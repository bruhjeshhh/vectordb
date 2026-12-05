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

func (v Vector) CosineSimilarity(a, b Vector) (float32, error) {

	var dotProduct, normsA, normsB float32
	for i := 0; i < len(a); i++ {
		dotProduct += a[i] * b[i]
		normsA += a[i] * a[i]
		normsB += b[i] * b[i]
	}
	dotProducts := float64(dotProduct)
	// Check for zero magnitude before taking square roots or dividing
	if normsA == 0 || normsB == 0 {
		return 0.0, nil
	}
	normA := float64(normsA)
	normB := float64(normsB)
	res := float32(dotProducts / (math.Sqrt(normA) * math.Sqrt(normB)))
	return res, nil
}
