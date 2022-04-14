package main

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"regexp"
	"strconv"
	"strings"
)

// FilterRule defines a matching criteria for filtering records.
type FilterRule struct {
	ColumnName string `json:"column_name"`
	Operator   string `json:"operator"` // equals, not_empty, regex
	Value      string `json:"value"`
}

// Config represents the top-level configuration for headers mapping and filters.
