package jsonhttp

import "github.com/labstack/echo/v4"

func ContextMiddleware(handler echo.HandlerFunc) echo.HandlerFunc {
	return func(echoContext echo.Context) error {
		context := NewContext(echoContext)

		return handler(context)
	}
}
