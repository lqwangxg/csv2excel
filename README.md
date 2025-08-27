# CSV to Excel Converter

This is a Go program that converts one or more CSV files into an Excel file, with each CSV file becoming a new sheet. It supports creating new Excel files, adding sheets to existing ones, and using an Excel template.

## Usage

Run the program from your terminal:

```bash
go run main.go [flags]
```

### Flags:

*   `-i <path>`: Path to an input CSV file. This flag can be specified multiple times to process multiple CSV files. If no `-i` flag is provided, it defaults to `input.csv`.
*   `-o <path>`: Path to the output Excel file. Defaults to `output.xlsx`.
*   `-t <path>`: Path to an Excel template file. If provided, and the output file specified by `-o` does not exist, the program will use this template to create the new Excel file. If the output file already exists, this flag is ignored.

### Examples:

1.  **Basic Conversion (single CSV to new Excel):**
    ```bash
    go run main.go -i input.csv -o output.xlsx
    ```
    This will convert `input.csv` into `output.xlsx`, creating `output.xlsx` if it doesn't exist, and adding a sheet named `input`.

2.  **Converting Multiple CSVs to a New Excel File:**
    ```bash
    go run main.go -i file1.csv -i file2.csv -o combined_output.xlsx
    ```
    This will create `combined_output.xlsx` (if it doesn't exist) and add two sheets named `file1` and `file2` (or `file1-timestamp`, `file2-timestamp` if names conflict).

3.  **Adding a Sheet to an Existing Excel File:**
    ```bash
    go run main.go -i new_data.csv -o existing_file.xlsx
    ```
    This will open `existing_file.xlsx` and add a new sheet named `new_data` (or `new_data-timestamp` if a sheet with that name already exists).

4.  **Using an Excel Template for a New Excel File:**
    ```bash
    go run main.go -i data.csv -t my_template.xlsx -o new_report.xlsx
    ```
    If `new_report.xlsx` does not exist, it will be created based on `my_template.xlsx`, and a new sheet named `data` will be added to it.

## Sheet Naming Convention:

*   Sheets are named after the input CSV file (without the `.csv` extension).
*   If a sheet with the same name already exists in the Excel file, a timestamp (`YYYYMMDDHHmmss`) will be appended to the sheet name to ensure uniqueness (e.g., `data-20250826143000`).