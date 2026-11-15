---
name: gor-design-swiss
description: The Swiss-grid design system for gor apps that installed the swiss design pack (gor g design swiss — check .gor/manifest.json for "design":"swiss"). Use for ANY frontend/UI change in such an app - pages, components, forms, charts, styling - so every screen stays on-system.
---

# gor design pack: swiss

The app's whole look is this system. `web/src/index.css` owns the tokens;
the kit in `web/src/components/ui/` and shell pieces in
`web/src/components/shell/` are the only building blocks. Keep every new
screen inside these rules:

## The grid

- **Square everything**: `--radius: 0rem`; structure is drawn with 1px
  hairlines (`border-slate-200`, inner rules `border-slate-100`) — never
  curvature, never heavy shadows. Color swatches/chips are square; only
  true data marks (graph nodes, chart dots) may be circles.
- **One palette**: white sheet, navy ink `#0c255c` (slate-800/900 remap),
  muted `slate-500`, and a single sky-anchored indigo ramp
  (`indigo-50..950`; action blue `indigo-600 #1d5a9e` = primary). No other
  accent hues. Status colors only for status, never as "series 4".
- **Type**: Plus Jakarta Sans (+ Geist Mono for code/hex). Titles bold with
  `tracking-[-0.02em]`; nav/tabs/CTAs/card headers are micro-labels:
  `text-[11px] font-semibold uppercase tracking-[0.1em]` (wordmark 0.18em).
- **Tiles**: `border border-slate-200 bg-white`, generous `p-8`, ruled
  footer, hover → `border-indigo-600 bg-indigo-50/40`; icon chips
  `h-12 w-12 bg-indigo-50 text-indigo-600` inverting to solid indigo on
  hover. "Solid fill is for things you press, not things you look at":
  active/selected states are tints (`bg-indigo-50 text-indigo-700`), never
  solid fills or left border rules.
- **At most one dark panel per page** (`bg-slate-900` + an indigo glow
  blur) — the only element allowed a floating shadow.
- Entrances via `animate-in fade-in duration-500`; square scrollbars and
  indigo selection colors come from index.css. Content areas run full
  width (gutters only); narrow forms keep a left-aligned `max-w-*`.

## No ugly native components — ever

Never render a bare `<select>`, `window.confirm()/alert()/prompt()`, a
visible native file input, or `<input type="color">`. Use the kit:

- `Select` (`ui/select.tsx`): `options` + `value`/`onValueChange`,
  `ariaLabel`, `placeholder`. "" shows the placeholder, so map
  "all/root/any" choices to sentinel values ("all") and translate back.
- `Dialog` family (`ui/dialog.tsx`) for modals; `ConfirmButton` /
  `ConfirmAction` (`ui/confirm-button.tsx`) for destructive actions.
- File pickers: a styled `<label>` tile over an `sr-only` input.
  Color pickers: a swatch rail + mono hex `Input`.
- Plain text/number/date/checkbox fields use the styled `Input`/`Checkbox`.

Resources generated while the pack is installed emit the kit already; if a
file was generated before the pack (or by an older gor), swap its native
sort `<select>` and `confirm()` deletes to the kit.

## Page anatomy

Pages open with `PageHeader` (ruled title block: eyebrow micro-label, bold
title, subtitle, right-aligned actions) and use `TabBar` for tab rows —
both in `web/src/components/shell/page-header.tsx`. Long lists get a
borderless search cell (icon absolute-left, `focus:ring-2 ring-inset
ring-indigo-600`) debounced via `lib/use-debounced-value.ts`, and a pager
of square 8×8 hairline chevron buttons that fill navy on hover.

## Charts (when the app grows them)

Dependency-free SVG; one measure = one hue (the ramp's `#2a74c4`); square
bar ends; categorical hues assigned in fixed order, never cycled; legends
for ≥2 series; text in ink tokens, never series colors.
