package filter

import (
	"regexp"
	"strings"
)

// FilterRule defines a matching criteria for filtering records.
type FilterRule struct {
	ColumnName string `json:"column_name"`
	Operator   string `json:"operator"` // equals, not_empty, regex
	Value      string `json:"value"`
}

// ApplyFilters evaluates the row against the list of FilterRules.
