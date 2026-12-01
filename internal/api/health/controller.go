package health

import (
	"net/http"

	"github.com/labstack/echo/v4"
)

type controller struct{}

func newController() *controller {
	return &controller{}
}

type response struct {
	Status string `json:"status"`
}

func (c *controller) check(ctx echo.Context) error {
	return ctx.JSON(http.StatusOK, response{Status: "ok"})
}
