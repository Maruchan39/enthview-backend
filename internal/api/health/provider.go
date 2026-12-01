package health

import (
	"enthview-backend/pkg/bootstrap"
)

func Provide() {
	bootstrap.Provide(newController)
	bootstrap.Provide(newRouter)

	bootstrap.Invoke(func(r *router) {
		r.register()
	})
}
