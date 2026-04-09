# Contributing

Thanks for contributing to `01cloud-monitoring`.

## Before You Start

- Search existing issues and pull requests before opening a new one.
- For larger changes, open an issue first so we can align on scope.
- Keep pull requests focused and easy to review.

## Development Setup

1. Install Go 1.22 or newer.
2. Copy `.env.sample` to `.env`.
3. Configure PostgreSQL and any required service credentials.
4. Make sure you can access the private dependency `github.com/berrybytes/01cloud-store`, or use a local replacement while developing.

## Common Commands

```bash
go test ./...
make test-dev
make lint-dev
make format
```

## Pull Request Guidelines

- Add or update tests when behavior changes.
- Update documentation for new configuration, endpoints, or workflows.
- Keep commit messages clear and descriptive.
- If your change affects users, add an entry to the appropriate changelog file when needed.

## Code Style

- Run `gofmt` before submitting changes.
- Prefer small, composable functions and explicit error handling.
- Follow existing package layout and naming patterns.

## Community Expectations

By participating in this project, you agree to follow the [Code of Conduct](/home/berrybytes/Desktop/berrybytes/01cloud-monitoring/CODE_OF_CONDUCT.md).
