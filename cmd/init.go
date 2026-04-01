package cmd

import (
	"fmt"

	"github.com/D3ss3rtTV/vestige/internal/db"
	"github.com/D3ss3rtTV/vestige/internal/profile"
	"github.com/D3ss3rtTV/vestige/internal/report"
	"github.com/spf13/cobra"
)

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Set up your local opt-out profile",
	Long:  `Generate a local UUID and store your opt-out profile interactively. All data is encrypted at rest.`,
	RunE:  runInit,
}

func runInit(cmd *cobra.Command, args []string) error {
	database, err := db.Open()
	if err != nil {
		return fmt.Errorf("open db: %w", err)
	}
	defer database.Close()

	existing, err := profile.Load(database)
	if err != nil {
		return fmt.Errorf("load profile: %w", err)
	}
	if existing != nil {
		report.Info("Profile already exists. Use `vestige profile --edit` to update it.")
		return nil
	}

	p, err := profile.Collect()
	if err != nil {
		return fmt.Errorf("collect profile: %w", err)
	}

	if err := profile.Save(database, p); err != nil {
		return fmt.Errorf("save profile: %w", err)
	}

	report.Success("Profile saved. You're ready to run `vestige run`.")
	return nil
}
