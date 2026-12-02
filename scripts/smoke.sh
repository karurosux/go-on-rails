#!/usr/bin/env bash
# Smoke test: builds gor, scaffolds a throwaway app, runs every generator,
# and verifies the result compiles, passes its tests, and typechecks.
# Database-free: nothing here needs Postgres (sqlc works from the schema).
#
# Requires: go, node/npm, sqlc on PATH.
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
WORK="$(mktemp -d)"
trap 'rm -rf "$WORK"' EXIT

echo "==> building gor"
GOR="$WORK/gor"
(cd "$ROOT" && go build -o "$GOR" ./cmd/gor)

command -v sqlc >/dev/null || {
  echo "sqlc is required: go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest"
  exit 1
}

cd "$WORK"
echo "==> gor new"
"$GOR" new smoke --skip-install
cd smoke
go mod tidy

echo "==> generators"
"$GOR" g realtime
"$GOR" g observability
"$GOR" g devcycle
grep -q "test-all:" Makefile || { echo "devcycle: Makefile missing test-all"; exit 1; }
grep -q "(the development cycle)" AGENTS.md || { echo "devcycle: AGENTS.md missing cycle section"; exit 1; }
test -f docs/feature-map.md || { echo "devcycle: docs/feature-map.md missing"; exit 1; }
"$GOR" g devcycle   # idempotent second run
"$GOR" g auth
"$GOR" g auth-emails
"$GOR" g design swiss
"$GOR" g layout tabs
"$GOR" g uploads
"$GOR" g jobs
"$GOR" g job cleanup --every 1h --live
"$GOR" g job report --cron "0 9 * * *"
"$GOR" g mailer welcome
"$GOR" g resource post title:string body:text published:bool views:int price:decimal published_at:timestamp attachment:file --live --protected
"$GOR" g resource author name:string bio:text --service --api-only
"$GOR" g resource widget title:string body:text in_stock:bool --headless
"$GOR" g model tag name:string
"$GOR" g migration add_slug_to_posts slug:string
"$GOR" g sync post --no-live
"$GOR" skills install --project
"$GOR" plugins install "$ROOT/examples/plugins/sysinfo" --project
"$GOR" g sysinfo
"$GOR" plugins new sample
"$GOR" plugins install ./gor-sample --project
"$GOR" g sample
rm -rf gor-sample

echo "==> backend: vet + build + tests"
go vet ./...
go build ./...
go test ./...

echo "==> frontend: install + strict typecheck"
cd web
npm install --no-fund --no-audit
npx tsc -b

echo "==> dashboard layout variant"
cd "$WORK"
"$GOR" new smoke2 --skip-install
cd smoke2
go mod tidy
"$GOR" g auth
"$GOR" g design swiss
"$GOR" g layout dashboard
"$GOR" g resource note title:string body:text --protected
go build ./...
cd web
npm install --no-fund --no-audit
npx tsc -b

echo
echo "SMOKE OK"
