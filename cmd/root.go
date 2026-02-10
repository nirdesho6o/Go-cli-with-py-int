package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"krkn-go-integration-demo/internal/runner"
)

var debugFlag bool

var rootCmd = &cobra.Command{
	Use:   "krkn-go-demo",
	Short: "A demo CLI for Go-Python integration",
	Long:  `A sample CLI tool to demonstrate invoking a Python script and parsing its JSON output.`,
}

var discoverCmd = &cobra.Command{
	Use:   "discover [query]",
	Short: "Send a query to the python service",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		query := args[0]
		if debugFlag {
			fmt.Printf("Debug enabled. Query: %s\n", query)
		}

		result, err := runner.RunPythonScript(query, debugFlag)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}

		fmt.Println("--- Result ---")
		fmt.Printf("Input: %s\n", result.Input)
		fmt.Printf("Accepted: %v\n", result.Accepted)
		if result.Message != "" {
			fmt.Printf("Message: %s\n", result.Message)
		}
	},
}

func init() {
	rootCmd.AddCommand(discoverCmd)
	discoverCmd.Flags().BoolVarP(&debugFlag, "debug", "d", false, "Enable debug output")
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
