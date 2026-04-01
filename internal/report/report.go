package report

import (
	"fmt"
	"os"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/D3ss3rtTV/vestige/internal/broker"
	"github.com/D3ss3rtTV/vestige/internal/db"
	"github.com/D3ss3rtTV/vestige/internal/profile"
)

// RunResult is a summary of a single broker submission attempt.
// Defined here to avoid import cycles (engine imports report would cycle).
type RunResult struct {
	Broker  *broker.Broker
	Status  db.SubmissionStatus
	Notes   string
	DryRun  bool
	Skipped bool
}

// Info prints an informational message.
func Info(msg string) {
	fmt.Fprintln(os.Stdout, msg)
}

// Infof prints a formatted informational message.
func Infof(format string, a ...any) {
	fmt.Fprintf(os.Stdout, format+"\n", a...)
}

// Success prints a success message.
func Success(msg string) {
	fmt.Fprintln(os.Stdout, "✓ "+msg)
}

// Successf prints a formatted success message.
func Successf(format string, a ...any) {
	fmt.Fprintf(os.Stdout, "✓ "+format+"\n", a...)
}

// Results prints a summary table of engine run results.
func Results(results []*RunResult) {
	if len(results) == 0 {
		fmt.Println("No brokers processed.")
		return
	}

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "BROKER\tSTATUS\tNOTES")
	fmt.Fprintln(w, strings.Repeat("-", 60))
	for _, r := range results {
		status := string(r.Status)
		if r.DryRun {
			status = "dry-run"
		} else if r.Skipped {
			status = "skipped"
		}
		fmt.Fprintf(w, "%s\t%s\t%s\n", r.Broker.Name, status, truncate(r.Notes, 50))
	}
	w.Flush()
}

// StatusTable renders the submission status table to stdout.
func StatusTable(submissions []*db.Submission) {
	if len(submissions) == 0 {
		fmt.Println("No submissions recorded yet. Run `vestige run` to get started.")
		return
	}

	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "BROKER\tSTATUS\tSUBMITTED\tRECHECK DUE")
	fmt.Fprintln(w, strings.Repeat("-", 70))
	for _, s := range submissions {
		recheck := "-"
		if s.RecheckDue != nil {
			recheck = s.RecheckDue.Format("2006-01-02")
			if time.Now().After(*s.RecheckDue) {
				recheck += " (overdue)"
			}
		}
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\n",
			s.BrokerID,
			s.Status,
			s.SubmittedAt.Format("2006-01-02"),
			recheck,
		)
	}
	w.Flush()
}

// ManualBrokers prints manual broker instructions.
func ManualBrokers(brokers []*broker.Broker) {
	if len(brokers) == 0 {
		fmt.Println("No manual brokers defined.")
		return
	}

	for _, b := range brokers {
		fmt.Printf("\n%s\n", strings.Repeat("=", 60))
		fmt.Printf("  %s\n", b.Name)
		fmt.Printf("  %s\n", b.URL)
		if b.Notes != "" {
			fmt.Printf("\n  Note: %s\n", b.Notes)
		}
		fmt.Printf("\nSteps:\n%s\n", b.ManualSteps)
	}
}

// Profile prints a masked view of the stored profile.
func Profile(p *profile.Profile) {
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "FIELD\tVALUE")
	fmt.Fprintln(w, strings.Repeat("-", 40))
	fmt.Fprintf(w, "ID\t%s\n", p.ID)
	fmt.Fprintf(w, "First name\t%s\n", p.FirstName)
	fmt.Fprintf(w, "Last name\t%s\n", p.LastName)
	fmt.Fprintf(w, "Email\t%s\n", maskEmail(p.Email))
	fmt.Fprintf(w, "City\t%s\n", p.City)
	fmt.Fprintf(w, "State\t%s\n", p.State)
	fmt.Fprintf(w, "ZIP\t%s\n", p.Zip)
	if p.Phone != "" {
		fmt.Fprintf(w, "Phone\t%s\n", maskPhone(p.Phone))
	}
	if len(p.PreviousAddresses) > 0 {
		fmt.Fprintf(w, "Previous addresses\t%s\n", strings.Join(p.PreviousAddresses, "; "))
	}
	w.Flush()
}

func maskEmail(email string) string {
	at := strings.Index(email, "@")
	if at <= 1 {
		return email
	}
	return email[:1] + strings.Repeat("*", at-1) + email[at:]
}

func maskPhone(phone string) string {
	if len(phone) < 4 {
		return phone
	}
	return strings.Repeat("*", len(phone)-4) + phone[len(phone)-4:]
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n-3] + "..."
}
