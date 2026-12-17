# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.1.0] - 2026-12-18

Initial public release. CLI-first tool for engineering managers to track 1:1s,
goals, and growth signals for their direct reports.

### Added

- Track people, personal context and meeting history with `whet person`, `whet context` and `whet meet`.
- Capture and search notes with `whet note add` and `whet note search`.
- Track goals, action items and initiatives with `whet goal`, `whet actions` and `whet initiative`.
- Prepare for 1:1s with `whet prep` and review upcoming commitments with `whet status`.
- Record growth assessments, plan onboarding and use GROW coaching prompts.
- Export Markdown profiles and back up or restore records as JSON.
- Access a local JSON API with `whet web`. The browser page is a placeholder.
- Store records in SQLite under `~/.whet` or select a directory with `--data-dir`.

### Notes

- This release covers the core CLI workflow. A browser UI and MCP server
  integration are planned for future releases.
- See the [README quickstart](https://github.com/mbell-nzl/whet/blob/v0.1.0/README.md) and [USAGE guide](https://github.com/mbell-nzl/whet/blob/v0.1.0/docs/USAGE.md) for
  full command reference and configuration details.

[Unreleased]: https://github.com/mbell-nzl/whet/compare/v0.1.0...HEAD
[0.1.0]: https://github.com/mbell-nzl/whet/releases/tag/v0.1.0
