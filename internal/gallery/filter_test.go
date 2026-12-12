package gallery

import (
	"go/parser"
	"go/token"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestFilterCatalogLocalizesByStableSlug(t *testing.T) {
	for code, want := range map[string]string{
		"Filter-01": "Click a field, then select a finite value to apply an AND filter.",
		"Filter-02": "Wrap readable filter chips and use the same two-step menu in a narrow sidebar.",
		"Filter-03": "Keep fields visible while hovering into an adjacent value submenu.",
	} {
		entry, ok := LookupCatalogCode(code)
		if !ok {
			t.Fatal(code)
		}
		if got := catalogText("en", entry, "purpose"); got != want {
			t.Fatalf("%s English purpose = %q", code, got)
		}
		if got := catalogText("zh-Hans", entry, "purpose"); got == want || got == "" {
			t.Fatalf("%s missing Chinese purpose", code)
		}
	}
}

func TestFilterSourceTracksInteractiveEdits(t *testing.T) {
	var demo filterDemo
	var boundSource string
	tt := newGalleryTester(t, func() {
		ui.Column().Style(s.Width(s.Fill)).Children(func() {
			renderFilter(&demo, 0)
			filterSettings(&demo)
			c := ui.Current()
			ui.Watch(func() string { return demo.source(0, c.Locale()) }, func(code, _ string) { boundSource = code })
		})
	}, 800, 700)
	tt.SetLocale("en")
	initial := demo.source(0, "en")
	if browserUsage()["filter"] != initial {
		t.Fatal("generic usage differs from the live form's initial public example")
	}
	click := func(role ui.AccessRole, label string) {
		t.Helper()
		a, ok := tt.AccessByRole(role, label)
		if !ok {
			t.Fatalf("missing %v %q", role, label)
		}
		tt.ClickAt(a.Bounds.Center())
		tt.Advance(time.Second)
		if got := demo.source(0, "en"); boundSource != got {
			t.Fatalf("stale bound example after %s", label)
		}
	}
	conditions := func(source string) string { prefix, _, _ := strings.Cut(source, "fields :="); return prefix }
	click(ui.RoleButton, "Add filter")
	click(ui.RoleMenuItem, "Project")
	click(ui.RoleMenuItemRadio, "Atlas · Research workspace")
	if code := demo.source(0, "en"); !strings.Contains(conditions(code), `Field: "project"`) || code == initial {
		t.Fatal("selected condition did not reach the copied source")
	}
	click(ui.RoleButton, "Clear all")
	if strings.Contains(conditions(demo.source(0, "en")), "Field:") {
		t.Fatal("clear left stale predicates in copied source")
	}
	click(ui.RoleButton, "Replace conditions")
	code := demo.source(0, "en")
	if !strings.Contains(conditions(code), `Values: []string{"p1",}`) || !strings.Contains(code, "Revision: 1") {
		t.Fatal("host replacement/revision did not refresh source")
	}
	click(ui.RoleButton, "Refresh project options")
	code = demo.source(0, "en")
	if strings.Contains(code, "Research workspace") || !strings.Contains(conditions(code), `"p1"`) {
		t.Fatal("dynamic options were stale or removed the caller's condition")
	}
	tt.SetLocale("zh-Hans")
	if code := demo.source(0, "zh-Hans"); boundSource != code || !strings.Contains(code, "项目") || strings.Contains(code, `Label: "Project"`) {
		t.Fatal("source language did not follow the live catalog")
	}
	for index := range 3 {
		code := demo.source(index, "en")
		wantStacked := "Stacked: false"
		if index == 1 {
			wantStacked = "Stacked: true"
		}
		if !strings.Contains(code, wantStacked) || strings.Contains(code, "filter.CascadingMenu") != (index == 2) {
			t.Fatalf("form %d source diverges from its layout", index)
		}
		if _, err := parser.ParseFile(token.NewFileSet(), "usage.go", "package example\nfunc example() {\n"+code+"\n}", 0); err != nil {
			t.Fatal(err)
		}
	}
	if (&filterDemo{}).source(0, "en") != initial {
		t.Fatal("a separate instance inherited this form's source state")
	}
}

func TestFilterSourceCacheAvoidsFormattingOnUnchangedFrames(t *testing.T) {
	var demo filterDemo
	demo.source(0, "en")
	if allocations := testing.AllocsPerRun(100, func() { demo.source(0, "en") }); allocations != 0 {
		t.Fatalf("unchanged source allocated %.1f times per build", allocations)
	}
}
