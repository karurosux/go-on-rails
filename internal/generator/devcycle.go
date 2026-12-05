package generator

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/karurosux/go-on-rails/internal/project"
	"github.com/karurosux/go-on-rails/internal/render"
)

// DevCycle installs the verification-first development cycle: a feature map
// agents use to drive the real app, verify targets in the Makefile, and the
// cycle section in AGENTS.md. New scaffolds ship the Makefile/AGENTS.md
// parts already; this generator exists so older apps can be retrofitted,
// and both paths share the feature map.
func DevCycle(root, appName string, force bool) error {
	data := struct {
		AppName   string
		HasMobile bool
		HasAuth   bool
	}{AppName: appName, HasMobile: HasMobile(root), HasAuth: HasAuth(root)}

	path := filepath.Join("docs", "feature-map.md")
	if !force && render.Exists(filepath.Join(root, path)) {
		fmt.Printf("  keep    %s (exists; --force overwrites)\n", path)
	} else {
		content, err := render.File("devcycle/feature-map.md.tmpl", data)
		if err != nil {
			return err
		}
		if err := render.Write(filepath.Join(root, path), content, true); err != nil {
			return err
		}
		fmt.Printf("  create  %s\n", path)
	}

	// Makefile: append the verify targets unless they are already there.
	mk, err := render.File("devcycle/snippets/makefile.tmpl", data)
	if err != nil {
		return err
	}
	changed, err := appendUnlessPresent(filepath.Join(root, "Makefile"), "test-all:", string(mk))
	if err != nil {
		return err
	}
	if changed {
		fmt.Println("  append  Makefile")
	}

	// AGENTS.md: upgrade the plain verify section to the cycle section, or
	// append it when no verify section exists yet.
	section, err := render.File("devcycle/snippets/agents-section.md.tmpl", data)
	if err != nil {
		return err
	}
	changed, err = upsertSection(filepath.Join(root, "AGENTS.md"),
		"## Verify your changes", "devcycle-section v2", string(section))
	if err != nil {
		return err
	}
	if changed {
		fmt.Println("  update  AGENTS.md")
	}

	if err := installGuards(root, force); err != nil {
		return err
	}

	if err := installWebE2E(root, appName, force); err != nil {
		return err
	}

	if data.HasMobile {
		if err := installMobileE2E(root, appName, force); err != nil {
			return err
		}
	}

	m, err := loadManifest(root)
	if err != nil {
		return err
	}
	m.DevCycle = "v1"
	if err := m.save(root); err != nil {
		return err
	}

	fmt.Print(`
Development cycle installed. Fill docs/feature-map.md with the app's real
routes and flows — it is how agents verify changes against the running app.
`)
	return nil
}

// installGuards writes the guard mechanism, both halves:
//   - result guards: a guards/ package of deterministic checks over the
//     source tree, run by `go test ./...` (and therefore make test-all);
//   - action guards: rules about what tool calls an AI may make, enforced
//     by a PreToolUse hook (guards/hook) registered in .claude/settings.json
//     so forbidden edits and commands are refused before they happen.
//
// The result-guard set ships empty — guards are added as corrections
// happen, in guards/rules.go. The action set ships with defaults that
// protect the enforcement layer itself (guards/actions.go).
func installGuards(root string, force bool) error {
	module, err := project.Module(root)
	if err != nil {
		return err
	}
	data := struct{ Module string }{Module: module}

	files := []struct{ tmpl, dest string }{
		{"devcycle/guards/guards.go.tmpl", filepath.Join("guards", "guards.go")},
		{"devcycle/guards/rules.go.tmpl", filepath.Join("guards", "rules.go")},
		{"devcycle/guards/guards_test.go.tmpl", filepath.Join("guards", "guards_test.go")},
		{"devcycle/guards/actions.go.tmpl", filepath.Join("guards", "actions.go")},
		{"devcycle/guards/hook-main.go.tmpl", filepath.Join("guards", "hook", "main.go")},
	}
	for _, f := range files {
		if !force && render.Exists(filepath.Join(root, f.dest)) {
			fmt.Printf("  keep    %s\n", f.dest)
			continue
		}
		content, err := render.File(f.tmpl, data)
		if err != nil {
			return err
		}
		if err := render.Write(filepath.Join(root, f.dest), content, true); err != nil {
			return err
		}
		fmt.Printf("  create  %s\n", f.dest)
	}
	return mergeHookSettings(root)
}

// hookCommand runs the action-guard hook; its presence in the settings
// file is the idempotency sentinel.
const hookCommand = "go run ./guards/hook"

// mergeHookSettings registers the PreToolUse guard hook in the project's
// .claude/settings.json, preserving whatever else the file holds.
func mergeHookSettings(root string) error {
	path := filepath.Join(root, ".claude", "settings.json")
	settings := map[string]any{}
	if raw, err := os.ReadFile(path); err == nil && len(strings.TrimSpace(string(raw))) > 0 {
		if strings.Contains(string(raw), hookCommand) {
			return nil
		}
		if err := json.Unmarshal(raw, &settings); err != nil {
			return fmt.Errorf("parsing %s: %w", path, err)
		}
	}
	hooks, _ := settings["hooks"].(map[string]any)
	if hooks == nil {
		hooks = map[string]any{}
	}
	pre, _ := hooks["PreToolUse"].([]any)
	pre = append(pre, map[string]any{
		"matcher": "Edit|Write|NotebookEdit|Bash",
		"hooks":   []any{map[string]any{"type": "command", "command": hookCommand}},
	})
	hooks["PreToolUse"] = pre
	settings["hooks"] = hooks
	out, err := json.MarshalIndent(settings, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(path, append(out, '\n'), 0o644); err != nil {
		return err
	}
	fmt.Println("  update  .claude/settings.json (PreToolUse guard hook)")
	return nil
}

// installWebE2E writes the Playwright harness: a config that targets the
// running dev server, a boot smoke spec, a sign-in spec against the seeded
// account (with auth), the seed script, and the web-e2e Makefile target.
// Installing @playwright/test and its browser stays manual and is printed
// as next steps.
func installWebE2E(root, appName string, force bool) error {
	data := struct {
		AppName       string
		HasAuth       bool
		HasAuthEmails bool
	}{
		AppName:       appName,
		HasAuth:       HasAuth(root),
		HasAuthEmails: render.Exists(filepath.Join(root, "internal", "auth", "emails.go")),
	}

	files := []struct {
		tmpl, dest string
		when       bool
	}{
		{"devcycle/web/playwright.config.ts.tmpl", filepath.Join("web", "playwright.config.ts"), true},
		{"devcycle/web/smoke.spec.ts.tmpl", filepath.Join("web", "e2e", "smoke.spec.ts"), true},
		{"devcycle/web/signin.spec.ts.tmpl", filepath.Join("web", "e2e", "signin.spec.ts"), data.HasAuth},
		{"devcycle/mobile/e2e-seed.sh.tmpl", filepath.Join("scripts", "e2e-seed.sh"), data.HasAuth},
	}
	for _, f := range files {
		if !f.when {
			continue
		}
		if !force && render.Exists(filepath.Join(root, f.dest)) {
			fmt.Printf("  keep    %s\n", f.dest)
			continue
		}
		content, err := render.File(f.tmpl, data)
		if err != nil {
			return err
		}
		if err := render.Write(filepath.Join(root, f.dest), content, true); err != nil {
			return err
		}
		fmt.Printf("  create  %s\n", f.dest)
	}
	if data.HasAuth {
		if err := os.Chmod(filepath.Join(root, "scripts", "e2e-seed.sh"), 0o755); err != nil && !os.IsNotExist(err) {
			return err
		}
	}

	// Makefile: the web-e2e target.
	mk, err := render.File("devcycle/web/makefile-web-e2e.tmpl", data)
	if err != nil {
		return err
	}
	changed, err := appendUnlessPresent(filepath.Join(root, "Makefile"), "web-e2e:", string(mk))
	if err != nil {
		return err
	}
	if changed {
		fmt.Println("  append  Makefile (web-e2e)")
	}

	// web/.gitignore: Playwright artifacts.
	changed, err = appendUnlessPresent(filepath.Join(root, "web", ".gitignore"),
		"playwright-report/", "\n# Playwright\ntest-results/\nplaywright-report/\n")
	if err != nil {
		return err
	}
	if changed {
		fmt.Println("  append  web/.gitignore")
	}

	fmt.Print(`
Web E2E (Playwright) scaffolded. One-time setup still needed:

  1. cd web && npm install -D @playwright/test
  2. cd web && npx playwright install chromium
  3. Run it: make dev (in another terminal), then make web-e2e
`)
	return nil
}

// installMobileE2E writes the Patrol harness: smoke/sign-in tests, the seed
// script, the iOS UI-test-target script, Android instrumentation, the
// pubspec patrol block and the mobile-e2e Makefile target. The one-time
// native setup (patrol_cli, pod target, ruby script) stays manual and is
// printed as next steps.
func installMobileE2E(root, appName string, force bool) error {
	data := struct {
		AppName        string
		DartPackage    string
		AndroidPackage string
		IOSBundleID    string
		HasMobileAuth  bool
		HasAuthEmails  bool
	}{
		AppName:        appName,
		DartPackage:    dartPackageName(root),
		AndroidPackage: androidPackage(root),
		IOSBundleID:    iosBundleID(root),
		HasMobileAuth:  HasMobileAuth(root),
		HasAuthEmails:  render.Exists(filepath.Join(root, "internal", "auth", "emails.go")),
	}

	files := []struct {
		tmpl, dest string
		when       bool
	}{
		{"devcycle/mobile/smoke_test.dart.tmpl", filepath.Join("mobile", "patrol_test", "smoke_test.dart"), true},
		{"devcycle/mobile/helpers.dart.tmpl", filepath.Join("mobile", "patrol_test", "helpers.dart"), data.HasMobileAuth},
		{"devcycle/mobile/signin_flow_test.dart.tmpl", filepath.Join("mobile", "patrol_test", "signin_flow_test.dart"), data.HasMobileAuth},
		{"devcycle/mobile/e2e-seed.sh.tmpl", filepath.Join("scripts", "e2e-seed.sh"), data.HasMobileAuth},
		{"devcycle/mobile/RunnerUITests.m.tmpl", filepath.Join("mobile", "ios", "RunnerUITests", "RunnerUITests.m"), true},
		{"devcycle/mobile/add_ios_uitests_target.rb.tmpl", filepath.Join("mobile", "scripts", "add_ios_uitests_target.rb"), true},
		{"devcycle/mobile/MainActivityTest.java.tmpl", filepath.Join("mobile", "android", "app", "src", "androidTest", "java", filepath.Join(strings.Split(data.AndroidPackage, ".")...), "MainActivityTest.java"), data.AndroidPackage != ""},
	}
	for _, f := range files {
		if !f.when {
			continue
		}
		if !force && render.Exists(filepath.Join(root, f.dest)) {
			fmt.Printf("  keep    %s\n", f.dest)
			continue
		}
		content, err := render.File(f.tmpl, data)
		if err != nil {
			return err
		}
		if err := render.Write(filepath.Join(root, f.dest), content, true); err != nil {
			return err
		}
		fmt.Printf("  create  %s\n", f.dest)
	}
	if err := os.Chmod(filepath.Join(root, "scripts", "e2e-seed.sh"), 0o755); err != nil && !os.IsNotExist(err) {
		return err
	}

	// pubspec: the patrol config block.
	block, err := render.File("devcycle/mobile/pubspec-patrol.tmpl", data)
	if err != nil {
		return err
	}
	changed, err := appendUnlessPresent(filepath.Join(root, "mobile", "pubspec.yaml"), "\npatrol:", string(block))
	if err != nil {
		return err
	}
	if changed {
		fmt.Println("  append  mobile/pubspec.yaml")
	}

	// Makefile: the mobile-e2e target.
	mk, err := render.File("devcycle/mobile/makefile-e2e.tmpl", data)
	if err != nil {
		return err
	}
	changed, err = appendUnlessPresent(filepath.Join(root, "Makefile"), "mobile-e2e:", string(mk))
	if err != nil {
		return err
	}
	if changed {
		fmt.Println("  append  Makefile (mobile-e2e)")
	}

	fmt.Print(`
Mobile E2E (Patrol) scaffolded. One-time setup still needed:

  1. dart pub global activate patrol_cli
  2. cd mobile && flutter pub add dev:patrol
  3. cd mobile && ruby scripts/add_ios_uitests_target.rb   (needs CocoaPods' xcodeproj gem)
  4. In mobile/ios/Podfile, inside target 'Runner', add:
       target 'RunnerUITests' do
         inherit! :complete
       end
     then: cd mobile/ios && pod install
  5. Run it: make dev (in another terminal), then make mobile-e2e

Camera note: the simulator has no camera. If a flow needs photos, gate the
capture code on: const bool kFakeCamera = bool.fromEnvironment('FAKE_CAMERA');
and produce a generated image when it is set — make mobile-e2e already
builds with --dart-define=FAKE_CAMERA=true.
`)
	return nil
}

// dartPackageName reads the `name:` from mobile/pubspec.yaml.
func dartPackageName(root string) string {
	raw, err := os.ReadFile(filepath.Join(root, "mobile", "pubspec.yaml"))
	if err != nil {
		return "app"
	}
	for _, line := range strings.Split(string(raw), "\n") {
		if strings.HasPrefix(line, "name:") {
			return strings.TrimSpace(strings.TrimPrefix(line, "name:"))
		}
	}
	return "app"
}

// androidPackage finds MainActivity's package under mobile/android.
func androidPackage(root string) string {
	var pkg string
	base := filepath.Join(root, "mobile", "android", "app", "src", "main")
	_ = filepath.Walk(base, func(path string, info os.FileInfo, err error) error {
		if err != nil || pkg != "" || info.IsDir() {
			return nil
		}
		if filepath.Base(path) != "MainActivity.kt" && filepath.Base(path) != "MainActivity.java" {
			return nil
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return nil
		}
		for _, line := range strings.Split(string(raw), "\n") {
			if strings.HasPrefix(strings.TrimSpace(line), "package ") {
				pkg = strings.Trim(strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(line), "package ")), ";")
				return nil
			}
		}
		return nil
	})
	return pkg
}

var bundleIDRe = regexp.MustCompile(`PRODUCT_BUNDLE_IDENTIFIER = ([^;\s]+);`)

// iosBundleID reads the Runner target's bundle id from the Xcode project.
func iosBundleID(root string) string {
	raw, err := os.ReadFile(filepath.Join(root, "mobile", "ios", "Runner.xcodeproj", "project.pbxproj"))
	if err != nil {
		return "com.example.app"
	}
	for _, m := range bundleIDRe.FindAllStringSubmatch(string(raw), -1) {
		id := m[1]
		if !strings.Contains(id, "RunnerTests") && !strings.Contains(id, "RunnerUITests") {
			return id
		}
	}
	return "com.example.app"
}

// appendUnlessPresent appends block to the file unless sentinel already
// appears in it. The file is created when missing.
func appendUnlessPresent(path, sentinel, block string) (bool, error) {
	raw, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		return false, err
	}
	if strings.Contains(string(raw), sentinel) {
		return false, nil
	}
	if len(raw) > 0 && !strings.HasSuffix(string(raw), "\n") {
		raw = append(raw, '\n')
	}
	return true, os.WriteFile(path, append(raw, []byte(block)...), 0o644)
}

// upsertSection replaces the markdown section that starts at the line
// beginning with header (up to the next "## " heading) with content, or
// appends content when no such section exists. A section already containing
// sentinel is left alone.
func upsertSection(path, header, sentinel, content string) (bool, error) {
	content = strings.TrimRight(content, "\n") + "\n"
	raw, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		return false, err
	}
	text := string(raw)

	start := -1
	for _, idx := range []int{strings.Index(text, "\n" + header), strings.Index(text, header)} {
		if idx == 0 || (idx > 0 && text[idx] == '\n') {
			start = idx
			break
		}
	}
	if start == -1 {
		if len(text) > 0 && !strings.HasSuffix(text, "\n") {
			text += "\n"
		}
		return true, os.WriteFile(path, []byte(text+"\n"+content), 0o644)
	}
	if start > 0 {
		start++ // skip the leading newline
	}
	end := strings.Index(text[start+1:], "\n## ")
	if end == -1 {
		end = len(text)
	} else {
		end = start + 1 + end + 1 // keep the newline before the next heading
	}
	if strings.Contains(text[start:end], sentinel) {
		return false, nil
	}
	return true, os.WriteFile(path, []byte(text[:start]+content+text[end:]), 0o644)
}
