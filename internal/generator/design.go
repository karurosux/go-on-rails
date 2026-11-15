package generator

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/karurosux/go-on-rails/internal/inject"
	"github.com/karurosux/go-on-rails/internal/render"
)

// DesignPacks lists the installable design packs.
var DesignPacks = []string{"swiss"}

// designDeps are the npm packages a design pack's components need, pinned
// to known-good majors.
var designDeps = map[string][][2]string{
	"swiss": {
		{"@base-ui/react", "^1.9.0"},
		{"@fontsource-variable/plus-jakarta-sans", "^5.3.0"},
		{"@fontsource/geist-mono", "^5.3.0"},
	},
}

// Design installs a design pack: the theme (index.css tokens), the styled
// component kit that replaces native browser controls (Select, Dialog,
// ConfirmButton), the shell basics (Logo, PageHeader/TabBar), fonts and
// the favicon. Resource scaffolds generated afterwards emit the pack's
// components instead of native <select>/confirm().
func Design(root, pack string, force bool) error {
	valid := false
	for _, p := range DesignPacks {
		if p == pack {
			valid = true
		}
	}
	if !valid {
		return fmt.Errorf("unknown design pack %q (available: %s)", pack, strings.Join(DesignPacks, ", "))
	}
	webPkg := filepath.Join(root, "web", "package.json")
	if !render.Exists(webPkg) {
		return fmt.Errorf("no web/ frontend in this app — design packs style the SPA")
	}

	appName := filepath.Base(root)
	data := struct {
		AppName  string
		Wordmark string
	}{AppName: appName, Wordmark: strings.ToUpper(appName)}

	base := "design/" + pack + "/"
	files := []plannedFile{
		{base + "ui/select.tsx.tmpl", filepath.Join("web", "src", "components", "ui", "select.tsx")},
		{base + "ui/dialog.tsx.tmpl", filepath.Join("web", "src", "components", "ui", "dialog.tsx")},
		{base + "ui/confirm-button.tsx.tmpl", filepath.Join("web", "src", "components", "ui", "confirm-button.tsx")},
		{base + "shell/logo.tsx.tmpl", filepath.Join("web", "src", "components", "shell", "logo.tsx")},
		{base + "shell/page-header.tsx.tmpl", filepath.Join("web", "src", "components", "shell", "page-header.tsx")},
		{base + "lib/app.ts.tmpl", filepath.Join("web", "src", "lib", "app.ts")},
		{base + "lib/use-debounced-value.ts.tmpl", filepath.Join("web", "src", "lib", "use-debounced-value.ts")},
		{base + "icon.svg.tmpl", filepath.Join("web", "public", "icon.svg")},
	}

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

	// The theme replaces index.css outright: the pack owns the tokens.
	css, err := render.FileDelims(base+"index.css.tmpl", data)
	if err != nil {
		return err
	}
	cssPath := filepath.Join("web", "src", "index.css")
	if err := render.Write(filepath.Join(root, cssPath), css, true); err != nil {
		return err
	}
	fmt.Printf("  replace %s (the design pack owns the theme)\n", cssPath)

	// Favicon link, once.
	indexHTML := filepath.Join(root, "web", "index.html")
	if changed, err := inject.InsertBefore(indexHTML, "<title>",
		`    <link rel="icon" type="image/svg+xml" href="/icon.svg" />`); err == nil && changed {
		fmt.Println("  inject  web/index.html (favicon)")
	}

	if err := addNpmDeps(root, designDeps[pack]); err != nil {
		return err
	}

	manifest, err := loadManifest(root)
	if err != nil {
		return err
	}
	manifest.Design = pack
	if err := manifest.save(root); err != nil {
		return err
	}

	fmt.Printf(`
Design pack %q installed.

  Theme:      web/src/index.css (tokens: zero radius, hairlines, navy ink,
              one indigo ramp; Plus Jakarta Sans + Geist Mono)
  Kit:        Select, Dialog, ConfirmButton/ConfirmAction — use these, never
              native <select> / confirm() / alert()
  Shell:      Logo, PageHeader, TabBar (compose pages with them)

Resources generated from now on emit the kit automatically. Install the
matching agent skill with: gor skills install
Next: pick an app layout — gor g layout tabs | gor g layout dashboard
`, pack)
	return nil
}

// addNpmDeps inserts missing dependencies into web/package.json and runs
// npm install (best-effort — a failure downgrades to a note).
func addNpmDeps(root string, deps [][2]string) error {
	path := filepath.Join(root, "web", "package.json")
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	s := string(raw)
	anchor := `"dependencies": {`
	if !strings.Contains(s, anchor) {
		return fmt.Errorf("web/package.json has no dependencies block")
	}
	added := false
	for _, d := range deps {
		if strings.Contains(s, `"`+d[0]+`"`) {
			continue
		}
		s = strings.Replace(s, anchor, anchor+"\n    \""+d[0]+"\": \""+d[1]+"\",", 1)
		added = true
	}
	if !added {
		return nil
	}
	if err := os.WriteFile(path, []byte(s), 0o644); err != nil {
		return err
	}
	fmt.Println("  update  web/package.json (design pack dependencies)")
	cmd := exec.Command("npm", "install")
	cmd.Dir = filepath.Join(root, "web")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		fmt.Printf("  note    npm install failed (%v) — run it in web/ yourself\n", err)
	}
	return nil
}
