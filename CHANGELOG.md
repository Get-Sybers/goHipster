# Changelog

All notable changes to this project are documented here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/).

## [Unreleased]

### Added

- **The practices of the [OpenSSF](https://openssf.org/).** Its Scorecard runs every
  week and shows what it finds under *Security, Code scanning*. `SECURITY.md` says by
  when a report is answered, and GitHub's form for a private report is switched on. The
  scan reads a clone, because GitHub's archive of this repository leaves out `.github/`.
- Repository scaffolding: layout, meta files and CI gate from the gotool family.
- **MIT licence.** `LICENSE` (MIT, Copyright (c) 2026 Get-Sybers), the same text as gopinfo's and
  gomount's. BalrogsGate's lint tier requires the file.

### Changed

- CI calls BalrogsGate v0.8.0 (was v0.5.0).
- **CI is a caller of BalrogsGate.** `.github/workflows/ci.yml` calls BalrogsGate's reusable
  workflows at a pinned release: the lint and docs tiers, the Go gate (structure, gofmt, vet, tidy,
  golangci-lint, build and test on two platforms, a build for `linux/amd64`, `darwin/arm64` and
  `windows/amd64`, the `go generate` check, govulncheck), the verdict behind `all_green`. `make
  conform` stays as the gate on a developer's machine. The configuration the lint and docs tiers
  read is new under `.github/`.
- **A weekly "Update pins" workflow.** `.github/workflows/update.yml` calls BalrogsGate's update
  workflow every Monday: the hook revisions in `.github/.pre-commit-config.yaml` move to the newest
  release at least seven days old and the `go` directive to the newest Go, in one signed pull
  request that the gate then judges.
- **The `go` directive is 1.27.5**, the newest Go release, raised from 1.27.1. govulncheck finds
  nothing this module reaches in either; BalrogsGate's Go gate builds, tests and checks with the Go
  that `go.mod` names, so the directive is kept current.

### Fixed

- **`scripts/go-conform.sh` could skip the `go generate` drift check.** It tested for a directive
  with a pipe that ended in `grep -q`, which under `pipefail` is a race: a module with a directive
  could be taken for one without. The files are listed first now and the list is tested.
  `scripts/structlint.sh` reads `go.mod`'s JSON from a here-string for the same reason. shellcheck
  0.12 reports both, and the weekly pin raise brings that version.
