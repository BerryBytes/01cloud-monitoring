<!--
Sync Impact Report
- Version: 0.0.0 (template) → 1.0.0 (initial ratification, DRAFT pending maintainer review)
- Principles added: I–VI (all new)
- Sections added: Technology & Security Constraints, Development Workflow & Quality Gates, Governance
- Templates: .specify/templates/plan-template.md "Constitution Check" gates should reference principles I–VI — ✅ compatible, no edits required
- Deferred TODOs: RATIFICATION_DATE to be confirmed by maintainers on merge
-->

# 01Cloud Monitoring Constitution

## Core Principles

### I. Tenant & Environment Isolation (NON-NEGOTIABLE)

Every API that reads or mutates cluster state (pods, labels, restarts, alerts, terminal tokens,
insights) MUST resolve the target namespace from the authenticated environment record and MUST
NOT accept a raw namespace, cluster or PromQL fragment from the caller. User-supplied values that
end up in PromQL, label selectors or SQL MUST be validated or parameterised. A request for one
environment MUST never be able to observe or affect another.

### II. Test-Backed Changes

Every behaviour change MUST ship with tests in the same PR. Controllers are covered with
Ginkgo/Gomega suites; database access is tested with `go-sqlmock` using exact, meaningful SQL
expectations (no blanket `.*` matchers); external systems (Kubernetes, Prometheus, Alertmanager,
Firestore) are accessed through interfaces so they can be mocked (`mockgen`). Bug fixes start
with a failing test that reproduces the bug. `go test ./...` MUST pass before merge.

### III. Clear Layering

Code follows the existing layout: `internal/app/controllers` (HTTP/Gin handlers, request
validation, response shaping), `internal/app/adapter` (database and repositories),
`internal/app/application/utils` (Kubernetes, Prometheus and helper clients),
`internal/app/models` (data types). Handlers MUST NOT talk to the database or cluster clients
directly when an adapter/util exists. New external integrations get their own package behind an
interface.

### IV. Observability of the Observer

This service monitors others, so it MUST itself be observable: structured logs via `logrus` with
environment/request context, errors from downstream systems (Kubernetes, Prometheus, PostgreSQL)
logged and surfaced as proper HTTP status codes rather than swallowed, and Prometheus metrics for
new long-running or high-traffic paths. Every outbound call MUST use a `context.Context` with a
timeout.

### V. Secure & Current Dependencies

The module targets the latest stable Go release (`go`/`toolchain` directives in `go.mod`, the
Dockerfile builder image kept in step). `govulncheck ./...` MUST report no vulnerabilities before
a release; findings with no upstream fix are documented in the PR. Secrets come only from the
environment (`.env` locally, never committed); `gitleaks`/`trivy` pre-commit hooks MUST pass.
Container images are pinned to explicit tags.

### VI. Simplicity & Backwards-Compatible APIs

Prefer the smallest change that satisfies the spec (YAGNI). Existing HTTP routes and response
shapes consumed by the 01Cloud platform UI MUST NOT change incompatibly without a versioned route
or a documented migration. New dependencies require a stated reason in the plan.

## Technology & Security Constraints

- Language/runtime: Go (latest stable, currently 1.27), Gin HTTP API, GORM + PostgreSQL (pgx v5),
  `k8s.io/client-go` with all `k8s.io/*` modules on the same minor version, Prometheus
  `client_golang`.
- Deployment: Kubernetes; image built from the multi-stage `Dockerfile`; configuration via
  environment variables documented in `.env.sample`.
- `go.mod`/`go.sum` MUST be tidy (`go mod tidy` produces no diff) since the image build runs it.
- Least privilege: Kubernetes RBAC and DB credentials scoped to what the feature needs.

## Development Workflow & Quality Gates

- Features follow Spec Kit: `/speckit-specify` → (`/speckit-clarify`) → `/speckit-plan` →
  `/speckit-tasks` → (`/speckit-analyze`) → `/speckit-implement` → `/speckit-converge`. Specs live
  in `specs/NNN-feature-name/`.
- The plan's Constitution Check MUST pass (or list justified violations under Complexity
  Tracking) before tasks are generated.
- Merge gates: `go build ./...`, `go vet ./...`, `go test ./...`, `make lint` (golangci-lint),
  `govulncheck ./...`, pre-commit hooks, and Conventional Commits (`commitlint.config.cjs`).
- At least one maintainer review per PR, per `CONTRIBUTING.md`.

## Governance

This constitution supersedes ad-hoc practices for this repository. Amendments are made by PR that
updates this file, bumps the version (MAJOR: principle removed/redefined; MINOR: principle or
section added; PATCH: wording), and updates dependent templates in `.specify/templates/`. Reviewers
verify compliance with these principles on every PR; deviations must be justified in the plan.

**Version**: 1.0.0 | **Ratified**: TODO(RATIFICATION_DATE): set on merge | **Last Amended**: 2026-12-04
