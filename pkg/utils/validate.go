package utils

import (
	"reflect"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/go-playground/locales/en"
	ut "github.com/go-playground/universal-translator"
	"github.com/go-playground/validator/v10"
	en_translations "github.com/go-playground/validator/v10/translations/en"
)

type Validator struct {
	Validate   *validator.Validate
	Translator ut.Translator
}

func NewValidator() *Validator {
	en := en.New()
	uni := ut.New(en, en)
	trans, _ := uni.GetTranslator("en")

	val := validator.New()

	// register custom json tag name func
	val.RegisterTagNameFunc(func(fld reflect.StructField) string {
		name := strings.SplitN(fld.Tag.Get("json"), ",", 2)[0]
		if name == "-" {
			return ""
		}
		return name
	})

	_ = en_translations.RegisterDefaultTranslations(val, trans)

	// register custom validations
	_ = val.RegisterValidation("password_secure", validatePasswordSecure)

	// register translation for custom validation
	_ = val.RegisterTranslation("password_secure", trans, func(ut ut.Translator) error {
		return ut.Add("password_secure", "{0} must be at least 8 characters, at most 72 bytes and contain at least one uppercase, one lowercase, and one number", true)
	}, func(ut ut.Translator, fe validator.FieldError) string {
		t, _ := ut.T("password_secure", fe.Field())
		return t
	})

	return &Validator{
		Validate:   val,
		Translator: trans,
	}
}

// custom validation logic
func validatePasswordSecure(fl validator.FieldLevel) bool {
	val := fl.Field().String()
	return utf8.RuneCountInString(val) >= 8 && len(val) <= 72 && strings.IndexFunc(val, unicode.IsUpper) >= 0 && strings.IndexFunc(val, unicode.IsLower) >= 0 && strings.IndexFunc(val, unicode.IsDigit) >= 0
}
