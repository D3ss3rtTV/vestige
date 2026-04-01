# vestige

> leave none.

A FOSS CLI tool that automates data broker opt-out submissions. Built for privacy-conscious, technically literate users who don't want to pay a subscription service to fill out forms on their behalf.

---

## install

```sh
git clone https://github.com/D3ss3rtTV/vestige
cd vestige
go build -o vestige .
```

Requires Go 1.22+ and a Chromium-based browser (for `form`-method brokers).

---

## usage

```sh
# First-time setup
vestige init

# Submit opt-out requests to all automatable brokers
vestige run

# Target a single broker
vestige run --broker spokeo

# Preview without submitting
vestige run --dry-run

# Check submission status
vestige status

# List brokers requiring manual action
vestige manual

# View stored profile (masked)
vestige profile

# Edit stored profile
vestige profile --edit

# Pull latest broker definitions from upstream
vestige update
```

---

## privacy

All state is local. No telemetry. No accounts. No data leaves your machine except the opt-out requests themselves.

- Profile stored in SQLite at `~/.local/share/vestige/vestige.db`
- Local UUID generated via `crypto/rand`
- `vestige update` pulls from `github.com/D3ss3rtTV/vestige-brokers` over HTTPS only

---

## broker definitions

Brokers are defined as YAML files in the `brokers/` directory. See [vestige-brokers](https://github.com/D3ss3rtTV/vestige-brokers) for the community-maintained collection.

### methods

| method | description |
|--------|-------------|
| `form` | chromedp fills and submits a web form |
| `manual` | cannot be automated — instructions surfaced via `vestige manual` |
| `email` | *(planned)* |
| `api` | *(planned)* |

---

## contributing

Broker definitions live in a [separate repo](https://github.com/D3ss3rtTV/vestige-brokers). PRs for new brokers or corrections welcome there.

For engine bugs or feature requests, open an issue here.

---

## license

MIT
