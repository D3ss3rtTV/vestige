package db

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

// DB wraps a SQLite connection and provides all data access methods.
type DB struct {
	conn *sql.DB
}

// SubmissionStatus represents the lifecycle state of an opt-out submission.
type SubmissionStatus string

const (
	StatusPending        SubmissionStatus = "pending"
	StatusSubmitted      SubmissionStatus = "submitted"
	StatusConfirmed      SubmissionStatus = "confirmed"
	StatusFailed         SubmissionStatus = "failed"
	StatusManualRequired SubmissionStatus = "manual_required"
	StatusSkipped        SubmissionStatus = "skipped"
)

// Submission is a row from the submissions table.
type Submission struct {
	ID          int64
	BrokerID    string
	SubmittedAt time.Time
	Status      SubmissionStatus
	RecheckDue  *time.Time
	Notes       string
}

// ProfileRow is a row from the profile table.
type ProfileRow struct {
	ID                string
	CreatedAt         time.Time
	FirstName         string
	LastName          string
	Email             string
	City              string
	State             string
	Zip               string
	Phone             string
	PreviousAddresses string // JSON array
}

// Open opens (or creates) the vestige SQLite database and runs migrations.
func Open() (*DB, error) {
	dir, err := dataDir()
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, fmt.Errorf("create data dir: %w", err)
	}
	return OpenAt(filepath.Join(dir, "vestige.db"))
}

// OpenAt opens a SQLite database at the given path and runs migrations.
// Used in tests to open a temporary database.
func OpenAt(path string) (*DB, error) {
	conn, err := sql.Open("sqlite3", path+"?_foreign_keys=on&_journal_mode=WAL")
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}

	if err := conn.Ping(); err != nil {
		conn.Close()
		return nil, fmt.Errorf("ping sqlite: %w", err)
	}

	d := &DB{conn: conn}
	if err := d.migrate(); err != nil {
		conn.Close()
		return nil, fmt.Errorf("migrate: %w", err)
	}
	return d, nil
}

// Close closes the underlying database connection.
func (d *DB) Close() error {
	return d.conn.Close()
}

func (d *DB) migrate() error {
	_, err := d.conn.Exec(schema)
	return err
}

// SaveProfile inserts or replaces the user profile.
func (d *DB) SaveProfile(p *ProfileRow) error {
	_, err := d.conn.Exec(`
		INSERT OR REPLACE INTO profile
		  (id, created_at, first_name, last_name, email, city, state, zip, phone, previous_addresses)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		p.ID, p.CreatedAt.UTC(), p.FirstName, p.LastName,
		p.Email, p.City, p.State, p.Zip, p.Phone, p.PreviousAddresses,
	)
	return err
}

// LoadProfile returns the stored profile, or nil if none exists.
func (d *DB) LoadProfile() (*ProfileRow, error) {
	row := d.conn.QueryRow(`SELECT id, created_at, first_name, last_name, email, city, state, zip, phone, previous_addresses FROM profile LIMIT 1`)

	var p ProfileRow
	var createdAt string
	err := row.Scan(&p.ID, &createdAt, &p.FirstName, &p.LastName,
		&p.Email, &p.City, &p.State, &p.Zip, &p.Phone, &p.PreviousAddresses)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	p.CreatedAt, err = time.Parse(time.RFC3339, createdAt)
	if err != nil {
		// Fallback for datetime without timezone
		p.CreatedAt, err = time.Parse("2006-01-02T15:04:05Z07:00", createdAt)
		if err != nil {
			p.CreatedAt, _ = time.Parse("2006-01-02 15:04:05", createdAt)
		}
	}
	return &p, nil
}

// RecordSubmission inserts a new submission record.
func (d *DB) RecordSubmission(s *Submission) error {
	var recheckDue interface{}
	if s.RecheckDue != nil {
		recheckDue = s.RecheckDue.UTC()
	}
	_, err := d.conn.Exec(`
		INSERT INTO submissions (broker_id, submitted_at, status, recheck_due, notes)
		VALUES (?, ?, ?, ?, ?)`,
		s.BrokerID, s.SubmittedAt.UTC(), string(s.Status), recheckDue, s.Notes,
	)
	return err
}

// LatestSubmission returns the most recent submission for a broker, or nil.
func (d *DB) LatestSubmission(brokerID string) (*Submission, error) {
	row := d.conn.QueryRow(`
		SELECT id, broker_id, submitted_at, status, recheck_due, notes
		FROM submissions WHERE broker_id = ?
		ORDER BY submitted_at DESC LIMIT 1`, brokerID)
	return scanSubmission(row)
}

// AllSubmissions returns all submissions, most recent per broker.
func (d *DB) AllSubmissions() ([]*Submission, error) {
	rows, err := d.conn.Query(`
		SELECT id, broker_id, submitted_at, status, recheck_due, notes
		FROM submissions
		WHERE id IN (
			SELECT MAX(id) FROM submissions GROUP BY broker_id
		)
		ORDER BY broker_id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []*Submission
	for rows.Next() {
		s, err := scanSubmissionRow(rows)
		if err != nil {
			return nil, err
		}
		result = append(result, s)
	}
	return result, rows.Err()
}

func scanSubmission(row *sql.Row) (*Submission, error) {
	var s Submission
	var submittedAt string
	var recheckDue *string
	err := row.Scan(&s.ID, &s.BrokerID, &submittedAt, &s.Status, &recheckDue, &s.Notes)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	s.SubmittedAt, _ = time.Parse(time.RFC3339, submittedAt)
	if recheckDue != nil {
		t, _ := time.Parse(time.RFC3339, *recheckDue)
		s.RecheckDue = &t
	}
	return &s, nil
}

func scanSubmissionRow(rows *sql.Rows) (*Submission, error) {
	var s Submission
	var submittedAt string
	var recheckDue *string
	err := rows.Scan(&s.ID, &s.BrokerID, &submittedAt, &s.Status, &recheckDue, &s.Notes)
	if err != nil {
		return nil, err
	}
	s.SubmittedAt, _ = time.Parse(time.RFC3339, submittedAt)
	if recheckDue != nil {
		t, _ := time.Parse(time.RFC3339, *recheckDue)
		s.RecheckDue = &t
	}
	return &s, nil
}

func dataDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("locate home dir: %w", err)
	}
	return filepath.Join(home, ".local", "share", "vestige"), nil
}
