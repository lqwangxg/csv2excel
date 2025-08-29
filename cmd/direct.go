package cmd

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"github.com/xuri/excelize/v2"
	"csv2excel/excel"
)

var (
	inputFiles   []string
	outputFile   string
	templateFile string
	delimiter    string
)

var directCmd = &cobra.Command{
	Use:   "direct",
	Short: "Convert CSV files to Excel directly",
	Long:  `Directly converts one or more CSV files into an Excel spreadsheet, with options for specifying output, template, and delimiter.`,
	Run: func(cmd *cobra.Command, args []string) {
		processDirectly(inputFiles, outputFile, templateFile, delimiter)
	},
}

func init() {
	rootCmd.AddCommand(directCmd)
	directCmd.Flags().StringArrayVarP(&inputFiles, "input", "i", []string{}, "Path to input CSV file(s) (can be specified multiple times)")
	directCmd.Flags().StringVarP(&outputFile, "output", "o", "output.xlsx", "Path to the output Excel file")
	directCmd.Flags().StringVarP(&templateFile, "template", "t", "", "Path to the template Excel file")
	directCmd.Flags().StringVarP(&delimiter, "delimiter", "d", ",", "CSV delimiter (e.g., ',' or 'tab')")
	directCmd.MarkFlagRequired("input")
}

// processDirectly handles conversion using direct command-line arguments
func processDirectly(inputFiles []string, outputFile, templateFile, delimiter string) {
	var f *excelize.File
	var isNewFile bool
	var err error
	// Check if the output file exists
	if _, err = os.Stat(outputFile); os.IsNotExist(err) {
		isNewFile = true
		// If not exists, create a new Excel file
		if templateFile != "" {
			// If template is provided, use it
			// Check if template file exists
			if _, err = os.Stat(templateFile); os.IsNotExist(err) {
				log.Fatalf("Template file %s does not exist: %s", templateFile, err)
			}
			f, err = excelize.OpenFile(templateFile)
			if err != nil {
				log.Fatalf("Failed to open template file: %s", err)
			}
		} else {
			// Otherwise, create a new file
			f = excelize.NewFile()
		}
	} else {
		// If exists, open the existing Excel file
		f, err = excelize.OpenFile(outputFile)
		if err != nil {
			log.Fatalf("Failed to open existing Excel file: %s", err)
		}
		isNewFile = false
	}

	// Determine the actual delimiter
	actualDelimiter := rune(delimiter[0])
	if delimiter == "tab" || delimiter == "tsv" {
		actualDelimiter = '\t'
	} else if len(delimiter) != 1 {
		log.Fatalf("Delimiter must be a single character or 'tab'/'tsv', got: %s", delimiter)
	}

	for _, inputFile := range inputFiles {
		// Open the CSV file
		csvFile, err := os.Open(inputFile)
		if err != nil {
			log.Printf("Failed to open CSV file %s: %s", inputFile, err)
			continue
		}
		defer csvFile.Close()

		// Generate sheet name from CSV file name
		sheetName := strings.TrimSuffix(filepath.Base(inputFile), ".csv")

		// Check if sheet name already exists
		sheetExists := false
		for _, name := range f.GetSheetList() {
			if name == sheetName {
				sheetExists = true
				break
			}
		}

		if sheetExists {
			// If sheet exists, create a new unique name with a timestamp
			timestamp := time.Now().Format("20060102150405")
			sheetName = fmt.Sprintf("%s-%s", sheetName, timestamp)
		}

		// Process CSV and write to Excel sheet
		_, _, err = excel.ProcessCSVToSheet(f, csvFile, sheetName, actualDelimiter, false, inputFile) // Assuming no header for direct mode
		if err != nil {
			log.Printf("Error processing %s: %s", inputFile, err)
			continue
		}
	}

	// Delete the default "Sheet1" if we created a new file and it's not in the input files list
	if isNewFile {
		deleteSheet1 := true
		for _, inputFile := range inputFiles {
			if strings.TrimSuffix(filepath.Base(inputFile), ".csv") == "Sheet1" {
				deleteSheet1 = false
				break
			}
		}
		if deleteSheet1 {
			// Check if Sheet1 exists before deleting
			if _, err := f.GetSheetIndex("Sheet1"); err == nil {
				f.DeleteSheet("Sheet1")
			}
		}
	}

	// Update linked values
	f.UpdateLinkedValue()

	// Save the Excel file
	if err := f.SaveAs(outputFile); err != nil {
		log.Fatalf("Failed to save Excel file: %s", err)
	}

	fmt.Println("Successfully converted CSV to Excel!")
}