package broker

import "fmt"

// Method represents how an opt-out is performed.
type Method string

const (
	MethodForm   Method = "form"
	MethodEmail  Method = "email"
	MethodManual Method = "manual"
	MethodAPI    Method = "api"
)

// Field describes a single form field to be filled during automation.
type Field struct {
	Name     string `yaml:"name"`
	Type     string `yaml:"type"`     // input | select | checkbox
	Selector string `yaml:"selector"` // CSS selector
	Value    string `yaml:"value"`    // static override value (optional)
}

// Broker is the parsed representation of a broker YAML definition.
type Broker struct {
	ID          string   `yaml:"id"`
	Name        string   `yaml:"name"`
	URL         string   `yaml:"url"`
	Method      Method   `yaml:"method"`
	Fields      []Field  `yaml:"fields"`
	Recaptcha   bool     `yaml:"recaptcha"`
	RecheckDays int      `yaml:"recheck_days"`
	Tags        []string `yaml:"tags"`
	Notes       string   `yaml:"notes"`
	ManualSteps string   `yaml:"manual_steps"`
}

// Validate returns an error if the broker definition is invalid.
func (b *Broker) Validate() error {
	if b.ID == "" {
		return validationError("id is required")
	}
	if b.Name == "" {
		return validationError("name is required")
	}
	if b.URL == "" {
		return validationError("url is required")
	}
	switch b.Method {
	case MethodForm, MethodEmail, MethodManual, MethodAPI:
	default:
		return fmt.Errorf("unknown method %q", b.Method)
	}
	if b.Method == MethodManual && b.ManualSteps == "" {
		return validationError("manual_steps is required when method is manual")
	}
	if b.RecheckDays <= 0 {
		return validationError("recheck_days must be positive")
	}
	return nil
}

type validationError string

func (e validationError) Error() string { return string(e) }
