package collection

import (
	"reflect"
	"testing"

	"vectordb/internal/vector"
)

func TestVectorDBInsert(t *testing.T) {
	tests := []struct {
		name     string
		db       VectorDB
		inserts  []vector.Vector
		wantErr  []bool
		wantVecs []vector.Vector
	}{
		{
			name: "insert single valid vector",
			db:   VectorDB{dimension: 3},
			inserts: []vector.Vector{
				{1, 2, 3},
			},
			wantErr:  []bool{false},
			wantVecs: []vector.Vector{{1, 2, 3}},
		},
		{
			name: "insert multiple valid vectors",
			db:   VectorDB{dimension: 2},
			inserts: []vector.Vector{
				{1, 2},
				{3, 4},
			},
			wantErr:  []bool{false, false},
			wantVecs: []vector.Vector{{1, 2}, {3, 4}},
		},
		{
			name: "append to existing vectors",
			db: VectorDB{
				dimension: 2,
				vectors:   []vector.Vector{{1, 2}},
			},
			inserts:  []vector.Vector{{3, 4}},
			wantErr:  []bool{false},
			wantVecs: []vector.Vector{{1, 2}, {3, 4}},
		},
		{
			name: "dimension too small",
			db:   VectorDB{dimension: 3},
			inserts: []vector.Vector{
				{1, 2},
			},
			wantErr:  []bool{true},
			wantVecs: nil,
		},
		{
			name: "dimension too large",
			db:   VectorDB{dimension: 3},
			inserts: []vector.Vector{
				{1, 2, 3, 4},
			},
			wantErr:  []bool{true},
			wantVecs: nil,
		},
		{
			name: "invalid insert does not mutate existing vectors",
			db: VectorDB{
				dimension: 2,
				vectors:   []vector.Vector{{1, 2}},
			},
			inserts:  []vector.Vector{{3, 4, 5}},
			wantErr:  []bool{true},
			wantVecs: []vector.Vector{{1, 2}},
		},
		{
			name: "error after valid insert keeps previous vectors",
			db:   VectorDB{dimension: 2},
			inserts: []vector.Vector{
				{1, 2},
				{3, 4, 5},
			},
			wantErr:  []bool{false, true},
			wantVecs: []vector.Vector{{1, 2}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db := tt.db
			if db.vectors != nil {
				db.vectors = append([]vector.Vector(nil), db.vectors...)
			}

			if len(tt.inserts) != len(tt.wantErr) {
				t.Fatalf("test setup error: inserts and wantErr length mismatch")
			}

			for i, v := range tt.inserts {
				err := db.Insert(v)
				if (err != nil) != tt.wantErr[i] {
					t.Fatalf("Insert(%v) error = %v, wantErr %v", v, err, tt.wantErr[i])
				}
			}

			if !reflect.DeepEqual(db.vectors, tt.wantVecs) {
				t.Fatalf("vectors = %v, want %v", db.vectors, tt.wantVecs)
			}
		})
	}
}
