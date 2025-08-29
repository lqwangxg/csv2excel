package excel

import (
	"encoding/csv"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/xuri/excelize/v2"
)

// ProcessCSVToSheet handles reading CSV data and writing it to a specific Excel sheet.
func ProcessCSVToSheet(f *excelize.File, csvFile *os.File, sheetName string, actualDelimiter rune, firstRowHeader bool, csvFileName string) (string, string, error) {
	reader := csv.NewReader(csvFile)
	reader.Comma = actualDelimiter

	records, err := reader.ReadAll()
	if err != nil {
		return "", "", fmt.Errorf("failed to read CSV data from %s: %w", csvFileName, err)
	}

	// Check if sheet exists
	sheetIndex, _ := f.GetSheetIndex(sheetName)
	if sheetIndex != -1 {
		// Sheet exists, clear data from line 2 to max row
		// Get the dimension of the sheet
		dim, err := f.GetSheetDimension(sheetName)
		if err != nil {
			log.Printf("Failed to get sheet dimension for %s: %s", sheetName, err)
			// Continue without clearing if dimension cannot be retrieved
		} else {
			parts := strings.Split(dim, ":")
			if len(parts) < 2 {
				log.Printf("Invalid sheet dimension string for %s: %s", sheetName, dim)
			} else {
				endCell := parts[len(parts)-1] // Get the last cell in the dimension (e.g., "B2")
				_, endRow, err := excelize.CellNameToCoordinates(endCell)
				if err != nil {
					log.Printf("Failed to parse end cell coordinates for %s: %s", sheetName, err)
				} else {
					// Iterate from row 2 to max row and clear cells
					maxColToClear := 100 // A reasonable upper bound for columns to clear
					if len(records) > 0 && len(records[0]) > 0 {
						maxColToClear = len(records[0])
					}

					for r := 2; r <= endRow; r++ {
						for c := 1; c <= maxColToClear; c++ {
							cell, err := excelize.CoordinatesToCellName(c, r)
							if err != nil {
								log.Printf("Failed to get cell coordinates for clearing: %s", err)
								continue
							}
							f.SetCellValue(sheetName, cell, "")
						}
					}
				}
			}
		}
	} else {
		// Sheet does not exist, create a new one
		_, err = f.NewSheet(sheetName)
		if err != nil {
			return "", "", fmt.Errorf("failed to create new sheet %s for %s: %w", sheetName, csvFileName, err)
		}
	}

	// Set active sheet
	index, _ := f.GetSheetIndex(sheetName)
	if index == -1 {
		return "", "", fmt.Errorf("sheet %s not found after creation/check", sheetName)
	}
	f.SetActiveSheet(index)

	// Write the data to the Excel sheet
	dataRows := records
	if firstRowHeader {
		if len(records) > 1 {
			dataRows = records[1:] // Skip the first row (header)
		} else {
			dataRows = [][]string{} // No data rows if only header exists
		}
	}

	// Determine the starting row in Excel
	excelStartRow := 1 // Default to 1 if first_row_header is false
	if sheetIndex != -1 { // If sheet existed, we preserve the first row
		excelStartRow = 2
	}

	if len(dataRows) == 0 {
		return "", "", nil // No data to write
	}

	startCell, _ := excelize.CoordinatesToCellName(1, excelStartRow)
	endCell, _ := excelize.CoordinatesToCellName(len(dataRows[0]), excelStartRow+len(dataRows)-1)

	for i, row := range dataRows {
		excelRow := excelStartRow + i // Excel rows are 1-indexed
		for j, col := range row {
			cell, err := excelize.CoordinatesToCellName(j+1, excelRow)
			if err != nil {
				log.Printf("Failed to get cell coordinates for %s: %s", csvFileName, err)
				continue
			}
			f.SetCellValue(sheetName, cell, col)
		}
	}

	return startCell, endCell, nil
}