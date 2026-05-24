# Research: Personal Finance API MVP

## Decision: Go backend with standard library boundaries

**Rationale**: Go is the requested stack and fits a small REST API with strong
compile-time checks, simple deployment, fast tests, and direct support for HTTP
services.

**Alternatives considered**: Other backend languages were not evaluated because
the stack was explicitly defined by the user.

## Decision: Chi for HTTP routing

**Rationale**: Chi provides lightweight routing and middleware composition while
keeping handlers close to the standard `net/http` model. This is appropriate for
three MVP endpoints and avoids framework-level complexity.

**Alternatives considered**: The standard `http.ServeMux` would be sufficient
for simple routes but gives less structure for middleware and path parameters.
Larger frameworks were rejected as unnecessary for the MVP.

## Decision: SQLC for typed SQLite queries

**Rationale**: SQLC keeps SQL explicit while generating typed Go accessors. This
matches the project need for simple persistence, predictable queries, and clear
test coverage without introducing an ORM abstraction.

**Alternatives considered**: Hand-written `database/sql` calls were rejected due
to repetitive scanning and weaker query/type feedback. ORM-style persistence was
rejected as unnecessary for the current domain size.

## Decision: SQLite as the MVP database

**Rationale**: SQLite is sufficient for a single personal finance context and
keeps local development simple. The MVP does not need multi-node coordination or
server-managed database operations.

**Alternatives considered**: PostgreSQL offers stronger multi-user and
deployment scalability but adds operational complexity not required by the MVP.
In-memory persistence was rejected because financial entries must survive
process restarts.

## Decision: Store money as integer minor units

**Rationale**: Monetary values must avoid floating-point precision loss. The API
accepts decimal amounts for user ergonomics, validates them at boundaries, and
stores normalized integer cents.

**Alternatives considered**: Floating-point storage was rejected due to precision
risk. Storing decimal strings was rejected because it complicates sorting and
future calculations.

## Decision: Inclusive date period filtering

**Rationale**: The specification states dates on the start and end boundaries
are included. The persistence model indexes `occurred_on` and queries entries
with `occurred_on >= startDate AND occurred_on <= endDate`.

**Alternatives considered**: Half-open intervals were rejected because they
conflict with the current product requirement.

## Decision: Stable JSON error envelope

**Rationale**: Contract and validation tests need predictable error responses.
All API errors use a code and message; internal details remain out of responses
and can be logged separately without sensitive payloads.

**Alternatives considered**: Free-form error text was rejected because it makes
client behavior and tests fragile.
