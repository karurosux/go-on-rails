# The development cycle (`gor g devcycle`)

The verification-first way of working: every change gets verified locally
before it is called done — deterministic checks first, then the running app
for anything user-facing. New scaffolds ship most of it; `gor g devcycle`
installs the rest and retrofits older apps.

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
2. `make test-all` — backend tests, web typecheck, mobile analyze/tests.
3. User-facing change? Drive the real flow: browser against `gor dev`, or
   `make mobile-e2e` / the simulator for mobile. `docs/feature-map.md` says
   how to reach it.
4. Red → fix → rerun until green; done means "checks pass and the flow
   works", with the output as evidence.

Two habits keep it working: a touched flow without coverage gets a test in
the same change, and a correction you make twice becomes a deterministic
check (lint rule, analyzer option, test) instead of another line of prose.
