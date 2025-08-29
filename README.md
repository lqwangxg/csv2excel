[简体中文](README_cn.md) | [日本語](README_jp.md)

# CSV to Excel Converter

This is a Go program that converts CSV files into an Excel file. It supports two modes of operation: direct conversion using command-line flags, and conversion based on a YAML configuration file.

## Building from Source

You can build the executable for your platform by running:

```bash
go build
```

This will create a `csv2excel` (or `csv2excel.exe` on Windows) executable in the current directory.

### Cross-compilation

To build for a different platform, you can use the `GOOS` and `GOARCH` environment variables.

**For Linux:**
```bash
GOOS=linux GOARCH=amd64 go build -o csv2excel_linux
```

**For Windows:**
```bash
GOOS=windows GOARCH=amd64 go build -o csv2excel.exe
```

## Usage

Run the program from your terminal:

```bash
./csv2excel <command> [flags]
```

### Commands

*   `direct`: Convert CSV files to Excel directly.
*   `config`: Convert CSV to Excel using a YAML config file.

---

## Direct Mode

The `direct` command allows you to quickly convert one or more CSV files into an Excel spreadsheet.

### Usage

```bash
./csv2excel direct [flags]
```

### Flags

*   `-i, --input <path>`: Path to input CSV file(s) (can be specified multiple times). (required)
*   `-o, --output <path>`: Path to the output Excel file. (default "output.xlsx")
*   `-t, --template <path>`: Path to the template Excel file.
*   `-d, --delimiter <char>`: CSV delimiter (e.g., ',' or 'tab'). (default ",")

### Example

To convert two CSV files (`data1.csv` and `data2.csv`) into a single Excel file named `report.xlsx`:

```bash
./csv2excel direct -i data1.csv -i data2.csv -o report.xlsx
```

---

## Config Mode

The `config` command processes CSV files into an Excel spreadsheet based on rules defined in a YAML configuration file. This mode is ideal for more complex scenarios with multiple CSVs, different delimiters, and specific sheet names. If a sheet specified in the configuration does not exist in the template, it will be created automatically in the output Excel file.

### Usage

```bash
./csv2excel config [flags]
```

### Flags

*   `-f, --file <path>`: Path to the configuration YAML file. (required)

### Configuration File (`config.yaml` example)

The `config.yaml` file defines the overall process, including the template Excel file, the output Excel file, and the mappings between CSV files and the Excel sheets they should populate.

```yaml
template: my_template.xlsx
output: final_report.xlsx
mappings:
  - csv_file: data1.csv
    delimiter: ","
    first_row_header: true
    sheet_name: SalesData
    headers:
      - "A": "Product ID"
      - "B": "Product Name"
      - "C": "Sales"
  - csv_file: data2.csv
    delimiter: "tab"
    first_row_header: false
    sheet_name: MarketingData
    headers:
      - "A": "Campaign"
      - "B": "Clicks"
      - "C": "Impressions"
```

**Mapping Details:**

*   `csv_file`: Path to the input CSV file.
*   `delimiter`: The delimiter used in the CSV file (e.g., `,` for comma, `tab` or `tsv` for tab-separated values). If not specified, defaults to comma.
*   `first_row_header`: A boolean (`true` or `false`) indicating whether the first row of the CSV file should be treated as a header and skipped when writing data to the Excel sheet.
*   `sheet_name`: The name of the sheet in the Excel file where the CSV content will be loaded. If the sheet already exists, its content will be overwritten. If the sheet does not exist, a new one will be created.
*   `headers`: An optional list of maps, where each map defines a column letter and its corresponding header text (e.g., `- "A": "Column A Name"`). If provided, these headers will be written to the first row of the Excel sheet, and the CSV data will start from the second row.

### Example

To convert CSV files into an Excel report based on `config.yaml`:

```bash
./csv2excel config -f config.yaml
```
