package structs_test

import (
	"testing"

	"github.com/gookit/goutil/structs"
	"github.com/gookit/goutil/x/assert"
)

type recursiveNode struct {
	Name string         `json:"name"`
	Next *recursiveNode `json:"next"`
}

// TestStructToMapRecursiveValue a struct that points back to a value which is
// already being expanded must be reported as an error. It used to expand until
// the goroutine stack overflowed and killed the process.
func TestStructToMapRecursiveValue(t *testing.T) {
	a := &recursiveNode{Name: "a"}
	a.Next = a

	_, err := structs.StructToMap(a)
	assert.ErrMsgContains(t, err, "recursive struct value")

	// two nodes pointing at each other
	b := &recursiveNode{Name: "b"}
	c := &recursiveNode{Name: "c", Next: b}
	b.Next = c

	_, err = structs.StructToMap(b)
	assert.ErrMsgContains(t, err, "recursive struct value")
}

// TestStructToMapSharedPointer two fields holding the same struct pointer are
// not a cycle, so both values must still be collected.
func TestStructToMapSharedPointer(t *testing.T) {
	type inner struct {
		X int `json:"x"`
	}
	type outer struct {
		A *inner `json:"a"`
		B *inner `json:"b"`
	}

	shared := &inner{X: 3}
	mp, err := structs.StructToMap(outer{A: shared, B: shared})
	assert.NoErr(t, err)
	assert.Len(t, mp, 2)
	assert.Eq(t, map[string]any{"x": 3}, mp["a"])
	assert.Eq(t, map[string]any{"x": 3}, mp["b"])
}
