default:
  @just --list

# PostgreSQL
# Start the database
db-start:
  cd api && doppler run -- docker compose up -d

# Stop the database
db-stop:
  cd api && doppler run -- docker compose down

# Database status
db-status:
  cd api && doppler run -- docker compose ps

# Database logs
db-logs:
  cd api && doppler run -- docker compose logs -f db

# Database shell
db-shell:
  cd api && doppler run -- psql -h 127.0.0.1 -U surveyos -d surveyos

# Goose
# Create new migration
db-new name:
  cd api && doppler run -- goose -s create {{quote(name)}} sql

# Migrate up
db-migrate:
  cd api && doppler run -- goose up

# Migrate down
db-rollback:
  cd api && doppler run -- goose down

# Migration status
db-migrations:
  cd api && doppler run -- goose status

# Goose version
db-version:
  cd api && doppler run -- goose version

# sqlc
# Generate go code from sqlc
db-generate:
  cd api && sqlc generate

# OpenAPI
# Gnerate types for OpenAPI
api-generate:
  cd api && oapi-codegen -config oapi-codegen.yaml openapi.yaml

# Start the API
api-start:
  cd api && doppler run -- go run ./cmd/server

# Test the API with development configuration
api-test:
  cd api && doppler run -- go test ./... -count=1

# Generate TypeScript API bindings
web-generate:
  cd web && vp run api:generate

# Start the frontend
web-start:
  cd web && vp dev

# Check the frontend
web-check:
  cd web && vp check

# Test the frontend
web-test:
  cd web && vp test

# Build the frontend
web-build:
  cd web && vp build

# Browser integration tests
web-e2e:
  cd web && vp run test:e2e

# Vultr staging. Run on the host with the surveyos/stg Doppler service token.
deploy action slot="":
  doppler run --project surveyos --config stg -- bash deploy/rollout.sh {{quote(action)}} {{quote(slot)}}
