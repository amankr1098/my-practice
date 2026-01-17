package main

import (
	"attendance-system/api"
	"attendance-system/db"
	"attendance-system/db/services"
	"attendance-system/util"
	"attendance-system/websocket"
	"net/http"

	"github.com/joho/godotenv"
	"github.com/sirupsen/logrus"
)

func main() {
	// logrus.SetFormatter(&logrus.JSONFormatter{})
	logrus.Info("Starting the attendance system....")

	err := godotenv.Load()
	if err != nil {
		logrus.Error("error in loading env , error : ", err.Error())
	}
	util.InitValidation()

	db.Connect()

	db.CreateDatabase()

	for _, name := range db.ModelName {
		db.CreateCollection(name)
	}
	service := services.NewService()

	userHandler := api.NewUserHandler(service)
	classHandler := api.NewClassHandler(service)

	router := http.NewServeMux()

	router.HandleFunc("POST /auth/signup", userHandler.SignUpHandler)
	router.HandleFunc("POST /auth/login", userHandler.LoginHandler)
	router.HandleFunc("GET /auth/me", api.AuthorizeHandler(userHandler.GetUserHandler))

	router.Handle("GET /students", api.AuthorizeHandler(userHandler.GetStudentsHandler))

	router.HandleFunc("POST /class", api.AuthorizeHandler(classHandler.CreateClassHandler))
	router.HandleFunc("POST /class/{id}/add-student", api.AuthorizeHandler(classHandler.AddStudentToClassHandler))
	router.HandleFunc("GET /class/{id}", api.AuthorizeHandler(classHandler.GetClassHandler))
	router.HandleFunc("GET /class/{id}/my-attendance", api.AuthorizeHandler(classHandler.GetStudentAttendance))

	router.HandleFunc("POST /attendance/start", api.AuthorizeHandler(classHandler.StartClassHandler))

	router.HandleFunc("/ws", websocket.WebSocketHandler)

	if err := http.ListenAndServe(":8000", router); err != nil {
		logrus.Errorf("connect failed %v", err.Error())
	}
}
