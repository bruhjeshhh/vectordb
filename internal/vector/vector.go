package vector

import (
	"errors"
	"math"
)

type Vector []float32

func (v Vector) Validate(expectedDim int) error {
	if len(v) != expectedDim || expectedDim <= 0 {
		return errors.New("Unaccepted dimensions") // work for later, add better error messages  like expected:, actual: so need to move the expDim check elsewhere and handle is separately
	}
	return nil
}

func EuclideanDistance(a, b Vector) float32 {
	var sum float32
	for i := range a {
		diff := a[i] - b[i]
		sum += diff * diff
	}
	result := float32(math.Sqrt(float64(sum)))
	return result
}
