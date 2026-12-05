# The development cycle (`gor g devcycle`)

The verification-first way of working: every change gets verified locally
before it is called done — the running app first for anything user-facing,
the deterministic unit layer last, with guards constraining what an agent
may do (action guards, enforced before each tool call) and what may land
(result guards, enforced by the test run). New scaffolds ship most of it;
`gor g devcycle` installs the rest and retrofits older apps.

```bash
gor g devcycle          # inside any gor app; idempotent, append-only
gor skills install --project   # optional: the gor-devcycle agent skill
```

## What it installs

| Piece | Path | New scaffolds |
|---|---|---|
| Feature map stub | `docs/feature-map.md` | shipped by `gor new` |
| Verify targets (`web-test`, `test-all`) | `Makefile` | shipped by `gor new` |
| Cycle section | `AGENTS.md` ("Verify your changes (the development cycle)") | shipped by `gor new` |
| Agent skill | `.claude/skills/gor-devcycle/` | via `gor skills install` |
| Guard mechanism | `guards/` | only via `gor g devcycle` |
| Web E2E harness (Playwright) | see below | only via `gor g devcycle` |
| Mobile E2E harness | see below | only via `gor g devcycle` |

Everything is sentinel-guarded: running the generator twice changes
nothing, and hand-edited content is never overwritten (the feature map is
kept unless `--force`).

## The feature map

`docs/feature-map.md` tells an agent (or a new teammate) how to reach every
user-facing feature and what proves it works. The generator writes a stub;
filling it with the app's real routes and flows is the one manual step that
makes the rest of the cycle effective. Keep it current: when a flow
changes, its entry changes in the same commit.

## Guards (`guards/`)

The guard mechanism makes corrections permanent as code, enforced at two
moments:

- **Action guards** (`guards/actions.go`) run *before* every file edit or
  shell command an AI agent attempts. `gor g devcycle` registers a
  PreToolUse hook in `.claude/settings.json` that pipes each impending
  tool call through `guards/hook`; a blocked call is refused by the
  harness with the guard's reason, so the agent cannot skip or forget
  these. Defaults ship on: the guard framework and hook are themselves
  edit-protected, `.env` is edit-protected, existing migrations are
  immutable (new ones stay allowed), and destructive commands
  (`git push --force`, `git reset --hard`, `docker compose down -v`,
  `gor db reset`) are refused — the user runs those personally.
- **Result guards** (`guards/rules.go`) run as part of `go test ./...`,
  so `make test-all` goes red on any violation in the tree. No extra
  tool, no separate runner.

The result set ships **empty** on purpose; guards are born from
corrections, not imported wholesale. Banning a pattern is a few lines in
`guards/rules.go`:

```go
{
    Name:  "one-http-path",
    Why:   "web requests go through src/api (typed client + react-query)",
    Check: Forbid(`\bfetch\(`, []string{"web/src/**/*.ts", "web/src/**/*.tsx"}, "web/src/api/**"),
},
```

`Forbid` takes a regexp plus include/exclude path globs (`*` within a
segment, `**` any depth). For anything beyond pattern bans, write a custom
`Check func(root) ([]Violation, error)` — `WalkSources` walks the tree for
you — so a guard can verify structure, freshness, or any invariant a
function can decide. Action guards grow the same way:
`ProtectPaths`/`ProtectExisting`/`ForbidCommands` cover the common cases,
and a custom `Block func(tool, input) string` can decide anything from the
tool call itself. The agent skill directs corrections here ("corrected
twice → guard"), and forbids weakening a guard — or working around a
blocked action — to get green.

## Web E2E (Playwright)

`gor g devcycle` scaffolds a Playwright harness for the web app:

- `web/playwright.config.ts` — targets the running dev server
  (`BASE_URL` overrides `http://localhost:5173`); it does not boot the
  server itself, so runs are deterministic
- `web/e2e/smoke.spec.ts` — the app boots and renders the React shell
- `web/e2e/signin.spec.ts` (apps with auth) — signs in with the seeded
  `e2e@<app>.test` account; `scripts/e2e-seed.sh` registers it (shared
  with the mobile harness)
- `make web-e2e` — seeds (with auth) and runs the suite
- Playwright artifacts (`test-results/`, `playwright-report/`) are added
  to `web/.gitignore`

One-time setup after generating (also printed by the generator):

```bash
cd web && npm install -D @playwright/test
cd web && npx playwright install chromium
```

Then, with `make dev` running: `make web-e2e`.

In the cycle, the running app comes first for user-facing changes: an
agent drives the affected flow (Playwright MCP browser tools or a real
browser), runs `make web-e2e`, and finishes with the unit layer
(`make test-all`). A touched flow without a spec gets one in `web/e2e/`
in the same change.

## Mobile E2E (apps with `mobile/`)

When the app has a Flutter companion, the generator also scaffolds a
[Patrol](https://patrol.leancode.co) harness:

- `mobile/patrol_test/` — a boot smoke test, and (with auth) a sign-in test
  plus a `signIn` helper using the seeded account
- `scripts/e2e-seed.sh` — registers `e2e@<app>.test` against the local API
  (and marks it verified straight in the dev DB when auth-emails is
  installed), so E2E runs are deterministic
- `mobile/scripts/add_ios_uitests_target.rb` — creates the `RunnerUITests`
  Xcode target Patrol needs (idempotent; uses CocoaPods' xcodeproj gem)
- Android instrumentation (`MainActivityTest.java`) and a `patrol:` config
  block in `pubspec.yaml`
- `make mobile-e2e` — seeds, grants the simulator camera permission, and
  runs the suite with `--dart-define=FAKE_CAMERA=true`

One-time setup after generating (also printed by the generator):

```bash
dart pub global activate patrol_cli
cd mobile && flutter pub add dev:patrol
cd mobile && ruby scripts/add_ios_uitests_target.rb
# Podfile: inside target 'Runner' add
#   target 'RunnerUITests' do
#     inherit! :complete
#   end
cd mobile/ios && pod install
```

Then, with `make dev` running: `make mobile-e2e`.

### The fake camera

Simulators have no camera. If a flow captures photos, gate the capture code
on a compile-time define and produce a generated image when it is set:

```dart
const bool kFakeCamera = bool.fromEnvironment('FAKE_CAMERA');
```

`make mobile-e2e` already builds with `FAKE_CAMERA=true`; normal builds
never set it, so the seam is dead code in production.

## The cycle itself

1. Implement (prefer gor generators).
2. User-facing change? Prove it in the real app first: drive the flow
   (Playwright MCP browser or a real browser against `gor dev`), then the
   E2E suites — `make web-e2e`, and `make mobile-e2e` / the simulator for
   mobile. `docs/feature-map.md` says how to reach every flow.
3. Finish with the unit layer: `make test-all` — backend tests, web
   typecheck, mobile analyze/tests.
4. Red → fix → rerun until green; done means "checks pass and the flow
   works", with the output as evidence.

Two habits keep it working: a touched flow without coverage gets a test in
the same change, and a correction made twice becomes a guard in `guards/`
(result or action) instead of another line of prose.

## The agent skill

`gor skills install` delivers `gor-devcycle`, which teaches an agent the
cycle plus:

- **Sequenced plans** — sizeable features become
  `docs/prompts/feature-<name>.md` with per-step `Prompt` / `Touches` /
  `Done when`, executed one proven step at a time. Plan prose and
  feature-map entries are written in ASD-STE100 Simplified Technical
  English, using the writing rules from the `gor-ste-doc` skill (installed
  alongside), so steps read unambiguously to the subagent executing them.
- **Parallel subagents** — steps with no dependency and disjoint `Touches`
  lists may fan out to concurrent subagents (isolated worktrees when the
  tool supports them). Migrations, gor generators, and shared-file edits
  stay serial; after a parallel group lands, the orchestrator reruns
  `make test-all` on the integrated tree.
- **nvim integration** — when the agent runs inside nvim (`$NVIM` set), it
  opens the plan file in a host-editor buffer via
  `nvim --server "$NVIM" --remote`, so you can follow the plan as it is
  written and re-cut.
