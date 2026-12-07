package vectordb

import (
	"math"
	"reflect"
	"testing"

	"vectordb/internal/vector"
)

func TestVectorDBSearch(t *testing.T) {
	tests := []struct {
		name      string
		db        VectorDB
		query     vector.Vector
		k         int
		want      []SearchResult
		wantErr   bool
		errSubstr string
	}{
		{
			name: "returns most similar vectors in order",
			db: VectorDB{
				dimension: 2,
				vectors: []vector.Vector{
					{1, 0},
					{0, 1},
					{2, 0},
					{-1, 0},
				},
			},
			query: vector.Vector{1, 0},
			k:     3,
			want: []SearchResult{
				{Vector: vector.Vector{1, 0}, Score: 1},
				{Vector: vector.Vector{2, 0}, Score: 1},
				{Vector: vector.Vector{0, 1}, Score: 0},
			},
		},
		{
			name: "k larger than collection clamps to all results",
			db: VectorDB{
				dimension: 2,
				vectors: []vector.Vector{
					{0, 1},
					{1, 0},
				},
			},
			query: vector.Vector{1, 0},
			k:     10,
			want: []SearchResult{
				{Vector: vector.Vector{1, 0}, Score: 1},
				{Vector: vector.Vector{0, 1}, Score: 0},
			},
		},
		{
			name: "empty collection returns empty result",
			db: VectorDB{
				dimension: 2,
			},
			query: vector.Vector{1, 0},
			k:     3,
			want:  []SearchResult{},
		},
		{
			name: "dimension mismatch returns error",
			db: VectorDB{
				dimension: 3,
				vectors:   []vector.Vector{{1, 2, 3}},
			},
			query:     vector.Vector{1, 2},
			k:         1,
			wantErr:   true,
			errSubstr: "incorrect dimension",
		},
		{
			name: "non-positive k returns error",
			db: VectorDB{
				dimension: 2,
				vectors:   []vector.Vector{{1, 2}},
			},
			query:     vector.Vector{1, 2},
			k:         0,
			wantErr:   true,
			errSubstr: "k must be greater than 0",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.db.Search(tt.query, tt.k)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("Search() error = nil, want error containing %q", tt.errSubstr)
				}
				if tt.errSubstr != "" && !contains(err.Error(), tt.errSubstr) {
					t.Fatalf("Search() error = %q, want substring %q", err.Error(), tt.errSubstr)
				}
				return
			}
			if err != nil {
				t.Fatalf("Search() unexpected error: %v", err)
			}
			if len(got) != len(tt.want) {
				t.Fatalf("Search() len = %d, want %d; got=%v", len(got), len(tt.want), got)
			}
			for i := range tt.want {
				if !reflect.DeepEqual(got[i].Vector, tt.want[i].Vector) {
					t.Fatalf("Search()[%d].Vector = %v, want %v", i, got[i].Vector, tt.want[i].Vector)
				}
				if math.Abs(float64(got[i].Score-tt.want[i].Score)) > 1e-5 {
					t.Fatalf("Search()[%d].Score = %v, want %v", i, got[i].Score, tt.want[i].Score)
				}
			}
		})
	}
}

func contains(s, substr string) bool {
	return len(substr) == 0 || (len(s) >= len(substr) && indexOf(s, substr) >= 0)
}

func indexOf(s, substr string) int {
	for i := 0; i+len(substr) <= len(s); i++ {
		if s[i:i+len(substr)] == substr {
			return i
		}
	}
	return -1
}
