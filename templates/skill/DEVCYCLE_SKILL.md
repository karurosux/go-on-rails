---
name: gor-devcycle
description: The verification-first development cycle for gor apps that installed it (gor g devcycle — check .gor/manifest.json for "devcycle"). Use for ANY change in such an app — features, fixes, refactors — so every change is verified against the real app before it is called done; for planning sizeable features as sequenced, provable steps; and for fanning independent steps out to parallel subagents.
---

# gor dev cycle

Every change in this app follows the same loop: prove user-facing behavior
in the running app first, finish with the deterministic unit layer, and
let the guards constrain both what you may do and what may land. "It
compiles" is not done; "the flow works and the checks pass" is.

## The loop

1. Implement the change (prefer gor generators over hand-written
   boilerplate — see AGENTS.md).
2. User-facing change? Prove it in the real app first:
   - Web: drive the affected flow with the Playwright MCP browser tools
     against `gor dev` — `docs/feature-map.md` lists every route and what
     proves it works. Then run the deterministic Playwright suite:
     `make web-e2e` (needs `make dev` running). A flow you touched that has
     no spec gets one in `web/e2e/` in the same change.
   - Mobile: run the flow on a simulator; when the app has a Patrol
     harness, `make mobile-e2e` runs it (needs `make dev` running).
3. Finish with the unit layer. While iterating, scope it to what you
   touched (`go test ./internal/...`, `cd web && npx tsc -b`); before
   calling the change done, run the full `make test-all` (backend tests,
   web typecheck, and mobile analyze/tests when the app has `mobile/`).
4. Red → fix → rerun until green — red is any failing check, or a flow
   that does not behave as expected in the running app. Only report done
   with the passing output as evidence — quote the actual closing lines
   (`ok`, `PASS`, exit 0), never a paraphrase of them.

## Rules that keep the cycle honest

- A flow you touched that has no automated coverage gets a test in the same
  change when a harness exists (`web/e2e/` Playwright specs for web,
  `mobile/patrol_test/` for mobile), not "later".
- Corrected twice for the same mistake? Turn the correction into a guard
  in `guards/rules.go` (or a lint rule, analyzer option, test) instead of
  another instruction in a rules file.
- Keep `docs/feature-map.md` current: when a flow or route changes, update
  its entry in the same change.
- No inline narration comments. A comment that says what the next lines do
  restates the code, drifts out of date, and misleads the next agent that
  reads it as truth. Write code whose names and shape carry the intent.
  The only comments that stay: a constraint the code cannot express (an
  invariant, a non-obvious why, a warning), directives (`//go:embed`,
  `// eslint-disable`), and doc comments on exported Go identifiers.
- Never commit, merge, or make any other git write unless the user
  explicitly asks — leave work in the tree and report what is pending.

## Guards: deterministic rules about changes

`guards/` is the app's guard mechanism, enforced at two moments:

- **Action guards** (`guards/actions.go`) run BEFORE every file edit or
  shell command you attempt: the PreToolUse hook in `.claude/settings.json`
  pipes the call through `guards/hook`, and a blocked action is refused by
  the harness with the guard's reason. You cannot skip these. When a call
  of yours is refused, do not work around the block (another tool, a shell
  trick, editing the hook) — either the action is wrong, or the user must
  do it or loosen the guard; say so and continue with what is allowed.
- **Result guards** (`guards/rules.go`) run with `go test ./...` — so
  `make test-all` — and fail the build on any violation in the tree.

Both sets grow from corrections: `Forbid` bans a content pattern in a few
lines, `ProtectPaths`/`ProtectExisting`/`ForbidCommands` ban actions, and
a custom func can decide anything (`WalkSources` for tree checks; the tool
name + input for actions). When the user corrects you, or you catch
yourself repeating a class of mistake, add the guard in the same change —
code it in `rules.go` or `actions.go`. Never delete or weaken a guard to
get green or unblocked — raise it with the user instead. The framework
files (`guards/guards.go`, `guards/guards_test.go`, `guards/hook/`) are
themselves protected by an action guard.

## Sizeable features: sequence them

For anything bigger than a small fix, write a plan file first at
`docs/prompts/feature-<kebab-name>.md`: the intent in one paragraph, then
numbered steps where each step is the smallest change that can be proven,
dependency-ordered. Each step carries:

- Prompt: what to build, concretely.
- Touches: the files or directories the step changes (this is what makes
  parallel execution safe to judge — keep it honest).
- Done when: `<command>` shows `<result>`.

Write the plan's prose — the intent paragraph, step prompts, decisions — in
ASD-STE100 Simplified Technical English. The `gor-ste-doc` skill, installed
alongside this one, holds the writing rules; apply its "STE writing rules"
section only, not its artifact workflow. One instruction per sentence, one
meaning per word, an explicit agent in every sentence: that discipline is
what lets a subagent execute a step exactly as written, with you absent.
Feature-map entries follow the same rules.

Show the user the step list and get their OK, then execute — one step at a
time by default, in parallel where the plan allows it (next section). After
each step: implement, verify green, tick the checkbox. When reality
disagrees with a later step, update the plan file and note why under a
"Decisions & re-cuts" heading instead of silently diverging.

### The plan in your editor

When running inside nvim (the `NVIM` environment variable is set), open the
plan file in the host editor the moment you write it — and again after a
re-cut — so the user can follow along in a buffer:

```bash
[ -n "$NVIM" ] && nvim --server "$NVIM" --remote "$PWD/docs/prompts/feature-<name>.md"
```

Use the absolute path — the host nvim's working directory may differ from
yours. If the call fails, carry on; it must never block the cycle.

## Parallel steps: fan out subagents

Steps with no dependency between them and disjoint Touches lists may run
concurrently in subagents instead of strictly one at a time. Mark such
groups in the plan (e.g. "parallel with step 3") so the user approves the
fan-out along with the steps.

- Launch one subagent per independent step, all in a single message so they
  actually run in parallel. Give each the step's Prompt verbatim, its
  Touches list as the boundary it must stay inside, and its "Done when"
  check — and require the passing output back as evidence.
- Prefer isolated worktrees for parallel subagents when the tool supports
  them; without isolation, only parallelize steps whose Touches lists are
  disjoint, and never two steps that both run code generators.
- Serial by nature — never parallelize: database migrations and sqlc
  regeneration, gor generators (they write across the tree), and edits to
  shared files (Makefile, AGENTS.md, go.mod, package.json, pubspec.yaml).
- You own the plan file; subagents never edit it. Tick each checkbox as its
  evidence comes back.
- Subagent-green is not integrated-green: after a parallel group lands, run
  the full `make test-all` on the integrated tree and drive the affected
  flows once more. Integration failures are yours to fix, not a reason to
  respawn the group.
- Harvest the lessons. A subagent's report is also a record of what went
  wrong: a mistake you had to correct in one subagent's work goes into the
  brief of every later subagent, and a mistake that appears twice — across
  subagents, steps, or sessions — becomes a guard (`rules.go` or
  `actions.go`) before the next step starts, so the fleet stops repeating
  it. Lessons that re-cut the plan go under "Decisions & re-cuts"; lessons
  about how to work go into the guards, never only into prose briefs.
