package services

import (
	"attendance-system/db/model"
	"context"

	"github.com/sirupsen/logrus"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type ClassService struct {
	collection *mongo.Collection
}

func NewClassService(collection *mongo.Collection) ClassService {
	return ClassService{
		collection: collection,
	}
}

func (r *ClassService) CreateClass(class *model.Class) error {

	result, err := r.collection.InsertOne(context.Background(), class)
	if err != nil {
		return err
	}
	logrus.Info("sucessfully creted the class ", result.InsertedID)
	return nil
}

func (r *ClassService) GetClassByName(name string) (*model.Class, error) {
	class := &model.Class{}
	filter := bson.D{{Key: "class_name", Value: name}}
	err := r.collection.FindOne(context.Background(), filter).Decode(class)
	if err != nil {
		return nil, err
	}
	return class, nil
}

func (r *ClassService) GetClassById(id string) (*model.Class, error) {
	class := &model.Class{}
	filter := bson.D{{Key: "_id", Value: id}}
	err := r.collection.FindOne(context.Background(), filter).Decode(class)
	if err != nil {
		return nil, err
	}
	return class, nil
}

func (r *ClassService) UpdateClassById(id string, update any) error {
	result, err := r.collection.UpdateByID(context.Background(), id, update)
	if err != nil {
		return err
	}
	logrus.Info("sucessfully updated the class ", result.ModifiedCount)
	return nil
}

func (r *ClassService) GetClassByTeacherIdAndClassId(teacherId, classId string) (*model.Class, error) {
	class := &model.Class{}
	filter := bson.D{{Key: "_id", Value: classId}, {Key: "teacher_id", Value: teacherId}}
	err := r.collection.FindOne(context.Background(), filter).Decode(class)
	if err != nil {
		return nil, err
	}
	return class, nil
}

func (r *ClassService) GetClassByClassIdAndStudentId(classId string, studentId string) (*model.Class, error) {
	class := &model.Class{}
	filter := bson.D{{Key: "_id", Value: classId}, {Key: "student_id", Value: studentId}}
	err := r.collection.FindOne(context.Background(), filter).Decode(class)
	if err != nil {
		return nil, err
	}
	return class, nil
}
