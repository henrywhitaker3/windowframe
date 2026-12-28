package validation

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
)

type bongo string

type request struct {
	Name bongo `validate:"validateFn"`
}

func (b bongo) Validate() error {
	if b == "apples" {
		return fmt.Errorf("")
	}
	return nil
}

func TestItCallsValidateFunxs(t *testing.T) {
	v := New()
	err := v.Validate(request{
		Name: "bongo",
	})
	require.Nil(t, err)
	err = v.Validate(request{
		Name: "apples",
	})
	require.NotNil(t, err)
}
