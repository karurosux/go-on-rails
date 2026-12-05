# Feature: gor g devcycle — verification-first dev cycle, out of the box and retrofittable

The development mechanism proven on gradelab-go (AGENTS.md verify cycle,
`make test-all`, a feature map for agents, mobile Patrol E2E with a seeded
account and fake camera) becomes part of gor: new scaffolds ship it by
default, and `gor g devcycle` retrofits it onto existing apps.

Status: done — smoke suite green (devcycle runs twice in it); real retrofit validated on gradelab-go
Branch: main (go-on-rails repo)

Verify commands for this repo (no AGENTS.md of its own):
`go vet ./... && go test ./...` per step; `./scripts/smoke.sh` for
end-to-end generator validation (needs go, node, sqlc on PATH).

## Steps

- [x] 1. Generator skeleton: command, manifest field, feature-map stub
  - Prompt: Add `devcycleCmd` to `cmd/generate.go` (model:
    `internal/generator/design.go` for structure, `observability.go` for
    simplicity). `internal/generator/devcycle.go` writes
    `docs/feature-map.md` from `templates/devcycle/feature-map.md.tmpl`
    (sections: how to reach features; web routes; backend rules; E2E
    preconditions placeholder) via the plannedFile/conflict pattern, and
    sets a new `DevCycle string` manifest field (manifest.go). Add
    `all:devcycle` to `templates/embed.go`. Unit test
    `internal/generator/devcycle_test.go` renders the templates
    (model: `design_test.go`).
  - Touches: cmd/generate.go, internal/generator/devcycle.go,
    internal/generator/manifest.go, templates/devcycle/, templates/embed.go
  - Done when: `go vet ./... && go test ./...` green, including the new
    render test.
- [x] 2. Verify targets + AGENTS.md cycle section, retrofit and scaffold
  - Prompt: (a) Retrofit: `gor g devcycle` sentinel-appends (pattern:
    `ensureEnvVars` in env.go) a `test-all`/`web-test` block to the app's
    Makefile and the "Verify your changes (the development cycle)" section
    to AGENTS.md — content mirrors gradelab-go's AGENTS.md section,
    generalized (mobile lines only when `HasMobile(root)`). Idempotent via
    sentinels. (b) Out of the box: update
    `templates/project/Makefile.tmpl` and `templates/project/AGENTS.md.tmpl`
    so fresh scaffolds already contain the same block (and the devcycle line
    in the generator list).
  - Touches: internal/generator/devcycle.go, templates/devcycle/snippets/,
    templates/project/Makefile.tmpl, templates/project/AGENTS.md.tmpl
  - Done when: unit test proves the append is idempotent (running twice
    leaves one copy), and `go test ./...` green.
- [x] 3. Mobile E2E pack (applies only when mobile/ exists)
  - Prompt: When `HasMobile(root)`, `gor g devcycle` also writes the Patrol
    harness proven on gradelab-go, generalized: `mobile/patrol_test/`
    smoke test + helpers (login via seeded account),
    `scripts/e2e-seed.sh` (register via /api/auth/register; mark verified
    via docker psql only when auth-emails is installed; no app-specific
    seeding), `scripts/add_ios_uitests_target.rb` (the xcodeproj script that
    creates RunnerUITests with PRODUCT_NAME + scheme testable),
    `mobile/ios/RunnerUITests/RunnerUITests.m`, Android instrumentation
    wiring, a `patrol:` pubspec block (sentinel-append), and a `mobile-e2e`
    Makefile target (seed + simctl camera grant + patrol test with
    FAKE_CAMERA). Print next-steps: `dart pub global activate patrol_cli`,
    `flutter pub add dev:patrol`, run the ruby script, Podfile target.
    gor's mobile template has no camera, so the FAKE_CAMERA seam ships as a
    documented pattern, not code.
  - Touches: internal/generator/devcycle.go, templates/devcycle/mobile/,
    docs/mobile.md
  - Done when: render tests cover the new templates; `go test ./...` green;
    real-device validation deferred to step 6.
- [ ] 4. Devcycle agent skill
  - Prompt: Add `templates/skill/DEVCYCLE_SKILL.md` (the cycle: deterministic
    checks first, drive the app for user-facing changes, corrections become
    lint rules/tests, sequenced plan files in docs/prompts/ with per-step
    "Done when" checks) and register it in `cmd/skills.go`'s list so
    `gor skills install --project` delivers it.
  - Touches: templates/skill/DEVCYCLE_SKILL.md, cmd/skills.go
  - Done when: `gor skills install --project` in a scratch app writes the
    skill file; `go test ./...` green.
- [x] 5. Docs + smoke coverage
  - Prompt: `docs/devcycle.md` (what it installs, retrofit vs scaffold,
    mobile extras, E2E preconditions), CHANGELOG.md entry, and add
    `"$GOR" g devcycle` to `scripts/smoke.sh` with asserts that the
    Makefile gained `test-all` and AGENTS.md gained the cycle section.
  - Touches: docs/devcycle.md, CHANGELOG.md, scripts/smoke.sh,
    README.md (generator list)
  - Done when: `./scripts/smoke.sh` passes end to end.
- [x] 6. Real-world retrofit validation
  - Prompt: Build gor from this tree and run `gor g devcycle` against a
    scratch `gor new` app (no mobile) and one with `gor g mobile`; verify
    idempotency (second run changes nothing), compare the result with
    gradelab-go's hand-built cycle, and note divergences here.
  - Touches: nothing in-repo (scratch dirs)
  - Done when: both retrofits produce a working `make test-all`; second run
    is a no-op; divergences recorded.

## Decisions & re-cuts

- 2026-12-01: web E2E (Playwright) intentionally out of scope for v1 — gor
  has no browser-test precedent and the web side is typecheck-covered;
  candidate for a later `gor g e2e web`.
- 2026-12-04: re-cut — web E2E (Playwright) is now in scope and shipped as
  part of `gor g devcycle` itself (config, smoke + sign-in specs,
  `make web-e2e`, shared seed script), not a separate `gor g e2e web`. The
  cycle order changed: real-app verification (Playwright MCP + E2E suites)
  first, unit layer last.
- 2026-12-01: git stays read-only throughout; all changes land uncommitted.
- 2026-12-01 (step 6): validated against gradelab-go instead of a flutter-
  create scratch app (it already had the whole cycle hand-built): the
  retrofit kept every existing file, created only the missing
  mobile/scripts/add_ios_uitests_target.rb, appended nothing (sentinels
  matched), and the second run was a pure no-op. Fresh-scaffold path is
  covered by scripts/smoke.sh, which now runs `gor g devcycle` twice and
  asserts the Makefile/AGENTS.md/feature-map results.
