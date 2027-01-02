# SurveyOS

SurveyOS is GeoNexa's employee application for managing land surveying work.
The React frontend calls one Go API backed by PostgreSQL 19.

## Vultr demo

The demo runs at `https://surveyos.techsolvd.com`. Traefik serves HTTPS and
routes requests to one SurveyOS container in the active slot. Go serves the
compiled React frontend and API. Blue and green share the PostgreSQL 19
volume and optional shared ClamAV service. Switching slots leaves data in place.

### Prepare the host once

- Point `surveyos.techsolvd.com` at the Vultr Linux x86-64 host. Allow public
  TCP ports 80 and 443 and restrict SSH to administrators. Keep 5432 private.
- Install Docker Engine with Compose v2.24+ or v5, Bash, curl, flock, Just,
  Doppler CLI and Git with SHA-256 support. Use a clean checkout of `main`.
  Run `sudo install -d -o "$(id -u)" -g "$(id -g)" /var/lib/surveyos /var/lib/surveyos/routes`
  as the deployment user. This directory persists across releases.
- Sign in to `ghcr.io` with read access to the private SurveyOS package. Give
  the deployment user a Doppler service token scoped to `surveyos/stg`.
  Keep credentials outside Git. Run all commands from the repository root.
- In Doppler set `ACME_EMAIL` for Let's Encrypt, `PGPASSWORD`, a persistent
  32-byte `CONFIG_KEY`, `KINDE_ISSUER`, `KINDE_CLIENT_ID`, `KINDE_CLIENT_SECRET`
  and `KINDE_CALLBACK_URL`. Compose targets the internal `db` service for
  both Goose and the API. Keep the existing local database URLs unchanged.
- In Kinde use a back-end web application and enforce MFA there.

| Kinde setting | Value |
| --- | --- |
| Application login URI | `https://surveyos.techsolvd.com/api/v1/login` |
| Allowed callback URL and Doppler `KINDE_CALLBACK_URL` | `https://surveyos.techsolvd.com/api/v1/callback` |
| Allowed logout redirect URL | `https://surveyos.techsolvd.com/` |

### Publish and launch

Pull requests to `main` test the application image and the blue/green switch. After
merging, run **Actions → SurveyOS image → Run workflow** on `main`. The
workflow publishes one tested image to `ghcr.io/techsolvd/surveyos` tagged with the
full commit SHA. Traffic changes only on the host.

On the first deployment, use an empty database. Set the four temporary
`BOOTSTRAP_*` values described below. Verify the checked-out commit matches
the successful publish run.

```sh
git pull --ff-only origin main
git rev-parse HEAD
just deploy infra
just deploy pull
just deploy migrate
just deploy bootstrap
```

Remove the four bootstrap values from Doppler. Then run

```sh
just deploy stage blue
just deploy switch blue
just deploy status
```

Check sign-in, work board access and sign-out in a browser. Test uploads if
storage is configured. For logs use `docker logs surveyos-blue` or
`docker logs surveyos-green` for the active slot.

### Updates and rollback

After publishing the next commit, update the host checkout as above. With
blue active, use `just deploy pull`. Back up PostgreSQL before running
`just deploy migrate` and confirm migrations support both releases. Then run
`just deploy stage green`. Check its status before `just deploy switch green`.
Reverse the colors for the following release.

The switch checks the candidate container and the database, replaces the Traefik
route atomically and verifies HTTPS for the page and API. If verification
fails it restores the previous route. To roll back manually while the prior
slot is still running, use `just deploy switch blue`. This does not undo
migrations. Keep the previous slot intact until the new release is accepted.
Never remove the PostgreSQL volume.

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
On Vultr, run `just deploy infra` to start the scanner when enabling it.
Stage and switch the inactive slot to load updated Doppler settings.
The API image includes `clamdscan`, so no rebuild is needed.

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
