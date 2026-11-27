package error

import (
	"log/slog"
	"net/http"

	"github.com/cockroachdb/errors"
	"github.com/labstack/echo/v4"
)

type Handler struct {
}

func NewHandler() *Handler {
	return &Handler{}
}

func (h *Handler) Handle(err error, ctx echo.Context) {
	httpStatus := http.StatusInternalServerError
	var apiErr *APIError
	var e *APIError
	if errors.As(err, &e) {
		apiErr = e
		httpStatus = e.HTTPStatus
	} else if mapped := mapToAPIError(err); mapped != nil {
		apiErr = mapped
		httpStatus = mapped.HTTPStatus
	} else {
		details := []Detail{
			{
				Message: err.Error(),
			},
		}
		apiErr = New(GroupGeneral, CodeInternalError, MessageUnexpectedError, http.StatusInternalServerError, details...)
	}

	if isInternalServerErrorCode(httpStatus) {
		slog.Error("Internal server error occurred",
			"error", err.Error(),
		)
	}

	if ctx.Response().Committed {
		return
	}

	if err = ctx.JSON(httpStatus, Response{Error: apiErr}); err != nil {
		slog.Error("Failed to send error message", "error", err)
	}
}

func isInternalServerErrorCode(code int) bool {
	return (code / 100) == 5
}
