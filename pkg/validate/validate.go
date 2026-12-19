package validate

import (
	"errors"
	"net/http"
	"oomly/pkg/apierror"
	"reflect"
	"strings"

	"github.com/go-playground/validator/v10"
)

// Validator validates structs using their validate tags.
type Validator struct {
	rules *validator.Validate
}

// New creates a validator that reports JSON field names in validation errors.
func New() *Validator {
	rules := validator.New(validator.WithRequiredStructEnabled())
	rules.RegisterTagNameFunc(func(field reflect.StructField) string {
		name, _, _ := strings.Cut(field.Tag.Get("json"), ",")
		return name
	})

	return &Validator{rules: rules}
}

// Validate validates input and returns an API error for invalid fields.
func (v *Validator) Validate(input any) error {
	err := v.rules.Struct(input)
	if failures, ok := errors.AsType[validator.ValidationErrors](err); ok {
		field := failures[0]
		message := "invalid value for " + field.Field()

		if field.Tag() == "required" {
			message = field.Field() + " is required"
		}

		return apierror.New(http.StatusBadRequest, apierror.CodeInvalidRequest, message, "")
	}

	return err
}
