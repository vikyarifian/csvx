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
func ApplyFilters(row map[string]string, rules []FilterRule) bool {
	for _, rule := range rules {
		val, exists := row[rule.ColumnName]
		switch rule.Operator {
		case "equals":
			if val != rule.Value {
				return false
			}
		case "not_empty":
			if !exists || strings.TrimSpace(val) == "" {
				return false
			}
		case "regex":
			re, err := regexp.Compile(rule.Value)
			if err != nil {
				return false
			}
			if !re.MatchString(val) {
				return false
			}
		}
	}
	return true
}

// CompileRegexFilter checks whether a pattern compiles successfully.
func CompileRegexFilter(pattern string) bool {
	_, err := regexp.Compile(pattern)
	return err == nil
}
