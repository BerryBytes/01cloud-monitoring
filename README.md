# 01Cloud Monitoring

[![Go Version](https://img.shields.io/badge/Go-1.27-0f766e?style=for-the-badge&logo=go)](#tech-stack)
[![License](https://img.shields.io/badge/License-Apache%202.0-1d4ed8?style=for-the-badge)](/home/berrybytes/Desktop/berrybytes/01cloud-monitoring/LICENSE)
[![API](https://img.shields.io/badge/API-Gin-111827?style=for-the-badge)](#api-surface)
[![Kubernetes](https://img.shields.io/badge/Platform-Kubernetes-2563eb?style=for-the-badge&logo=kubernetes)](#overview)

`01cloud-monitoring` is a Go service for monitoring, pod operations, alert management, and terminal access across 01Cloud-managed Kubernetes environments.

## Overview

| What it does | Why it matters |
| --- | --- |
| Collects environment insights | Gives platform users a single monitoring entrypoint |
| Lists pods and containers | Helps operators inspect workloads quickly |
| Manages alert templates and rules | Simplifies alert rollout and maintenance |
| Generates terminal access tokens | Supports secure shell-style access workflows |
| Resolves tenant metadata from PostgreSQL | Keeps monitoring actions environment-aware |

## Project Status

> This repository is public and contribution-friendly, but full local builds still depend on the private module `github.com/berrybytes/01cloud-store`.
> External contributors may need a local `replace` directive or access to the private dependency until that module is made public or abstracted away.

## Table of Contents

- [Overview](#overview)
- [Architecture](#architecture)
- [Feature Highlights](#feature-highlights)
- [Tech Stack](#tech-stack)
- [Project Layout](#project-layout)
- [Quick Start](#quick-start)
- [Configuration](#configuration)
- [Development Workflow](#development-workflow)
- [API Surface](#api-surface)
- [Contributing](#contributing)
- [Security](#security)
- [License](#license)

## Architecture

```mermaid
flowchart LR
    Client[Client or Platform UI] --> API[01Cloud Monitoring API]
    API --> Auth[Middleware and Auth]
    API --> Controllers[Controllers]
    Controllers --> PG[(PostgreSQL)]
    Controllers --> K8s[Kubernetes API]
    Controllers --> Prom[Prometheus]
    Controllers --> Alerts[Alertmanager]
    Controllers --> Store[01cloud-store]
```

## Feature Highlights

### Monitoring and Visibility

- Environment-aware monitoring endpoints
- Pod and container inspection APIs
- Event, VPA, and alert-status accessors

### Operations

- Restart workload endpoints
- Terminal token generation
- Pod label read and update flows

### Alerting

- Alert template listing and install flows
- Alert creation and deletion
- Alert history and dashboard views

## Tech Stack

| Layer | Tools |
| --- | --- |
| Language | Go 1.27 |
| HTTP API | Gin |
| Database | PostgreSQL with GORM |
| Cluster Integration | Kubernetes `client-go` |
| Metrics | Prometheus client libraries |
| Local Tooling | Make, Docker, GolangCI-Lint |

## Project Layout

```text
.
├── main.go
├── internal/app/controllers        # HTTP handlers and routing
├── internal/app/adapter            # Database and external adapters
├── internal/app/models             # Domain models and interfaces
├── internal/app/application/utils  # Middleware and helper utilities
├── CHANGELOG                       # Release notes
└── .github                         # Repo automation and templates
```

## Quick Start

### Prerequisites

- Go `1.27` or newer (the `toolchain` line in `go.mod` auto-downloads it)
- PostgreSQL
- Kubernetes cluster credentials for the environments you want to inspect
- Docker, if you want to use containerized lint/test targets
- Access to `github.com/berrybytes/01cloud-store`, or a local replacement during development

### 1. Create local environment

```bash
cp .env.sample .env
```

### 2. Fill in configuration

Edit `.env` with database credentials, namespace settings, and any optional service URLs you need.

### 3. Download dependencies

```bash
go mod download
```

### 4. Start the service

```bash
go run main.go
```

The API listens on `PORT`, which defaults to `8081`.

<details>
<summary>Prefer Make targets?</summary>

```bash
make deps
make run-dev
```

</details>

## Configuration

The application reads configuration from `.env`.

| Variable | Required | Description |
| --- | --- | --- |
| `PORT` | No | HTTP server port. Defaults to `8081`. |
| `DB_HOST` | Yes | PostgreSQL host. |
| `DB_PORT` | Yes | PostgreSQL port. |
| `DB_DRIVER` | Yes | Database driver, usually `postgres`. |
| `DB_USER` | Yes | PostgreSQL username. |
| `DB_PASSWORD` | Yes | PostgreSQL password. |
| `DB_NAME` | Yes | PostgreSQL database name. |
| `GCLOUD_NAMESPACE` | Yes | Namespace prefix used to derive workload namespaces. |
| `API_SERVER_URL` | Optional | Backend API base URL used for activity logging. |
| `API_SECRET` | Optional | Shared secret used by internal service authentication flows. |
| `TERMINAL_URL` | Optional | Base URL used to generate terminal access links. |
| `ALERT_MANAGER_URL` | Optional | Alertmanager endpoint. |
| `ALERT_MANAGER_USER` | Optional | Alertmanager username. |
| `ALERT_MANAGER_PASSWORD` | Optional | Alertmanager password. |

## Development Workflow

### Common commands

| Command | Purpose |
| --- | --- |
| `make test-dev` | Run local tests with coverage output |
| `make lint-dev` | Run GolangCI-Lint locally |
| `make run-dev` | Start the API locally |
| `make format` | Format all Go files |
| `make fmtcheck` | Check formatting differences |
| `make deps` | Download Go dependencies |

### Container-based commands

The Docker-based `make test` and `make lint` targets assume SSH-backed access to the private dependency during build.

### Spec-driven development (Spec Kit)

New features follow [GitHub Spec Kit](https://github.com/github/spec-kit). Project principles live in `.specify/memory/constitution.md`; specs are written to `specs/NNN-feature-name/`. In Claude Code run, in order:

`/speckit-specify` → `/speckit-clarify` (optional) → `/speckit-plan` → `/speckit-tasks` → `/speckit-implement` → `/speckit-converge`

Install the CLI with `uv tool install specify-cli` (only needed to upgrade or add integrations: `specify integration install <agent>`).

## API Surface

Representative routes include:

| Method | Route | Purpose |
| --- | --- | --- |
| `POST` | `/monitoring/token` | Issue monitoring auth token |
| `POST` | `/monitoring/insights/:id` | Retrieve environment insights |
| `GET` | `/monitoring/podlist/:id` | List pods for an environment |
| `GET` | `/monitoring/containerlist/:id` | List containers for a workload |
| `POST` | `/monitoring/alerts/:id` | Create an alert rule |
| `GET` | `/monitoring/templates/:id` | List alert templates |

Routing and middleware live in [`internal/app/controllers`](/home/berrybytes/Desktop/berrybytes/01cloud-monitoring/internal/app/controllers) and [`internal/app/application/utils/middleware`](/home/berrybytes/Desktop/berrybytes/01cloud-monitoring/internal/app/application/utils/middleware).

## Contributing

Start with [CONTRIBUTING.md](/home/berrybytes/Desktop/berrybytes/01cloud-monitoring/CONTRIBUTING.md) for development setup, pull request expectations, and code style guidance.

## Security

Please report vulnerabilities privately using the process in [SECURITY.md](/home/berrybytes/Desktop/berrybytes/01cloud-monitoring/SECURITY.md).

## License

This project is licensed under the Apache License 2.0. See [LICENSE](/home/berrybytes/Desktop/berrybytes/01cloud-monitoring/LICENSE).
