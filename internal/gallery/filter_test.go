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

func TestFilterInteractivePreviewAndCompiledExamples(t *testing.T) {
	var demo filterDemo
	tt := newGalleryTester(t, func() {
		ui.Column().Style(s.Width(s.Fill)).Children(func() {
			renderFilter(&demo, 0)
			filterSettings(&demo)
		})
	}, 800, 700)
	tt.SetLocale("en")
	click := func(role ui.AccessRole, label string) {
		t.Helper()
		a, ok := tt.AccessByRole(role, label)
		if !ok {
			t.Fatalf("missing %v %q", role, label)
		}
		tt.ClickAt(a.Bounds.Center())
		tt.Advance(time.Second)
	}
	click(ui.RoleButton, "Add filter")
	click(ui.RoleMenuItem, "Project")
	click(ui.RoleMenuItemRadio, "Atlas · Research workspace")
	hasProject := false
	for _, cond := range demo.Conditions {
		if cond.Field == "project" && len(cond.Values) == 1 && cond.Values[0] == "p1" {
			hasProject = true
		}
	}
	if !hasProject {
		t.Fatalf("selected condition did not reach live state: %+v", demo.Conditions)
	}
	click(ui.RoleButton, "Clear all")
	if len(demo.Conditions) != 0 {
		t.Fatalf("clear left stale predicates: %+v", demo.Conditions)
	}
	click(ui.RoleButton, "Replace conditions")
	if len(demo.Conditions) != 1 || demo.Conditions[0].Field != "project" || demo.Revision.Peek() != 1 {
		t.Fatalf("host replacement/revision did not update live state: rev=%d conds=%+v", demo.Revision.Peek(), demo.Conditions)
	}
	click(ui.RoleButton, "Refresh project options")
	if !demo.Retired.Peek() || len(demo.Conditions) != 1 || demo.Conditions[0].Values[0] != "p1" {
		t.Fatalf("dynamic options refresh broke state: retired=%v conds=%+v", demo.Retired.Peek(), demo.Conditions)
	}

	st := New()
	defer st.Close()
	if browserUsage()["filter"] != compiledExample("Filter-01") {
		t.Fatal("generic usage differs from compiled Filter-01 example")
	}
	for index, formCode := range filterCodes {
		entry, ok := LookupCatalogCode(formCode)
		if !ok {
			t.Fatalf("missing %s", formCode)
		}
		want := compiledExample(formCode)
		for _, lang := range []string{"zh-Hans", "en"} {
			st.locale = lang
			detail := entry.sections(st)
			if detail.BuildCode != nil || detail.resolveCode() != want {
				t.Fatalf("%s (%s) expected static compiled example", formCode, lang)
			}
		}
		wantStacked := "Stacked:   false"
		if index == 1 {
			wantStacked = "Stacked:   true"
		}
		if !strings.Contains(want, wantStacked) || strings.Contains(want, "filter.CascadingMenu") != (index == 2) {
			t.Fatalf("form %s compiled example diverges from its layout:\n%s", formCode, want)
		}
		if _, err := parser.ParseFile(token.NewFileSet(), "usage.go", "package example\nfunc example() {\n"+want+"\n}", 0); err != nil {
			t.Fatal(err)
		}
	}
}

func TestFilterSidebarResults(t *testing.T) {
	st := New()
	defer st.Close()
	st.ComponentsOnly = true
	st.RestoreBrowserLocation("#components/Filter-02")
	tt := newGalleryTester(t, st.View, 1440, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	check := func(summary, row string) {
		t.Helper()
		if !tt.HasText(summary) || !tt.HasText(row) {
			t.Fatalf("missing %q or %q for %+v", summary, row, st.Filters.Forms[1].Conditions)
		}
	}
	check("Runs · 2 of 5", "#103 · Orion · Running")
	mustClick(t, tt, "Add filter")
	mustClick(t, tt, "Project")
	mustClick(t, tt, "Atlas · Research workspace")
	check("Runs · 1 of 5", "#105 · Nova · Running")
	if tt.HasText("#103 · Orion · Running") {
		t.Fatal("narrowing the project left an unmatched run visible")
	}
	mustClick(t, tt, "Add filter")
	mustClick(t, tt, "Run status")
	mustClick(t, tt, "Idle")
	check("Runs · 0 of 5", "No runs match these filters.")
	mustClick(t, tt, "Refresh project options")
	if !tt.HasText(filterCopy("en", "filterDemoUnavailable")) || tt.HasText("No runs match these filters.") {
		t.Fatal("unavailable project was treated as a valid empty query")
	}
	mustClick(t, tt, "Refresh project options")
	check("Runs · 0 of 5", "No runs match these filters.")
	mustClick(t, tt, "Clear all")
	check("Runs · 5 of 5", "#101 · Nova · Idle")
	mustClick(t, tt, "Replace conditions")
	check("Runs · 2 of 5", "#102 · Local program · Failed")
	mustClick(t, tt, "Refresh project options")
	if !tt.HasText(filterCopy("en", "filterDemoUnavailable")) || tt.HasText("#102 · Local program · Failed") {
		t.Fatal("unavailable project did not suspend results")
	}
	mustClick(t, tt, "Refresh project options")
	check("Runs · 2 of 5", "#102 · Local program · Failed")
	tt.SetLocale("zh-Hans")
	check("运行记录 · 2 / 5", "#102 · 本地程序 · 失败")
}

func TestFilterStageTitlesDoNotRepeatPageHeading(t *testing.T) {
	s := New()
	defer s.Close()
	for _, code := range []string{"Filter-01", "Filter-03"} {
		entry, ok := LookupCatalogCode(code)
		if !ok {
			t.Fatalf("missing %s", code)
		}
		for _, lang := range []string{"en", "zh-Hans"} {
			s.locale = lang
			detail := entry.sections(s)
			if len(detail.Stages) != 1 {
				t.Fatalf("%s (%s): expected 1 stage, got %d", code, lang, len(detail.Stages))
			}
			got := detail.Stages[0].Title
			if !strings.Contains(got, galleryText(lang, "filterDemoProject")) {
				t.Fatalf("%s (%s): missing project field cue in %q", code, lang, got)
			}
			if strings.EqualFold(got, catalogText(lang, entry, "name")) {
				t.Fatalf("%s (%s): stage title %q repeats page heading", code, lang, got)
			}
			if got == catalogText(lang, entry, "purpose") {
				t.Fatalf("%s (%s): stage title leaked catalog purpose %q", code, lang, got)
			}
		}
	}
}
