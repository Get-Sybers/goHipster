# Changelog

All notable changes to this project are documented here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/).

## [Unreleased]

### Added

- Repository scaffolding: layout, meta files and CI gate from the gotool family.
- **MIT licence.** `LICENSE` (MIT, Copyright (c) 2026 Get-Sybers), the same text as gopinfo's and
  gomount's. BalrogsGate's lint tier requires the file.

### Changed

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
