package collection

import (
	"fmt"
	"vectordb/internal/vector"
)

type VectorDB struct {
	vectors   []vector.Vector
	dimension int
}

func (vdb *VectorDB) Insert(v vector.Vector) error {
	insertionLength := len(v)
	if insertionLength != vdb.dimension {
		return fmt.Errorf("Incorrect Dimension, Exp: %v, Actual %v", vdb.dimension, insertionLength)
	}

	vdb.vectors = append(vdb.vectors, v)

	return nil
}
