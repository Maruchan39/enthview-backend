package user

import (
	pkgvalidator "enthview-backend/pkg/validator"
)

const LocationSharingValidationTag = "eq=true|eq=false"

type rule struct {
	tag        string
	errMessage string
}

var rules = []rule{
	{
		tag:        LocationSharingValidationTag,
		errMessage: "{0} must be either 'true' or 'false'",
	},
}

func registerValidationRules(v *pkgvalidator.FormValidator) {
	for _, r := range rules {
		v.AddTranslation(r.tag, r.errMessage)
	}
}
