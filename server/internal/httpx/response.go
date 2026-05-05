package httpx

import "encoding/json"

type OkResponse struct {
	Status int `json:"status"`
	Data   any `json:"data"`
}

type ErrorResponse struct {
	Status int      `json:"status"`
	Errors []string `json:"errors"`
}

func MarshalOK(status int, data any) ([]byte, error) {
	return json.Marshal(OkResponse{
		Status: status,
		Data:   data,
	})
}

func MarshalError(status int, errs []error) ([]byte, error) {
	return json.Marshal(ErrorResponse{
		Status: status,
		Errors: errorsToStrings(errs),
	})
}

func errorsToStrings(errs []error) []string {
	var result []string
	for _, e := range errs {
		result = append(result, e.Error())
	}
	return result
}
