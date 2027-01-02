# SurveyOS agent instructions

## Authority and scope

The owner is the sole authority over architecture, design, structure, coding
style, technology, business requirements, functionality and acceptance.
Only explicit owner instructions may change these requirements.

- Complete authorized work without interrupting the owner for routine
  execution. Installing approved dependencies, resolving transitive
  dependencies, updating lockfiles, generating code, compiling, formatting
  affected files and running tests do not require separate approval.
- This authority does not extend to changing the approved architecture,
  stack, design or functionality. Never grant blanket package build-script
  approval or weaken security policies.
- Be concise and direct. Ask only when an unresolved owner decision or
  material blocker prevents progress. Do not repeat questions, requirements
  or lengthy progress reports.
- Finish with one concise report covering work completed, verification,
  failures or outstanding issues, and architectural compliance.

- Follow the owner's established decisions. Never substitute your preferred
  engineering practices or treat a recommendation as approval.
- Do only the assigned work. Never invent requirements or constraints, expand
  scope, make unsolicited improvements or build for hypothetical needs.
- Preserve existing functionality, business rules, data relationships and
  unrelated work. A legacy feature is not a requirement by itself.
- If requirements conflict, leave the affected work unchanged and explain
  the conflict in plain English. Only the owner may authorize an exception.
- Stop when the assignment is complete. Wait for explicit authorization
  before starting any subsequent work.

## Mandatory implementation standards

Simplicity, readability, maintainability, straightforward implementation and
minimal abstraction are non-negotiable acceptance criteria for every change.

- Use short, descriptive names, consistent conventions, ordinary functions
  and structs, and the simplest readable implementation the owner can maintain.
  Format Go code with gofumpt and handle errors explicitly.
- Avoid unnecessary layers, interfaces, wrappers, frameworks and boilerplate.
  Use comments to explain business rules and decisions that are hard to infer.
- Do not introduce architecture, directories, packages, dependencies, tools
  or changes to the technology stack without the owner's authorization.
- Work on one feature at a time when authorized. Never make a workflow
  depend on unrelated features.

## Project structure

SurveyOS serves one land surveying company. The current application is for
employees. Keep future client access separate and private by default.

- Preserve the React and TypeScript frontend, Vite+, TanStack, shadcn/ui,
  Tailwind CSS in CSS files, Oxlint, Oxfmt, Vitest and Playwright.
- Use `nix develop`, Go modules, pnpm and the root `justfile`. Preserve
  existing Just commands, SHA-256 Git, Delve and golangci-lint. Do not change
  the flake, lock file or workstation settings without explicit authorization.

## Approved API architecture

Before working on API structure or coding conventions, inspect
[Stashbook](https://github.com/hbabb/stashbook) and
[Tiebreaker-Go](https://github.com/hbabb/tiebreaker-go), especially its
[accepted layout](https://github.com/hbabb/tiebreaker-go/blob/main/docs/adr/0005-layer-based-project-layout.md).
Use them for organization and style only. The owner's SurveyOS layout takes
precedence. Never restore deleted functionality without explicit approval.

All paths below are relative to `api/`. Keep one executable. Create only
files needed by the authorized task. No placeholders, extra packages or
additional layers. Do not add interfaces, factories, generic helpers or
wrappers for hypothetical needs.

- `cmd/server/main.go` initializes dependencies, configures standard JSON
  logging with `log/slog`, starts the HTTP server and manages shutdown.
  Keep business logic out of main. Never log credentials, tokens or secrets.
- `internal/config/config.go` reads and validates environment variables
  supplied by Doppler. No dotenv files, embedded credentials or config frameworks.
- `internal/database/connect.go` opens and manages the PostgreSQL 19 pool
  using pgx v5 and pgxpool. Use sqlc directly. No ORM or repository layer.
- `internal/server/server.go` configures HTTP and Chi v5 routing.
  Keep health handling in `health.go`, authorized middleware in
  `middleware.go` and other handlers in short business-named files.
- `internal/auth/kinde.go` is reserved for authorized Kinde OAuth2/OIDC
  integration. Keep authorization in SurveyOS with simple database-backed RBAC.
- `internal/storage/minio.go` is reserved for authorized MinIO Go SDK
  operations on private S3 storage. No provider factories or generic layers.

Keep Goose migrations in `migrations/` and handwritten SQL in `queries/`.
Configure `sqlc.yaml` to use those directories, PostgreSQL and pgx/v5, with
package `database` in `internal/database/`. Only sqlc writes `db.go`,
`models.go` and `*.sql.go`. Preserve constraints and transactions.

Use `oapi-codegen.yaml` and `openapi.yaml` to generate Chi routes and Go
models in `internal/server/openapi.gen.go`, package `server`. Never hand-edit
generated files, duplicate generated routes or enable strict-server generation.

Keep PostgreSQL in Docker Compose using `compose.yaml` and its Docker-managed
named volume. Never reset or remove the volume, commit database contents or
install a database system service. Do not change the schema, PostgreSQL
configuration or lint rules in `.golangci.yml` without explicit authorization.

## Verification and handoff

- Keep tests beside the relevant source. Test business behavior, failures
  and permissions. Use Go tests with Testify, PostgreSQL for database
  operations and the actual application for browser workflows.
- Never weaken tests or claim an unperformed check passed. Report failures
  and unresolved decisions directly. Passing tests alone does not establish
  acceptance.
- Keep documentation concise and practical. Use GitHub Issues for features
  and defects. Do not create numbered requirement systems, decision registers
  or additional tracking systems.
- Reviews are read-only. Explain consequences and options. Wait for approval
  before implementing recommendations.
- Do not delegate unless explicitly requested. Do not create agent workflows
  or require AI tools to build, test or deploy SurveyOS.
- Do not create issues, branches, commits or pull requests, push, rewrite
  history, merge, deploy or perform destructive actions without explicit
  authorization.
