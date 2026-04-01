package engine

import (
	"time"

	"github.com/D3ss3rtTV/vestige/internal/broker"
	"github.com/D3ss3rtTV/vestige/internal/db"
	"github.com/D3ss3rtTV/vestige/internal/profile"
	"github.com/D3ss3rtTV/vestige/internal/report"
)

// Engine orchestrates opt-out submissions.
type Engine struct {
	db     *db.DB
	dryRun bool
}

// New creates an Engine.
func New(database *db.DB, dryRun bool) *Engine {
	return &Engine{db: database, dryRun: dryRun}
}

// RunAll attempts submissions for all given brokers.
func (e *Engine) RunAll(brokers []*broker.Broker, p *profile.Profile) []*report.RunResult {
	var results []*report.RunResult
	for _, b := range brokers {
		r := e.run(b, p)
		results = append(results, r)
	}
	return results
}

func (e *Engine) run(b *broker.Broker, p *profile.Profile) *report.RunResult {
	r := &report.RunResult{Broker: b, DryRun: e.dryRun}

	// Check if recheck is due
	if !e.dryRun {
		latest, err := e.db.LatestSubmission(b.ID)
		if err == nil && latest != nil && latest.RecheckDue != nil {
			if time.Now().Before(*latest.RecheckDue) {
				r.Skipped = true
				r.Status = latest.Status
				r.Notes = "recheck not yet due"
				return r
			}
		}
	}

	switch b.Method {
	case broker.MethodManual:
		r.Status = db.StatusManualRequired
		r.Notes = "manual action required — run `vestige manual` for instructions"
	case broker.MethodForm:
		r.Status, r.Notes = runForm(b, p, e.dryRun)
	default:
		r.Status = db.StatusSkipped
		r.Notes = "method not yet supported in v1"
	}

	if !e.dryRun {
		recheckDue := time.Now().AddDate(0, 0, b.RecheckDays)
		_ = e.db.RecordSubmission(&db.Submission{
			BrokerID:    b.ID,
			SubmittedAt: time.Now().UTC(),
			Status:      r.Status,
			RecheckDue:  &recheckDue,
			Notes:       r.Notes,
		})
	}

	return r
}
