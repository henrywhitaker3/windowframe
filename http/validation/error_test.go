package validation

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestItMarshalsErrors(t *testing.T) {
	errObj := Build().With("bongo", "required field").
		With("another", "too long")

	by, err := json.Marshal(errObj)
	require.Nil(t, err)

	require.Equal(
		t,
		`{"another":"too long","bongo":"required field"}`,
		string(by),
	)
}

func TestStructTagValidationProducesNiceErrors(t *testing.T) {
	type request struct {
		Name string `json:"name" validate:"required,min=5,max=7"`
	}

	tcs := []struct {
		name   string
		req    any
		errors map[string]string
	}{
		{
			name: "missing",
			req:  request{},
			errors: map[string]string{
				"name": "This field is required",
			},
		},
		{
			name: "not long enough",
			req: request{
				Name: "bon",
			},
			errors: map[string]string{
				"name": "Must be at least 5",
			},
		},
		{
			name: "too long",
			req: request{
				Name: "bongo1234",
			},
			errors: map[string]string{
				"name": "Must be at most 7",
			},
		},
		{
			name: "valid request",
			req:  request{Name: "bongo"},
		},
		{
			name: "invalid email",
			req: struct {
				Email string `json:"email" validate:"email"`
			}{Email: "invalid"},
			errors: map[string]string{"email": "Must be an email address"},
		},
		{
			name: "invalid choice",
			req: struct {
				Role string `json:"role" validate:"oneof=admin member"`
			}{Role: "guest"},
			errors: map[string]string{"role": "Must be one of: admin member"},
		},
		{
			name: "numeric bound",
			req: struct {
				Age int `json:"age" validate:"gte=18"`
			}{Age: 17},
			errors: map[string]string{"age": "Must be at least 18"},
		},
		{
			name: "cross-field comparison",
			req: struct {
				Password string `json:"password"`
				Confirm  string `json:"confirm" validate:"eqfield=Password"`
			}{Password: "one", Confirm: "two"},
			errors: map[string]string{"confirm": "Must equal Password"},
		},
		{
			name: "conditional requirement",
			req: struct {
				Method string `json:"method"`
				Email  string `json:"email" validate:"required_if=Method email"`
			}{Method: "email"},
			errors: map[string]string{"email": "This field is required based on Method email"},
		},
		{
			name: "multiple invalid fields",
			req: struct {
				Email string `json:"email" validate:"email"`
				Code  string `json:"code" validate:"len=4"`
			}{Email: "invalid", Code: "12"},
			errors: map[string]string{
				"email": "Must be an email address",
				"code":  "Must have length or value 4",
			},
		},
	}

	validator := New()

	for _, c := range tcs {
		t.Run(c.name, func(t *testing.T) {
			err := validator.Validate(c.req)
			if len(c.errors) == 0 {
				require.Nil(t, err)
				return
			}
			require.NotNil(t, err)
			require.Equal(t, c.errors, err.(*ValidationError).errors)
		})
	}
}
