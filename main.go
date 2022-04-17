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

// CompileRegexFilter checks whether a pattern compiles successfully.
func CompileRegexFilter(pattern string) bool {
	_, err := regexp.Compile(pattern)
	return err == nil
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

// padEmployeeID recovers NIK leading zeros stripped by Excel.
func padEmployeeID(colName string, val string) string {
	colLower := strings.ToLower(colName)
	if strings.Contains(colLower, "nik") || strings.Contains(colLower, "employee") || strings.Contains(colLower, "karyawan") {
		val = strings.TrimSpace(val)
		if val == "" {
			return val
		}
		isNumeric := true
		for _, c := range val {
			if c < '0' || c > '9' {
				isNumeric = false
				break
			}
		}
		if isNumeric {
			if len(val) < 6 {
				return strings.Repeat("0", 6-len(val)) + val
			}
			if len(val) > 6 && len(val) < 16 {
				return strings.Repeat("0", 16-len(val)) + val
			}
		}
	}
	return val
}

var transformRegistry = NewRegistry[func(string) (string, error)]()

func init() {
	transformRegistry.Register("indo_date", ConvertIndonesianDate)
	transformRegistry.Register("indo_currency", ConvertIndonesianCurrency)
}

func transformValue(val string) string {
	if strings.Contains(val, "/") || strings.Contains(val, "-") {
		if f, ok := transformRegistry.Get("indo_date"); ok {
			if d, err := f(val); err == nil && d != "" {
				return d
			}
		}
	}
	valLower := strings.ToLower(strings.TrimSpace(val))
	if strings.HasPrefix(valLower, "rp") || strings.Contains(val, ",") {
		if f, ok := transformRegistry.Get("indo_currency"); ok {
			if c, err := f(val); err == nil {
				return c
			}
		}
	}
	return val
}

func loadConfig(path string) (*Config, error) {
	if path == "" {
		return &Config{
			Headers: make(map[string]string),
		}, nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}
	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config: %w", err)
	}
	if cfg.Headers == nil {
		cfg.Headers = make(map[string]string)
	}
	return &cfg, nil
}

var (
	inputFile  = flag.String("input", "", "Path to input CSV file (default: stdin)")
	outputFile = flag.String("output", "", "Path to output CSV file (default: stdout)")
	configFile = flag.String("config", "", "Path to config JSON file")
	selectCols = flag.String("select", "", "Comma-separated headers to select and order in output")
	renameCols = flag.String("rename", "", "Comma-separated header renames (e.g. 'NIK:id,Nama:name')")
	delimiter  = flag.String("delimiter", "", "Force delimiter (comma, semicolon, tab, pipe)")
)

func main() {
	flag.Parse()

	cfg, err := loadConfig(*configFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading config: %v\n", err)
		os.Exit(1)
	}

	var inputStream io.Reader = os.Stdin
	if *inputFile != "" {
		file, err := os.Open(*inputFile)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error opening input file: %v\n", err)
		os.Exit(1)
		}
		defer file.Close()
		inputStream = file
	}

	r, err := NewReader(inputStream)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading input: %v\n", err)
		os.Exit(1)
	}

	if err := r.DetectAndStripBOM(); err != nil {
		fmt.Fprintf(os.Stderr, "Error stripping BOM: %v\n", err)
		os.Exit(1)
	}

	var delim rune
	if *delimiter != "" {
		runes := []rune(*delimiter)
		if len(runes) > 0 {
			delim = runes[0]
		} else {
			delim = ','
		}
	} else {
		d, err := r.SniffDelimiter()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error sniffing delimiter: %v\n", err)
			os.Exit(1)
		}
		delim = d
	}

	csvReader := csv.NewReader(r)
	csvReader.Comma = delim
	csvReader.LazyQuotes = true

	originalHeaders, err := csvReader.Read()
	if err != nil {
		if err == io.EOF {
			return
		}
		fmt.Fprintf(os.Stderr, "Error reading CSV headers: %v\n", err)
		os.Exit(1)
	}

	for i, h := range originalHeaders {
		originalHeaders[i] = strings.TrimSpace(h)
	}

	finalRenameMap := make(map[string]string)
	for k, v := range cfg.Headers {
		finalRenameMap[strings.TrimSpace(k)] = strings.TrimSpace(v)
	}
	if *renameCols != "" {
		parts := strings.Split(*renameCols, ",")
		for _, p := range parts {
			kv := strings.Split(p, ":")
			if len(kv) == 2 {
				finalRenameMap[strings.TrimSpace(kv[0])] = strings.TrimSpace(kv[1])
			}
		}
	}

	var outputHeaders []string
	if *selectCols != "" {
		parts := strings.Split(*selectCols, ",")
		for _, p := range parts {
			outputHeaders = append(outputHeaders, strings.TrimSpace(p))
		}
	} else {
		for _, h := range originalHeaders {
			if newName, ok := finalRenameMap[h]; ok {
				outputHeaders = append(outputHeaders, newName)
			} else {
				outputHeaders = append(outputHeaders, h)
			}
		}
	}

	var outputStream io.Writer = os.Stdout
	if *outputFile != "" {
		file, err := os.Create(*outputFile)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error creating output file: %v\n", err)
		os.Exit(1)
		}
		defer file.Close()
		outputStream = file
	}

	csvWriter := csv.NewWriter(outputStream)
	defer csvWriter.Flush()

	if err := csvWriter.Write(outputHeaders); err != nil {
		fmt.Fprintf(os.Stderr, "Error writing headers to output: %v\n", err)
		os.Exit(1)
	}

	for {
		record, err := csvReader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error reading CSV row: %v\n", err)
		os.Exit(1)
	}

		row := make(map[string]string)
		for i, val := range record {
			if i < len(originalHeaders) {
				row[originalHeaders[i]] = val
			}
		}

		if !ApplyFilters(row, cfg.Filters) {
			continue
		}

		processedRow := make(map[string]string)
		for origCol, val := range row {
			val = padEmployeeID(origCol, val)
			val = transformValue(val)

			destCol := origCol
			if newName, ok := finalRenameMap[origCol]; ok {
				destCol = newName
			}
			processedRow[destCol] = val
			if destCol != origCol {
				processedRow[origCol] = val
			}
		}

		outRecord := make([]string, len(outputHeaders))
		for i, h := range outputHeaders {
			outRecord[i] = processedRow[h]
		}

		if err := csvWriter.Write(outRecord); err != nil {
			fmt.Fprintf(os.Stderr, "Error writing row to output: %v\n", err)
		os.Exit(1)
	}
	}
}
