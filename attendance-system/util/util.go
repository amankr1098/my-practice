package util

import (
	"attendance-system/data"
	"context"
	"errors"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/golang-jwt/jwt/v5"
	"github.com/sirupsen/logrus"
)

var Validate *validator.Validate

func GetContext(timeout time.Duration) (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.TODO(), timeout)
}

func GenratejwtToken(userId string, role string) (string, error) {

	claims := jwt.MapClaims{
		"userId": userId,
		"role":   role,
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	logrus.Info(token)
	tokenString, err := token.SignedString([]byte(data.JWT_SECRET_KEY))

	if err != nil {
		logrus.Error("GenratejwtToken , error : ", err.Error())
		return "", err
	}

	return tokenString, nil
}

func AuthorizeToken(token string) (*data.JwtAuth, error) {
	t, err := jwt.Parse(token, func(t *jwt.Token) (any, error) {
		return []byte(data.JWT_SECRET_KEY), nil
	})

	if err != nil {
		logrus.Error("error in parsing the token ", err.Error())
		return nil, errors.New(data.UNAUTHORIZED_MESSAGE)
	}
	if !t.Valid {
		return nil, errors.New(data.UNAUTHORIZED_MESSAGE)
	}

	userId := ""
	role := ""
	if claims, ok := t.Claims.(jwt.MapClaims); ok {
		userId = claims["userId"].(string)
		role = claims["role"].(string)
	}
	if len(userId) == 0 || len(role) == 0 {
		return nil, errors.New(data.UNAUTHORIZED_MESSAGE)
	}

	return &data.JwtAuth{
		UserID: userId,
		Role:   role,
	}, nil
}

func InitValidation() {
	Validate = validator.New(validator.WithRequiredStructEnabled())
}
