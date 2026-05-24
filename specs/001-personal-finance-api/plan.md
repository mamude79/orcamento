# Implementation Plan: Personal Finance API MVP

**Branch**: `001-personal-finance-api` | **Date**: 2026-05-24 | **Spec**: [spec.md](./spec.md)

**Input**: Feature specification from `/specs/001-personal-finance-api/spec.md`

**Note**: This template is filled in by the `/speckit-plan` command. See `.specify/templates/plan-template.md` for the execution workflow.

## Summary

Build a single backend REST API for personal finance expense entries. The MVP
supports creating expenses paid by credit card, PIX, or boleto; listing entries
by an inclusive period; and retrieving a single entry by identifier. The chosen
implementation stack is Go with Chi for routing, SQLC for typed database access,
and SQLite for persistence.

## Technical Context

**Language/Version**: Go 1.26.3 available locally; use Go 1.22+ language features only unless implementation explicitly updates the minimum.

**Primary Dependencies**: Chi router, SQLC-generated query package, SQLite driver, Go standard `testing` package, `httptest` for contract/integration tests.

**Storage**: SQLite database file with migrations under `migrations/` and SQLC queries under `queries/`.

**Testing**: Go unit tests for domain validation, HTTP contract tests for REST endpoints, and integration tests using an isolated SQLite database.

**Target Platform**: Local and deployable backend API process running as a single Go service.

**Project Type**: Backend REST API

**Performance Goals**: Users can create, list, and retrieve entries with responses that feel immediate for MVP-scale personal finance data; list-by-period queries are indexed by occurrence date.

**Constraints**: Amounts stored in integer minor units to avoid floating-point loss; dates validated at API boundaries; period filters use inclusive boundaries; errors use stable JSON shape; logs avoid sensitive payloads.

**Scale/Scope**: Single personal finance context, expenses only, no admin-user workflow, no income or transfer tracking in this MVP.

## Constitution Check

*GATE: Must pass before Phase 0 research. Re-check after Phase 1 design.*

- REST contract is defined for every endpoint in `contracts/openapi.yaml`,
  including methods, paths, schemas, status codes, and error response shape.
- MVP scope is limited to credit card entries, PIX purchases, boleto payments,
  and period filtering. Admin workflows, income, transfers, and multi-user
  ownership are excluded.
- Automated tests are planned for HTTP contracts, domain validation,
  persistence-backed integration flows, and period-filter behavior.
- Input validation, integer monetary storage, date handling, and persistence
  constraints are explicit in `data-model.md` and the OpenAPI contract.
- Structured logging, environment-driven configuration, and local run/test
  instructions are included in `quickstart.md`.

**Gate Status**: PASS. No constitution violations require justification.

## Project Structure

### Documentation (this feature)

```text
specs/001-personal-finance-api/
|-- plan.md
|-- research.md
|-- data-model.md
|-- quickstart.md
|-- contracts/
|   `-- openapi.yaml
`-- checklists/
    |-- requirements.md
    `-- api.md
```

### Source Code (repository root)

```text
cmd/
`-- api/
    `-- main.go

internal/
|-- config/
|-- domain/
|-- http/
|-- logging/
|-- persistence/
|   |-- sqlite/
|   `-- sqlc/
`-- service/

migrations/
queries/
tests/
|-- contract/
|-- integration/
`-- unit/

docs/
`-- api/

sqlc.yaml
go.mod
```

**Structure Decision**: Use conventional Go layout with `cmd/api` for the
executable and `internal/` packages for application code. `queries/` and
`migrations/` stay at repository root because SQLC and migration tooling are
cross-cutting build inputs rather than runtime packages.

## Complexity Tracking

> **Fill ONLY if Constitution Check has violations that must be justified**

No constitution violations.
