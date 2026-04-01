# vestige

> leave none.

A FOSS CLI tool that automates data broker opt-out submissions. Built for privacy-conscious, technically literate users who don't want to pay a subscription service to fill out forms on their behalf.

---

## what this is

vestige reads broker definitions from YAML files, submits opt-out requests on the user's behalf using browser automation, tracks submission state locally in SQLite, and reminds the user when re-checks are due. All state is local. No telemetry. No accounts. No data leaves the machine except the opt-out requests themselves.

## what this is not

- Not a web server. No HTTP layer unless a local dashboard is added in a future version.
- Not a SaaS product. No cloud sync, no user accounts, no backend.
- Not a scraper or data harvester. It removes data, it does not collect it.
- Not a replacement for manual opt-outs. Some brokers require physical ID or phone calls. vestige surfaces those as manual tasks with instructions.

---

## project structure

```
vestige/
  cmd/                  # cobra CLI commands
    root.go
    init.go
    run.go
    status.go
    manual.go
    update.go
  internal/
    db/                 # SQLite state management
      db.go
      migrations.go
    broker/             # broker definition loader and validator
      loader.go
      schema.go
    engine/             # automation engine (chromedp)
      engine.go
      executor.go
    profile/            # local user profile (encrypted at rest)
      profile.go
    report/             # status table renderer (terminal output)
      report.go
  brokers/              # YAML broker definitions (eventually a separate repo)
    spokeo.yaml
    whitepages.yaml
    beenverified.yaml
    ...
  main.go
  go.mod
  go.sum
  README.md
```

---

## broker YAML schema

Each broker is defined as a single YAML file in the `brokers/` directory.

```yaml
id: spokeo                          # unique slug, matches filename
name: Spokeo                        # display name
url: https://www.spokeo.com/optout  # opt-out entry URL
method: form                        # form | email | manual | api
fields:
  - name: email
    type: input
    selector: "#email-field"
  - name: first_name
    type: input
    selector: "#first-name"
  - name: last_name
    type: input
    selector: "#last-name"
recaptcha: false                    # true = flag as potentially blocked
recheck_days: 90                    # how often to re-submit
tags:
  - people-search
  - aggregator
notes: "Confirmation email sent after submission."
manual_steps: null                  # only used when method: manual
```

Manual-only brokers omit `fields` and use `manual_steps`:

```yaml
id: lexisnexis
name: LexisNexis
url: https://optout.lexisnexis.com
method: manual
recheck_days: 180
tags:
  - background-check
  - id-required
notes: "Requires government-issued ID upload. Allow 30 days."
manual_steps: |
  1. Visit https://optout.lexisnexis.com
  2. Complete identity verification form
  3. Upload a copy of government-issued ID
  4. Submit and record confirmation number
```

### valid method values

- `form` - chromedp fills and submits a web form
- `email` - send a templated opt-out email (future)
- `manual` - cannot be automated, surface instructions to user
- `api` - direct HTTP request, no browser needed (future)

---

## SQLite state schema

Three tables. No foreign key cascades needed for v1.

```sql
CREATE TABLE profile (
  id TEXT PRIMARY KEY,              -- locally generated UUID (Mullvad-style, no email)
  created_at DATETIME NOT NULL,
  first_name TEXT,
  last_name TEXT,
  email TEXT,
  city TEXT,
  state TEXT,
  zip TEXT,
  phone TEXT,
  previous_addresses TEXT          -- JSON array of address strings
);

CREATE TABLE submissions (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  broker_id TEXT NOT NULL,          -- matches YAML id field
  submitted_at DATETIME NOT NULL,
  status TEXT NOT NULL,             -- pending | submitted | confirmed | failed | manual_required
  recheck_due DATETIME,
  notes TEXT
);

CREATE TABLE broker_overrides (
  broker_id TEXT PRIMARY KEY,       -- user-local patches to broker definitions
  override_yaml TEXT NOT NULL,      -- raw YAML string
  updated_at DATETIME NOT NULL
);
```

---

## CLI commands

```
vestige init                        # generate local UUID, store opt-out profile interactively
vestige run                         # run all automatable brokers
vestige run --broker spokeo         # target a single broker by ID
vestige run --dry-run               # print what would be submitted, no actual requests
vestige status                      # render submission table (broker, status, recheck due)
vestige manual                      # list brokers requiring manual action with instructions
vestige update                      # pull latest broker definitions from upstream brokers repo
vestige profile                     # view stored profile fields (masked)
vestige profile --edit              # update stored profile fields
```

---

## privacy design constraints

These are non-negotiable. Do not suggest features that violate them.

- No telemetry of any kind
- No network requests except opt-out submissions and `vestige update` pulling broker YAMLs
- Profile data stored in SQLite with encryption at rest (use SQLCipher or AES via Go stdlib)
- No account creation, no email required to use vestige itself
- Local UUID generated via `crypto/rand`, not time-based
- `vestige update` pulls from a public GitHub repo over HTTPS only, no auth required
- If a government ID is attached for a manual broker (`--attach-id`), it is stored encrypted locally and never transmitted except by the user manually following `manual_steps`

---

## dependencies

Keep the dependency list lean. Prefer stdlib where reasonable.

| package | purpose |
|---|---|
| `github.com/spf13/cobra` | CLI framework |
| `github.com/chromedp/chromedp` | browser automation |
| `github.com/mattn/go-sqlite3` | SQLite driver |
| `gopkg.in/yaml.v3` | broker YAML parsing |
| `github.com/charmbracelet/bubbletea` | interactive init/profile prompts (optional) |
| `github.com/charmbracelet/lipgloss` | terminal table/status rendering (optional) |

Do not add web frameworks, HTTP servers, or database ORMs.

---

## coding conventions

- Go standard project layout
- All errors returned, not panicked, except in `main.go`
- Broker definitions are read-only at runtime, never modified by the engine
- User-facing output via `report/` package only, not scattered `fmt.Println` calls
- All DB access through `internal/db` package, no raw SQL outside that package
- `--dry-run` flag must be respected by the engine, no side effects when set
- Write tests for the broker YAML loader and the DB layer at minimum

---

## out of scope for v1

- Email-based opt-outs (method: email)
- API-based opt-outs (method: api)
- Local web dashboard
- CAPTCHA solving (mark affected brokers as `recaptcha: true` and surface to user)
- Windows support (Linux and macOS only for v1)
- Multi-profile support

---

## repo layout (planned)

- `github.com/D3ss3rtTV/vestige` - core CLI engine
- `github.com/D3ss3rtTV/vestige-brokers` - broker YAML definitions (separate repo, community contributions welcome)

The `brokers/` directory in this repo is a local copy. `vestige update` syncs it from `vestige-brokers`.
