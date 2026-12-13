# Changelog

All notable changes to GoFlux will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html) once pre-1.0 releases begin.

## [Unreleased]

### Added
- Phase 0 repository bootstrap: `main`/`dev` branch policy, `AGENTS.md`, modular `.agents/rules/*.md`.
- Wave A research reports (`docs/research/`), upstream provenance audit, `spec/manifest.json`, and authoritative Fluxer API/Gateway coverage matrix (`docs/api/coverage.md`, `docs/api/coverage.json`).
- Architecture Decision Records (`docs/adr/0001` through `0006`).
- Go `1.27.5` module (`example.com/goflux` temporary bootstrap path), strict integer-counter `tools/covercheck/`, `Makefile`, and GitHub Actions CI workflow.
- Initial `model/` package (`Snowflake`, `Optional[T]`, `Nullable[T]`, `APIError`, `FieldError`) with 100% unit statement coverage and fuzz targets.
