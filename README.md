# Oomly API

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

See [the OpenAPI specification](api/openapi.yaml) for schemas and error responses.

| Method | Path | Success |
| --- | --- | --- |
| POST | `/api/v1/users` | `201 Created` |
| GET | `/api/v1/users/{id}` | `200 OK` |
| PUT | `/api/v1/users/{id}` | `200 OK` |
| DELETE | `/api/v1/users/{id}` | `204 No Content` |

Send both `username` (1–64 characters) and `display_name` (1–100 characters) as `application/json` for POST and PUT. The API trims surrounding whitespace. PostgreSQL assigns the UUID and creation timestamp, and the update query refreshes `updated_at`. An existing username returns `409 Conflict`. A missing user returns `404 Not Found`.

## Calendars

Book a meeting with one other user using `POST /api/v1/meetings`.
Replace the example IDs with two existing user IDs.

```json
{
  "organizer_id": "45353598-d339-49f3-a832-372260ad546f",
  "participant_ids": ["4214c33e-f175-4187-8cb7-de39e1a61cda"],
  "starts_at": "2030-01-01T10:00:00Z",
  "ends_at": "2030-01-01T11:00:00Z"
}
```

The API returns the meeting (201) or a conflict (409) if either user is busy.
Adjacent meetings are allowed. Deleting the organizer cancels the meeting.
Deleting the invitee removes only their participation and leaves the organizer booked.
The API currently trusts the supplied organizer ID and does not restrict calendar access.

`GET /api/v1/users/{id}/calendar?from=2030-01-01T00:00:00Z&to=2030-01-02T00:00:00Z`
returns meetings overlapping the requested half-open interval, ordered by start time.
Use RFC3339 timestamps for both bounds. An empty calendar returns an empty array in `data`.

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

Unit tests live alongside their packages. Run them with `make test` to enable
the race detector and measure statement coverage. The Makefile generates mocks
before testing and linting.
To generate only the mocks, run `make generate-mocks`. Each mockgen directive
lives in the package that owns the interface and generates files in its ignored
`mocks/` directory.

### Integration tests

Integration tests live in `tests` and use the `integration` build
tag. The `users` suite covers CRUD, persistence, duplicate usernames (including
concurrent writes), JSON and name validation, and Unicode limits. The `http`
suite covers the HTTP protocol, response envelopes, health endpoints, and
database failure responses. Both use the shared setup in
`tests/internal/testenv`.

Use a dedicated PostgreSQL 14+ test database. Set `TEST_DATABASE_URL` to a
`postgres://` or `postgresql://` URL for a role allowed to create schemas:

```sh
export TEST_DATABASE_URL='postgres://postgres:postgres@127.0.0.1:5432/oomly_test?sslmode=disable'
make test-integration
```

Each database test creates a unique schema, applies the current `*.up.sql`
migrations, and drops only that schema during cleanup. No manual migrations are
needed. Tests never fall back to `DATABASE_URL`. Avoid using a production database;
an interrupted test process can leave its test schema behind.

`make test` and plain `go test ./...` run unit tests by default.
`make test-integration` enables the build tag, runs with the race detector,
measures application coverage, and requires `TEST_DATABASE_URL`.
To run the HTTP-only protocol test without PostgreSQL, use
`go test -tags=integration ./tests/http -run '^TestHTTPProtocol$'`.

## GitLab CI

Pushes to `master`, merge requests, and Git tag pushes run the `checks` and
`test` stages in parallel. The `checks` stage runs lint, builds the Go binary,
and verifies that `make generate` leaves no diff. The `test` stage runs
`unit-tests` and `integration-tests` with the race detector. Integration tests
use PostgreSQL 17.

Merge requests that change `api/openapi.yaml` run `oasdiff` against the merge
request diff base. The **OpenAPI compatibility report** is available from the
merge request. A confirmed breaking change is shown as a job warning. The
pipeline continues and the warning does not block the merge.

After the checks and tests pass, `build-image` runs automatically for
`master` and Git tags. For merge requests, run it manually. Every build
publishes the image under the full commit SHA. A tag pipeline also publishes the
same image under the Git tag name, such as `v1.2.3`. Use a Git tag that is valid
as a container image tag.

Enable the project's GitLab Container Registry and use a runner that can run
rootless BuildKit. GitLab supplies the registry credentials to the job.
