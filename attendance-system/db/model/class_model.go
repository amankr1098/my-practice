package model

type Class struct {
	Id        string   `bson:"_id"`
	ClassName string   `bson:"class_name"`
	TeacherId string   `bson:"teacher_id"`
	StudentId []string `bson:"student_id"`
}
