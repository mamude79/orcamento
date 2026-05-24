---

description: "Task list template for backend REST API feature implementation"
---

# Tasks: [FEATURE NAME]

**Input**: Design documents from `/specs/[###-feature-name]/`

**Prerequisites**: plan.md (required), spec.md (required for user stories), research.md, data-model.md, contracts/

**Tests**: Tests are REQUIRED for executable backend behavior. Include unit tests
for business rules, contract tests for API endpoints, and integration tests for
relevant persistence or request flows. Omit tests only for documentation-only
changes and state that explicitly.

**Organization**: Tasks are grouped by user story to enable independent implementation and testing of each story.

## Format: `[ID] [P?] [Story] Description`

- **[P]**: Can run in parallel (different files, no dependencies)
- **[Story]**: Which user story this task belongs to (e.g., US1, US2, US3)
- Include exact file paths in descriptions

## Path Conventions

- **Backend API**: `src/` and `tests/` at repository root
- **API layer**: `src/api/`
- **Domain logic**: `src/domain/` and `src/services/`
- **Persistence**: `src/persistence/`
- **Configuration/observability**: `src/config/`, `src/observability/`
- **Tests**: `tests/contract/`, `tests/integration/`, `tests/unit/`

<!--
  ============================================================================
  IMPORTANT: The tasks below are SAMPLE TASKS for illustration purposes only.

  The /speckit-tasks command MUST replace these with actual tasks based on:
  - User stories from spec.md (with their priorities P1, P2, P3...)
  - Feature requirements from plan.md
  - Entities from data-model.md
  - REST endpoints from contracts/
  - Constitution requirements for tests, validation, logging, and MVP scope

  Tasks MUST be organized by user story so each story can be:
  - Implemented independently
  - Tested independently
  - Delivered as an MVP increment

  DO NOT keep these sample tasks in the generated tasks.md file.
  ============================================================================
-->

## Phase 1: Setup (Shared Infrastructure)

**Purpose**: Project initialization and basic backend structure

- [ ] T001 Create project structure per implementation plan
- [ ] T002 Initialize [language] project with [REST framework] dependencies
- [ ] T003 [P] Configure linting and formatting tools
- [ ] T004 [P] Configure test runner and coverage/reporting command
- [ ] T005 [P] Configure environment-based application settings

---

## Phase 2: Foundational (Blocking Prerequisites)

**Purpose**: Core infrastructure that MUST be complete before ANY user story can be implemented

**CRITICAL**: No user story work can begin until this phase is complete

- [ ] T006 Setup database schema and migrations framework
- [ ] T007 [P] Implement authentication/authorization framework if required by spec
- [ ] T008 [P] Setup API routing, validation, and middleware structure
- [ ] T009 Create base financial-entry/payment-method models that all stories depend on
- [ ] T010 Configure error handling with stable API error response format
- [ ] T011 Configure structured logging for requests, validation failures, and mutations
- [ ] T012 Define monetary precision and date/time handling utilities

**Checkpoint**: Foundation ready - user story implementation can now begin in parallel

---

## Phase 3: User Story 1 - [Title] (Priority: P1) MVP

**Goal**: [Brief description of what this story delivers]

**Independent Test**: [How to verify this story works on its own]

### Tests for User Story 1 (REQUIRED for executable backend behavior)

> **NOTE: Write these tests FIRST, ensure they FAIL before implementation**

- [ ] T013 [P] [US1] Contract test for [endpoint] in tests/contract/test_[name].[ext]
- [ ] T014 [P] [US1] Unit test for [business rule] in tests/unit/test_[name].[ext]
- [ ] T015 [P] [US1] Integration test for [user journey] in tests/integration/test_[name].[ext]

### Implementation for User Story 1

- [ ] T016 [P] [US1] Create [Entity1] model in src/domain/[entity1].[ext]
- [ ] T017 [P] [US1] Create [Entity2] model in src/domain/[entity2].[ext]
- [ ] T018 [US1] Implement [Service] in src/services/[service].[ext] (depends on T016, T017)
- [ ] T019 [US1] Implement [endpoint/feature] in src/api/[location]/[file].[ext]
- [ ] T020 [US1] Add API input validation and stable error handling
- [ ] T021 [US1] Add structured logging for user story 1 operations
- [ ] T022 [US1] Document or update REST contract in specs/[###-feature]/contracts/

**Checkpoint**: At this point, User Story 1 should be fully functional and testable independently

---

## Phase 4: User Story 2 - [Title] (Priority: P2)

**Goal**: [Brief description of what this story delivers]

**Independent Test**: [How to verify this story works on its own]

### Tests for User Story 2 (REQUIRED for executable backend behavior)

- [ ] T023 [P] [US2] Contract test for [endpoint] in tests/contract/test_[name].[ext]
- [ ] T024 [P] [US2] Unit test for [business rule] in tests/unit/test_[name].[ext]
- [ ] T025 [P] [US2] Integration test for [user journey] in tests/integration/test_[name].[ext]

### Implementation for User Story 2

- [ ] T026 [P] [US2] Create [Entity] model in src/domain/[entity].[ext]
- [ ] T027 [US2] Implement [Service] in src/services/[service].[ext]
- [ ] T028 [US2] Implement [endpoint/feature] in src/api/[location]/[file].[ext]
- [ ] T029 [US2] Add API input validation and stable error handling
- [ ] T030 [US2] Add structured logging for user story 2 operations
- [ ] T031 [US2] Integrate with User Story 1 components (if needed)

**Checkpoint**: At this point, User Stories 1 AND 2 should both work independently

---

## Phase 5: User Story 3 - [Title] (Priority: P3)

**Goal**: [Brief description of what this story delivers]

**Independent Test**: [How to verify this story works on its own]

### Tests for User Story 3 (REQUIRED for executable backend behavior)

- [ ] T032 [P] [US3] Contract test for [endpoint] in tests/contract/test_[name].[ext]
- [ ] T033 [P] [US3] Unit test for [business rule] in tests/unit/test_[name].[ext]
- [ ] T034 [P] [US3] Integration test for [user journey] in tests/integration/test_[name].[ext]

### Implementation for User Story 3

- [ ] T035 [P] [US3] Create [Entity] model in src/domain/[entity].[ext]
- [ ] T036 [US3] Implement [Service] in src/services/[service].[ext]
- [ ] T037 [US3] Implement [endpoint/feature] in src/api/[location]/[file].[ext]
- [ ] T038 [US3] Add API input validation and stable error handling
- [ ] T039 [US3] Add structured logging for user story 3 operations

**Checkpoint**: All user stories should now be independently functional

---

[Add more user story phases as needed, following the same pattern]

---

## Phase N: Polish & Cross-Cutting Concerns

**Purpose**: Improvements that affect multiple user stories

- [ ] TXXX [P] Documentation updates in docs/
- [ ] TXXX [P] Additional unit tests in tests/unit/
- [ ] TXXX [P] API contract documentation updates in specs/[###-feature]/contracts/
- [ ] TXXX Security hardening
- [ ] TXXX Performance optimization across relevant endpoints
- [ ] TXXX Run quickstart.md validation
- [ ] TXXX Run full automated test suite

---

## Dependencies & Execution Order

### Phase Dependencies

- **Setup (Phase 1)**: No dependencies - can start immediately
- **Foundational (Phase 2)**: Depends on Setup completion - BLOCKS all user stories
- **User Stories (Phase 3+)**: All depend on Foundational phase completion
- **Polish (Final Phase)**: Depends on all desired user stories being complete

### User Story Dependencies

- **User Story 1 (P1)**: Can start after Foundational (Phase 2)
- **User Story 2 (P2)**: Can start after Foundational (Phase 2)
- **User Story 3 (P3)**: Can start after Foundational (Phase 2)

### Within Each User Story

- Tests MUST be written and FAIL before implementation
- Contract tests before endpoint implementation
- Domain models before services
- Services before endpoints
- Validation and error format before story completion
- Logging before story completion
- Story complete before moving to next priority

### Parallel Opportunities

- All Setup tasks marked [P] can run in parallel
- All Foundational tasks marked [P] can run in parallel within Phase 2
- Once Foundational phase completes, all user stories can start in parallel if staffed
- All tests for a user story marked [P] can run in parallel
- Models within a story marked [P] can run in parallel
- Different user stories can be worked on in parallel by different team members

---

## Implementation Strategy

### MVP First (User Story 1 Only)

1. Complete Phase 1: Setup
2. Complete Phase 2: Foundational
3. Write failing tests for User Story 1
4. Complete Phase 3: User Story 1
5. STOP and VALIDATE: run contract, unit, and integration tests for User Story 1
6. Deploy/demo if ready

### Incremental Delivery

1. Complete Setup + Foundational
2. Add User Story 1, test independently, deploy/demo
3. Add User Story 2, test independently, deploy/demo
4. Add User Story 3, test independently, deploy/demo
5. Each story adds value without breaking previous stories

---

## Notes

- [P] tasks = different files, no dependencies
- [Story] label maps task to specific user story for traceability
- Each user story should be independently completable and testable
- Verify tests fail before implementing
- Commit after each task or logical group
- Stop at any checkpoint to validate story independently
- Avoid vague tasks, same-file conflicts, and cross-story dependencies that break independence
