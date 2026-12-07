package collection

import (
	"vectordb/internal/vector"
)

type VectorDB struct {
	vectors   []vector.Vector
	dimension int
}

func (vdb *VectorDB) Insert(v vector.Vector) error {
	return nil
}
