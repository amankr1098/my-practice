package api

import (
	"attendance-system/data"
	"attendance-system/db/model"
	"attendance-system/db/services"
	"encoding/json"
	"net/http"
	"slices"

	"github.com/sirupsen/logrus"
	"go.mongodb.org/mongo-driver/v2/bson"
)

type ClassHandler struct {
	UserService       services.UserService
	ClassService      services.ClassService
	AttendanceService services.AttendanceService
}

func NewClassHandler(service services.Service) ClassHandler {
	return ClassHandler{
		ClassService:      service.ClassService,
		UserService:       service.UserService,
		AttendanceService: service.AttendanceService,
	}
}

func (handler *ClassHandler) CreateClassHandler(w http.ResponseWriter, r *http.Request) {
	logrus.Info("CreateClassHandler called .... ")

	role := r.Header.Get("role")

	if err := VerifyRole(role, data.TEACHER); err != nil {
		logrus.Error("invalid role type ", role)
		w = ConstructErrorApiReponse(err.Error(), http.StatusForbidden, w)
		return
	}

	payload := &data.ClassRequest{}
	err := json.NewDecoder(r.Body).Decode(&payload)
	if err != nil {
		logrus.Error("error in parsing the payload ", err.Error())
		w = ConstructErrorApiReponse(data.INVALID_REQUEST_SCHEMA, http.StatusBadRequest, w)
		return
	}
	if payload.ClassName == "" {
		w = ConstructErrorApiReponse(data.INVALID_REQUEST_SCHEMA, http.StatusBadRequest, w)
		return
	}

	userId := r.Header.Get("userId")

	// classDb, _ := handler.ClassService.GetClassByName(payload.ClassName)
	// if classDb != nil {
	// 	logrus.Error("Class is already exist with name ", payload.ClassName)
	// 	w = ConstructErrorApiReponse(data.CLASS_ALREADY_REQUEST, http.StatusBadRequest, w)
	// 	return
	// }
	// if classDb == nil {
	classDb := &model.Class{
		Id:        model.GetObjectId(),
		ClassName: payload.ClassName,
		TeacherId: userId,
		StudentId: []string{},
	}
	err = handler.ClassService.CreateClass(classDb)
	if err != nil {
		w = ConstructErrorApiReponse("error in creating the class with name "+payload.ClassName, http.StatusInternalServerError, w)
		return
	}
	// }

	responseClass := data.ClassResponse{
		ClassBaseResponse: data.ClassBaseResponse{
			Id:        classDb.Id,
			ClassName: classDb.ClassName,
			TeacherId: classDb.TeacherId,
		},
		StudentId: classDb.StudentId,
	}

	w = ConstructSuccessApiResponse(http.StatusCreated, responseClass, w)

}

func (handler *ClassHandler) AddStudentToClassHandler(w http.ResponseWriter, r *http.Request) {
	logrus.Info("AddStudentToClassHandler called .....")

	role := r.Header.Get("role")
	userId := r.Header.Get("userId")

	if err := VerifyRole(role, data.TEACHER); err != nil {
		logrus.Error("Invalid role type ", role)
		w = ConstructErrorApiReponse(err.Error(), http.StatusForbidden, w)
		return
	}

	classId := r.PathValue("id")
	if len(classId) == 0 {
		w = ConstructErrorApiReponse("Id cannot be empty", http.StatusBadRequest, w)
		return
	}

	payload := &data.AddStudentReq{}
	err := json.NewDecoder(r.Body).Decode(&payload)
	if err != nil {
		logrus.Error("error in parsing the payload ", err.Error())
		w = ConstructErrorApiReponse(data.INVALID_REQUEST_SCHEMA, http.StatusBadRequest, w)
		return
	}

	if payload.StudentId == "" {
		w = ConstructErrorApiReponse(data.INVALID_REQUEST_SCHEMA, http.StatusBadRequest, w)
		return
	}

	class, err := handler.ClassService.GetClassById(classId)
	if err != nil {
		logrus.Errorf("error in fetching the class with Id %v and error [%v] ", classId, err.Error())
		w = ConstructErrorApiReponse(data.CLASS_NOT_FOUND, http.StatusNotFound, w)
		return
	}

	if class.TeacherId != userId {
		logrus.Errorf("error , teacher not belongs to this class ..")
		w = ConstructErrorApiReponse(data.FORBIDDEN_CLASS, http.StatusForbidden, w)
		return
	}

	_, err = handler.UserService.FindByUserId(payload.StudentId)
	if err != nil {
		logrus.Errorf("error in fetching the student with Id %v and error [%v] ", classId, err.Error())
		w = ConstructErrorApiReponse(data.STUDENT_NOT_FOUND, http.StatusNotFound, w)
		return
	}

	studentIds := class.StudentId
	if !slices.Contains(studentIds, payload.StudentId) {
		studentIds = append(studentIds, payload.StudentId)

		updateData := bson.D{{Key: "$set", Value: bson.D{{Key: "student_id", Value: studentIds}}}}

		err = handler.ClassService.UpdateClassById(classId, updateData)
		if err != nil {
			logrus.Error("error in updating the class ", err.Error())
			w = ConstructErrorApiReponse(err.Error(), http.StatusInternalServerError, w)
			return
		}
	}
	class.StudentId = studentIds
	responseClass := data.ClassResponse{
		ClassBaseResponse: data.ClassBaseResponse{
			Id:        class.Id,
			ClassName: class.ClassName,
			TeacherId: class.TeacherId,
		},
		StudentId: class.StudentId,
	}

	w = ConstructSuccessApiResponse(http.StatusOK, responseClass, w)

}

func (handler *ClassHandler) GetClassHandler(w http.ResponseWriter, r *http.Request) {
	logrus.Info("GetClassHandler called..")

	classId := r.PathValue("id")
	if len(classId) == 0 {
		w = ConstructErrorApiReponse(data.INVALID_REQUEST_SCHEMA, http.StatusBadRequest, w)
		return
	}
	userId := r.Header.Get("userId")
	role := r.Header.Get("role")
	class, err := handler.ClassService.GetClassById(classId)
	if err != nil {
		logrus.Errorf("error in fetching the class with Id %v and error [%v] ", classId, err.Error())
		w = ConstructErrorApiReponse(data.CLASS_NOT_FOUND, http.StatusNotFound, w)
		return
	}

	if role == data.TEACHER && class.TeacherId != userId {
		logrus.Errorf("error , teacher not belongs to this class ..")
		w = ConstructErrorApiReponse(data.FORBIDDEN_CLASS, http.StatusForbidden, w)
		return
	}

	students := []data.Student{}

	for _, studentId := range class.StudentId {
		if role == data.STUDENT && userId != studentId {
			continue
		}
		studentDb, _ := handler.UserService.FindByUserId(studentId)
		if studentDb != nil {
			student := data.Student{
				Id:    studentDb.Id,
				Name:  studentDb.Name,
				Email: studentDb.Email,
			}
			students = append(students, student)
		}
	}

	if len(students) == 0 {
		logrus.Errorf("error , Student not belongs to this class ..")
		w = ConstructErrorApiReponse(data.FORBIDDEN_CLASS, http.StatusForbidden, w)
		return
	}

	responseClass := data.ClassDetailsResponse{
		ClassBaseResponse: data.ClassBaseResponse{
			Id:        class.Id,
			ClassName: class.ClassName,
			TeacherId: class.TeacherId,
		},
		Students: students,
	}

	w = ConstructSuccessApiResponse(http.StatusOK, responseClass, w)

}

func (handler *ClassHandler) GetStudentAttendance(w http.ResponseWriter, r *http.Request) {
	role := r.Header.Get("role")

	if err := VerifyRole(role, data.STUDENT); err != nil {
		logrus.Error("Invalid role type ", role)
		w = ConstructErrorApiReponse(err.Error(), http.StatusForbidden, w)
		return
	}

	classId := r.PathValue("id")
	if len(classId) == 0 {
		w = ConstructErrorApiReponse(data.INVALID_REQUEST_SCHEMA, http.StatusBadRequest, w)
		return
	}

	userId := r.Header.Get("userId")

	_, err := handler.ClassService.GetClassByClassIdAndStudentId(classId, userId)
	if err != nil {
		logrus.Error("student not enrolled to this class ")
		w = ConstructErrorApiReponse(data.INVALID_ENROLLED_CLASS, http.StatusBadRequest, w)
		return
	}

	attendance, _ := handler.AttendanceService.FetchAttendnaceByClassAndStudentId(classId, userId)

	response := data.StudentAttendanceResponse{
		ClassId: classId,
		Status:  nil,
	}

	if attendance != nil && attendance.Status != "" {
		response.Status = &attendance.Status
	}

	w = ConstructSuccessApiResponse(http.StatusCreated, response, w)
}

func (handler *ClassHandler) StartClassHandler(w http.ResponseWriter, r *http.Request) {
	logrus.Info("StartClassHandler called ... ")
	role := r.Header.Get("role")

	if err := VerifyRole(role, data.TEACHER); err != nil {
		logrus.Error("Invalid role type ", role)
		w = ConstructErrorApiReponse(err.Error(), http.StatusForbidden, w)
		return
	}

	payload := &data.StartClassReq{}

	err := json.NewDecoder(r.Body).Decode(&payload)
	if err != nil {
		logrus.Error("error in parsing the payload ", err.Error())
		w = ConstructErrorApiReponse(data.INVALID_REQUEST_SCHEMA, http.StatusBadRequest, w)
		return
	}

	classId := payload.ClassId
	if len(classId) == 0 {
		w = ConstructErrorApiReponse(data.INVALID_REQUEST_SCHEMA, http.StatusBadRequest, w)
		return
	}

	userId := r.Header.Get("userId")

	class, err := handler.ClassService.GetClassById(classId)
	if err != nil {
		logrus.Errorf("error in fetching the class with Id %v and error [%v] ", classId, err.Error())
		w = ConstructErrorApiReponse(data.CLASS_NOT_FOUND, http.StatusNotFound, w)
		return
	}

	if class.TeacherId != userId {
		logrus.Errorf("error , teacher not belongs to this class ..")
		w = ConstructErrorApiReponse(data.FORBIDDEN_CLASS, http.StatusForbidden, w)
		return
	}

	data.Session = data.InitActiveSession(classId, class.TeacherId)

	response := &data.ActiveSession{
		ClassId:   classId,
		StartedAt: data.Session.StartedAt,
	}

	for _, val := range class.StudentId {
		data.Session.Attendance[val] = ""
	}

	w = ConstructSuccessApiResponse(http.StatusOK, response, w)

}
