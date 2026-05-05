package httpx

import "encoding/json"

type FieldError struct {
	Field   string `json:"field,omitempty"`
	Message string `json:"message"`
}

func Err(message string) FieldError {
	return FieldError{Message: message}
}

func FieldErr(field, message string) FieldError {
	return FieldError{Field: field, Message: message}
}

type OkResponse struct {
	Status int `json:"status"`
	Data   any `json:"data"`
}

type ErrorResponse struct {
	Status int          `json:"status"`
	Errors []FieldError `json:"errors"`
}

func MarshalOK(status int, data any) ([]byte, error) {
	return json.Marshal(OkResponse{
		Status: status,
		Data:   data,
	})
}

func MarshalError(status int, errs []FieldError) ([]byte, error) {
	return json.Marshal(ErrorResponse{
		Status: status,
		Errors: errs,
	})
}
