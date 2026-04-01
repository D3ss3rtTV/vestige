package cmd

import (
	"fmt"

	"github.com/D3ss3rtTV/vestige/internal/db"
	"github.com/D3ss3rtTV/vestige/internal/profile"
	"github.com/D3ss3rtTV/vestige/internal/report"
	"github.com/spf13/cobra"
)

var editProfile bool

var profileCmd = &cobra.Command{
	Use:   "profile",
	Short: "View or edit your stored opt-out profile",
	RunE:  runProfile,
}

func init() {
	profileCmd.Flags().BoolVar(&editProfile, "edit", false, "Edit stored profile fields")
}

func runProfile(cmd *cobra.Command, args []string) error {
	database, err := db.Open()
	if err != nil {
		return fmt.Errorf("open db: %w", err)
	}
	defer database.Close()

	p, err := profile.Load(database)
	if err != nil {
		return fmt.Errorf("load profile: %w", err)
	}
	if p == nil {
		return fmt.Errorf("no profile found — run `vestige init` first")
	}

	if editProfile {
		updated, err := profile.Edit(p)
		if err != nil {
			return fmt.Errorf("edit profile: %w", err)
		}
		if err := profile.Save(database, updated); err != nil {
			return fmt.Errorf("save profile: %w", err)
		}
		report.Success("Profile updated.")
		return nil
	}

	report.Profile(p)
	return nil
}
