# Getting started

## `gor new <name>`

Scaffolds a full project, runs `go mod tidy` and `npm install`, and initializes git.

```bash
gor new myapp
gor new myapp --module github.com/me/myapp   # custom Go module path
gor new myapp --skip-install                 # skip tidy/npm/git (offline, CI)
```

Generated layout:

```
myapp/
  cmd/server/main.go     wiring, middleware, graceful shutdown
  cmd/seed/main.go       dev seed data (gor db seed)
  internal/
    config/              env config, .env support in dev
    db/                  pgx pool; db/gen = sqlc output
    httpx/               JSON helpers, validation, error envelope
    middleware/          slog request logging, SPA serving
    routes/routes.go     route registration (generators append here)
  migrations/            goose SQL migrations
  queries/               sqlc query files
  web/                   React + Vite + TS app (src/api, src/features)
    src/components/ui/   vendored shadcn/ui components (button, input, table, ...)
    src/index.css        Tailwind v4 theme — CSS variables retheme everything
    components.json      shadcn CLI config: npx shadcn@latest add <component>
  embed.go               //go:embed web/dist with SPA fallback
  docker-compose.yml     dev Postgres (18); host port derived from the app name
  sqlc.yaml  .air.toml  Makefile  Procfile.dev  .env.example
```

Version enforcement is baked in: `go.mod` pins your Go version, and the
frontend gets `"engines"` + `engine-strict` + `.nvmrc` pinned to your Node
major, so the wrong toolchain fails loudly instead of mysteriously.

## `gor setup`

Prepares the development environment so `gor dev` just works — on a fresh
clone of an existing gor app, after dependencies changed, or right after
`gor new`. Idempotent: every step checks before acting, so re-running is
always safe (generated Makefiles expose it as `make setup`).

1. Required tools present (missing ones point at `gor doctor --fix`)
2. `.env` — copied from the committed `.env.example` when missing
3. `go mod download`
4. `npm install` in `web/` when `node_modules` is missing
5. Database: Docker Postgres up + migrations (the `gor db setup` path)

## `gor dev`

Runs Air (Go hot reload) and Vite together with prefixed, colored output;
with jobs set up, the worker runs too (`[job]` prefix). Ctrl+C stops
everything cleanly. Vite proxies `/api` to the Go server (following `PORT`
from `.env`), so there's no CORS in development. Editing `queries/*.sql` or
`migrations/*.sql` re-runs `sqlc generate` automatically before each rebuild.

## `gor doctor`

Checks every external tool (`sqlc`, `goose`, `air`, `node`/`npm`, Docker)
with install instructions for anything missing — the command shown matches
your platform's package manager (brew, apt, dnf, pacman, apk, winget), and
the Go tools use `go install`.

```bash
gor doctor        # report only
gor doctor --fix  # install the missing required tools, then re-check
```

`--fix` installs with your package manager (it may ask for your sudo
password) and `go install`; optional tools (Docker, Flutter) are reported
but never auto-installed. If a `go install` tool is still "missing" after
the fix, the usual cause is `$(go env GOPATH)/bin` not being on PATH —
doctor detects that and prints the export line to add.

## Styling & theming

The frontend uses Tailwind CSS v4 with vendored shadcn/ui components
(`web/src/components/ui/` — yours to edit). Retheme the whole app by
editing the CSS variables in `web/src/index.css`; a `.dark` palette is
included. Add more components with `npx shadcn@latest add <component>`.
