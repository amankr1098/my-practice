package services

import (
	"attendance-system/db/model"
	"context"

	"github.com/sirupsen/logrus"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type AttendanceService struct {
	collection *mongo.Collection
}

func NewAttendanceService(collection *mongo.Collection) AttendanceService {
	return AttendanceService{
		collection: collection,
	}
}

func (r *AttendanceService) CreateAttendance(attendance *model.Attendance) error {
	result, err := r.collection.InsertOne(context.Background(), attendance)
	if err != nil {
		return err
	}
	logrus.Info("sucessfully created the attendance ", result.InsertedID)
	return nil
}

func (r *AttendanceService) FetchAttendnaceByClassAndStudentId(classId, studentId string) (*model.Attendance, error) {
	attendance := &model.Attendance{}
	filter := bson.D{{Key: "class_id", Value: classId}, {Key: "student_id", Value: studentId}}
	err := r.collection.FindOne(context.Background(), filter).Decode(attendance)
	if err != nil {
		return nil, err
	}
	return attendance, nil
}
