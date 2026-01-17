package websocket

import (
	"attendance-system/data"
	"attendance-system/db"
	"attendance-system/util"
	"encoding/json"
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/websocket"
	"github.com/sirupsen/logrus"
)

var upgrader = websocket.Upgrader{
	HandshakeTimeout: time.Duration(10 * time.Second),
}

type WsMessage struct {
	EventName string `json:"event"`
	Data      any    `json:"data,omitempty"`
}

type UserInfo struct {
	UserId string
	Role   string
}

type Client struct {
	Conn     *websocket.Conn
	UserInfo UserInfo
}

var mutex = &sync.Mutex{}

var Clients = make(map[*Client]bool, 0)

var BroadCast = make(chan []byte)

func WebSocketHandler(w http.ResponseWriter, r *http.Request) {

	token := r.URL.Query().Get("token")
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		w.Header().Set(data.HEADERS_CONTENT_TYPE, data.HEADERS_APPLICATION_JSON)
		apiReponse := data.ApiResponse{
			Success: false,
			Error:   "Connection failure " + err.Error(),
		}
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(&apiReponse)
		return
	}
	jwtData, err := util.AuthorizeToken(token)
	if err != nil {
		message := WsMessage{
			EventName: "ERROR",
			Data: map[string]string{
				"message": "Unauthorized or invalid token",
			},
		}
		// dataMeesage, _ := json.Marshal(message)
		conn.WriteJSON(message)
		conn.Close()
		return
	}
	client := Client{
		UserInfo: UserInfo{
			UserId: jwtData.UserID,
			Role:   jwtData.Role,
		},
		Conn: conn,
	}

	Clients[&client] = true

	go HandleMessage()

	for {
		_, message, err := conn.ReadMessage()
		if err != nil {
			mutex.Lock()
			conn.Close()
			delete(Clients, &client)
			mutex.Unlock()
			break
		}
		response, cast := client.ProcessMessages(message)
		if response == nil {
			message := WsMessage{
				EventName: "ERROR",
				Data: map[string]string{
					"message": "Invalid message format",
				},
			}
			// dataMeesage, _ := json.Marshal(message)
			conn.WriteJSON(message)
			conn.Close()
			return
		}

		if cast == "unicast" {
			err := conn.WriteJSON(*response)
			if err != nil {
				conn.Close()
				delete(Clients, &client)
			}
			continue
		}

		msg, _ := json.Marshal(response)

		BroadCast <- msg
	}

}

func HandleMessage() {
	for {
		message := <-BroadCast

		dataMsg := &WsMessage{}

		json.Unmarshal(message, dataMsg)

		mutex.Lock()

		for client := range Clients {
			err := client.Conn.WriteJSON(dataMsg)
			if err != nil {
				client.Conn.Close()
				delete(Clients, client)
			}
		}
		mutex.Unlock()

	}
}

func (client *Client) ProcessMessages(message []byte) (*WsMessage, string) {
	payloadMessage := &WsMessage{}

	err := json.Unmarshal(message, &payloadMessage)
	if err != nil {
		return nil, ""
	}

	response := &WsMessage{}
	logrus.Infof("payloadMessage %+v", payloadMessage)
	cast := "all"

	switch payloadMessage.EventName {
	case "ATTENDANCE_MARKED":
		response, cast = MarkAttendance(client.UserInfo.UserId, client.UserInfo.Role, payloadMessage.Data.(map[string]any))
	case "TODAY_SUMMARY":
		response, cast = TodaySummary(client.UserInfo.UserId, client.UserInfo.Role)
	case "MY_ATTENDANCE":
		response, cast = MyAttendance(client.UserInfo.Role, client.UserInfo.UserId)
	case "DONE":
		response, cast = DoneAttendance(client.UserInfo.UserId, client.UserInfo.Role)
	default:
		logrus.Info("wrong event name")
		response = &WsMessage{
			EventName: "ERROR",
			Data: map[string]string{
				"message": "Unknown event",
			},
		}

	}

	return response, cast

}

func MarkAttendance(userId, role string, wsdata map[string]any) (*WsMessage, string) {
	if role != data.TEACHER {
		d := map[string]string{
			"message": "Forbidden, teacher event only",
		}
		return &WsMessage{
			EventName: "ERROR",
			Data:      d,
		}, "unicast"
	}

	if data.Session == nil || data.Session.TeacherId != userId {
		d := map[string]string{
			"message": "No active attendance session",
		}
		return &WsMessage{
			EventName: "ERROR",
			Data:      d,
		}, "all"
	}
	// for k, v := range wsdata {
	// logrus.Info("k and v", k, v)
	// if strVal, ok := v.(string); ok {
	data.Session.Attendance[wsdata["studentId"].(string)] = wsdata["status"].(string)
	// }
	// }
	logrus.Info("attendance .. ", data.Session.Attendance)
	return &WsMessage{
		EventName: "ATTENDANCE_MARKED",
		Data:      wsdata,
	}, "all"
}

func TodaySummary(userId, role string) (*WsMessage, string) {
	if role != data.TEACHER {
		d := map[string]string{
			"message": "Forbidden, teacher event only",
		}
		return &WsMessage{
			EventName: "ERROR",
			Data:      d,
		}, "unicast"
	}

	if data.Session == nil || data.Session.TeacherId != userId {
		d := map[string]string{
			"message": "No active attendance session",
		}
		return &WsMessage{
			EventName: "ERROR",
			Data:      d,
		}, "all"
	}

	present := 0
	absent := 0

	for _, val := range data.Session.Attendance {
		switch val {
		case "present":
			present++
		case "absent":
			absent++
		}
	}

	responseData := make(map[string]any)
	responseData["present"] = present
	responseData["absent"] = absent
	responseData["total"] = present + absent
	return &WsMessage{
		EventName: "TODAY_SUMMARY",
		Data:      responseData,
	}, "all"
}

func MyAttendance(role string, userId string) (*WsMessage, string) {
	if role != data.STUDENT {
		d := map[string]string{
			"message": "Forbidden, student event only",
		}
		return &WsMessage{
			EventName: "ERROR",
			Data:      d,
		}, "unicast"
	}

	if data.Session == nil {
		d := map[string]string{
			"message": "No active attendance session",
		}
		return &WsMessage{
			EventName: "ERROR",
			Data:      d,
		}, "all"
	}
	status := "not yet updated"
	if val, ok := data.Session.Attendance[userId]; ok {
		if val != "" {
			status = val
		}
	} else {
		d := map[string]string{
			"message": "No active attendance session",
		}
		return &WsMessage{
			EventName: "ERROR",
			Data:      d,
		}, "all"
	}

	responseData := map[string]string{
		"status": status,
	}
	return &WsMessage{
		EventName: "MY_ATTENDANCE",
		Data:      responseData,
	}, "unicast"
}

func DoneAttendance(userId, role string) (*WsMessage, string) {
	if role != data.TEACHER {
		d := map[string]string{
			"message": "Forbidden, teacher event only",
		}
		return &WsMessage{
			EventName: "ERROR",
			Data:      d,
		}, "unicast"
	}

	if data.Session == nil || data.Session.TeacherId != userId {
		d := map[string]string{
			"message": "No active attendance session",
		}
		return &WsMessage{
			EventName: "ERROR",
			Data:      d,
		}, "all"
	}

	present := 0
	absent := 0

	for k, val := range data.Session.Attendance {
		if val == "" {
			data.Session.Attendance[k] = "absent"
			val = "absent"
		}
		switch val {
		case "present":
			present++
		case "absent":
			absent++
		}
	}

	responseData := make(map[string]any)
	responseData["message"] = "Attendance persisted"
	responseData["present"] = present
	responseData["absent"] = absent
	responseData["total"] = present + absent

	db.PersistAttendanceData()

	data.Session = nil

	return &WsMessage{
		EventName: "DONE",
		Data:      responseData,
	}, "all"

}
