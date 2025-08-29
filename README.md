# CSV to Excel Converter

This is a Go program that converts CSV files into an Excel file based on a configuration file. It loads CSV content into specified sheets within a template Excel file.

## Usage

Run the program from your terminal:

```bash
go run main.go [flags]
```

### Flags:

*   `-c <path>`: Path to the configuration YAML file. Defaults to `config.yaml`.

### Configuration File (`config.yaml` example):

The `config.yaml` file defines the overall process, including the template Excel file, the output Excel file, and the mappings between CSV files and the Excel sheets they should populate.

```yaml
template: my_template.xlsx
output: final_report.xlsx
mappings:
  - csv_file: data1.csv
    delimiter: ","
    first_row_header: true
    sheet_name: SalesData
  - csv_file: data2.csv
    delimiter: "tab"
    first_row_header: false
    sheet_name: MarketingData
```

**Mapping Details:**

*   `csv_file`: Path to the input CSV file.
*   `delimiter`: The delimiter used in the CSV file (e.g., `,` for comma, `tab` or `tsv` for tab-separated values). If not specified, defaults to comma.
*   `first_row_header`: A boolean (`true` or `false`) indicating whether the first row of the CSV file should be treated as a header and skipped when writing data to the Excel sheet.
*   `sheet_name`: The name of the sheet in the Excel file where the CSV content will be loaded. If the sheet already exists, its content will be overwritten.

### Example:

To convert CSV files into an Excel report based on `config.yaml`:

```bash
go run main.go -c config.yaml
```

In this example, `config.yaml` would specify the `template` Excel file, the `output` Excel file, and the `mappings` for each CSV file, including their `delimiter` and `first_row_header` settings.