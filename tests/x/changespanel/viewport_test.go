package changespanel_test

import (
	"strings"
	"testing"
	"time"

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

func TestQuickJumpStaysInStream(t *testing.T) {
	for _, mode := range []string{"enter", "click", "second"} {
		t.Run(mode, func(t *testing.T) {
			tt, st, page := nestedChanges(t)
			clickCenter(t, tt, ui.RoleButton, "Jump to file")
			if mode != "second" {
				tt.Type("sto")
			}
			tt.Frame()
			if mode == "enter" {
				tt.Key(0, ui.KeyEnter)
			} else {
				row, ok := tt.AccessByRole(ui.RoleListItem, "store.go")
				if !ok {
					t.Fatal("missing result")
				}
				p := row.Bounds.Center()
				tt.ClickAt(p)
				tt.Frame()
				tt.ClickCount(p, 2)
				tt.Frame()
				if !tt.Focused("Jump to file") {
					t.Fatal("second click reached the diff")
				}
				if mode == "click" {
					tt.ClickCount(p, 3)
					if !tt.Focused("New text") {
						t.Fatal("third click missed the diff")
					}
				}
				if mode == "second" {
					before := st.Scroll.Y()
					tt.Wheel(p, 0, 50, true, 0)
					tt.Frame()
					if st.Scroll.Y() <= before {
						t.Fatal("wheel missed the diff")
					}
				}
				tt.ClickAt(p)
				if !tt.Focused("New text") {
					t.Fatal("fresh click missed the diff")
				}
			}
			for range 5 {
				tt.Frame()
			}
			_, open := tt.AccessByRole(ui.RoleTextField, "Jump to file")
			r, ok := tt.AccessNamed("destination")
			if open || st.SelectedPath != "store.go" || !ok || r.Bounds.H <= 0 || page.Y() != 0 || st.Scroll.Y() == 0 {
				t.Fatalf("open=%v selected=%q target=%v page=%v stream=%v", open, st.SelectedPath, r.Bounds, page.Y(), st.Scroll.Y())
			}
		})
	}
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

func TestJumpRepeatOnlyAfterMouseSelection(t *testing.T) {
	for _, mode := range []string{"file", "viewed", "reopen", "pause", "shortcut", "enter"} {
		t.Run(mode, func(t *testing.T) {
			tt, st, _ := nestedChanges(t)
			point := func(role ui.AccessRole, name string) ui.Point {
				t.Helper()
				el, ok := tt.AccessByRole(role, name)
				if !ok || el.Bounds.H == 0 {
					t.Fatalf("missing %s", name)
				}
				return el.Bounds.Center()
			}
			const jump = "Jump to file"
			if err := tt.Focus(jump); err != nil {
				t.Fatal(err)
			}
			path := "a.go"
			switch mode {
			case "reopen":
				p := point(ui.RoleButton, jump)
				tt.ClickAt(p)
				tt.ClickAt(p)
				if _, ok := tt.AccessByRole(ui.RoleTextField, jump); ok {
					t.Fatal("jump did not close")
				}
				tt.ClickCount(p, 2)
				if _, ok := tt.AccessByRole(ui.RoleTextField, jump); !ok {
					t.Fatal("jump did not reopen")
				}
				return
			case "shortcut", "pause", "enter":
				if mode == "shortcut" {
					if err := tt.Focus("a.go"); err != nil {
						t.Fatal(err)
					}
					tt.Key(ui.Ctrl, ui.KeyP)
				} else {
					tt.ClickAt(point(ui.RoleButton, jump))
				}
				tt.Frame()
				if mode != "pause" {
					path = "store.go"
					tt.Type("sto")
				}
				tt.Frame()
				if mode == "enter" {
					tt.Key(0, ui.KeyEnter)
				} else {
					tt.ClickAt(point(ui.RoleListItem, path))
				}
				tt.Frame()
				if st.SelectedPath != path {
					t.Fatal("jump did not activate")
				}
				if mode == "shortcut" || mode == "enter" {
					tt.ClickCount(gutterPoint(t, tt, "destination"), 2)
					if tt.HasExactText("L1") != (mode == "enter") {
						t.Fatal("wrong repeat handling after jump")
					}
					return
				}
				tt.Advance(5 * time.Second)
			}
			p := point(ui.RoleButton, path)
			if mode == "viewed" {
				p = point(ui.RoleToggleButton, "Mark as viewed: "+path)
			}
			tt.ClickAt(p)
			if st.IsExpanded(path) {
				t.Fatal("first click did not collapse file")
			}
			tt.ClickCount(p, 2)
			if !st.IsExpanded(path) || st.IsViewed(path, "") {
				t.Fatal("second click did not restore file")
			}
		})
	}
}
