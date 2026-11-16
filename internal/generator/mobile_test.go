package generator

import (
	"strings"
	"testing"

	"github.com/karurosux/go-on-rails/internal/render"
)

func TestDartProjectName(t *testing.T) {
	for in, want := range map[string]string{
		"myapp":    "myapp",
		"my-app":   "my_app",
		"My.App":   "myapp",
		"1shop":    "app_1shop",
		"-":        "app_",
		"blog_api": "blog_api",
	} {
		if got := DartProjectName(in); got != want {
			t.Errorf("DartProjectName(%q) = %q, want %q", in, got, want)
		}
	}
}

// TestMobileScaffoldTemplatesRender renders the mobile app shell templates.
func TestMobileScaffoldTemplatesRender(t *testing.T) {
	data := mobileData{AppName: "myapp", Human: "Myapp"}
	for _, tmpl := range []string{
		"mobile/main.dart.tmpl",
		"mobile/app.dart.tmpl",
		"mobile/api_client.dart.tmpl",
		"mobile/widget_test.dart.tmpl",
		"mobile/auth/auth_user.dart.tmpl",
		"mobile/auth/auth_repository.dart.tmpl",
		"mobile/auth/session_cubit.dart.tmpl",
		"mobile/auth/auth_gate.dart.tmpl",
		"mobile/auth/login_page.dart.tmpl",
		"mobile/auth/register_page.dart.tmpl",
		"mobile/auth/account_page.dart.tmpl",
		"mobile/auth/imports.tmpl",
		"mobile/auth/nav.tmpl",
		"mobile/auth/widget_test.dart.tmpl",
	} {
		out, err := render.File(tmpl, data)
		if err != nil {
			t.Errorf("%s: %v", tmpl, err)
			continue
		}
		if strings.Contains(string(out), "<no value>") {
			t.Errorf("%s: rendered a missing template variable (<no value>)", tmpl)
		}
	}
	app, err := render.File("mobile/app.dart.tmpl", data)
	if err != nil {
		t.Fatal(err)
	}
	for _, marker := range []string{"// gor:imports", "// gor:nav"} {
		if !strings.Contains(string(app), marker) {
			t.Errorf("app.dart.tmpl is missing the %s marker", marker)
		}
	}
}

// TestMobileResourceTemplatesRender renders every Dart resource template
// with the full field set and with a single field.
func TestMobileResourceTemplatesRender(t *testing.T) {
	for _, single := range []bool{false, true} {
		fs := sampleFields(t)
		if single {
			fs = fs[:1]
		}
		r := BuildResource("myapp", "blog_post", fs, false)
		r.Mobile = true
		for _, tmpl := range []string{
			"resource/mobile/model.dart.tmpl",
			"resource/mobile/repository.dart.tmpl",
			"resource/mobile/list_cubit.dart.tmpl",
			"resource/mobile/form_cubit.dart.tmpl",
			"resource/mobile/list_page.dart.tmpl",
			"resource/mobile/detail_page.dart.tmpl",
			"resource/mobile/form_page.dart.tmpl",
			"resource/snippets/mobile_imports.tmpl",
			"resource/snippets/mobile_nav.tmpl",
		} {
			out, err := render.File(tmpl, r)
			if err != nil {
				t.Errorf("single=%v %s: %v", single, tmpl, err)
				continue
			}
			if strings.Contains(string(out), "<no value>") {
				t.Errorf("single=%v %s: rendered a missing template variable (<no value>)", single, tmpl)
			}
		}
	}
}

func TestDartFieldExpressions(t *testing.T) {
	r := BuildResource("myapp", "blog_post", sampleFields(t), false)

	title := r.Fields[0] // title:string
	if title.DartType != "String" || title.DartFrom != "json['title'] as String" {
		t.Errorf("string field mapped wrong: %+v", title)
	}
	views := r.Fields[2] // views:int
	if views.DartType != "int" || views.DartFrom != "(json['views'] as num).toInt()" {
		t.Errorf("int field mapped wrong: %+v", views)
	}
	if views.DartGet != "int.tryParse(_viewsController.text) ?? 0" {
		t.Errorf("int DartGet = %q", views.DartGet)
	}
	published := r.Fields[4] // published:bool
	if published.DartShow != "item.published ? 'Yes' : 'No'" || published.DartGet != "_published" {
		t.Errorf("bool field mapped wrong: %+v", published)
	}
	ts := r.Fields[6] // published_at:timestamp
	if ts.DartType != "DateTime" || ts.DartFrom != "DateTime.parse(json['publishedAt'] as String)" {
		t.Errorf("timestamp field mapped wrong: %+v", ts)
	}
	if ts.DartTo != "publishedAt.toUtc().toIso8601String()" {
		t.Errorf("timestamp DartTo = %q", ts.DartTo)
	}
	author := r.Fields[8] // author:references
	if author.DartType != "String" || author.DartFrom != "json['authorId'] as String" {
		t.Errorf("references field mapped wrong: %+v", author)
	}
}

// TestPlanFilesMobile pins which files a mobile-enabled resource generates.
func TestPlanFilesMobile(t *testing.T) {
	r := BuildResource("myapp", "post", sampleFields(t), false)
	r.Mobile = true

	paths := func(opts Options) map[string]bool {
		out := map[string]bool{}
		for _, f := range planFiles(r, opts, "") {
			out[f.path] = true
		}
		return out
	}

	full := paths(Options{})
	for _, want := range []string{
		"mobile/lib/features/posts/post.dart",
		"mobile/lib/features/posts/posts_repository.dart",
		"mobile/lib/features/posts/posts_cubit.dart",
		"mobile/lib/features/posts/post_form_cubit.dart",
		"mobile/lib/features/posts/posts_list_page.dart",
		"mobile/lib/features/posts/post_detail_page.dart",
		"mobile/lib/features/posts/post_form_page.dart",
	} {
		if !full[want] {
			t.Errorf("planFiles missing %s", want)
		}
	}

	headless := paths(Options{Headless: true})
	if !headless["mobile/lib/features/posts/posts_cubit.dart"] {
		t.Error("headless should keep the cubits")
	}
	if headless["mobile/lib/features/posts/posts_list_page.dart"] {
		t.Error("headless should not generate mobile pages")
	}
}
