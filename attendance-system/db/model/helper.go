package model

import (
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func GetObjectId() string {
	return primitive.NewObjectID().Hex()
}
