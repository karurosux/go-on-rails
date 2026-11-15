---
name: gor-layout-tabs
description: The tabbed-workspace layout for gor apps that installed it (gor g layout tabs - check .gor/manifest.json for "layout":"tabs"). Use when adding pages/areas/modules to such an app, wiring navigation, or changing tab behavior - new screens must be registered as tab types, not bare routes.
---

# gor layout: tabs

The signed-in area is a tabbed workspace (`web/src/components/shell/
tabs-layout.tsx` + `tabs.tsx`): a ruled h-14 top bar — square module
launcher (a centered modal palette with a filter), brand cell, the tab
strip, session cell — and the viewport below belongs to the tabs. Public
pages (/, /login, /register) keep the masthead in `App.tsx`.

## The mental model

**Ship a page, declare its tab type.** The shell is generic; a new kind of
screen is:

1. A routed component, added inside `WorkspaceRoutes` in
   `web/src/routes.tsx` (the `gor:protected-routes` marker lives there, so
   `gor g resource` output lands correctly on its own).
2. A `TAB_TYPES` entry in `tabs.tsx` at the `// gor:tab-types` marker:

```ts
{
  key: "invoice",            // stable id
  label: "Invoices",         // strip + launcher label
  icon: FileText,            // lucide icon
  menu: true,                // in the launcher grid? false = hidden type
  path: "/invoices",         // where the launcher opens it (menu types)
  match: (p) => p === "/invoices",
  canonical: (p) => `invoice:${p.split("/")[2]}`, // dedupe key (omit = singleton)
  multi: true,               // or (pathname) => boolean; instances multiply
}
```

**Visible vs hidden**: list/module types are `menu: true`; detail/profile
types (`/invoices/:id`) are `menu: false` — they spawn when a plain
`<Link>` navigates there. Dedupe by `canonical`: one tab per key, so
re-opening a profile focuses its tab. `multi` types spawn fresh instances
instead (the launcher and `openNew` always spawn; plain navigation reuses
the active tab when it is already that kind).

3. Unregistered paths still work: they fall back to a generic "page" tab
   (one per path, auto-titled). Registering adds the icon, launcher tile
   and deliberate dedupe/multi behavior.

## Rules that keep it working

- Pages name their tab with `useTabTitle(name)` (e.g. the record's name).
  It resolves through `TabPaneContext`, so background panes title their
  own tab — never read the global URL to decide "which tab am I".
- Background panes STAY MOUNTED (state survives switching). A hook that
  must only react when visible gates on `usePaneActive()`. Avoid polling
  in heavy background panes.
- Tab state (pins, names, order) persists in guarded localStorage; the
  strip supports pin (menu), rename (double-click/menu), drag-reorder
  within pin group, close/close-others/close-all, middle-click close.
- Deliberate tab switches name their target internally; never bypass the
  engine with your own history manipulation.
- Signed-in home is `/dashboard`; auth redirects land there.
- A global ⌘K search bar is a natural extension: a ruled search cell
  before the strip whose suggestions navigate (profiles dedupe into their
  tabs) — wire it to the app's own search endpoints.
