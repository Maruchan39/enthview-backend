package health

import (
	"github.com/labstack/echo/v4"
)

type router struct {
	api        *echo.Echo
	controller *controller
}

func newRouter(api *echo.Echo, controller *controller) *router {
	return &router{
		api:        api,
		controller: controller,
	}
}

func (r *router) register() {
	group := r.api.Group("/v1/health")

	group.GET("", r.controller.check)
}
