# Grow Together API

A starter HTTP API built with Go 1.26 and Echo. The project is based on [apigo](https://github.com/jus1d/apigo).

## Run with Docker Compose

```sh
docker compose up --build -d
docker compose logs migrate
curl -fsS http://127.0.0.1:8080/readiness
```

Compose waits for PostgreSQL to become healthy, then runs `golang-migrate up` against the root `migrations/` directory. The API starts only after the migration container exits successfully. The migrator records applied versions, so subsequent starts apply only pending migrations. PostgreSQL data persists in the `postgres-data` volume.

## Run locally without Docker

Start PostgreSQL 14 or newer, create a database, and install the [golang-migrate CLI](https://github.com/golang-migrate/migrate/tree/v4.18.3/cmd/migrate). Set `DATABASE_URL` to point to that database.

```sh
cp .env.example .env
# Edit DATABASE_URL in .env to match your local PostgreSQL instance.
set -a
. ./.env
set +a
migrate -path migrations -database "$DATABASE_URL" up
make run
```

The API listens on `127.0.0.1:8080` by default. Set `CONFIG_PATH` to select a configuration file. The local development configuration is in `config/dev.yaml`.

```sh
curl -fsS http://127.0.0.1:8080/liveness
curl -fsS http://127.0.0.1:8080/readiness
```

Version 1 routes are under `/api/v1`. Prometheus metrics are available at `/metrics`.

## User API

| Method | Path | Success |
| --- | --- | --- |
| POST | `/api/v1/users` | `201 Created` |
| GET | `/api/v1/users/{id}` | `200 OK` |
| PUT | `/api/v1/users/{id}` | `200 OK` |
| DELETE | `/api/v1/users/{id}` | `204 No Content` |

Send both `username` (1–64 characters) and `display_name` (1–100 characters) as `application/json` for POST and PUT. The API trims surrounding whitespace. PostgreSQL assigns the UUID and creation timestamp, and the update query refreshes `updated_at`. An existing username returns `409 Conflict`. A missing user returns `404 Not Found`.

## Database code generation

Run `make generate` after changing a file in `migrations/` or `internal/db/queries/`. sqlc writes the Go query code to `internal/db/internal`. The surrounding `internal/db` package exposes the database API.

## Checks and build

```sh
make ok
go vet ./...
```

`make ok` runs the build, linter, and tests in that order. `make build` embeds
the Git commit and branch in the binary for startup logs.

`make lint` checks for bugs, unchecked errors, and Go formatting issues using the
version of golangci-lint pinned in the Makefile.

To include PostgreSQL integration tests, set `TEST_DATABASE_URL` to a
PostgreSQL connection URL whose role can create schemas in the database. Tests
apply the repository's migrations in isolated schemas and drop them when done.

```sh
TEST_DATABASE_URL='postgres://postgres:postgres@127.0.0.1:5432/oomly_test?sslmode=disable' go test -race -cover ./...
```
