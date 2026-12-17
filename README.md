# whet

> [!NOTE]
> whet is a solo side project built with Claude Code and Codex as an
> experiment in AI-assisted development. The project uses test-driven development.

**A local-first command-line tool for engineering managers.** Track your direct
reports, their goals and growth, your 1:1 notes, and meeting history — all
stored in a single SQLite file on your own machine. No account, no cloud sync,
no subscription.

---

## Install

**Pre-built binaries** are available for Linux and macOS (amd64 and arm64) and Windows (amd64).

Download the archive for your platform from the
[GitHub Releases page](https://github.com/mbell-nzl/whet/releases), extract,
and put the `whet` binary somewhere on your `PATH`.

**Install from source** with Go 1.26.1 or later.

```bash
go install github.com/mbell-nzl/whet/cmd/whet@latest
```

GitHub release binaries show the release tag in `whet version`. Builds from
`go install` show `v0.0.0-dev`. To check the installed module version, run
`go version -m "$(command -v whet)"` in a POSIX shell.

---

## 60-second quickstart

```bash
# First-time setup
whet init --name "Your Name"

# Add a direct report
whet person add --name "Alex Chen" --role "Senior Engineer"

# Record a note from a 1:1
whet note add --person alex --content "Strong work leading the payments migration"

# Track a goal
whet goal add alex --title "Complete API design review"

# Action item
whet actions add alex --description "Send the post-mortem template"

# Prep for your next 1:1
whet prep alex

# Cross-person status dashboard
whet status
```

---

## What's in the box

whet covers the full 1:1 management workflow from a single `whet --help`:

| Area | Commands |
|---|---|
| **People** | `person add/list/view/update/archive` · `context add/list/remove` |
| **Notes** | `note add/list/view/search` · categories, labels, references, visibility |
| **Goals** | `goal add/list/view/status` · due-date tracking, overdue flags |
| **Actions** | `actions add/list/view/status` · owner kinds, cross-person dashboard |
| **Meetings** | `meet` (editor-based) · `meet create/list/view/section/summary/action` |
| **Prep** | `prep` — assembles topics, goals, growth, notes before a 1:1 |
| **Growth** | `growth add/list/update/delete/assess/view` · configurable dimensions and scales |
| **GROW coaching** | `grow` — Goal / Reality / Options / Will read-only view |
| **Initiatives** | `initiative add/list/view/status/link` |
| **Onboarding** | `onboarding template` · `onboarding assign/complete/view` |
| **Meeting templates** | `template add/list/view/duplicate/update` · section management |
| **Status** | `status` — cross-person dashboard with urgency grouping |
| **Export / Import** | Full JSON round-trip backup · profile export · handover / review docs |
| **Web / API** | `whet web` — local HTTP server with a JSON API under `/api/` |
| **Version** | `whet version` · `--json` flag on most commands |

Full command reference: **[docs/USAGE.md](docs/USAGE.md)**

---

## Data and privacy

By default, whet stores your database in `~/.whet/whet.db` and your settings
in `~/.whet/config.toml`. Set `WHET_DATA_DIR` or pass
`whet --data-dir /path/to/dir <command>` to use a different directory.

Use `whet export --all --output whet-backup.json` to back up your records.
Backups include private notes. Keep the database and exported files somewhere
only you can access.

---

## About

Use whet to keep context between 1:1s, follow up on commitments, and
prepare for your next conversation without having to dig through old notes.

- **Local-first.** Your 1:1 notes are personal and often sensitive. SQLite on
  your own machine means they stay yours.
- **CLI-first.** Keyboard-driven, scriptable, composable with your existing
  tools. A browser UI is planned for a future release.
- **Defaults.** New people default to the `report` relationship and notes
  default to `private`. Use `--relationship` or `--visibility` to change them.
- **Portable.** Export a Markdown profile for one person or a JSON backup of the whole database.

---

## Roadmap

| Status | Area |
|---|---|
| ✅ Released | Full CLI (people, notes, goals, actions, growth, meetings, prep, status, export) |
| ✅ Released | Local JSON API with a placeholder browser page (`whet web`) |
| 🔜 Planned | Browser UI — forms and dashboards over the existing JSON API |
| 🔜 Planned | MCP server — expose whet data to AI assistants via the Model Context Protocol |

---

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md). Contributions are welcome; please
read the CLA section before opening a pull request.

Bug reports and feature requests: [open an issue](https://github.com/mbell-nzl/whet/issues).

---

## License

[AGPL-3.0](LICENSE) — use it, modify it, share it under the same terms.
