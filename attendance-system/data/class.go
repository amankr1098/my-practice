package data

type ClassRequest struct {
	ClassName string `json:"className"`
}

type ClassBaseResponse struct {
	Id        string `json:"_id"`
	ClassName string `json:"className"`
	TeacherId string `json:"teacherId"`
}

type ClassResponse struct {
	ClassBaseResponse
	StudentId []string `json:"studentIds"`
}

type AddStudentReq struct {
	StudentId string `json:"studentId"`
}

type Student struct {
	Id    string `json:"_id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

type ClassDetailsResponse struct {
	ClassBaseResponse
	Students []Student `json:"students"`
}

type StudentAttendanceResponse struct {
	ClassId string  `json:"classId"`
	Status  *string `json:"status"`
}

type StartClassReq struct {
	ClassId string `json:"classId"`
}
