package db

import (
	"attendance-system/data"
	"attendance-system/db/model"
	"attendance-system/util"
	"context"
	"os"
	"time"

	"github.com/sirupsen/logrus"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

var dbClient *mongo.Client
var database *mongo.Database

func Connect() {
	uri := os.Getenv("MONGODB_URI")

	logrus.Info("URI ", uri)

	optionclient := options.Client().ApplyURI(uri)

	client, err := mongo.Connect(optionclient)
	if err != nil {
		logrus.Error("error in connecting with mongodb")
		os.Exit(1)
		return
	}

	if err := client.Ping(context.TODO(), nil); err != nil {
		logrus.Error("error in pinging mongo db")
		os.Exit(1)
		return
	}
	dbClient = client
}

func GetDbClient() *mongo.Client {
	if dbClient == nil {
		logrus.Error("dbclient is nil .. exiting the program")
		os.Exit(1)
	}
	return dbClient
}

func CreateDatabase() {
	databaseClient := GetDbClient().Database("attendance_system")
	if databaseClient == nil {
		logrus.Error("error in database creation..")
		os.Exit(1)
	}
	database = databaseClient
}

func GetDataBase() *mongo.Database {
	if database == nil {
		logrus.Error("error database client is nil , exiting the program")
		os.Exit(1)
	}
	return database
}

func CreateCollection(name string) {
	ctx, cancel := util.GetContext(10 * time.Second)
	defer cancel()
	err := GetDataBase().CreateCollection(ctx, name)
	if err != nil {
		logrus.Error("error in creating the collection with name ", name)
		return
	}

	logrus.Info("collection successfully created...")
}

func PersistAttendanceData() {
	collection := GetDataBase().Collection("attendance")
	for key, val := range data.Session.Attendance {
		attendance := model.Attendance{
			Id:        model.GetObjectId(),
			ClassId:   data.Session.ClassId,
			StudentId: key,
			Status:    val,
		}
		result, err := collection.InsertOne(context.Background(), attendance)
		if err != nil {
			return
		}
		logrus.Info("sucessfully created the attendance ", result.InsertedID)
	}
}
