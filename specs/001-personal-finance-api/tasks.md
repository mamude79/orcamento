---

description: "Tasks for Personal Finance API MVP"
---

# Tasks: Personal Finance API MVP

**Input**: Design documents from `/specs/001-personal-finance-api/`

**Prerequisites**: plan.md, spec.md, research.md, data-model.md, contracts/openapi.yaml, quickstart.md

**Tests**: Required by the project constitution and implementation plan. Contract,
unit, and integration tests are included before implementation tasks for each
executable user story.

**Organization**: Tasks are grouped by user story to enable independent implementation and testing of each story.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependencies)
- **[Story]**: Which user story this task belongs to (e.g., US1, US2, US3)
- Include exact file paths in descriptions

## Path Conventions

- **Executable**: `cmd/api/main.go`
- **HTTP layer**: `internal/http/`
- **Domain logic**: `internal/domain/` and `internal/service/`
- **Persistence**: `internal/persistence/`, `migrations/`, `queries/`, `sqlc.yaml`
- **Tests**: `tests/contract/`, `tests/integration/`, `tests/unit/`
- **Docs**: `docs/api/`

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: Initialize Go project, source tree, tooling, and dependency skeleton.

- [ ] T001 Create project directories `cmd/api/`, `internal/config/`, `internal/domain/`, `internal/http/`, `internal/logging/`, `internal/persistence/sqlite/`, `internal/persistence/sqlc/`, `internal/service/`, `migrations/`, `queries/`, `tests/contract/`, `tests/integration/`, `tests/unit/`, and `docs/api/`
- [ ] T002 Initialize Go module `orcamento` in `go.mod`
- [ ] T003 Add Chi router, SQLite driver, and SQLC-related Go dependencies in `go.mod`
- [ ] T004 [P] Create initial API entry point stub in `cmd/api/main.go`
- [ ] T005 [P] Create application configuration package in `internal/config/config.go`
- [ ] T006 [P] Create structured logging package in `internal/logging/logger.go`
- [ ] T007 Create `sqlc.yaml` configured for SQLite queries from `queries/` into `internal/persistence/sqlc/`
- [ ] T008 [P] Copy API contract reference from `specs/001-personal-finance-api/contracts/openapi.yaml` to `docs/api/openapi.yaml`

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Build shared domain, database, routing, and test infrastructure that all user stories need.

**CRITICAL**: No user story work can begin until this phase is complete.

- [ ] T009 Create financial entry migration in `migrations/001_create_financial_entries.sql`
- [ ] T010 Create SQLC query definitions for create, list-by-period, and get-by-id operations in `queries/financial_entries.sql`
- [ ] T011 Generate SQLC code into `internal/persistence/sqlc/` using `sqlc generate`
- [ ] T012 Define payment method constants and financial entry domain types in `internal/domain/financial_entry.go`
- [ ] T013 Define period filter domain type in `internal/domain/period_filter.go`
- [ ] T014 Define domain validation errors in `internal/domain/errors.go`
- [ ] T015 Implement amount parsing and formatting helpers for integer cents in `internal/domain/money.go`
- [ ] T016 Implement SQLite database connection and migration runner in `internal/persistence/sqlite/database.go`
- [ ] T017 Implement repository wrapper around SQLC queries in `internal/persistence/sqlite/financial_entry_repository.go`
- [ ] T018 Define service interfaces and shared service errors in `internal/service/errors.go`
- [ ] T019 Implement JSON error envelope helpers in `internal/http/errors.go`
- [ ] T020 Implement request/response JSON helpers in `internal/http/json.go`
- [ ] T021 Implement Chi router construction and middleware wiring in `internal/http/router.go`
- [ ] T022 Implement test database helper for isolated SQLite integration tests in `tests/integration/testdb_test.go`
- [ ] T023 Implement HTTP test server helper in `tests/contract/server_test.go`

**Checkpoint**: Foundation ready - user story implementation can now begin in parallel.

---

## Phase 3: User Story 1 - Registrar lancamentos financeiros (Priority: P1) MVP

**Goal**: Register credit card, PIX, and boleto expense entries with required fields and stable responses.

**Independent Test**: Create one valid entry for each supported payment method and confirm each entry is persisted and returned with id, amount, date, description, payment method, createdAt, and updatedAt.

### Tests for User Story 1

- [ ] T024 [P] [US1] Add unit tests for amount parsing, required fields, and payment method validation in `tests/unit/financial_entry_validation_test.go`
- [ ] T025 [P] [US1] Add contract tests for `POST /entries` success and validation errors in `tests/contract/create_entry_test.go`
- [ ] T026 [P] [US1] Add integration tests for persisted credit card, PIX, and boleto entries in `tests/integration/create_entry_test.go`

### Implementation for User Story 1

- [ ] T027 [US1] Implement financial entry domain validation in `internal/domain/financial_entry.go`
- [ ] T028 [US1] Implement create-entry service method in `internal/service/financial_entry_service.go`
- [ ] T029 [US1] Implement create-entry request and response DTOs in `internal/http/entry_dto.go`
- [ ] T030 [US1] Implement `POST /entries` handler in `internal/http/entry_handler.go`
- [ ] T031 [US1] Register `POST /entries` route in `internal/http/router.go`
- [ ] T032 [US1] Add structured log event for successful entry creation in `internal/service/financial_entry_service.go`
- [ ] T033 [US1] Wire config, SQLite repository, service, router, and HTTP server in `cmd/api/main.go`
- [ ] T034 [US1] Run `go test ./...` and fix failures related to US1 implementation

**Checkpoint**: User Story 1 is fully functional and testable independently.

---

## Phase 4: User Story 2 - Consultar lancamentos por periodo (Priority: P2)

**Goal**: List financial entries within an inclusive start/end date period and return an empty list for valid periods without entries.

**Independent Test**: Persist entries before, inside, and after a period; query the period; confirm only boundary-inclusive matching entries are returned.

### Tests for User Story 2

- [ ] T035 [P] [US2] Add unit tests for period filter validation and inclusive boundary behavior in `tests/unit/period_filter_validation_test.go`
- [ ] T036 [P] [US2] Add contract tests for `GET /entries?startDate={date}&endDate={date}` success, empty list, and invalid period errors in `tests/contract/list_entries_test.go`
- [ ] T037 [P] [US2] Add integration tests for list-by-period query ordering and inclusive boundaries in `tests/integration/list_entries_test.go`

### Implementation for User Story 2

- [ ] T038 [US2] Implement period filter validation in `internal/domain/period_filter.go`
- [ ] T039 [US2] Implement list-by-period service method in `internal/service/financial_entry_service.go`
- [ ] T040 [US2] Implement list-entry query parameter parsing in `internal/http/entry_handler.go`
- [ ] T041 [US2] Implement `GET /entries` handler response mapping in `internal/http/entry_handler.go`
- [ ] T042 [US2] Register `GET /entries` route in `internal/http/router.go`
- [ ] T043 [US2] Add structured log event for validation failures on list-by-period requests in `internal/http/entry_handler.go`
- [ ] T044 [US2] Run `go test ./...` and fix failures related to US2 implementation

**Checkpoint**: User Stories 1 and 2 both work independently.

---

## Phase 5: User Story 3 - Ver detalhes de um lancamento (Priority: P3)

**Goal**: Retrieve one financial entry by identifier and return a clear not-found result when it does not exist.

**Independent Test**: Persist an entry, retrieve it by id, and confirm the returned fields match; request an unknown id and confirm the not-found error envelope.

### Tests for User Story 3

- [ ] T045 [P] [US3] Add unit tests for id parsing and not-found service mapping in `tests/unit/get_entry_validation_test.go`
- [ ] T046 [P] [US3] Add contract tests for `GET /entries/{id}` success, invalid id, and not-found responses in `tests/contract/get_entry_test.go`
- [ ] T047 [P] [US3] Add integration tests for get-by-id persistence flow in `tests/integration/get_entry_test.go`

### Implementation for User Story 3

- [ ] T048 [US3] Implement get-by-id service method in `internal/service/financial_entry_service.go`
- [ ] T049 [US3] Implement id path parameter parsing in `internal/http/entry_handler.go`
- [ ] T050 [US3] Implement `GET /entries/{id}` handler response and not-found mapping in `internal/http/entry_handler.go`
- [ ] T051 [US3] Register `GET /entries/{id}` route in `internal/http/router.go`
- [ ] T052 [US3] Add structured log event for not-found entry lookups in `internal/http/entry_handler.go`
- [ ] T053 [US3] Run `go test ./...` and fix failures related to US3 implementation

**Checkpoint**: All user stories are independently functional.

---

## Phase 6: Polish & Cross-Cutting Concerns

**Purpose**: Final consistency, documentation, observability, and validation work across all stories.

- [ ] T054 [P] Update `docs/api/openapi.yaml` if implementation changed any contract details
- [ ] T055 [P] Update `specs/001-personal-finance-api/quickstart.md` with final run, migration, SQLC, and test commands
- [ ] T056 [P] Add README section for local API startup and test execution in `README.md`
- [ ] T057 Add request logging middleware without sensitive request bodies in `internal/http/router.go`
- [ ] T058 Add graceful shutdown handling in `cmd/api/main.go`
- [ ] T059 Run `gofmt` on `cmd/`, `internal/`, and `tests/`
- [ ] T060 Run `go test ./...` and document any non-executed checks in `specs/001-personal-finance-api/quickstart.md`
- [ ] T061 Validate `docs/api/openapi.yaml` against implemented handlers and update mismatches

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: No dependencies - can start immediately.
- **Foundational (Phase 2)**: Depends on Setup completion - blocks all user stories.
- **User Story 1 (Phase 3)**: Depends on Foundational completion.
- **User Story 2 (Phase 4)**: Depends on Foundational completion and uses entries created by US1 for end-to-end integration tests.
- **User Story 3 (Phase 5)**: Depends on Foundational completion and uses entries created by US1 for end-to-end integration tests.
- **Polish (Phase 6)**: Depends on desired user stories being complete.

### User Story Dependencies

- **US1 Registrar lancamentos financeiros (P1)**: MVP core and first deliverable.
- **US2 Consultar lancamentos por periodo (P2)**: Can be implemented after foundation, but integration validation benefits from US1 create flow.
- **US3 Ver detalhes de um lancamento (P3)**: Can be implemented after foundation, but integration validation benefits from US1 create flow.

### Within Each User Story

- Tests before implementation.
- Domain validation before service behavior.
- Service behavior before HTTP handlers.
- HTTP handler before route registration.
- Route registration before story-level `go test ./...`.

## Parallel Opportunities

- T004, T005, T006, and T008 can run in parallel during setup.
- T012, T013, T014, and T015 can run in parallel after migration/query files are drafted.
- T024, T025, and T026 can run in parallel for US1 tests.
- T035, T036, and T037 can run in parallel for US2 tests.
- T045, T046, and T047 can run in parallel for US3 tests.
- US2 and US3 can proceed in parallel after US1 establishes a stable create flow or with seeded integration fixtures.
- T054, T055, and T056 can run in parallel during polish.

## Parallel Example: User Story 1

```text
Task: T024 [P] [US1] Add unit tests in tests/unit/financial_entry_validation_test.go
Task: T025 [P] [US1] Add contract tests in tests/contract/create_entry_test.go
Task: T026 [P] [US1] Add integration tests in tests/integration/create_entry_test.go
```

## Parallel Example: User Story 2

```text
Task: T035 [P] [US2] Add unit tests in tests/unit/period_filter_validation_test.go
Task: T036 [P] [US2] Add contract tests in tests/contract/list_entries_test.go
Task: T037 [P] [US2] Add integration tests in tests/integration/list_entries_test.go
```

## Parallel Example: User Story 3

```text
Task: T045 [P] [US3] Add unit tests in tests/unit/get_entry_validation_test.go
Task: T046 [P] [US3] Add contract tests in tests/contract/get_entry_test.go
Task: T047 [P] [US3] Add integration tests in tests/integration/get_entry_test.go
```

## Implementation Strategy

### MVP First (User Story 1 Only)

1. Complete Phase 1: Setup.
2. Complete Phase 2: Foundational.
3. Complete Phase 3: User Story 1.
4. Validate `POST /entries` with contract, unit, and integration tests.
5. Stop and review before adding list/detail behavior.

### Incremental Delivery

1. Deliver US1 for creating expenses.
2. Add US2 for period-based listing.
3. Add US3 for detail retrieval and not-found handling.
4. Run `go test ./...` after each story.

### Suggested MVP Scope

The first demonstrable MVP is US1 only: registering credit card, PIX, and boleto
expenses with persistence and contract-compliant responses.

## Notes

- Every task uses the required checkbox, task ID, optional `[P]`, optional story label, and concrete file path.
- Tests are included because the constitution and plan require automated tests for executable backend behavior.
- Contract tasks trace to `specs/001-personal-finance-api/contracts/openapi.yaml`.
- Data tasks trace to `specs/001-personal-finance-api/data-model.md`.
