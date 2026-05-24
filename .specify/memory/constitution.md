<!--
Sync Impact Report
Version change: template -> 1.0.0
Modified principles:
- Template principle 1 -> I. API REST Contract First
- Template principle 2 -> II. MVP Simplicity and Domain Focus
- Template principle 3 -> III. Testable Behavior
- Template principle 4 -> IV. Security, Validation, and Data Integrity
- Template principle 5 -> V. Observability and Operability
Added sections:
- Backend API Constraints
- Development Workflow and Quality Gates
Removed sections:
- Placeholder SECTION_2 and SECTION_3 content
Templates requiring updates:
- UPDATED .specify/templates/plan-template.md
- UPDATED .specify/templates/spec-template.md
- UPDATED .specify/templates/tasks-template.md
- REVIEWED .specify/templates/checklist-template.md
- NOT PRESENT .specify/templates/commands/*.md
- REVIEWED AGENTS.md
Follow-up TODOs:
- None
-->
# Orcamento Constitution

## Core Principles

### I. API REST Contract First

All product behavior MUST be exposed through a versioned REST API contract before
implementation. Endpoints MUST use predictable resource names, HTTP methods,
status codes, request schemas, and response schemas. Contract changes MUST be
documented in the feature plan and reflected in tests before code is considered
complete.

Rationale: this MVP is a backend API. A clear contract keeps implementation,
tests, and future clients aligned without requiring a frontend to discover
behavior.

### II. MVP Simplicity and Domain Focus

The system MUST prioritize the personal finance MVP scope: credit card entries,
PIX purchases, boleto payments, and period-based filtering. Features outside
that scope, including admin-user workflows, MUST be excluded unless a later
specification explicitly amends scope. Implementations MUST choose the simplest
design that satisfies the current contract and avoids speculative abstractions.

Rationale: the first usable backend must validate the core finance workflows
before expanding roles, modules, or infrastructure.

### III. Testable Behavior

Each feature MUST include automated tests for business rules, API contracts, and
relevant integration paths. Tests MUST cover success cases, validation failures,
authorization or access boundaries when applicable, and period-filter behavior
when the feature reads financial entries. A task or plan that omits tests MUST
state why the behavior is non-executable documentation only.

Rationale: financial data workflows are error-sensitive, and API behavior must
remain stable as the MVP grows.

### IV. Security, Validation, and Data Integrity

All external input MUST be validated at API boundaries. Monetary values, dates,
payment methods, and identifiers MUST use explicit types and documented
constraints. The API MUST avoid leaking internal errors, secrets, stack traces,
or persistence details. Data mutations MUST preserve consistency, and destructive
actions MUST be explicit in the contract and covered by tests.

Rationale: even an MVP handles personal financial information and must protect
data correctness from the first implementation.

### V. Observability and Operability

The backend MUST provide structured logs for request handling, validation
failures, and business operations that change financial records. Errors MUST be
traceable without exposing sensitive data. Configuration MUST be environment
driven, and the project MUST document how to run the API and its test suite
locally.

Rationale: an API-only MVP needs fast diagnosis in development and predictable
operation when deployed.

## Backend API Constraints

The project is a backend REST API for personal finances. Plans and tasks MUST
default to a single backend service unless a feature demonstrates a concrete
need for additional services. The API MUST represent credit card purchases, PIX
purchases, and boleto payments as explicit domain concepts or documented
variants of a shared financial-entry model.

Period filters MUST define inclusive or exclusive date boundaries in the API
contract. Monetary calculations MUST avoid floating-point precision loss.
Persistence choices, authentication choices, and deployment targets MUST be
recorded in the plan before implementation.

## Development Workflow and Quality Gates

Every feature MUST start from a specification with independently testable user
stories. The implementation plan MUST pass the Constitution Check before design
work and again before task generation. Tasks MUST include setup, contract tests,
business-rule tests, implementation, observability, and documentation required
to run the feature.

Before a feature is complete, the team MUST run the relevant automated tests and
record any tests that could not be executed. Code changes MUST keep API
contracts, data model documentation, and quickstart instructions synchronized.

## Governance

This constitution supersedes conflicting project practices and templates. Any
feature specification, implementation plan, or task list that violates a
principle MUST document the violation, the reason it is necessary, and the
simpler alternative that was rejected.

Amendments require updating this file, recording the impact in the Sync Impact
Report, and synchronizing affected templates or runtime guidance. Versioning
follows semantic versioning:

- MAJOR: removes or redefines existing principles in a backward-incompatible way.
- MINOR: adds a principle, section, or materially expands governance.
- PATCH: clarifies wording without changing required behavior.

Compliance review is required during planning and before implementation is
marked complete. The reviewer or implementer MUST verify REST contract clarity,
MVP scope control, tests, validation, data integrity, and observability.

**Version**: 1.0.0 | **Ratified**: 2026-05-24 | **Last Amended**: 2026-05-24
