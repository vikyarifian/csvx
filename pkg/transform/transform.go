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

func (r *Registry[T]) Get(name string) (T, bool) {
	val, ok := r.transforms[name]
	return val, ok
}

// ConvertIndonesianDate reformats DD/MM/YYYY into standard YYYY-MM-DD.
func ConvertIndonesianDate(input string) (string, error) {
	input = strings.TrimSpace(input)
	if input == "" {
		return "", nil
	}
	delimiter := "/"
	if strings.Contains(input, "-") {
		delimiter = "-"
	}
	parts := strings.Split(input, delimiter)
	if len(parts) != 3 {
		return "", fmt.Errorf("invalid date format: %s", input)
	}
	day := parts[0]
	month := parts[1]
	year := parts[2]

	if len(day) == 1 {
		day = "0" + day
	}
	if len(month) == 1 {
		month = "0" + month
	}
	if len(year) == 2 {
		year = "20" + year
	}

	d, err1 := strconv.Atoi(day)
	m, err2 := strconv.Atoi(month)
	y, err3 := strconv.Atoi(year)
	if err1 != nil || err2 != nil || err3 != nil {
		return "", fmt.Errorf("invalid date values: %s", input)
	}

	if d < 1 || d > 31 || m < 1 || m > 12 {
		return "", fmt.Errorf("date values out of range: %s", input)
	}

	return fmt.Sprintf("%04d-%02d-%02d", y, m, d), nil
}

// ConvertIndonesianCurrency parses localized IDR numbers (dots as thousands, comma as decimal) to standard numbers.
func ConvertIndonesianCurrency(input string) (string, error) {
	input = strings.TrimSpace(input)
	if input == "" {
		return "0", nil
	}
	input = strings.TrimPrefix(input, "Rp")
	input = strings.TrimPrefix(input, "rp")
	input = strings.TrimPrefix(input, "RP")
	input = strings.TrimPrefix(input, "Rp.")
	input = strings.TrimPrefix(input, "rp.")
	input = strings.TrimPrefix(input, ".")
	input = strings.TrimSpace(input)

	parts := strings.Split(input, ",")
	if len(parts) > 2 {
		return "", fmt.Errorf("invalid currency format (multiple commas): %s", input)
	}

	intPart := strings.ReplaceAll(parts[0], ".", "")

	if len(parts) == 2 {
		decPart := parts[1]
		_, err1 := strconv.ParseInt(intPart, 10, 64)
		_, err2 := strconv.ParseInt(decPart, 10, 64)
		if err1 != nil || err2 != nil {
			if intPart != "-" && intPart != "" {
				return "", fmt.Errorf("invalid currency characters: %s", input)
			}
		}
		return intPart + "." + decPart, nil
	}

	if intPart == "" {
		return "0", nil
	}
	_, err := strconv.ParseInt(intPart, 10, 64)
	if err != nil {
		return "", fmt.Errorf("invalid currency characters: %s", input)
	}
	return intPart, nil
}
