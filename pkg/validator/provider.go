package validator

import "enthview-backend/pkg/bootstrap"

func Provide() {
	bootstrap.Provide(NewFormValidator)
}
