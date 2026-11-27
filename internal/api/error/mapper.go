package error

import (
	"errors"

	"github.com/labstack/echo/v4"
)

var errorMappings = map[error]*APIError{
	echo.ErrUnauthorized: New(GroupGeneral, CodeUnauthorized, echo.ErrUnauthorized.Error(), echo.ErrUnauthorized.Code),
	echo.ErrNotFound:     New(GroupGeneral, CodeRouteNotFound, echo.ErrNotFound.Error(), echo.ErrNotFound.Code),
}

func mapToAPIError(err error) *APIError {
	for k, v := range errorMappings {
		if errors.Is(err, k) {
			return v
		}
	}

	var echoErr *echo.HTTPError
	if errors.As(err, &echoErr) && echoErr.Code < 500 {
		return New(GroupGeneral, CodeEchoHTTPError, echoErr.Error(), echoErr.Code)
	}
	return nil
}
