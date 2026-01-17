package data

var HEADERS_CONTENT_TYPE = "Content-Type"
var HEADERS_APPLICATION_JSON = "application/json"

//error

var (
	INVALID_REQUEST_SCHEMA   = "Invalid request schema"
	EMAIL_ALREADY_REQUEST    = "Email already exists"
	USER_NOT_FOUND           = "User not found"
	INVAILD_CREDS            = "Invalid email or password"
	UNAUTHORIZED_MESSAGE     = "Unauthorized, token missing or invalid"
	FORBIDDEN_ACCESS_TEACHER = "Forbidden, teacher access required"
	FORBIDDEN_ACCESS_STUDENT = "Forbidden, student access required"
	CLASS_ALREADY_REQUEST    = "Class already exists"
	CLASS_NOT_FOUND          = "Class not found"
	STUDENT_NOT_FOUND        = "Student not found"
	INVALID_ENROLLED_CLASS   = "Student not enrolled in this class"
	FORBIDDEN_CLASS          = "Forbidden, not class teacher"
)

//key

var JWT_SECRET_KEY = "attendance-system"

// role
var (
	TEACHER = "teacher"
	STUDENT = "student"
)
