# SurveyOS

SurveyOS is GeoNexa's employee application for managing land surveying work.
The React frontend calls one Go API backed by PostgreSQL 19.

## Local development

Run `nix develop` at the repository root. Install frontend packages with
`(cd web && pnpm install --frozen-lockfile)`. Use Doppler for configuration.

- Set `DATABASE_URL`, `PGPASSWORD` and the Goose variables for the same
  development database. Set `GOOSE_MIGRATION_DIR` to `migrations`.
- Configure a Kinde web application for employees. Require MFA in Kinde.
  Set `KINDE_ISSUER`, `KINDE_CLIENT_ID`, `KINDE_CLIENT_SECRET` and
  `KINDE_CALLBACK_URL`. Register the exact callback in Kinde. For local
  development use `http://localhost:5173/api/v1/callback`.
- Set `CONFIG_KEY` to a persistent random 32-byte secret before saving
  authentication or S3 credentials. Back it up separately from PostgreSQL.

Check `just db-status`. Use `just db-start` if needed. Verify the database
target and back it up before running `just db-migrate`.

For the first SuperUser only, set `BOOTSTRAP_SUBJECT` to the employee's
verified Kinde user ID. Supply `BOOTSTRAP_NAME`, `BOOTSTRAP_INITIALS` and
`BOOTSTRAP_EMAIL`. With an empty employee table run
`(cd api && doppler run -- go run ./cmd/server bootstrap)` once. Remove the
four bootstrap variables afterward.

Start `just api-start` and `just web-start` in separate development shells.
Open `http://localhost:5173`. Vite forwards API requests to port 8080.

## Employee setup

In Company Admin, create offices with IANA time zones. Link employees to
their Kinde IDs, roles and authorized offices. Titles and project assignments
do not grant access. Use Application Admin for roles and provider settings.

Uploads always enforce the 32 MiB file limit and check the file type.
By default the API requires a successful scan using `clamdscan` and a running
ClamAV daemon with current signatures. Set `CLAMAV_ENABLED=false` in Doppler
to skip scanning for the demo. Set it to `true` to require scanning again.
Restart the API with the updated Doppler environment after each change.
The image does not need rebuilding if it already includes `clamdscan`.

For files, provision a private S3-compatible bucket. Block anonymous access
at the provider. In Application Admin, enter its HTTPS endpoint host, region
if needed, bucket and credentials. Verify and activate the connection.
Switching providers affects new uploads. Keep old buckets and their
credentials available for earlier versions. Back up object data separately.

## Generation and tests

After changing SQL or migrations run `just db-generate` and
`(cd api && sqlc vet)`. After editing `api/openapi.yaml`, run
`just api-generate` and `just web-generate`.

Run `just api-test`, `(cd api && golangci-lint run)`, `just web-check`,
`just web-test` and `just web-build`. For the full Go workflow test, supply
`TEST_DATABASE_URL` pointing at a fresh, migrated, disposable PostgreSQL
database whose name starts with `surveyos_test_`. The test inserts synthetic
records. Use a separate empty database for each run.

Run `just web-e2e` against both running development servers. The employee
test requires a separate synthetic database and a temporary SuperUser
session token in `TEST_SESSION`. The health test needs no session.
These tests do not sign in to an external Kinde tenant.
