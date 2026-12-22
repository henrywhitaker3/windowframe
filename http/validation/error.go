package validation

import (
	"encoding/json"
	"fmt"

	"github.com/henrywhitaker3/windowframe/v2/http/httperrors"
)

type ValidationError struct {
	errors map[string]string
}

func Build() *ValidationError {
	return &ValidationError{
		errors: map[string]string{},
	}
}

func (v *ValidationError) With(field string, message string) *ValidationError {
	v.errors[field] = message
	return v
}

func (v *ValidationError) Error() string {
	data, err := json.Marshal(v)
	if err != nil {
		return httperrors.ErrValidation.Error()
	}
	return fmt.Sprintf("%v: %s", httperrors.ErrValidation, string(data))
}

func (v ValidationError) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.errors)
}
