package main

import (
	"encoding/csv"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"csvx/pkg/filter"
	"csvx/pkg/reader"
	"csvx/pkg/transform"
)

// Config represents the top-level configuration for headers mapping and filters.
type Config struct {
	Headers map[string]string   `json:"headers"` // original_name -> new_name
	Filters []filter.FilterRule `json:"filters"`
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

var transformRegistry = transform.NewRegistry[func(string) (string, error)]()

func init() {
	transformRegistry.Register("indo_date", transform.ConvertIndonesianDate)
	transformRegistry.Register("indo_currency", transform.ConvertIndonesianCurrency)
}

func transformValue(val string) string {
	if strings.Contains(val, "/") || strings.Contains(val, "-") {
		if f, ok := transformRegistry.Get("indo_date"); ok {
			if d, err := f(val); err == nil && d != "" {
				return d
			}
		}
	}

	hasCurrencyIndicator := false
	valTrimmed := strings.TrimSpace(val)
	valLower := strings.ToLower(valTrimmed)
	if strings.HasPrefix(valLower, "rp") || strings.HasPrefix(valLower, "-rp") {
		hasCurrencyIndicator = true
	} else if strings.Contains(val, ",") {
		testVal := strings.ReplaceAll(valTrimmed, " ", "")
		testVal = strings.ReplaceAll(testVal, ".", "")
		testVal = strings.ReplaceAll(testVal, ",", "")
		testVal = strings.ReplaceAll(testVal, "-", "")
		testVal = strings.TrimPrefix(testVal, "rp")
		testVal = strings.TrimPrefix(testVal, "RP")
		testVal = strings.TrimPrefix(testVal, "Rp")
		isNumeric := true
		for _, c := range testVal {
			if c < '0' || c > '9' {
				isNumeric = false
				break
			}
		}
		if isNumeric && len(testVal) > 0 {
			hasCurrencyIndicator = true
		}
	}

	if hasCurrencyIndicator {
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

	r, err := reader.NewReader(inputStream)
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
	defer func() {
		csvWriter.Flush()
		if err := csvWriter.Error(); err != nil {
			fmt.Fprintf(os.Stderr, "Error flushing output: %v\n", err)
			os.Exit(1)
		}
	}()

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

		if !filter.ApplyFilters(row, cfg.Filters) {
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
