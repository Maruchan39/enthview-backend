package error

import (
	"fmt"
	"net/http"

	"enthview-backend/pkg/validator"
)

type Detail struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

type APIError struct {
	Code       int      `json:"code"`
	Message    string   `json:"message"`
	Details    []Detail `json:"details"`
	HTTPStatus int      `json:"-"`
}

func (e *APIError) Error() string {
	return fmt.Sprintf("code=%d status=%d msg=%s", e.Code, e.HTTPStatus, e.Message)
}

type Response struct {
	Error *APIError `json:"error"`
}

func New(groupCode, errorCode int, message string, status int, details ...Detail) *APIError {
	detailSlice := details
	if detailSlice == nil {
		detailSlice = make([]Detail, 0)
	}
	return &APIError{
		Code:       groupCode*1000 + errorCode,
		Message:    message,
		Details:    detailSlice,
		HTTPStatus: status,
	}
}

func NewBindError(groupCode int, err error) *APIError {
	return New(groupCode, CodeBindError, err.Error(), http.StatusBadRequest)
}

func NewValidationError(groupCode int, errors validator.ValidationErrors) *APIError {
	return New(groupCode, CodeValidationError, MessageValidationError, http.StatusBadRequest, ValidationErrsToDetails(errors)...)
}

func NewInternalError(groupCode int, err error) *APIError {
	return New(groupCode, CodeInternalError, err.Error(), http.StatusInternalServerError)
}

func ValidationErrsToDetails(validationErrs map[string]string) []Detail {
	details := make([]Detail, 0, len(validationErrs))
	for field, msg := range validationErrs {
		details = append(details, Detail{
			Field:   field,
			Message: msg,
		})
	}
	return details
}
