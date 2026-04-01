package cmd

import (
	"fmt"

	"github.com/D3ss3rtTV/vestige/internal/broker"
	"github.com/D3ss3rtTV/vestige/internal/db"
	"github.com/D3ss3rtTV/vestige/internal/engine"
	"github.com/D3ss3rtTV/vestige/internal/profile"
	"github.com/D3ss3rtTV/vestige/internal/report"
	"github.com/spf13/cobra"
)

var (
	runBrokerID string
	dryRun      bool
)

var runCmd = &cobra.Command{
	Use:   "run",
	Short: "Submit opt-out requests to data brokers",
	Long:  `Run automated opt-out submissions. Use --broker to target a single broker, --dry-run to preview without submitting.`,
	RunE:  runRun,
}

func init() {
	runCmd.Flags().StringVar(&runBrokerID, "broker", "", "Target a single broker by ID")
	runCmd.Flags().BoolVar(&dryRun, "dry-run", false, "Print what would be submitted without making requests")
}

func runRun(cmd *cobra.Command, args []string) error {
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

	brokers, err := broker.LoadAll()
	if err != nil {
		return fmt.Errorf("load brokers: %w", err)
	}

	if runBrokerID != "" {
		b := broker.FindByID(brokers, runBrokerID)
		if b == nil {
			return fmt.Errorf("broker %q not found", runBrokerID)
		}
		brokers = []*broker.Broker{b}
	}

	eng := engine.New(database, dryRun)
	results := eng.RunAll(brokers, p)
	report.Results(results)
	return nil
}
