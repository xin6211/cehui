# Repository Guidelines

## Project Structure & Module Organization
`cehui` is a Go CLI for network asset mapping and Ollama detection.

- `main.go`: CLI entrypoint; parses flags and calls `internal/app.Run`.
- `internal/app`: orchestration, output handling, and integration coverage.
- `internal/target`: target expansion (`CIDR`) and port parsing logic.
- `internal/probe`: protocol-specific HTTP probing (`HTTP/1.0`, `HTTP/2.0`).
- `internal/fingerprint`: Ollama matching rules from headers/body/payload.
- `internal/scanner`: scanning pipeline that combines probing + fingerprinting.
- `README.md`: product intent and expected output fields.

Keep new code under `internal/<domain>` unless it must be public.

## Build, Test, and Development Commands
- `go run . --cidr 127.0.0.1/32 --ports 11434`: run the CLI locally.
- `go test ./...`: run all unit and integration tests.
- `go test ./internal/app -run TestRunIncludesHTTP10AndHTTP20 -v`: run protocol coverage integration test only.
- `go test -race ./...`: check for data races in concurrent scan flow.
- `go vet ./...`: catch common correctness issues.

## Coding Style & Naming Conventions
- Follow standard Go formatting: run `gofmt` on changed files before commit.
- Package names are short, lowercase nouns (for example `probe`, `target`).
- Exported symbols use `PascalCase`; internal helpers use `camelCase`.
- Prefer explicit config structs (`Config`) over scattered parameters.
- For networked operations, pass `context.Context` as the first argument.

## Testing Guidelines
- Place tests beside code in `*_test.go`; keep integration tests in `internal/app`.
- Use names like `Test<Behavior>` (example: `TestParsePortsInvalid`).
- Prefer deterministic local mocks (`httptest`, local listeners), not external services.
- When touching scan/probe/fingerprint paths, ensure both `HTTP/1.0` and `HTTP/2.0` remain covered.

## Commit & Pull Request Guidelines
This repository currently has no commit history yet, so use this convention from now on:

- Commit format: `<type>(<scope>): <summary>` (for example `feat(scanner): add TLS probe fallback`).
- Keep one logical change per commit; include tests in the same commit when applicable.
- PRs should include: purpose, key changes, commands run (with results), and any output schema impact.
- If output fields change, include a JSONL sample in the PR description.

## Security & Configuration Tips
- Only scan networks/assets you are authorized to test.
- Treat captured `body` and `header` data as sensitive; avoid committing real scan data.
