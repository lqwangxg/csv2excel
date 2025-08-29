package main

import (
	"flag"
	"fmt"
	"os"
)

func main() {
	// Define command-line flags for config mode
	configFile := flag.String("c", "", "path to the configuration YAML file")

	// Define command-line flags for direct mode
	var inputFiles arrayFlags
	flag.Var(&inputFiles, "i", "path to the input CSV file (can be specified multiple times)")
	outputFile := flag.String("o", "output.xlsx", "path to the output Excel file")
	templateFile := flag.String("t", "", "path to the template Excel file")
	delimiter := flag.String("d", ",", "CSV delimiter (e.g., ',' for comma, 'tab'/'tsv' for tab-separated values)")

	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage of %s:\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  Converts CSV files to Excel sheets.\n")
		fmt.Fprintf(os.Stderr, "  Supports two modes: using a config file or direct command-line arguments.\n")
		fmt.Fprintf(os.Stderr, "\nFlags:\n")
		flag.PrintDefaults()
	}

	flag.Parse()

	// Determine mode of operation
	if *configFile != "" && len(inputFiles) > 0 {
		fmt.Fprintf(os.Stderr, "Error: Cannot use -c and -i flags together. Please choose one mode.\n\n")
		flag.Usage()
		os.Exit(1)
	} else if *configFile != "" {
		// Config file mode
		processWithConfig(*configFile)
	} else if len(inputFiles) > 0 {
		// Direct command-line mode
		processDirectly(inputFiles, *outputFile, *templateFile, *delimiter)
	} else {
		fmt.Fprintf(os.Stderr, "Error: Either -c or -i must be provided.\n\n")
		flag.Usage()
		os.Exit(1)
	}
}