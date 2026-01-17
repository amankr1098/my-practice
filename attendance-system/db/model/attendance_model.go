package model

type Attendance struct {
	Id        string `bson:"_id"`
	ClassId   string `bson:"class_id"`
	StudentId string `bson:"student_id"`
	Status    string `bson:"status"`
}
