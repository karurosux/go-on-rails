# Design packs & app layouts

Apps grow a look and a shell. gor ships both as installable generators, so
every app you scaffold can start where the last one ended up.

```bash
gor g design swiss            # 1. the look
gor g auth                    # 2. layouts frame the signed-in area
gor g layout tabs             # 3a. tabbed workspace …
gor g layout dashboard        # 3b. …or a sidebar shell
gor skills install            # agent skills for keeping apps on-system
```

## `gor g design <pack>`

A design pack owns the frontend's visual system:

- **Theme** — replaces `web/src/index.css` with the pack's tokens. The
  `swiss` pack: zero radius (structure drawn with 1px hairlines), white
  sheet + navy ink, one sky-anchored indigo ramp, Plus Jakarta Sans +
  Geist Mono, square scrollbars, selection colors.
- **Component kit** — `web/src/components/ui/`: `Select` (Base UI
  dropdown), `Dialog`, `ConfirmButton`/`ConfirmAction`. These replace
  native `<select>`, `confirm()`/`alert()` everywhere.
- **Shell basics** — `Logo`, `PageHeader` (ruled title block), `TabBar`,
  `lib/app.ts` (APP_NAME/WORDMARK), a debounce hook, the favicon.
- Adds the pack's npm dependencies and records itself in
  `.gor/manifest.json` (`"design": "swiss"`).

**Resources become pack-aware**: `gor g resource` generated after the pack
emits the kit (styled sort `Select`, `ConfirmButton` deletes) instead of
native controls. Files generated before the pack keep working — swap their
natives when you touch them (the `gor-design-swiss` skill shows how).

## `gor g layout <tabs|dashboard>`

Layouts frame the signed-in area and need a design pack + `gor g auth`.
Both replace `web/src/App.tsx` (public pages keep the ruled masthead),
add a `/dashboard` home, and retarget post-auth redirects to it.

### tabs — a tabbed workspace

A ruled top bar: square module **launcher** (a centered palette with a
text filter), the **tab strip** (pin, rename via double-click or context
menu, drag-reorder, close/close-others/close-all, middle-click close,
multi-instance types), and the session cell. Every open tab's pane stays
mounted, so switching tabs loses no state.

`routes.tsx` is restructured: the protected block moves into an exported
`WorkspaceRoutes({ location })` rendered once per tab. The
`gor:protected-routes` marker moves with it, so later `gor g resource`
runs keep wiring themselves into every tab's tree. Register tab types in
`web/src/components/shell/tabs.tsx` at the `// gor:tab-types` marker —
`menu: true` shows a type in the launcher; hidden types (detail pages)
spawn by navigation and dedupe by their `canonical` key; `multi` types
spawn fresh instances. Pages name their tab with `useTabTitle(name)`.

### dashboard — a sidebar shell

A collapsible column of ruled cells: centered 84px brand cell, micro-label
group headers, nav cells (active = indigo tint + accent letters — never a
left border rule), the user cell, sign-out behind its own rule. Below `md`
it stacks into a horizontal rail. Add nav entries to the `NAV` array in
`dashboard-layout.tsx`; resource-injected `{/* gor:nav */}` links render
but deserve restyling into cells (see the `gor-layout-dashboard` skill).

## Skills

`gor skills install` now also installs `gor-design-swiss`,
`gor-layout-tabs` and `gor-layout-dashboard`: the conventions an AI agent
needs to keep building on-system — the no-native-components rule, the tab
type contract, the sidebar cell grammar, contextual sub-rails, and the
chart rules. Re-run after upgrading gor.
