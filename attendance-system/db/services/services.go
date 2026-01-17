package services

import (
	"attendance-system/db"
)

type Service struct {
	UserService
	ClassService
	AttendanceService
}

func NewService() Service {
	return Service{
		UserService:       NewUserService(db.GetDataBase().Collection("users")),
		ClassService:      NewClassService(db.GetDataBase().Collection("class")),
		AttendanceService: NewAttendanceService(db.GetDataBase().Collection("attendance")),
	}
}
