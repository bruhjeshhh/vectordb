package vector

import (
	"math"
	"testing"
)

func TestVectorValidate(t *testing.T) {
	tests := []struct {
		name        string
		vector      Vector
		expectedDim int
		wantErr     bool
	}{
		{
			name:        "valid vector",
			vector:      Vector{1, 2, 3},
			expectedDim: 3,
			wantErr:     false,
		},
		{
			name:        "dimension mismatch",
			vector:      Vector{1, 2},
			expectedDim: 3,
			wantErr:     true,
		},
		{
			name:        "zero expected dimension",
			vector:      Vector{},
			expectedDim: 0,
			wantErr:     true,
		},
		{
			name:        "negative expected dimension",
			vector:      Vector{1, 2},
			expectedDim: -1,
			wantErr:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.vector.Validate(tt.expectedDim)

			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestEuclideanDistance(t *testing.T) {
	tests := []struct {
		name string
		a    Vector
		b    Vector
		want float32
	}{
		{
			name: "identical vectors",
			a:    Vector{1, 2, 3},
			b:    Vector{1, 2, 3},
			want: 0,
		},
		{
			name: "simple distance",
			a:    Vector{0, 0},
			b:    Vector{3, 4},
			want: 5,
		},
		{
			name: "negative values",
			a:    Vector{-1, -2, -3},
			b:    Vector{1, 2, 3},
			want: float32(math.Sqrt(56)),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := EuclideanDistance(tt.a, tt.b)
			if math.Abs(float64(got-tt.want)) > 1e-5 {
				t.Errorf("EuclideanDistance() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestCosineSimilarity(t *testing.T) {
	tests := []struct {
		name    string
		a       Vector
		b       Vector
		want    float32
		wantErr bool
	}{
		{
			name: "identical vectors",
			a:    Vector{1, 2, 3},
			b:    Vector{1, 2, 3},
			want: 1,
		},
		{
			name: "orthogonal vectors",
			a:    Vector{1, 0},
			b:    Vector{0, 1},
			want: 0,
		},
		{
			name: "opposite vectors",
			a:    Vector{1, 2, 3},
			b:    Vector{-1, -2, -3},
			want: -1,
		},
		{
			name: "zero vector",
			a:    Vector{0, 0, 0},
			b:    Vector{1, 2, 3},
			want: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.a.CosineSimilarity(tt.a, tt.b)
			if (err != nil) != tt.wantErr {
				t.Fatalf("CosineSimilarity() error = %v, wantErr %v", err, tt.wantErr)
			}
			if math.Abs(float64(got-tt.want)) > 1e-5 {
				t.Errorf("CosineSimilarity() = %v, want %v", got, tt.want)
			}
		})
	}
}
