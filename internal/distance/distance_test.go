package distance

import (
	"math"
	"testing"

	"vectordb/internal/vector"
)

func TestEuclidean(t *testing.T) {
	tests := []struct {
		name string
		a    vector.Vector
		b    vector.Vector
		want float32
	}{
		{
			name: "identical vectors",
			a:    vector.Vector{1, 2, 3},
			b:    vector.Vector{1, 2, 3},
			want: 0,
		},
		{
			name: "simple distance",
			a:    vector.Vector{0, 0},
			b:    vector.Vector{3, 4},
			want: 5,
		},
		{
			name: "negative values",
			a:    vector.Vector{-1, -2, -3},
			b:    vector.Vector{1, 2, 3},
			want: float32(math.Sqrt(56)),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Euclidean(tt.a, tt.b)
			if math.Abs(float64(got-tt.want)) > 1e-5 {
				t.Errorf("Euclidean() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestCosineSimilarity(t *testing.T) {
	tests := []struct {
		name    string
		a       vector.Vector
		b       vector.Vector
		want    float32
		wantErr bool
	}{
		{
			name: "identical vectors",
			a:    vector.Vector{1, 2, 3},
			b:    vector.Vector{1, 2, 3},
			want: 1,
		},
		{
			name: "orthogonal vectors",
			a:    vector.Vector{1, 0},
			b:    vector.Vector{0, 1},
			want: 0,
		},
		{
			name: "opposite vectors",
			a:    vector.Vector{1, 2, 3},
			b:    vector.Vector{-1, -2, -3},
			want: -1,
		},
		{
			name: "zero vector",
			a:    vector.Vector{0, 0, 0},
			b:    vector.Vector{1, 2, 3},
			want: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := CosineSimilarity(tt.a, tt.b)
			if (err != nil) != tt.wantErr {
				t.Fatalf("CosineSimilarity() error = %v, wantErr %v", err, tt.wantErr)
			}
			if math.Abs(float64(got-tt.want)) > 1e-5 {
				t.Errorf("CosineSimilarity() = %v, want %v", got, tt.want)
			}
		})
	}
}
