package generator

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/karurosux/go-on-rails/internal/render"
)

// The retrofit edits must be idempotent: a second run leaves one copy.
func TestDevCycleRetrofitIdempotent(t *testing.T) {
	dir := t.TempDir()

	mk := filepath.Join(dir, "Makefile")
	os.WriteFile(mk, []byte("test:\n\tgo test ./...\n"), 0o644)
	for i := 0; i < 2; i++ {
		if _, err := appendUnlessPresent(mk, "test-all:", "\ntest-all:\n\t$(MAKE) test\n"); err != nil {
			t.Fatal(err)
		}
	}
	raw, _ := os.ReadFile(mk)
	if got := strings.Count(string(raw), "test-all:"); got != 1 {
		t.Fatalf("Makefile has %d test-all blocks, want 1:\n%s", got, raw)
	}

	agents := filepath.Join(dir, "AGENTS.md")
	os.WriteFile(agents, []byte("# app\n\n## Verify your changes\n\nold content\n\n## Layout\n\nstuff\n"), 0o644)
	section := "## Verify your changes (the development cycle)\n\nnew content\n"
	for i := 0; i < 2; i++ {
		if _, err := upsertSection(agents, "## Verify your changes", "(the development cycle)", section); err != nil {
			t.Fatal(err)
		}
	}
	raw, _ = os.ReadFile(agents)
	s := string(raw)
	if strings.Contains(s, "old content") {
		t.Fatalf("old verify section survived:\n%s", s)
	}
	if got := strings.Count(s, "(the development cycle)"); got != 1 {
		t.Fatalf("cycle section appears %d times, want 1:\n%s", got, s)
	}
	if !strings.Contains(s, "## Layout") {
		t.Fatalf("following section lost:\n%s", s)
	}

	// No verify section at all -> appended once.
	bare := filepath.Join(dir, "BARE.md")
	os.WriteFile(bare, []byte("# app\n"), 0o644)
	for i := 0; i < 2; i++ {
		if _, err := upsertSection(bare, "## Verify your changes", "(the development cycle)", section); err != nil {
			t.Fatal(err)
		}
	}
	raw, _ = os.ReadFile(bare)
	if got := strings.Count(string(raw), "(the development cycle)"); got != 1 {
		t.Fatalf("appended section appears %d times, want 1:\n%s", got, raw)
	}
}

// The feature-map stub must render both with and without a mobile app, and
// the mobile-only sections must actually be conditional.
func TestDevCycleTemplatesRender(t *testing.T) {
	for _, hasMobile := range []bool{false, true} {
		data := struct {
			AppName   string
			HasMobile bool
		}{AppName: "sample", HasMobile: hasMobile}

		out, err := render.File("devcycle/feature-map.md.tmpl", data)
		if err != nil {
			t.Fatalf("render feature-map (mobile=%v): %v", hasMobile, err)
		}
		s := string(out)
		if !strings.Contains(s, "# Feature map") {
			t.Fatalf("feature map missing title (mobile=%v)", hasMobile)
		}
		if hasMobile != strings.Contains(s, "## Mobile app") {
			t.Fatalf("mobile section presence wrong (mobile=%v)", hasMobile)
		}
		if hasMobile != strings.Contains(s, "E2E preconditions") {
			t.Fatalf("E2E section presence wrong (mobile=%v)", hasMobile)
		}
		for _, tmpl := range []string{
			"devcycle/snippets/makefile.tmpl",
			"devcycle/snippets/agents-section.md.tmpl",
		} {
			if _, err := render.File(tmpl, data); err != nil {
				t.Fatalf("render %s (mobile=%v): %v", tmpl, hasMobile, err)
			}
		}
	}

	mobileData := struct {
		AppName        string
		DartPackage    string
		AndroidPackage string
		IOSBundleID    string
		HasMobileAuth  bool
		HasAuthEmails  bool
	}{"sample", "sample_app", "com.example.sample", "com.example.sample", true, true}
	for _, tmpl := range []string{
		"devcycle/mobile/smoke_test.dart.tmpl",
		"devcycle/mobile/helpers.dart.tmpl",
		"devcycle/mobile/signin_flow_test.dart.tmpl",
		"devcycle/mobile/e2e-seed.sh.tmpl",
		"devcycle/mobile/RunnerUITests.m.tmpl",
		"devcycle/mobile/add_ios_uitests_target.rb.tmpl",
		"devcycle/mobile/MainActivityTest.java.tmpl",
		"devcycle/mobile/makefile-e2e.tmpl",
		"devcycle/mobile/pubspec-patrol.tmpl",
	} {
		if _, err := render.File(tmpl, mobileData); err != nil {
			t.Fatalf("render %s: %v", tmpl, err)
		}
	}
}
