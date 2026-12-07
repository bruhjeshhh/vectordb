package distance

import (
	"math"

	"vectordb/internal/vector"
)

func Euclidean(a, b vector.Vector) float32 {
	var sum float32
	for i := range a {
		diff := a[i] - b[i]
		sum += diff * diff
	}
	return float32(math.Sqrt(float64(sum)))
}

func CosineSimilarity(a, b vector.Vector) (float32, error) {
	var dotProduct, normsA, normsB float32
	for i := 0; i < len(a); i++ {
		dotProduct += a[i] * b[i]
		normsA += a[i] * a[i]
		normsB += b[i] * b[i]
	}

	if normsA == 0 || normsB == 0 {
		return 0.0, nil
	}

	dotProducts := float64(dotProduct)
	normA := float64(normsA)
	normB := float64(normsB)
	return float32(dotProducts / (math.Sqrt(normA) * math.Sqrt(normB))), nil
}
