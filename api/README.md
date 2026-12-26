# SurveyOS API

Run `nix develop` from the repository root. Run the Go and database commands below from `api/`.

- `cmd/server` loads settings, opens the PostgreSQL pool and starts the server.
- `internal/config` reads environment variables.
- `internal/handler` contains the Chi routes, feature handlers and their tests.
- `queries` contains named SQL statements. Edit these files and regenerate `internal/repository` with sqlc.
- `migrations` contains the Goose schema history. Add a migration for schema changes.

## Build and run

Build the frontend once with `cd web && pnpm install --frozen-lockfile && pnpm build` from the repository root. The Go server serves `../web/dist` relative to its working directory.

Set `DATABASE_URL`, `ORIGIN` (the HTTPS origin without a trailing slash) and a persistent, secret 32-byte `CONFIG_KEY`. Keep this key with your protected backup credentials. The server needs the same key to read stored credentials after restart.

```sh
goose -dir migrations postgres "$DATABASE_URL" up
go build -o surveyos ./cmd/server
./surveyos
```

For initial setup, supply `ISSUER`, `CLIENT_ID`, `CLIENT_SECRET` and the first administrator's OIDC subject in `ADMIN_SUB`. Run `./surveyos bootstrap` once against an empty employee database. Remove the bootstrap variables afterward. Register `/callback` under the configured origin and require MFA. The server listens on 127.0.0.1:8080 behind HTTPS.

## Generate and test

```sh
sqlc generate
sqlc vet
oapi-codegen -generate types -package handler -o internal/handler/contract.gen.go openapi.yaml
golangci-lint run
go test ./...
```

Set `TEST_DATABASE_URL` to a disposable PostgreSQL 19 database. Tests insert synthetic records and sessions. Never use a live database.

```sh
goose -dir migrations postgres "$TEST_DATABASE_URL" up
BROWSER_TEST=1 go test -count=1 ./...
```

The browser tests launch the Go router over local HTTPS and use the built frontend. Seeded sessions exercise application authorization independently of the external identity provider.
