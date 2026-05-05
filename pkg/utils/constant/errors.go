package constant

import "errors"

var (
	// Generic HTTP errors
	ErrBadRequest          = errors.New("bad request")
	ErrUnauthorized        = errors.New("unauthorized")
	ErrForbidden           = errors.New("forbidden")
	ErrNotFound            = errors.New("not found")
	ErrConflict            = errors.New("conflict")
	ErrMethodNotAllowed    = errors.New("method not allowed")
	ErrInternalServerError = errors.New("internal server error")
	ErrExpectedError       = errors.New("expected error")

	// Specific errors
	ErrRecordNotFound       = errors.New("record not found")
	ErrInvalidFormatID      = errors.New("invalid format ID")
	ErrInvalidFormatData    = errors.New("invalid format data")
	ErrAuthNotProvided      = errors.New("authorization not provided")
	ErrInvalidToken         = errors.New("invalid token")
	ErrDataInToken          = errors.New("user_id not found in token")
	ErrUserNotAuthenticated = errors.New("user not authenticated")
	ErrUserNotValid         = errors.New("user not found")
	ErrInvalidPassword      = errors.New("invalid password")
	ErrInvalidEmail         = errors.New("invalid email")
	ErrInvalidUsername      = errors.New("invalid username")
	ErrInvalidEmailPassword = errors.New("invalid email or password")
	ErrEmailAlreadyRegister = errors.New("email already registered")
	ErrReqBodyToLarge       = errors.New("request body too large")
	ErrParseMultipartForm   = errors.New("failed to parse multipart form")
	ErrReqDataRequired      = errors.New("request data is required")
	ErrDataAlreadyExist     = errors.New("data already exist")
	ErrExpiredToken         = errors.New("token has expired")
)
