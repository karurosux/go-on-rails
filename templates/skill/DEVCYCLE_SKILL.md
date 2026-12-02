---
name: gor-devcycle
description: The verification-first development cycle for gor apps that installed it (gor g devcycle — check .gor/manifest.json for "devcycle"). Use for ANY change in such an app — features, fixes, refactors — so every change is verified against the real app before it is called done, and for planning sizeable features as sequenced, provable steps.
---

# gor dev cycle

Every change in this app follows the same loop: deterministic checks first,
then the running app for anything user-facing. "It compiles" is not done;
"the checks pass and the flow works" is.

## The loop

1. Implement the change (prefer gor generators over hand-written
   boilerplate — see AGENTS.md).
2. Run the deterministic layer: `make test-all` (backend tests, web
   typecheck, and mobile analyze/tests when the app has `mobile/`).
3. User-facing change? Drive the real flow:
   - Web: open the route against `gor dev`; `docs/feature-map.md` lists
     every route and what proves it works.
   - Mobile: run the flow on a simulator; when the app has a Patrol
     harness, `make mobile-e2e` runs it (needs `make dev` running).
4. Red → fix → rerun until green. Only report done with the passing output
   as evidence.

## Rules that keep the cycle honest

- A flow you touched that has no automated coverage gets a test in the same
  change when a harness exists (`mobile/patrol_test/` for mobile), not
  "later".
- Corrected twice for the same mistake? Turn the correction into a
  deterministic check (lint rule, analyzer option, test) instead of another
  instruction in a rules file.
- Keep `docs/feature-map.md` current: when a flow or route changes, update
  its entry in the same change.
- Never commit, merge, or make any other git write unless the user
  explicitly asks — leave work in the tree and report what is pending.

## Sizeable features: sequence them

For anything bigger than a small fix, write a plan file first at
`docs/prompts/feature-<kebab-name>.md`: the intent in one paragraph, then
numbered steps where each step is the smallest change that can be proven
("Done when: <command> shows <result>"), dependency-ordered. Show the user
the step list and get their OK, then execute strictly one step at a time —
implement, verify green, tick the checkbox, next. When reality disagrees
with a later step, update the plan file and note why under a
"Decisions & re-cuts" heading instead of silently diverging.
