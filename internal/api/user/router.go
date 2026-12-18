package user

import (
	"github.com/labstack/echo/v4"
)

type router struct {
	api        *echo.Echo
	controller *controller
}

func newRouter(
	api *echo.Echo,
	controller *controller,
) *router {
	return &router{
		api:        api,
		controller: controller,
	}
}

func (r *router) register() {
	group := r.api.Group("/v1/users")

	group.GET("", r.controller.find)
	group.GET("/count", r.controller.count)
	group.POST("", r.controller.create)

	group.GET("/:id", r.controller.get)
	group.PUT("/:id", r.controller.update)
	group.DELETE("/:id", r.controller.delete)
}
