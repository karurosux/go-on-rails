---
name: gor-layout-dashboard
description: The sidebar dashboard layout for gor apps that installed it (gor g layout dashboard - check .gor/manifest.json for "layout":"dashboard"). Use when adding pages/nav/areas to such an app, or restyling injected resource nav links into sidebar cells.
---

# gor layout: dashboard

The signed-in area lives in a ruled-cell sidebar shell
(`web/src/components/shell/dashboard-layout.tsx`); public pages (/,
/login, /register) keep the masthead in `App.tsx`, which switches shells
by pathname.

## The sidebar's grammar

A column of **ruled cells** — every entry a full-width cell with a
hairline between (`px-4 py-[18px] text-sm`, `border-b border-slate-100`):

- Centered 84px brand cell (its rule lines up across columns).
- Micro-label group-header cells ("Workspace": `h-9` ruled,
  `text-[11px] uppercase tracking-[0.12em] text-slate-400`).
- Nav cells: icon (`h-4 w-4`, strokeWidth 1.75) + `text-sm` label. Active
  = tint + accent letters (`bg-indigo-50 font-semibold text-indigo-700`,
  icon indigo-600) — never a left border rule, never solid fill ("solid
  fill is for things you press").
- The signed-in user in its own `h-16` cell; sign-out behind its own rule;
  the collapse toggle is its own cell (folds to a w-16 icon rail,
  remembered in guarded localStorage).
- Below `md` the sidebar stacks on top as a horizontal rail (cells ruled
  with `border-r`); from `md` up the shell is one viewport tall and each
  column scrolls on its own. Content runs full width, gutters only.

## Adding navigation

Add entries to the `NAV` array in `dashboard-layout.tsx`. `gor g resource`
injects plain `<Link>` elements at the `{/* gor:nav */}` marker — they
render but off-system; restyle each into a NAV entry (or a cell using
`cellClass`) when you touch the file. Signed-in home is `/dashboard`
(`web/src/features/dashboard/DashboardHome.tsx` — grow it with stat tiles
linking into the app's areas).

## Contextual sub-rails

An area with many siblings (e.g. thousands of records) earns a
**sub-sidebar rail** beside the main one: same ruled cells, an 84px header
cell aligning its first rule with the brand cell's, a borderless search
cell (debounced, server-side filter), one cell per item, and a pinned
pager footing (square 8×8 chevron buttons that fill navy on hover). Make
it collapsible to a w-10 strip with a sideways micro-label. Render it
between the sidebar and the content column, only for that area's routes.
