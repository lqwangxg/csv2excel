package main

import (
	"encoding/csv"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/xuri/excelize/v2"
)

// arrayFlags is a custom flag type to handle multiple input files
type arrayFlags []string

func (i *arrayFlags) String() string {
	return strings.Join(*i, ", ")
}

func (i *arrayFlags) Set(value string) error {
	*i = append(*i, value)
	return nil
}

func main() {
	// Define and parse command-line flags
	var inputFiles arrayFlags
	flag.Var(&inputFiles, "i", "path to the input CSV file (required, can be specified multiple times)")
	outputFile := flag.String("o", "output.xlsx", "path to the output Excel file")
	templateFile := flag.String("t", "", "path to the template Excel file")
	delimiter := flag.String("d", ",", "CSV delimiter (e.g., ',' for comma, 'tab' for tab-separated values)")

	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage of %s:\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  Converts one or more CSV files into an Excel file.\n")
		fmt.Fprintf(os.Stderr, "  Each CSV file becomes a new sheet in the Excel file.\n")
		fmt.Fprintf(os.Stderr, "  If the output Excel file does not exist, it will be created.\n")
		fmt.Fprintf(os.Stderr, "  If the output Excel file exists, new sheets will be added to it.\n")
		fmt.Fprintf(os.Stderr, "\nFlags:\n")
		flag.PrintDefaults()
	}

	flag.Parse()

	// Check if -i flag is provided
	if len(inputFiles) == 0 {
		fmt.Fprintf(os.Stderr, "Error: The -i flag is required.\n\n")
		flag.Usage()
		os.Exit(1)
	}

	var f *excelize.File
	var isNewFile bool
	// Check if the output file exists
	if _, err := os.Stat(*outputFile); os.IsNotExist(err) {
		isNewFile = true
		// If not exists, create a new Excel file
		if *templateFile != "" {
			// If template is provided, use it
			f, err = excelize.OpenFile(*templateFile)
			if err != nil {
				log.Fatalf("Failed to open template file: %s", err)
			}
		} else {
			// Otherwise, create a new file
			f = excelize.NewFile()
		}
	} else {
		// If exists, open the existing Excel file
		f, err = excelize.OpenFile(*outputFile)
		if err != nil {
			log.Fatalf("Failed to open existing Excel file: %s", err)
		}
		isNewFile = false
	}

	for _, inputFile := range inputFiles {
		// Open the CSV file
		csvFile, err := os.Open(inputFile)
		if err != nil {
			log.Printf("Failed to open CSV file %s: %s", inputFile, err)
			continue
		}
		defer csvFile.Close()

		// Read the CSV data
		reader := csv.NewReader(csvFile)
		// Set the delimiter
		actualDelimiter := rune((*delimiter)[0])
		if *delimiter == "tab" || *delimiter == "tsv" {
			actualDelimiter = '\t'
		} else if len(*delimiter) != 1 {
			log.Fatalf("Delimiter must be a single character or 'tab'/'tsv', got: %s", *delimiter)
		}
		reader.Comma = actualDelimiter

		records, err := reader.ReadAll()
		if err != nil {
			log.Printf("Failed to read CSV data from %s: %s", inputFile, err)
			continue
		}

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

		// Create a new sheet
		index, err := f.NewSheet(sheetName)
		if err != nil {
			log.Printf("Failed to create new sheet for %s: %s", inputFile, err)
			continue
		}

		// Switch to the new sheet
		f.SetActiveSheet(index)

		// Write the data to the Excel sheet
		for i, row := range records {
			for j, col := range row {
				cell, err := excelize.CoordinatesToCellName(j+1, i+1)
				if err != nil {
					log.Printf("Failed to get cell coordinates for %s: %s", inputFile, err)
					continue
				}
				f.SetCellValue(sheetName, cell, col)
			}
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

	// Save the Excel file
	if err := f.SaveAs(*outputFile); err != nil {
		log.Fatalf("Failed to save Excel file: %s", err)
	}

	fmt.Println("Successfully converted CSV to Excel!")
}