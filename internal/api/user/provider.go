package user

import (
	"enthview-backend/pkg/bootstrap"
	"enthview-backend/pkg/validator"

	"github.com/labstack/echo/v4"
	"go.uber.org/dig"
)

func Provide() {
	bootstrap.Provide(newController)
	bootstrap.Provide(func(p struct {
		dig.In
		API        *echo.Echo
		Controller *controller
	}) *router {
		return newRouter(p.API, p.Controller)
	})

	bootstrap.Invoke(func(r *router) {
		r.register()
	})

	bootstrap.Invoke(func(v *validator.FormValidator) {
		registerValidationRules(v)
	})
}
