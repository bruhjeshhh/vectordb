package vectordb

import (
	"fmt"
	"sort"

	"vectordb/internal/distance"
	"vectordb/internal/vector"
)

type SearchResult struct {
	Vector vector.Vector
	Score  float32
}

func (db *VectorDB) Search(query vector.Vector, k int) ([]SearchResult, error) {
	if k <= 0 {
		return nil, fmt.Errorf("k must be greater than 0, got %d", k)
	}
	if len(query) != db.dimension {
		return nil, fmt.Errorf("incorrect dimension, exp: %v, actual %v", db.dimension, len(query))
	}
	if len(db.vectors) == 0 {
		return []SearchResult{}, nil
	}

	results := make([]SearchResult, 0, len(db.vectors))
	for _, v := range db.vectors {
		score, err := distance.CosineSimilarity(query, v)
		if err != nil {
			return nil, err
		}
		results = append(results, SearchResult{
			Vector: v,
			Score:  score,
		})
	}

	sort.SliceStable(results, func(i, j int) bool {
		return results[i].Score > results[j].Score
	})

	if k > len(results) {
		k = len(results)
	}
	return results[:k], nil
}
