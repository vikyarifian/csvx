# csvx

`csvx` is a command-line tool for cleaning, reformatting, and transforming CSV files exported from internal corporate systems (such as SAP exports, local HR systems, and legacy banking reports). It helps automate delimiter normalization, header remapping, date/number formatting, and basic row filtering before importing data into database systems.

## Features

- Auto-detection and normalization of delimiters (comma, semicolon, tab, pipe).
- Automatic UTF-8 BOM removal.
- Indonesian date formatting (`DD/MM/YYYY`) conversion to standard ISO (`YYYY-MM-DD`).
- Localized Indonesian currency/number sanitization (e.g., `Rp 1.500.000,00` to `1500000.00`).
- Column selection, renaming, and reordering via flags or mapping files.
- Row filtering based on empty values, exact column matches, or regular expressions.

## Installation & Building

Ensure you have Go 1.18 installed.

```bash
go build -o csvx main.go
```

For distributing to non-developer workstations or internal servers:

```bash
# Linux / Server cron
GOOS=linux GOARCH=amd64 go build -o csvx main.go

# Windows desktop (HR / Finance staff)
GOOS=windows GOARCH=amd64 go build -o csvx.exe main.go
```

## Usage

### Normalize Delimiter & Remove BOM

Convert a semicolon-separated file with BOM into a clean comma-separated CSV:

```bash
./csvx -i export_lap_absensi.csv -o clean_absensi.csv -delimiter ","
```

### Format Dates and Currency

Format date columns and currency fields into standard database values:

```bash
./csvx -i raw_payroll.csv -o db_payroll.csv -date-cols "Tanggal,Tanggal_Lembur" -currency-cols "Gaji,PPh21,Tunjangan"
```

### Rename and Select Columns

Select specific columns and map original headers to database schema names:

```bash
./csvx -i vendor_export.csv -o vendor_import.csv -map-file mapping.json
```

Sample `mapping.json`:

```json
{
  "Nama Vendor": "vendor_name",
  "No. NPWP": "tax_id",
  "Total Tagihan": "amount"
}
```

### Filter Rows

Skip empty rows or filter by specific rules:

```bash
./csvx -i raw_data.csv -o filtered_data.csv -drop-empty "NIK,Nama" -filter-col "Status" -filter-val "ACTIVE"
```
