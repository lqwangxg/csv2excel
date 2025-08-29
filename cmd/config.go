package cmd

import (
	"fmt"
	"io/ioutil"
	"log"
	"os"

	"csv2excel/excel"
	"github.com/spf13/cobra"
	"github.com/xuri/excelize/v2"
	"gopkg.in/yaml.v2"
)

// Config struct for YAML parsing
type Config struct {
	Template string    `yaml:"template"`
	Output   string    `yaml:"output"`
	Mappings []Mapping `yaml:"mappings"`
}

// Mapping struct for individual CSV to Sheet mapping
type Mapping struct {
	CSVFile        string `yaml:"csv_file"`
	Delimiter      string `yaml:"delimiter"`
	FirstRowHeader bool   `yaml:"first_row_header"`
	SheetName      string `yaml:"sheet_name"`
	Headers        []map[string]string `yaml:"headers,omitempty"`
}

var configFile string

var configCmd = &cobra.Command{
	Use:   "config",
	Short: "Convert CSV to Excel using a YAML config file",
	Long:  `Processes CSV files into an Excel spreadsheet based on rules defined in a YAML configuration file.`,
	Run: func(cmd *cobra.Command, args []string) {
		processWithConfig(configFile)
	},
}

func init() {
	rootCmd.AddCommand(configCmd)
	configCmd.Flags().StringVarP(&configFile, "file", "f", "", "path to the configuration YAML file (required)")
	configCmd.MarkFlagRequired("file")
}

// processWithConfig handles conversion using a config.yaml file
func processWithConfig(configFile string) {
	// Check if config file exists
	if _, err := os.Stat(configFile); os.IsNotExist(err) {
		log.Fatalf("Config file %s does not exist: %s", configFile, err)
	}

	// Read and parse config.yaml
	configData, err := ioutil.ReadFile(configFile)
	if err != nil {
		log.Fatalf("Failed to read config file %s: %s", configFile, err)
	}

	var cfg Config
	err = yaml.Unmarshal(configData, &cfg)
	if err != nil {
		log.Fatalf("Failed to parse config file %s: %s. This error often means a field that should be a simple value (like 'csv_file: my_data.csv') is incorrectly structured as a map (e.g., 'csv_file:\n  path: my_data.csv'). Please check the structure of your YAML file.", configFile, err)
	}

	// Validate config fields
	if cfg.Template == "" {
		log.Fatalf("Template file path is required in config.yaml")
	}
	if cfg.Output == "" {
		log.Fatalf("Output file path is required in config.yaml")
	}

	// Open the template Excel file
	f, err := excelize.OpenFile(cfg.Template)
	if err != nil {
		log.Fatalf("Failed to open template Excel file %s: %s", cfg.Template, err)
	}

	// Process each mapping
	for _, mapping := range cfg.Mappings {
		// Open the CSV file
		csvFile, err := os.Open(mapping.CSVFile)
		if err != nil {
			log.Printf("Failed to open CSV file %s: %s", mapping.CSVFile, err)
			continue
		}
		defer csvFile.Close()

		// Set the delimiter for this mapping
		actualDelimiter := rune(',') // Default to comma
		if mapping.Delimiter == "tab" || mapping.Delimiter == "tsv" {
			actualDelimiter = '\t'
		} else if len(mapping.Delimiter) == 1 {
			actualDelimiter = rune(mapping.Delimiter[0])
		} else if mapping.Delimiter != "" {
			log.Printf("Invalid delimiter for %s: %s. Must be a single character or 'tab'/'tsv'. Using default comma.", mapping.CSVFile, mapping.Delimiter)
		}

		// Determine startRow for CSV data
		csvStartRow := 1 // Default
		if len(mapping.Headers) > 0 {
			csvStartRow = 2 // CSV data starts from row 2 if headers are provided
		}

		// Process CSV and write to Excel sheet (this ensures the sheet exists)
		err = excel.ProcessCSVToSheet(f, csvFile, mapping.SheetName, actualDelimiter, mapping.FirstRowHeader, mapping.CSVFile, csvStartRow)
		if err != nil {
			log.Printf("Error processing %s: %s", mapping.CSVFile, err)
			continue
		}

		// Now that the sheet is guaranteed to exist, write custom headers if provided
		if len(mapping.Headers) > 0 {
			for _, headerMap := range mapping.Headers {
				for col, headerText := range headerMap {
					cell := col + "1"
					if err := f.SetCellValue(mapping.SheetName, cell, headerText); err != nil {
						log.Printf("Failed to set header for cell %s: %s", cell, err)
					}
				}
			}
		}
		if err != nil {
			log.Printf("Error processing %s: %s", mapping.CSVFile, err)
			continue
		}

		
	}

	// Update linked values
	f.UpdateLinkedValue()

	// Save the Excel file
	if err := f.SaveAs(cfg.Output); err != nil {
		log.Fatalf("Failed to save Excel file: %s", err)
	}

	fmt.Println("Successfully converted CSV to Excel based on config!")
}
