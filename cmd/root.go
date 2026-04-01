package cmd

import (
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "vestige",
	Short: "Automate data broker opt-out submissions",
	Long: `vestige automates opt-out requests to data brokers on your behalf.
All state is stored locally. No telemetry. No accounts. No data leaves
your machine except the opt-out requests themselves.`,
}

func Execute() error {
	return rootCmd.Execute()
}

func init() {
	rootCmd.AddCommand(initCmd)
	rootCmd.AddCommand(runCmd)
	rootCmd.AddCommand(statusCmd)
	rootCmd.AddCommand(manualCmd)
	rootCmd.AddCommand(updateCmd)
	rootCmd.AddCommand(profileCmd)
}
