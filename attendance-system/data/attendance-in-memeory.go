package data

import "time"

type ActiveSession struct {
	ClassId    string            `json:"classId"`
	TeacherId  string            `json:"teacherId"`
	StartedAt  string            `json:"startedAt"`
	Attendance map[string]string `json:"attendance,omitempty"`
}

var Session *ActiveSession = nil

func InitActiveSession(classId string, teacherId string) *ActiveSession {
	now := time.Now().UTC()
	// Format time with milliseconds to match JavaScript Date.toISOString() format
	currentTime := now.Truncate(time.Millisecond).Format("2006-01-02T15:04:05.000Z")
	return &ActiveSession{
		ClassId:    classId,
		TeacherId:  teacherId,
		StartedAt:  currentTime,
		Attendance: make(map[string]string),
	}
}
