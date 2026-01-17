package api

import (
	"attendance-system/data"
	"attendance-system/db/model"
	"attendance-system/db/services"
	"attendance-system/util"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/sirupsen/logrus"
)

type UserHandler struct {
	UserService services.UserService
}

func NewUserHandler(service services.Service) UserHandler {
	return UserHandler{
		UserService: service.UserService,
	}
}

func (handler *UserHandler) SignUpHandler(w http.ResponseWriter, r *http.Request) {
	logrus.Info("SignUpHandler called .. ")

	authrequest := &data.AuthSignUpRequest{}
	// TODO:VALIDATION of payload
	err := json.NewDecoder(r.Body).Decode(authrequest)
	if err != nil {
		errMsg := "error in fetching the payload " + err.Error()
		logrus.Error(errMsg)
		w = ConstructErrorApiReponse(data.INVALID_REQUEST_SCHEMA, http.StatusBadRequest, w)
		return

	}

	err = util.Validate.Struct(authrequest)
	if err != nil {
		errMsg := "error in validating the payload " + err.Error()
		logrus.Error(errMsg)
		w = ConstructErrorApiReponse(data.INVALID_REQUEST_SCHEMA, http.StatusBadRequest, w)
		return

	}

	//check email exist or not
	user, _ := handler.UserService.FindByEmail(authrequest.Email)
	if user != nil {
		errMsg := "error : Email already exists with email " + user.Email
		logrus.Error(errMsg)
		w = ConstructErrorApiReponse(data.EMAIL_ALREADY_REQUEST, http.StatusBadRequest, w)
		return
	}

	user = &model.Users{
		Id:       model.GetObjectId(),
		Name:     authrequest.Name,
		Email:    authrequest.Email,
		Password: authrequest.Password, // NEED TO ENCRYPT THE PASSWORD
		Role:     authrequest.Role,
	}

	err = handler.UserService.CreateUser(user)
	if err != nil {
		errMsg := "error in sign up the user " + authrequest.Name
		logrus.Error(errMsg)
		w = ConstructErrorApiReponse(errMsg, http.StatusInternalServerError, w)
		return
	}

	resposeData := data.AuthSignUpResponse{
		User: data.User{
			Id:    user.Id,
			Name:  user.Name,
			Email: user.Email,
			Role:  user.Role,
		},
	}

	w = ConstructSuccessApiResponse(http.StatusCreated, resposeData, w)
}

func (handler *UserHandler) LoginHandler(w http.ResponseWriter, r *http.Request) {
	logrus.Info("Login handler called ....")

	loginRequest := &data.LoginRequest{}

	err := json.NewDecoder(r.Body).Decode(loginRequest)
	if err != nil {
		errMsg := "error in reading the request " + err.Error()
		logrus.Error(errMsg)
		w = ConstructErrorApiReponse(data.INVALID_REQUEST_SCHEMA, http.StatusBadRequest, w)
		return
	}
	err = util.Validate.Struct(loginRequest)
	if err != nil {
		logrus.Error(err.Error())
		w = ConstructErrorApiReponse(data.INVALID_REQUEST_SCHEMA, http.StatusBadRequest, w)
		return
	}

	user, _ := handler.UserService.FindByEmail(loginRequest.Email)
	if user == nil {
		errMsg := "error : Email not exists with email " + loginRequest.Email
		logrus.Error(errMsg)
		w = ConstructErrorApiReponse(data.INVAILD_CREDS, http.StatusBadRequest, w)
		return
	}

	if strings.Compare(loginRequest.Password, user.Password) != 0 {
		errMsg := "password didn't match "
		logrus.Error(errMsg)
		w = ConstructErrorApiReponse(data.INVAILD_CREDS, http.StatusBadRequest, w)
		return
	}
	token, err := util.GenratejwtToken(user.Id, user.Role)

	if err != nil {
		errMsg := "error in generating the token " + err.Error()
		logrus.Error(errMsg)
		w = ConstructErrorApiReponse("error in genrating the token", http.StatusInternalServerError, w)
		return
	}

	loginResponse := data.LoginResponse{
		Token: token,
	}

	w = ConstructSuccessApiResponse(http.StatusOK, loginResponse, w)

}

func (handler *UserHandler) GetUserHandler(w http.ResponseWriter, r *http.Request) {
	logrus.Info("GetUserHandler called ...")

	userId := r.Header.Get("userId")

	user, err := handler.UserService.FindByUserId(userId)
	if err != nil {
		logrus.Errorf("error in fetching the user by id %v and error [%v]", userId, err.Error())
		w = ConstructErrorApiReponse(data.USER_NOT_FOUND, http.StatusNotFound, w)
		return
	}

	userData := data.User{
		Id:    userId,
		Name:  user.Name,
		Email: user.Email,
		Role:  user.Role,
	}

	w = ConstructSuccessApiResponse(http.StatusOK, userData, w)

}

func (handler *UserHandler) GetStudentsHandler(w http.ResponseWriter, r *http.Request) {

	role := r.Header.Get("role")

	if err := VerifyRole(role, data.TEACHER); err != nil {
		logrus.Error("Invalid role type ", role)
		w = ConstructErrorApiReponse(err.Error(), http.StatusForbidden, w)
		return
	}

	students := []data.Student{}

	studentsList, _ := handler.UserService.FindByRoleType(data.STUDENT)

	for _, studentData := range studentsList {

		student := data.Student{
			Id:    studentData.Id,
			Name:  studentData.Name,
			Email: studentData.Email,
		}
		students = append(students, student)
	}

	w = ConstructSuccessApiResponse(http.StatusOK, students, w)

}
