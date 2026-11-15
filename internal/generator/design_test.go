package generator

import (
	"strings"
	"testing"

	"github.com/karurosux/go-on-rails/internal/render"
)

// Every design/layout template must render: a missing embed pattern or a
// stray delimiter in a ported file should fail here, not in a user's app.
func TestDesignAndLayoutTemplatesRender(t *testing.T) {
	data := struct {
		AppName  string
		Wordmark string
	}{AppName: "sample", Wordmark: "SAMPLE"}

	templates := []string{
		"design/swiss/index.css.tmpl",
		"design/swiss/ui/select.tsx.tmpl",
		"design/swiss/ui/dialog.tsx.tmpl",
		"design/swiss/ui/confirm-button.tsx.tmpl",
		"design/swiss/shell/logo.tsx.tmpl",
		"design/swiss/shell/page-header.tsx.tmpl",
		"design/swiss/lib/app.ts.tmpl",
		"design/swiss/lib/use-debounced-value.ts.tmpl",
		"design/swiss/icon.svg.tmpl",
		"layout/tabs/tabs.tsx.tmpl",
		"layout/tabs/tabs-layout.tsx.tmpl",
		"layout/tabs/App.tsx.tmpl",
		"layout/tabs/DashboardHome.tsx.tmpl",
		"layout/dashboard/dashboard-layout.tsx.tmpl",
		"layout/dashboard/App.tsx.tmpl",
		"layout/dashboard/DashboardHome.tsx.tmpl",
	}
	for _, name := range templates {
		out, err := render.FileDelims(name, data)
		if err != nil {
			t.Fatalf("render %s: %v", name, err)
		}
		if strings.Contains(string(out), "[[") {
			t.Fatalf("render %s: unrendered [[ ]] action left in output", name)
		}
	}

	// The parameterized ones actually interpolate.
	out, err := render.FileDelims("design/swiss/lib/app.ts.tmpl", data)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(out), `"SAMPLE"`) {
		t.Fatalf("app.ts.tmpl did not interpolate the wordmark: %s", out)
	}

	// The tabs engine template keeps its extension marker.
	out, err = render.FileDelims("layout/tabs/tabs.tsx.tmpl", data)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(out), "// gor:tab-types") {
		t.Fatal("tabs.tsx.tmpl lost the gor:tab-types marker")
	}
}
