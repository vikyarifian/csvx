package transform

import (
	"fmt"
	"strconv"
	"strings"
)

// Registry is a generic registry to hold transformer functions.
type Registry[T any] struct {
	transforms map[string]T
}

func NewRegistry[T any]() *Registry[T] {
	return &Registry[T]{
		transforms: make(map[string]T),
	}
}

func (r *Registry[T]) Register(name string, t T) {
	r.transforms[name] = t
}

