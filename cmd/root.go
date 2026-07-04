// Package cmd holds the Cobra commands for omnifocus-cli.
package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

// rootCmd is the entry point command.
var rootCmd = &cobra.Command{
	Use:   "omnifocus-cli",
	Short: "Talk to OmniFocus from the shell via the OmniJS bridge",
	Long: "omnifocus-cli drives OmniFocus through JavaScript automation " +
		"(JXA → OmniJS) to read and write tasks, projects, and tags.\n\n" +
		"Requires macOS and OmniFocus Pro. The first run will prompt for " +
		"Automation permission.",
}

// Execute runs the root command and is the only entry called from main.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
