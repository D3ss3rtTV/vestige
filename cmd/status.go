package cmd

import (
	"fmt"

	"github.com/D3ss3rtTV/vestige/internal/db"
	"github.com/D3ss3rtTV/vestige/internal/report"
	"github.com/spf13/cobra"
)

var statusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show submission status for all brokers",
	RunE:  runStatus,
}

func runStatus(cmd *cobra.Command, args []string) error {
	database, err := db.Open()
	if err != nil {
		return fmt.Errorf("open db: %w", err)
	}
	defer database.Close()

	submissions, err := database.AllSubmissions()
	if err != nil {
		return fmt.Errorf("query submissions: %w", err)
	}

	report.StatusTable(submissions)
	return nil
}
