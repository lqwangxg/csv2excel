package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var (
	inputFiles  []string
	outputFile  string
	templateFile string
	delimiter   string
)

func init() {
	directCmd.Flags().StringArrayVarP(&inputFiles, "input", "i", []string{}, "Path to input CSV file(s) (can be specified multiple times).")
	directCmd.MarkFlagRequired("input")
	directCmd.Flags().StringVarP(&outputFile, "output", "o", "output.xlsx", "Path to the output Excel file.")
	directCmd.Flags().StringVarP(&templateFile, "template", "t", "", "Path to the template Excel file.")
	directCmd.Flags().StringVarP(&delimiter, "delimiter", "d", ",", "CSV delimiter (e.g., ',' or 'tab').")
}

var directCmd = &cobra.Command{
	Use:   "direct",
	Short: "Convert CSV files to Excel directly.",
	Long: `The direct command allows you to quickly convert one or more CSV files into an Excel spreadsheet.

Example:
  csv2excel direct -i data1.csv -i data2.csv -o report.xlsx`,
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("Direct conversion mode selected.")
		// TODO: Implement direct conversion logic here
		fmt.Printf("Input files: %v\n", inputFiles)
		fmt.Printf("Output file: %s\n", outputFile)
		fmt.Printf("Template file: %s\n", templateFile)
		fmt.Printf("Delimiter: %s\n", delimiter)

		if len(inputFiles) == 0 {
			fmt.Fprintln(os.Stderr, "Error: At least one input CSV file is required.")
			os.Exit(1)
		}
	},
}
