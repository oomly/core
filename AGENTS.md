# AGENTS.md

- This repository follows the [Google Go Style Guide](https://google.github.io/styleguide/go/).
- Write simple, idiomatic Go. Prefer the standard library when it meets the project's needs.
- The API entry point is in `cmd/api`. Configuration lives in `internal/config`, HTTP transport in `internal/transport/http`, and version 1 routes in `internal/transport/http/v1`. Reuse shared components from `pkg/`.
- Keep handwritten database access in `internal/db` and sqlc output in `internal/db/internal`. Keep migrations in `migrations/`. Run `make generate` after changing migrations or queries.
- Handle errors explicitly and add context where it helps diagnose failures.
- Format changed Go files with `gofmt`. After making changes, run `make ok` to build, lint, and test the implementation. Also run `go vet ./...` before finishing.

## Git commits

- Create commits only when the user explicitly asks;
- Every commit message must follow the Conventional Commits format and fit on a single line;
- Do not add co-author attribution or trailers.
