package validator

import (
	"strings"

	"github.com/go-playground/locales/en"
	ut "github.com/go-playground/universal-translator"
	"github.com/go-playground/validator/v10"
	errorEn "github.com/go-playground/validator/v10/translations/en"
)

type ValidationErrors map[string]string

func (errs ValidationErrors) Error() string {
	var errorMessages []string
	for field, message := range errs {
		errorMessages = append(errorMessages, field+": "+message)
	}
	return strings.Join(errorMessages, ", ")
}

type FormValidator struct {
	validator  *validator.Validate
	translator *ut.Translator
}

func NewFormValidator() *FormValidator {
	enLocale := en.New()
	uni := ut.New(enLocale, enLocale)

	t, _ := uni.GetTranslator(enLocale.Locale())
	v := validator.New()

	_ = errorEn.RegisterDefaultTranslations(v, t)

	return &FormValidator{
		validator:  v,
		translator: &t,
	}
}

func (v *FormValidator) RegisterValidation(tag string, fn validator.Func) {
	_ = v.validator.RegisterValidation(tag, fn)
}

func (v *FormValidator) AddTranslation(tag string, message string) {
	registerFn := func(ut ut.Translator) error {
		return ut.Add(tag, message, false)
	}

	transFn := func(ut ut.Translator, fe validator.FieldError) string {
		fp := fe.Param()
		ft := fe.Tag()

		t, err := ut.T(ft, fe.Field(), fp)
		if err != nil {
			return fe.(error).Error()
		}
		return t
	}

	_ = v.validator.RegisterTranslation(tag, *v.translator, registerFn, transFn)
}

func (v *FormValidator) Validate(i interface{}) error {
	err := v.validator.Struct(i)
	if err == nil {
		return nil
	}

	errorMap := err.(validator.ValidationErrors).Translate(*v.translator)

	validationErrs := make(ValidationErrors)
	for field, message := range errorMap {
		fieldName := field
		// remove struct name prefix
		idx := strings.Index(field, ".")
		if idx != -1 {
			fieldName = fieldName[idx+1:]
		}
		validationErrs[fieldName] = message
	}

	return validationErrs
}
