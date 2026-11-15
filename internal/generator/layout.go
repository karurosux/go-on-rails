package generator

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/karurosux/go-on-rails/internal/inject"
	"github.com/karurosux/go-on-rails/internal/render"
)

// LayoutKinds lists the installable app layouts.
var LayoutKinds = []string{"tabs", "dashboard"}

// Layout installs an app layout for the signed-in area:
//
//	tabs       — a tabbed workspace: top bar with a module launcher, a tab
//	             strip (pin/rename/reorder/close, multi-instance types),
//	             keep-alive panes; pages classify into tab types.
//	dashboard  — a ruled-cell sidebar shell (collapsible) with the content
//	             column beside it.
//
// Both need a design pack (gor g design <pack>) and auth (gor g auth).
func Layout(root, kind string, force bool) error {
	valid := false
	for _, k := range LayoutKinds {
		if k == kind {
			valid = true
		}
	}
	if !valid {
		return fmt.Errorf("unknown layout %q (available: %s)", kind, strings.Join(LayoutKinds, ", "))
	}
	if DesignPack(root) == "" {
		return fmt.Errorf("layouts build on a design pack: run `gor g design swiss` first")
	}
	if !HasAuth(root) {
		return fmt.Errorf("layouts frame the signed-in area: run `gor g auth` first")
	}

	appName := filepath.Base(root)
	data := struct {
		AppName  string
		Wordmark string
	}{AppName: appName, Wordmark: strings.ToUpper(appName)}

	switch kind {
	case "dashboard":
		if err := layoutDashboard(root, data, force); err != nil {
			return err
		}
	case "tabs":
		if err := layoutTabs(root, data, force); err != nil {
			return err
		}
	}

	// Post-auth navigation should land in the app, not on the landing page.
	retargetAuthRedirects(root)

	manifest, err := loadManifest(root)
	if err != nil {
		return err
	}
	manifest.Layout = kind
	if err := manifest.save(root); err != nil {
		return err
	}
	return nil
}

func writeLayoutFiles(root string, files []plannedFile, data any, force bool) error {
	if !force {
		var conflicts []string
		for _, f := range files {
			if render.Exists(filepath.Join(root, f.path)) {
				conflicts = append(conflicts, f.path)
			}
		}
		if len(conflicts) > 0 {
			return fmt.Errorf("these files already exist (use --force to overwrite):\n  %s",
				strings.Join(conflicts, "\n  "))
		}
	}
	for _, f := range files {
		content, err := render.FileDelims(f.template, data)
		if err != nil {
			return err
		}
		if err := render.Write(filepath.Join(root, f.path), content, true); err != nil {
			return err
		}
		fmt.Printf("  create  %s\n", f.path)
	}
	return nil
}

func replaceAppTsx(root, template string, data any) error {
	content, err := render.FileDelims(template, data)
	if err != nil {
		return err
	}
	path := filepath.Join("web", "src", "App.tsx")
	if err := render.Write(filepath.Join(root, path), content, true); err != nil {
		return err
	}
	fmt.Printf("  replace %s (the layout owns the shell)\n", path)
	return nil
}

func layoutDashboard(root string, data any, force bool) error {
	files := []plannedFile{
		{"layout/dashboard/dashboard-layout.tsx.tmpl", filepath.Join("web", "src", "components", "shell", "dashboard-layout.tsx")},
		{"layout/dashboard/DashboardHome.tsx.tmpl", filepath.Join("web", "src", "features", "dashboard", "DashboardHome.tsx")},
	}
	if err := writeLayoutFiles(root, files, data, force); err != nil {
		return err
	}
	if err := replaceAppTsx(root, "layout/dashboard/App.tsx.tmpl", data); err != nil {
		return err
	}
	routes := filepath.Join(root, "web", "src", "routes.tsx")
	if _, err := inject.InsertBefore(routes, "// gor:imports",
		`import { DashboardHome } from "./features/dashboard/DashboardHome";`); err != nil {
		return err
	}
	changed, err := inject.InsertBefore(routes, "{/* gor:protected-routes */}",
		`          <Route path="dashboard" element={<DashboardHome />} />`)
	if err != nil {
		return err
	}
	if changed {
		fmt.Println("  inject  web/src/routes.tsx")
	}

	fmt.Print(`
Dashboard layout installed: a ruled-cell sidebar (collapsible) around the
signed-in area; public pages keep the masthead. The sidebar's nav keeps the
{/* gor:nav */} marker — restyle injected resource links into nav cells (the
layout skill shows how), or add entries to its NAV list by hand.
Signed-in home: /dashboard
`)
	return nil
}

func layoutTabs(root string, data any, force bool) error {
	files := []plannedFile{
		{"layout/tabs/tabs.tsx.tmpl", filepath.Join("web", "src", "components", "shell", "tabs.tsx")},
		{"layout/tabs/tabs-layout.tsx.tmpl", filepath.Join("web", "src", "components", "shell", "tabs-layout.tsx")},
		{"layout/tabs/DashboardHome.tsx.tmpl", filepath.Join("web", "src", "features", "dashboard", "DashboardHome.tsx")},
	}
	if err := writeLayoutFiles(root, files, data, force); err != nil {
		return err
	}
	if err := replaceAppTsx(root, "layout/tabs/App.tsx.tmpl", data); err != nil {
		return err
	}
	if err := transformRoutesForTabs(root); err != nil {
		return err
	}

	fmt.Print(`
Tabs layout installed: a tabbed workspace (module launcher, tab strip with
pin/rename/reorder/close, keep-alive panes). Every open tab renders the
WorkspaceRoutes tree at its own location; generated resources join it via
the gor:protected-routes marker automatically.

  Register tab types in web/src/components/shell/tabs.tsx (gor:tab-types):
  menu: true shows a type in the launcher; hidden types (detail pages)
  spawn by navigation. Pages name their tab via useTabTitle(name).
Signed-in home: /dashboard
`)
	return nil
}

// transformRoutesForTabs restructures web/src/routes.tsx: the protected
// route block (everything auth + resources put under RequireAuth) moves
// into an exported WorkspaceRoutes component that each tab renders at its
// own location, and a catch-all route hands the rest of the URL space to
// the tabbed shell. The gor markers survive in their new homes.
func transformRoutesForTabs(root string) error {
	path := filepath.Join(root, "web", "src", "routes.tsx")
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	s := string(raw)
	if strings.Contains(s, "WorkspaceRoutes") {
		fmt.Println("  skip    web/src/routes.tsx (already restructured)")
		return nil
	}

	const (
		reqAuthOpen  = "<Route element={<RequireAuth />}>"
		protMarker   = "{/* gor:protected-routes */}"
		routesMarker = "{/* gor:routes */}"
	)
	manual := func(what string) error {
		return fmt.Errorf(`could not find %s in web/src/routes.tsx — the file has been
restructured by hand. Move your protected routes into an exported
WorkspaceRoutes({ location }) component (see the gor-layout-tabs skill) and
re-run with the file in the auth-generated shape, or finish the wiring
manually`, what)
	}

	iOpen := strings.Index(s, reqAuthOpen)
	if iOpen == -1 {
		return manual("the <Route element={<RequireAuth />}> block")
	}
	openLineEnd := strings.Index(s[iOpen:], "\n")
	if openLineEnd == -1 {
		return manual("the RequireAuth line end")
	}
	childrenStart := iOpen + openLineEnd + 1

	iProt := strings.Index(s, protMarker)
	if iProt == -1 || iProt < childrenStart {
		return manual("the gor:protected-routes marker")
	}
	protLineStart := strings.LastIndex(s[:iProt], "\n") + 1
	protChildren := s[childrenStart:protLineStart]

	// The </Route> closing RequireAuth, right after the marker line.
	afterMarker := s[iProt:]
	iClose := strings.Index(afterMarker, "</Route>")
	if iClose == -1 {
		return manual("the </Route> closing RequireAuth")
	}
	closeEnd := iProt + iClose + len("</Route>")

	iRoutes := strings.Index(s, routesMarker)
	if iRoutes == -1 || iRoutes < closeEnd {
		return manual("the gor:routes marker")
	}
	routesLineStart := strings.LastIndex(s[:iRoutes], "\n") + 1
	publicExtras := strings.TrimRight(s[closeEnd:routesLineStart], " \t")

	// RequireAuth's own line, with its indentation.
	authLineStart := strings.LastIndex(s[:iOpen], "\n") + 1

	head := s[:authLineStart]
	tail := s[routesLineStart:] // from "{/* gor:routes */}" to EOF

	// Close AppRoutes after the public routes and hand everything else to
	// the tabbed shell; WorkspaceRoutes carries the protected tree.
	iTailClose := strings.Index(tail, "</Route>")
	if iTailClose == -1 {
		return manual("the closing of the <App /> route")
	}
	appRoutesTail := tail[:iTailClose+len("</Route>")]
	workspace := `      {/* Everything else is the tabbed workspace; each tab renders the
          workspace tree at its own location. */}
      <Route
        path="*"
        element={<TabsLayout renderTab={(path) => <WorkspaceRoutes location={path} />} />}
      />
    </Routes>
  );
}

/**
 * The workspace route tree, rendered ONCE PER TAB with that tab's own
 * location, so background tabs stay mounted and keep their state. The
 * gor:protected-routes marker lives here: generated resources join every
 * tab's tree automatically.
 */
export function WorkspaceRoutes({ location }: { location: string }) {
  return (
    <Routes location={location}>
      <Route element={<RequireAuth />}>
        <Route path="dashboard" element={<DashboardHome />} />
` + protChildren + `        {/* gor:protected-routes */}
      </Route>
    </Routes>
  );
}
`

	// head runs through the public routes; appRoutesTail carries the
	// gor:routes marker and the </Route> closing the <App /> block.
	out := head + publicExtras + appRoutesTail + "\n" + workspace

	if err := os.WriteFile(path, []byte(out), 0o644); err != nil {
		return err
	}
	fmt.Println("  rework  web/src/routes.tsx (WorkspaceRoutes + tabbed shell)")

	for _, imp := range []string{
		`import { TabsLayout } from "@/components/shell/tabs-layout";`,
		`import { DashboardHome } from "./features/dashboard/DashboardHome";`,
	} {
		if _, err := inject.InsertBefore(path, "// gor:imports", imp); err != nil {
			return err
		}
	}
	return nil
}

// retargetAuthRedirects points the auth flow at /dashboard instead of the
// landing page. The auth files are generated (possibly edited), so a miss
// downgrades to a note.
func retargetAuthRedirects(root string) {
	targets := []struct{ file, old, new string }{
		{filepath.Join("web", "src", "features", "auth", "RequireAuth.tsx"),
			`?.from?.pathname ?? "/";`, `?.from?.pathname ?? "/dashboard";`},
		{filepath.Join("web", "src", "features", "auth", "LoginPage.tsx"),
			`?.from?.pathname ?? "/";`, `?.from?.pathname ?? "/dashboard";`},
		{filepath.Join("web", "src", "features", "auth", "RegisterPage.tsx"),
			`navigate("/", { replace: true });`, `navigate("/dashboard", { replace: true });`},
	}
	for _, t := range targets {
		path := filepath.Join(root, t.file)
		raw, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		s := string(raw)
		if !strings.Contains(s, t.old) {
			if !strings.Contains(s, "/dashboard") {
				fmt.Printf("  note    %s: could not retarget redirect to /dashboard — adjust it yourself\n", t.file)
			}
			continue
		}
		if err := os.WriteFile(path, []byte(strings.Replace(s, t.old, t.new, 1)), 0o644); err == nil {
			fmt.Printf("  update  %s (redirect → /dashboard)\n", t.file)
		}
	}
}
