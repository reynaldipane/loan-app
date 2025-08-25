package common

var (
	ErrInternalServerError = "ErrInternalServerError"
	ErrResourceNotFound    = "ErrResourceNotFound"
	ErrInvalidParams       = "ErrInvalidParams"
)

type AppError struct {
	Code    string
	Message string
}

func (e *AppError) Error() string {
	return e.Message
}

func NewError(code string, err error) *AppError {
	return &AppError{Code: code, Message: err.Error()}
}
