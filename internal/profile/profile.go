package profile

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/D3ss3rtTV/vestige/internal/db"
)

// Profile holds the user's opt-out information.
type Profile struct {
	ID                string
	CreatedAt         time.Time
	FirstName         string
	LastName          string
	Email             string
	City              string
	State             string
	Zip               string
	Phone             string
	PreviousAddresses []string
}

// Load returns the stored profile, or nil if none exists.
func Load(database *db.DB) (*Profile, error) {
	row, err := database.LoadProfile()
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, nil
	}
	return fromRow(row)
}

// Save persists the profile to the database.
func Save(database *db.DB, p *Profile) error {
	row, err := toRow(p)
	if err != nil {
		return err
	}
	return database.SaveProfile(row)
}

// Collect prompts the user interactively for profile fields.
func Collect() (*Profile, error) {
	id, err := generateID()
	if err != nil {
		return nil, err
	}

	p := &Profile{
		ID:        id,
		CreatedAt: time.Now().UTC(),
	}

	fields := []struct {
		label  string
		target *string
	}{
		{"First name", &p.FirstName},
		{"Last name", &p.LastName},
		{"Email address", &p.Email},
		{"City", &p.City},
		{"State (abbrev, e.g. CA)", &p.State},
		{"ZIP code", &p.Zip},
		{"Phone number (optional, press Enter to skip)", &p.Phone},
	}

	for _, f := range fields {
		val, err := prompt(f.label)
		if err != nil {
			return nil, err
		}
		*f.target = val
	}

	prev, err := prompt("Previous addresses (comma-separated, optional)")
	if err != nil {
		return nil, err
	}
	if prev != "" {
		for _, a := range strings.Split(prev, ",") {
			a = strings.TrimSpace(a)
			if a != "" {
				p.PreviousAddresses = append(p.PreviousAddresses, a)
			}
		}
	}

	return p, nil
}

// Edit prompts for updates to an existing profile, preserving existing values on empty input.
func Edit(existing *Profile) (*Profile, error) {
	updated := *existing

	fields := []struct {
		label  string
		target *string
		cur    string
	}{
		{"First name", &updated.FirstName, existing.FirstName},
		{"Last name", &updated.LastName, existing.LastName},
		{"Email address", &updated.Email, existing.Email},
		{"City", &updated.City, existing.City},
		{"State", &updated.State, existing.State},
		{"ZIP code", &updated.Zip, existing.Zip},
		{"Phone number", &updated.Phone, existing.Phone},
	}

	for _, f := range fields {
		val, err := promptWithDefault(f.label, f.cur)
		if err != nil {
			return nil, err
		}
		if val != "" {
			*f.target = val
		}
	}

	return &updated, nil
}

func generateID() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("generate id: %w", err)
	}
	return hex.EncodeToString(b), nil
}

func fromRow(row *db.ProfileRow) (*Profile, error) {
	p := &Profile{
		ID:        row.ID,
		CreatedAt: row.CreatedAt,
		FirstName: row.FirstName,
		LastName:  row.LastName,
		Email:     row.Email,
		City:      row.City,
		State:     row.State,
		Zip:       row.Zip,
		Phone:     row.Phone,
	}
	if row.PreviousAddresses != "" {
		if err := json.Unmarshal([]byte(row.PreviousAddresses), &p.PreviousAddresses); err != nil {
			return nil, fmt.Errorf("parse previous_addresses: %w", err)
		}
	}
	return p, nil
}

func toRow(p *Profile) (*db.ProfileRow, error) {
	addrs := "[]"
	if len(p.PreviousAddresses) > 0 {
		b, err := json.Marshal(p.PreviousAddresses)
		if err != nil {
			return nil, fmt.Errorf("marshal previous_addresses: %w", err)
		}
		addrs = string(b)
	}
	return &db.ProfileRow{
		ID:                p.ID,
		CreatedAt:         p.CreatedAt,
		FirstName:         p.FirstName,
		LastName:          p.LastName,
		Email:             p.Email,
		City:              p.City,
		State:             p.State,
		Zip:               p.Zip,
		Phone:             p.Phone,
		PreviousAddresses: addrs,
	}, nil
}

func prompt(label string) (string, error) {
	fmt.Printf("  %s: ", label)
	var val string
	_, err := fmt.Scanln(&val)
	if err != nil && err.Error() != "unexpected newline" {
		return "", nil // empty input is fine
	}
	return strings.TrimSpace(val), nil
}

func promptWithDefault(label, def string) (string, error) {
	if def != "" {
		fmt.Printf("  %s [%s]: ", label, def)
	} else {
		fmt.Printf("  %s: ", label)
	}
	var val string
	_, err := fmt.Scanln(&val)
	if err != nil && err.Error() != "unexpected newline" {
		return def, nil
	}
	val = strings.TrimSpace(val)
	if val == "" {
		return def, nil
	}
	return val, nil
}
