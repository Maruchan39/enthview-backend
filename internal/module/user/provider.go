package user

import (
	"enthview-backend/pkg/bootstrap"
)

func Provide() {
	bootstrap.Provide(newRepository)
	bootstrap.Provide(newService)
}
