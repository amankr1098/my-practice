package services

import (
	"attendance-system/db/model"
	"context"

	"github.com/sirupsen/logrus"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type UserService struct {
	collection *mongo.Collection
}

func NewUserService(collection *mongo.Collection) UserService {
	return UserService{
		collection: collection,
	}
}

func (r *UserService) CreateUser(user *model.Users) error {
	result, err := r.collection.InsertOne(context.Background(), user)
	if err != nil {
		return err
	}

	logrus.Info("user created successfully , id ", result.InsertedID)

	return nil
}

func (r *UserService) FindByUserId(id string) (*model.Users, error) {
	user := &model.Users{}
	filter := bson.D{{Key: "_id", Value: id}}
	err := r.collection.FindOne(context.Background(), filter).Decode(user)
	if err != nil {
		return nil, err
	}

	return user, nil
}

func (r *UserService) FindByEmail(email string) (*model.Users, error) {
	user := &model.Users{}
	filter := bson.D{{Key: "email", Value: email}}
	err := r.collection.FindOne(context.Background(), filter).Decode(user)
	if err != nil {
		return nil, err
	}
	return user, nil
}

func (r *UserService) FindByRoleType(role string) ([]*model.Users, error) {
	users := make([]*model.Users, 0)

	filter := bson.D{{Key: "role", Value: role}}
	cursor, err := r.collection.Find(context.Background(), filter)
	if err != nil {
		return users, err
	}

	err = cursor.All(context.Background(), &users)
	if err != nil {
		return users, err
	}
	return users, nil
}
