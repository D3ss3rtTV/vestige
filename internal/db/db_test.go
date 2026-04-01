package db_test

import (
	"os"
	"testing"
	"time"

	"github.com/D3ss3rtTV/vestige/internal/db"
)

// openTestDB opens a temporary in-memory-style SQLite DB for testing.
func openTestDB(t *testing.T) *db.DB {
	t.Helper()
	// Write to a temp file (go-sqlite3 doesn't support :memory: with our Open wrapper)
	f, err := os.CreateTemp(t.TempDir(), "vestige-test-*.db")
	if err != nil {
		t.Fatal(err)
	}
	f.Close()
	t.Setenv("VESTIGE_DB_PATH", f.Name())
	database, err := db.OpenAt(f.Name())
	if err != nil {
		t.Fatalf("OpenAt: %v", err)
	}
	t.Cleanup(func() { database.Close() })
	return database
}

func TestSaveAndLoadProfile(t *testing.T) {
	d := openTestDB(t)

	p := &db.ProfileRow{
		ID:                "abc123",
		CreatedAt:         time.Now().UTC().Truncate(time.Second),
		FirstName:         "Jane",
		LastName:          "Doe",
		Email:             "jane@example.com",
		City:              "Springfield",
		State:             "IL",
		Zip:               "62701",
		Phone:             "5551234567",
		PreviousAddresses: `["123 Old St"]`,
	}

	if err := d.SaveProfile(p); err != nil {
		t.Fatalf("SaveProfile: %v", err)
	}

	got, err := d.LoadProfile()
	if err != nil {
		t.Fatalf("LoadProfile: %v", err)
	}
	if got == nil {
		t.Fatal("LoadProfile returned nil")
	}

	if got.ID != p.ID {
		t.Errorf("ID: got %q, want %q", got.ID, p.ID)
	}
	if got.Email != p.Email {
		t.Errorf("Email: got %q, want %q", got.Email, p.Email)
	}
	if got.PreviousAddresses != p.PreviousAddresses {
		t.Errorf("PreviousAddresses: got %q, want %q", got.PreviousAddresses, p.PreviousAddresses)
	}
}

func TestLoadProfile_empty(t *testing.T) {
	d := openTestDB(t)
	got, err := d.LoadProfile()
	if err != nil {
		t.Fatalf("LoadProfile: %v", err)
	}
	if got != nil {
		t.Errorf("expected nil profile on empty DB, got %+v", got)
	}
}

func TestRecordAndQuerySubmissions(t *testing.T) {
	d := openTestDB(t)

	now := time.Now().UTC().Truncate(time.Second)
	recheck := now.AddDate(0, 0, 90)

	s := &db.Submission{
		BrokerID:    "spokeo",
		SubmittedAt: now,
		Status:      db.StatusSubmitted,
		RecheckDue:  &recheck,
		Notes:       "test submission",
	}

	if err := d.RecordSubmission(s); err != nil {
		t.Fatalf("RecordSubmission: %v", err)
	}

	latest, err := d.LatestSubmission("spokeo")
	if err != nil {
		t.Fatalf("LatestSubmission: %v", err)
	}
	if latest == nil {
		t.Fatal("expected latest submission, got nil")
	}
	if latest.BrokerID != "spokeo" {
		t.Errorf("BrokerID: got %q, want %q", latest.BrokerID, "spokeo")
	}
	if latest.Status != db.StatusSubmitted {
		t.Errorf("Status: got %q, want %q", latest.Status, db.StatusSubmitted)
	}
}

func TestLatestSubmission_missing(t *testing.T) {
	d := openTestDB(t)
	got, err := d.LatestSubmission("nonexistent")
	if err != nil {
		t.Fatalf("LatestSubmission: %v", err)
	}
	if got != nil {
		t.Errorf("expected nil for missing broker, got %+v", got)
	}
}

func TestAllSubmissions(t *testing.T) {
	d := openTestDB(t)

	now := time.Now().UTC()
	recheck := now.AddDate(0, 0, 90)

	for _, id := range []string{"spokeo", "whitepages", "spokeo"} {
		_ = d.RecordSubmission(&db.Submission{
			BrokerID:    id,
			SubmittedAt: now,
			Status:      db.StatusSubmitted,
			RecheckDue:  &recheck,
		})
	}

	all, err := d.AllSubmissions()
	if err != nil {
		t.Fatalf("AllSubmissions: %v", err)
	}
	// Should return one row per broker (latest)
	if len(all) != 2 {
		t.Errorf("len(AllSubmissions) = %d, want 2", len(all))
	}
}
