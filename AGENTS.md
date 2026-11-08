# AGENTS.md — atmmi-info-ui

Single **Go** server (not a monorepo). Dashboard for ATM Milano transit info. See `CLAUDE.md` for
the full architecture notes.

## Commands

| Command                         | Action                                                                  |
| ------------------------------- | ----------------------------------------------------------------------- |
| `go run . -dev`                 | Dev server on :3000; templates/CSS re-read per request, no SW           |
| `go build -o atmmi-info-ui .`   | Production binary with embedded templates, CSS and static files         |
| `./atmmi-info-ui`               | Serve on `$PORT` (or `-addr`), default `:3000`                          |
| `gofmt -l . && go vet ./...`    | Format and vet checks                                                   |
| `go test ./...`                 | Unit tests (data parsing, JS-compat helpers, view logic, template)      |
| `docker compose up -d --build`   | Container on `127.0.0.1:3201` (distroless, non-root, read-only)         |

CI: push to `main` runs gofmt → `go vet` → `go test`; pull requests also run `go build`.

## Architecture

- **Entry**: `main.go` — embeds `assets/`, `static/`, `templates/`; flags `-addr`, `-dev`.
- **Server**: `internal/web/server.go` — routes, static files, CSS build (esbuild Go API), JSON API.
- **Page**: `templates/index.html` + `internal/web/view.go` (view logic per card).
- **API**: `/api/{service,status,v1/status,traffic,news,surface,weather,air}` — JSON from the
  `internal/data` getters.
- **Upstream HTTP**: every request goes through `atm.Get`/`atm.GetJSON` (verified TLS, body size
  cap) and sends `atm.UserAgent` (ATM rejects Go's default User-Agent). The `internal/data` getters
  are cached (`fetch.go`), so traffic upstream does not grow with visitors.
- **Security headers**: `server.secure` in `internal/web/server.go`; the CSP hashes the template's
  inline scripts, which must stay free of template actions.
- **HTML parsing**: goquery in `internal/data/parser.go` and data modules.
- **JS compatibility**: `internal/jsutil` (trim, rounding, number parsing, URL resolution).
