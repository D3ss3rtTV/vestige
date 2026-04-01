package db

const schema = `
CREATE TABLE IF NOT EXISTS profile (
  id                 TEXT PRIMARY KEY,
  created_at         DATETIME NOT NULL,
  first_name         TEXT,
  last_name          TEXT,
  email              TEXT,
  city               TEXT,
  state              TEXT,
  zip                TEXT,
  phone              TEXT,
  previous_addresses TEXT    -- JSON array of address strings
);

CREATE TABLE IF NOT EXISTS submissions (
  id           INTEGER PRIMARY KEY AUTOINCREMENT,
  broker_id    TEXT     NOT NULL,
  submitted_at DATETIME NOT NULL,
  status       TEXT     NOT NULL,
  recheck_due  DATETIME,
  notes        TEXT
);

CREATE TABLE IF NOT EXISTS broker_overrides (
  broker_id    TEXT PRIMARY KEY,
  override_yaml TEXT NOT NULL,
  updated_at   DATETIME NOT NULL
);
`
