package api

import (
	"attendance-system/data"
	"attendance-system/util"
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/sirupsen/logrus"
)

func ConstructErrorApiReponse(errorMessage string, statusCode int, w http.ResponseWriter) http.ResponseWriter {
	w.Header().Set(data.HEADERS_CONTENT_TYPE, data.HEADERS_APPLICATION_JSON)
	apiReponse := data.ApiResponse{
		Success: false,
		Error:   errorMessage,
	}
	logrus.Errorf("API RESPONSE statuscode %v and response %#v", statusCode, apiReponse)
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(&apiReponse)
	return w
}

func ConstructSuccessApiResponse(statusCode int, responsedata any, w http.ResponseWriter) http.ResponseWriter {
	w.Header().Set(data.HEADERS_CONTENT_TYPE, data.HEADERS_APPLICATION_JSON)
	apiReponse := data.ApiResponse{
		Success: true,
		Data:    responsedata,
	}

	logrus.Infof("response printing %#v", apiReponse)
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(&apiReponse)
	return w
}

func AuthorizeHandler(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		logrus.Info("AuthorizeHandler called ...")
		token := r.Header.Get("Authorization")
		if token == "" {
			token = r.URL.Query().Get("token")
		}
		logrus.Info("token ... ", token)
		parsedData, err := util.AuthorizeToken(token)
		if err != nil {
			logrus.Error("error in Authorize token " + err.Error())

			w = ConstructErrorApiReponse(err.Error(), http.StatusUnauthorized, w)
			return
		}

		r.Header.Set("userId", parsedData.UserID)
		r.Header.Set("role", parsedData.Role)
		next.ServeHTTP(w, r)
	}
}

func VerifyRole(role string, validRole string) error {
	if strings.Compare(role, validRole) == 0 {
		return nil
	}

	if validRole == "teacher" {
		return errors.New(data.FORBIDDEN_ACCESS_TEACHER)
	}

	return errors.New(data.FORBIDDEN_ACCESS_STUDENT)
}
