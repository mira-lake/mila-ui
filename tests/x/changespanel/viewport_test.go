package changespanel_test

import (
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/x/changespanel"
)

func nestedChanges(t *testing.T) (*ui.Tester, *changespanel.State, *ui.ScrollState) {
	t.Helper()
	data := &changespanel.Data{Files: []changespanel.File{
		{Path: "a.go", NewText: "one\ntwo\nthree\nfour\nfive\nsix\nseven\neight\nnine\nten\neleven\ntwelve\n" + strings.Repeat("more\n", 25)},
		{Path: "store.go", NewText: "destination\n" + strings.Repeat("after\n", 25)},
	}, Notes: []changespanel.ReviewNote{{ID: "note", Path: "a.go", Line: 10, Body: "existing"}}}
	st := &changespanel.State{}
	st.ExpandAll(data.Files)
	page := ui.NewScrollState()
	src := ui.NewSignal(data)
	opt := changespanel.Options{
		Prefs:     &changespanel.Prefs{IndexClosed: true, WrapLines: true},
		OnAddNote: func(changespanel.ReviewNote) {},
	}
	tt := panelTester(t, func() {
		ui.ScrollView().TrackScroll(page).Style(s.Size(s.Fill)).Children(func() {
			ui.Column().Style(s.Width(s.Fill)).Children(func() {
				ui.Box().Style(s.Height(220))
				ui.Box().Style(s.Width(s.Fill), s.Height(420)).Children(func() { changespanel.Panel(st, src, opt) })
				ui.Box().Style(s.Height(800))
			})
		})
	}, 800, 700)
	tt.SetLocale("en")
	for range 5 {
		tt.Frame()
	}
	return tt, st, page
}

func openGutterDraft(t *testing.T, tt *ui.Tester, line string) {
	t.Helper()
	p := gutterPoint(t, tt, line)
	p.X = 14
	tt.MoveTo(p)
	tt.Frame()
	for _, r := range tt.AccessAll() {
		if r.Role == ui.RoleButton && strings.HasPrefix(r.Name, "Line ") {
			tt.ClickAt(r.Bounds.Center())
			tt.Frame()
			return
		}
	}
	t.Fatalf("missing comment action on %s", line)
}

func TestDraftStaysInStream(t *testing.T) {
	for _, line := range []string{"two", "ten"} {
		t.Run(line, func(t *testing.T) {
			tt, st, page := nestedChanges(t)
			openGutterDraft(t, tt, line)
			tt.Type("quick")
			for range 5 {
				tt.Frame()
			}
			btn, ok := tt.AccessByRole(ui.RoleButton, "Add to queue")
			tray, _ := tt.AccessByRole(ui.RoleButton, "Review notes (1) ↓")
			if !ok || btn.Disabled || btn.Bounds.H == 0 || btn.Bounds != btn.UnclippedBounds || btn.Bounds.Y+btn.Bounds.H > tray.Bounds.Y-16 || page.Y() != 0 {
				t.Fatalf("action=%v tray=%v page=%v stream=%v", btn.Bounds, tray.Bounds, page.Y(), st.Scroll.Y())
			}
			y := st.Scroll.Y()
			if line == "two" && y != 0 {
				t.Fatalf("already visible, scrolled %v", y)
			}
			tt.Type(" typing")
			tt.Frame()
			if st.Scroll.Y() != y {
				t.Fatal("typing moved stream")
			}
			if line == "two" {
				openGutterDraft(t, tt, "five")
				for range 3 {
					tt.Frame()
				}
				field, _ := tt.AccessByRole(ui.RoleTextField, "Add note")
				if page.Y() != 0 || !field.Focused || field.Value != "quick typing" {
					t.Fatalf("page=%v focused=%v text=%q", page.Y(), field.Focused, field.Value)
				}
			}
		})
	}
}
