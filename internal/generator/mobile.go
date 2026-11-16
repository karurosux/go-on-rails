package generator

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/karurosux/go-on-rails/internal/deps"
	"github.com/karurosux/go-on-rails/internal/fields"
	"github.com/karurosux/go-on-rails/internal/inject"
	"github.com/karurosux/go-on-rails/internal/render"
	"github.com/karurosux/go-on-rails/internal/run"
)

// HasMobile reports whether the app has the Flutter mobile client (used to
// decide whether resources also generate Dart code).
func HasMobile(root string) bool {
	return render.Exists(filepath.Join(root, "mobile", "pubspec.yaml"))
}

var dartNameStrip = regexp.MustCompile(`[^a-z0-9_]`)

// DartProjectName turns an app name into a valid Dart package name
// (lower_snake_case; "my-app" -> "my_app").
func DartProjectName(appName string) string {
	name := strings.ToLower(appName)
	name = strings.ReplaceAll(name, "-", "_")
	name = dartNameStrip.ReplaceAllString(name, "")
	name = strings.Trim(name, "_")
	if name == "" || name[0] >= '0' && name[0] <= '9' {
		name = "app_" + name
	}
	return name
}

// mobileData is the data every mobile scaffold template renders with.
type mobileData struct {
	AppName string // Dart package name
	Human   string // app title, e.g. "My app"
}

// Mobile scaffolds the Flutter client in mobile/: `flutter create` for the
// platform directories, then gor's API client and app shell (with gor:
// markers) on top. Resources generated afterwards include their Dart code
// automatically; existing ones adopt it via `gor g sync <resource>`.
func Mobile(root, appName, org string, force bool) error {
	if err := deps.Check("flutter"); err != nil {
		return err
	}
	if HasMobile(root) && !force {
		return fmt.Errorf("mobile/ is already set up (use --force to overwrite gor's files; flutter create is only run once)")
	}

	project := DartProjectName(appName)
	data := mobileData{AppName: project, Human: fields.Humanize(project)}
	mobileDir := filepath.Join(root, "mobile")

	if !HasMobile(root) {
		fmt.Println("  run     flutter create mobile")
		if err := run.Command(root, "flutter", "create",
			"--project-name", project,
			"--org", org,
			"--platforms", "ios,android",
			"mobile"); err != nil {
			return err
		}
	}

	files := []plannedFile{
		{"mobile/main.dart.tmpl", filepath.Join("mobile", "lib", "main.dart")},
		{"mobile/app.dart.tmpl", filepath.Join("mobile", "lib", "app.dart")},
		{"mobile/api_client.dart.tmpl", filepath.Join("mobile", "lib", "api", "api_client.dart")},
		{"mobile/widget_test.dart.tmpl", filepath.Join("mobile", "test", "widget_test.dart")},
	}
	for _, f := range files {
		content, err := render.File(f.template, data)
		if err != nil {
			return err
		}
		// flutter create wrote lib/main.dart; gor owns these three files.
		if err := render.Write(filepath.Join(root, f.path), content, true); err != nil {
			return err
		}
		fmt.Printf("  create  %s\n", f.path)
	}

	fmt.Println("  run     flutter pub add http flutter_bloc")
	if err := run.CommandQuiet(mobileDir, "flutter", "pub", "add", "http", "flutter_bloc"); err != nil {
		return err
	}

	manifest, err := loadManifest(root)
	if err != nil {
		return err
	}
	var existing []string
	for _, r := range manifest.Resources {
		if !r.APIOnly && !r.ModelOnly {
			existing = append(existing, r.Name)
		}
	}

	fmt.Printf(`
Mobile app scaffolded in mobile/ (Flutter, iOS + Android).

  lib/api/api_client.dart  JSON client for the gor API (error envelope included)
  lib/app.dart             app shell with gor: markers — resources inject their nav here

  New resources now also generate Dart code: model, repository,
  cubits (flutter_bloc), and list/detail/form pages.

  Run it against gor dev:  gor mobile dev
  (picks the right API_URL for the simulator, Android emulator, or a phone)
`)
	if len(existing) > 0 {
		fmt.Printf("Add the mobile code for existing resources:\n")
		for _, name := range existing {
			fmt.Printf("  gor g sync %s\n", name)
		}
	}
	if HasAuth(root) {
		if err := MobileAuth(root, project, force); err != nil {
			return err
		}
	} else {
		fmt.Println("\nNote: --protected resources need auth (`gor g auth`); generating auth adds\nthe mobile login flow automatically.")
	}
	return nil
}

// HasMobileAuth reports whether the mobile app has the auth client.
func HasMobileAuth(root string) bool {
	return render.Exists(filepath.Join(root, "mobile", "lib", "auth", "session_cubit.dart"))
}

// MobileAuth generates the Flutter auth client — secure token storage,
// session cubit, auth gate, login/register/account pages — and wires the
// app shell behind the gate. `g auth` calls it when mobile exists and
// `g mobile` when auth exists, so generation order doesn't matter.
func MobileAuth(root, dartProject string, force bool) error {
	data := mobileData{AppName: dartProject, Human: fields.Humanize(dartProject)}
	authDir := filepath.Join("mobile", "lib", "auth")
	files := []plannedFile{
		{"mobile/auth/auth_user.dart.tmpl", filepath.Join(authDir, "auth_user.dart")},
		{"mobile/auth/auth_repository.dart.tmpl", filepath.Join(authDir, "auth_repository.dart")},
		{"mobile/auth/session_cubit.dart.tmpl", filepath.Join(authDir, "session_cubit.dart")},
		{"mobile/auth/auth_gate.dart.tmpl", filepath.Join(authDir, "auth_gate.dart")},
		{"mobile/auth/login_page.dart.tmpl", filepath.Join(authDir, "login_page.dart")},
		{"mobile/auth/register_page.dart.tmpl", filepath.Join(authDir, "register_page.dart")},
		{"mobile/auth/account_page.dart.tmpl", filepath.Join(authDir, "account_page.dart")},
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
		content, err := render.File(f.template, data)
		if err != nil {
			return err
		}
		if err := render.Write(filepath.Join(root, f.path), content, force); err != nil {
			return err
		}
		fmt.Printf("  create  %s\n", f.path)
	}

	fmt.Println("  run     flutter pub add flutter_secure_storage")
	if err := run.CommandQuiet(filepath.Join(root, "mobile"), "flutter", "pub", "add", "flutter_secure_storage"); err != nil {
		return err
	}

	// The smoke test gor wrote at scaffold time expects the home screen;
	// behind the gate the app opens on login, so gor replaces its own test.
	test, err := render.File("mobile/auth/widget_test.dart.tmpl", data)
	if err != nil {
		return err
	}
	if err := render.Write(filepath.Join(root, "mobile", "test", "widget_test.dart"), test, true); err != nil {
		return err
	}
	fmt.Println("  update  mobile/test/widget_test.dart (expects the login page now)")

	if err := wireMobileAuth(root, data); err != nil {
		return err
	}

	// Apps whose internal/auth predates bearer-token support need the
	// server side updated too; detect by the helper the new templates add.
	mw := filepath.Join(root, "internal", "auth", "middleware.go")
	if raw, err := os.ReadFile(mw); err == nil && !strings.Contains(string(raw), "requestToken") {
		fmt.Println("\n  warning: internal/auth was generated by an older gor and has no bearer-token\n" +
			"  support — the mobile client cannot sign in until it does. If you have not\n" +
			"  edited internal/auth, regenerate it with `gor g auth --force`; otherwise add\n" +
			"  the Authorization: Bearer path and tokenAuth responses yourself (docs/mobile.md).")
	}

	fmt.Print(`
Mobile auth generated: the app opens on a login page and keeps the session
token in the platform keychain/keystore. Sessions are the same server rows
the web cookie uses (sign-out revokes, expiry slides).
`)
	return nil
}

// wireMobileAuth wraps the home screen in the AuthGate and adds the
// Account nav tile.
func wireMobileAuth(root string, data mobileData) error {
	appDart := filepath.Join(root, "mobile", "lib", "app.dart")

	imports, err := render.File("mobile/auth/imports.tmpl", data)
	if err != nil {
		return err
	}
	if _, err := inject.InsertBefore(appDart, "// gor:imports", strings.TrimRight(string(imports), "\n")); err != nil {
		return err
	}
	nav, err := render.File("mobile/auth/nav.tmpl", data)
	if err != nil {
		return err
	}
	changed, err := inject.InsertBefore(appDart, "// gor:nav", strings.TrimRight(string(nav), "\n"))
	if err != nil {
		return err
	}
	if changed {
		fmt.Println("  inject  mobile/lib/app.dart")
	}

	raw, err := os.ReadFile(appDart)
	if err != nil {
		return err
	}
	content := string(raw)
	if strings.Contains(content, "AuthGate(") {
		return nil // already gated
	}
	const home = "home: const HomeScreen(),"
	if !strings.Contains(content, home) {
		fmt.Println("  warning: could not find `home: const HomeScreen(),` in mobile/lib/app.dart —\n" +
			"  wrap your home widget yourself: home: const AuthGate(home: HomeScreen()),")
		return nil
	}
	content = strings.Replace(content, home, "home: const AuthGate(home: HomeScreen()),", 1)
	if err := os.WriteFile(appDart, []byte(content), 0o644); err != nil {
		return err
	}
	fmt.Println("  update  mobile/lib/app.dart (home is now behind the AuthGate)")
	return nil
}

// wireMobileNav injects a resource's import and nav tile into the mobile
// app shell.
func wireMobileNav(root string, r Resource) error {
	appDart := filepath.Join(root, "mobile", "lib", "app.dart")

	importLine, err := render.File("resource/snippets/mobile_imports.tmpl", r)
	if err != nil {
		return err
	}
	if _, err := inject.InsertBefore(appDart, "// gor:imports", strings.TrimSpace(string(importLine))); err != nil {
		return err
	}
	nav, err := render.File("resource/snippets/mobile_nav.tmpl", r)
	if err != nil {
		return err
	}
	changed, err := inject.InsertBefore(appDart, "// gor:nav", strings.TrimRight(string(nav), "\n"))
	if err != nil {
		return err
	}
	if changed {
		fmt.Println("  inject  mobile/lib/app.dart")
	}
	return nil
}
