package vector

import (
	"errors"
)

type Vector []float32

func (v Vector) Validate(expectedDim int) error {
	if len(v) != expectedDim || expectedDim <= 0 {
		return errors.New("Unaccepted dimensions") // work for later, add better error messages  like expected:, actual: so need to move the expDim check elsewhere and handle is separately
	}
	return nil
}
