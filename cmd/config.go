package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var (
	configFile string
)

func init() {
	configCmd.Flags().StringVarP(&configFile, "file", "f", "", "Path to the configuration YAML file.")
	configCmd.MarkFlagRequired("file")
}

var configCmd = &cobra.Command{
	Use:   "config",
	Short: "Convert CSV to Excel using a YAML config file.",
	Long: `The config command processes CSV files into an Excel spreadsheet based on rules defined in a YAML configuration file.

Example:
  csv2excel config -f config.yaml`,
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("Config conversion mode selected.")
		// TODO: Implement config conversion logic here
		fmt.Printf("Config file: %s\n", configFile)

		if configFile == "" {
			fmt.Fprintln(os.Stderr, "Error: Configuration file path is required.")
			os.Exit(1)
		}
	},
}
