# Contributing to whet

Thank you for your interest in contributing to whet.

## Contributor License Agreement (CLA)

Before we can accept your contribution, you must sign the whet Contributor
License Agreement (CLA). This is a legal document that ensures the project
has the rights to use and distribute your contributions under the AGPL-3.0
license.

By submitting a pull request or patch, you certify that:

1. You have the legal right to grant the rights described in the CLA.
2. Your contribution does not include any material that infringes third-party
   intellectual property rights.
3. You agree that your contribution will be licensed under AGPL-3.0.

### Signing the CLA

Before opening a pull request, [open a CLA issue](https://github.com/mbell-nzl/whet/issues/new?template=cla.md)
titled `CLA: <your full name>`. The maintainer will send you the agreement.
Return the signed copy privately using the instructions provided. The
maintainer will confirm receipt on the issue. Link the issue in your pull request.

Please follow our [Code of Conduct](CODE_OF_CONDUCT.md).

## Reporting security issues

Follow the [security policy](SECURITY.md) to report a vulnerability privately.

## Development

This project uses [Task](https://taskfile.dev) as its build tool:

- `task build` — compile the binary
- `task test` — run unit tests with race detection
- `task lint` — run golangci-lint
- `task fmt` — format code
- `task cover` — run tests with coverage
- `task check` — run all quality checks

The race-enabled suites allow 35 minutes per package. To override the timeout,
run `task test TEST_TIMEOUT=15m` or set `TEST_TIMEOUT` in the environment.

See `AGENTS.md` for project conventions and architecture notes.

## Releasing

> This section is for the maintainer.

Releases are triggered by pushing a version tag to `main`. The primary path is
fully automated via GitHub Actions:

```
git tag -a vX.Y.Z -m "vX.Y.Z"
git push origin vX.Y.Z
```

The `.github/workflows/release.yml` workflow picks up the tag, runs
[GoReleaser](https://goreleaser.com), and publishes a GitHub Release with
cross-platform binaries and a `checksums.txt`. Release notes are sourced from
the matching entry in `CHANGELOG.md`.

**Local fallback** (if the GHA workflow fails): set `GITHUB_TOKEN` in your
environment and run `task release` from the repo root. Both paths share
`.goreleaser.yml` as the single configuration source.
