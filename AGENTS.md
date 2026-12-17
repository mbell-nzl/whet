# whet - Project Context

## What is whet?
A local-first, privacy-respecting CLI and web tool for managers to track the
growth and development of the people they work with.

## Tech Stack
- Language: Go 1.26+
- Database: SQLite via modernc.org/sqlite (pure Go, no CGO)
- CLI: Cobra + Viper
- Web UI: local HTTP API + embedded placeholder UI; production frontend planned for a future release
- Testing: Go stdlib + testify
- Build: Taskfile.yml (use `task` command, not `make`)

## Architecture
- Layered: CLI/Web/MCP -> Core Services -> Repository -> SQLite
- All business logic in internal/core/
- All SQL in internal/db/
- Interfaces are thin adapters, no business logic

## Key Conventions
- TDD: Write failing test first, then implementation
- Table-driven tests using testify (assert + require)
- Error wrapping: fmt.Errorf("context: %w", err)
- gofmt + goimports for formatting
- Max 60 lines per function, max 400 lines per file (excluding tests)
- Each source file has a matching _test.go file
- Update impacted docs in the same task as the code change
- Use Conventional Commits for commit subjects; put phase/task references in the body or footer
- Display convention: underscore in DB columns (follow_up, skip_level), hyphen in user-facing display (follow-up, skip-level)

## CLI Conventions
- All RunE functions that use app.DB must be wrapped with wrapRunE(app, fn) to guarantee DB closure on error
- UX-critical CLI stderr and exit-code behavior must have entrypoint-level regression coverage in `cmd/whet`, not only `cli.NewRootCmd().Execute()` coverage

## Dependency Budget
- Do **not** add a new runtime dependency without a spec update (task spec, decision entry, or golden-doc edit) recording: the need (what problem it solves and why stdlib or an existing dep won't), alternatives considered, and licence check (permissive only — MIT / BSD / Apache-2.0 / MPL-2.0; no GPL / AGPL / SSPL)
- Test-only and dev-only dependencies follow the same rule with a lower bar; record the rationale in the task completion report
- When unsure, do not add the dep — escalate via `tl_escalations_current.md`

## Commands
- task test — run unit tests with race detection
- task lint — run golangci-lint
- task cover — test with coverage report
- task integration — run integration tests
- task build — build whet binary
- task check — run all quality checks (fmt, lint, cover, integration)
- task fmt — format all Go code
