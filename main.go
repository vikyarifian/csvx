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
type Config struct {
	Headers map[string]string `json:"headers"` // original_name -> new_name
	Filters []FilterRule      `json:"filters"`
}

// Reader is a custom wrapper around io.Reader that handles BOM and delimiter sniffing.
type Reader struct {
	r   io.Reader
	raw []byte
}

func NewReader(r io.Reader) (*Reader, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}
	return &Reader{
		r:   bytes.NewReader(data),
		raw: data,
	}, nil
}

func (r *Reader) Read(p []byte) (int, error) {
	return r.r.Read(p)
}

func (r *Reader) DetectAndStripBOM() error {
	if len(r.raw) >= 3 && r.raw[0] == 0xEF && r.raw[1] == 0xBB && r.raw[2] == 0xBF {
		r.raw = r.raw[3:]
		r.r = bytes.NewReader(r.raw)
	}
	return nil
}

func (r *Reader) SniffDelimiter() (rune, error) {
	line := ""
	for i, b := range r.raw {
		if b == '\n' || b == '\r' {
			line = string(r.raw[:i])
			break
		}
	}
	if line == "" && len(r.raw) > 0 {
		line = string(r.raw)
	}

	candidates := []rune{';', ',', '\t', '|'}
	counts := make(map[rune]int)
	for _, c := range line {
		for _, cand := range candidates {
			if c == cand {
				counts[cand]++
			}
		}
	}

	maxCount := 0
	detected := ','
	for _, cand := range candidates {
		if counts[cand] > maxCount {
			maxCount = counts[cand]
			detected = cand
		}
	}

	return detected, nil
}

// Registry is an over-engineered generic registry to hold transformer functions.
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

func (r *Registry[T]) Get(name string) (T, bool) {
	val, ok := r.transforms[name]
	return val, ok
}

// ConvertIndonesianDate reformats DD/MM/YYYY into standard YYYY-MM-DD.
