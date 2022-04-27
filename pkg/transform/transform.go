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

