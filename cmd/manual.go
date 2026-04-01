package cmd

import (
	"fmt"

	"github.com/D3ss3rtTV/vestige/internal/broker"
	"github.com/D3ss3rtTV/vestige/internal/report"
	"github.com/spf13/cobra"
)

var manualCmd = &cobra.Command{
	Use:   "manual",
	Short: "List brokers requiring manual action",
	Long:  `Display brokers that cannot be automated, along with their opt-out instructions.`,
	RunE:  runManual,
}

func runManual(cmd *cobra.Command, args []string) error {
	brokers, err := broker.LoadAll()
	if err != nil {
		return fmt.Errorf("load brokers: %w", err)
	}

	var manual []*broker.Broker
	for _, b := range brokers {
		if b.Method == broker.MethodManual {
			manual = append(manual, b)
		}
	}

	report.ManualBrokers(manual)
	return nil
}
