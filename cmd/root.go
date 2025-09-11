package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "csv2excel",
	Short: "A CLI tool to convert CSV files to Excel sheets",
	Long: `csv2excel is a versatile tool that allows you to convert data from CSV files into Excel spreadsheets.

It supports two modes of operation:
1. Direct Mode: Specify input CSV files directly via command-line flags.
2. Config Mode: Use a YAML configuration file to define complex mappings from multiple CSVs to different sheets in an Excel file.`,
	Run: func(cmd *cobra.Command, args []string) {
		// If no subcommand is given, print help
		cmd.Help()
	},
}

func init() {
	rootCmd.AddCommand(directCmd)
	rootCmd.AddCommand(configCmd)
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Whoops. There was an error while executing your CLI '%s'", err)
		os.Exit(1)
	}
}
