package engine

import (
	"context"
	"fmt"
	"time"

	"github.com/chromedp/chromedp"

	"github.com/D3ss3rtTV/vestige/internal/broker"
	"github.com/D3ss3rtTV/vestige/internal/db"
	"github.com/D3ss3rtTV/vestige/internal/profile"
)

const defaultTimeout = 60 * time.Second

// runForm submits a form-based opt-out using chromedp.
// Returns the resulting status and any notes.
func runForm(b *broker.Broker, p *profile.Profile, dryRun bool) (db.SubmissionStatus, string) {
	if dryRun {
		return db.StatusPending, formatDryRun(b, p)
	}

	if b.Recaptcha {
		return db.StatusFailed, "broker has reCAPTCHA — manual submission required"
	}

	ctx, cancel := chromedp.NewContext(context.Background())
	defer cancel()

	ctx, cancelTimeout := context.WithTimeout(ctx, defaultTimeout)
	defer cancelTimeout()

	actions, err := buildActions(b, p)
	if err != nil {
		return db.StatusFailed, fmt.Sprintf("build actions: %v", err)
	}

	if err := chromedp.Run(ctx, actions...); err != nil {
		return db.StatusFailed, fmt.Sprintf("chromedp: %v", err)
	}

	return db.StatusSubmitted, ""
}

func buildActions(b *broker.Broker, p *profile.Profile) ([]chromedp.Action, error) {
	fieldValues := profileFieldValues(p)

	actions := []chromedp.Action{
		chromedp.Navigate(b.URL),
		chromedp.WaitReady("body"),
	}

	for _, f := range b.Fields {
		val := f.Value
		if val == "" {
			v, ok := fieldValues[f.Name]
			if !ok {
				return nil, fmt.Errorf("no profile value for field %q", f.Name)
			}
			val = v
		}

		switch f.Type {
		case "input", "":
			actions = append(actions,
				chromedp.WaitVisible(f.Selector),
				chromedp.Clear(f.Selector),
				chromedp.SendKeys(f.Selector, val),
			)
		case "select":
			actions = append(actions,
				chromedp.WaitVisible(f.Selector),
				chromedp.SetValue(f.Selector, val),
			)
		case "checkbox":
			if val == "true" {
				actions = append(actions,
					chromedp.WaitVisible(f.Selector),
					chromedp.Click(f.Selector),
				)
			}
		default:
			return nil, fmt.Errorf("unknown field type %q", f.Type)
		}
	}

	// Submit the form — look for a submit button or input[type=submit]
	actions = append(actions,
		chromedp.Click(`input[type="submit"], button[type="submit"]`),
		chromedp.WaitReady("body"),
	)

	return actions, nil
}

func profileFieldValues(p *profile.Profile) map[string]string {
	return map[string]string{
		"first_name": p.FirstName,
		"last_name":  p.LastName,
		"email":      p.Email,
		"city":       p.City,
		"state":      p.State,
		"zip":        p.Zip,
		"phone":      p.Phone,
	}
}

func formatDryRun(b *broker.Broker, p *profile.Profile) string {
	vals := profileFieldValues(p)
	msg := fmt.Sprintf("[dry-run] Would submit to %s (%s)\n  Fields:", b.Name, b.URL)
	for _, f := range b.Fields {
		val := f.Value
		if val == "" {
			val = vals[f.Name]
		}
		msg += fmt.Sprintf("\n    %s (%s) = %q", f.Name, f.Selector, val)
	}
	return msg
}
