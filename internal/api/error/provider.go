package error

import "enthview-backend/pkg/bootstrap"

func Provide() {
	bootstrap.Provide(NewHandler)
}
