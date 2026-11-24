package utils

import "github.com/go-playground/validator/v10"

// validate is shared by every package, it is safe for concurrent use and
// caches the struct info.
var validate = validator.New(validator.WithRequiredStructEnabled())

// ValidateStruct validates the struct fields against their `validate` tags.
func ValidateStruct(s any) error {
	return validate.Struct(s)
}
