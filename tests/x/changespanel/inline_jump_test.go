package changespanel_test

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/x/changespanel"
)

func noteJumpPanel(t *testing.T, lines int, expanded, split, reduced bool) (*ui.Tester, *changespanel.State) {
	t.Helper()
	const path = "a.go"
	text := strings.Repeat("before\n", 59) + "destination\n" + strings.Repeat("after\n", lines-60)
	d := changespanel.Data{
		Files: []changespanel.File{{Path: path, NewText: text}},
		Notes: []changespanel.ReviewNote{
			{ID: "one", Path: path, Line: 58, Body: strings.Repeat("first\n", 10) + "end"},
			{ID: "target", Path: path, Line: 60, Body: "target note"},
			{ID: "two", Path: path, Line: 59, Body: strings.Repeat("second\n", 24) + "end"},
			{ID: "other", Path: path, Line: 10, Body: "earlier note"},
		},
	}
	state := &changespanel.State{ShowFullFile: map[string]bool{path: true}}
	if expanded {
		state.ExpandAll(d.Files)
	}
	prefs := &changespanel.Prefs{IndexClosed: true, WrapLines: true}
	if split {
		prefs.SplitMode = changespanel.DiffSplitSideBySide
	}
	src := ui.NewSignal(&d)
	tt := panelTester(t, func() { changespanel.Panel(state, src, changespanel.Options{Prefs: prefs}) }, 800, 420, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: reduced}})
	tt.SetLocale("en")
	for range 4 {
		tt.Frame()
	}
	return tt, state
}

func TestInlineNoteJumpAfterMeasurement(t *testing.T) {
	for _, tc := range []struct {
		name                     string
		lines                    int
		expanded, split, reduced bool
	}{
		{"collapsed", 120, false, false, false},
		{"expanded", 120, true, false, true},
		{"split", 120, true, true, false},
		{"virtual", 600, false, false, true},
		{"virtual-split", 600, true, true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tt, state := noteJumpPanel(t, tc.lines, tc.expanded, tc.split, tc.reduced)
			if err := tt.Click("Review notes (4) ↓"); err != nil {
				t.Fatal(err)
			}
			for range 12 {
				tt.Frame()
			}
			line, ok := tt.AccessNamed("destination")
			note, shown := tt.AccessNamed("target note")
			if !ok || !shown || line.Bounds.H <= 0 || line.Bounds.Y < 69 || line.Bounds.Y > 71 || note.Bounds.Y <= line.Bounds.Y || note.Bounds.H <= 0 {
				t.Fatalf("jump landed at line=%+v note=%+v scroll=%v", line.Bounds, note.Bounds, state.Scroll.Y())
			}
		})
	}
}

func TestInlineNoteJumpYieldsToInput(t *testing.T) {
	for _, action := range []string{"wheel", "keyboard", "next jump", "virtual wheel"} {
		t.Run(action, func(t *testing.T) {
			lines := 120
			if action == "virtual wheel" {
				lines = 600
			}
			tt, state := noteJumpPanel(t, lines, true, false, true)
			if err := tt.Click("Review notes (4) ↓"); err != nil {
				t.Fatal(err)
			}
			switch action {
			case "keyboard":
				tt.Key(0, ui.KeyEscape)
			case "next jump":
				if err := tt.Click("Review notes (4) ↑"); err != nil {
					t.Fatal(err)
				}
			default:
				tt.Wheel(ui.Point{X: 320, Y: 140}, 0, 100, true, 0)
			}
			for range 10 {
				tt.Frame()
			}
			switch action {
			case "next jump":
				if state.ActiveNoteIndex != 0 {
					t.Fatalf("active note = %d", state.ActiveNoteIndex)
				}
				note, ok := tt.AccessNamed(strings.Repeat("first\n", 10) + "end")
				if !ok || note.Bounds.H <= 0 {
					t.Fatalf("new destination missing: %+v", note.Bounds)
				}
			case "virtual wheel":
				if _, ok := tt.AccessNamed("destination"); ok {
					t.Fatal("jump overrode native scrolling")
				}
			case "wheel":
				if y := state.Scroll.Y(); y != 100 {
					t.Fatalf("jump overrode scroll, y=%v", y)
				}
			case "keyboard":
				if y := state.Scroll.Y(); y != 0 {
					t.Fatalf("jump continued after keyboard input, y=%v", y)
				}
			}
		})
	}
}

func TestInlineNoteJumpStopsAfterFirstScroll(t *testing.T) {
	tt, state := noteJumpPanel(t, 120, false, false, true)
	if err := tt.Click("Review notes (4) ↓"); err != nil {
		t.Fatal(err)
	}
	for range 5 {
		if state.Scroll.Y() > 0 {
			break
		}
		tt.Frame()
	}
	start := state.Scroll.Y()
	if start <= 0 {
		t.Fatal("jump did not start")
	}
	tt.Wheel(ui.Point{X: 320, Y: 140}, 0, -100, true, 0)
	for range 8 {
		tt.Frame()
	}
	if got := state.Scroll.Y(); got != start-100 {
		t.Fatalf("jump resumed after scrolling: %v -> %v", start, got)
	}
}

func TestInlineNoteJumpCancelsOnFileReplacement(t *testing.T) {
	file := func(v string) changespanel.File {
		a, b := makeNumberedLines(v, 520, 2)
		return changespanel.File{Path: "a", Revision: v, OldText: a, NewText: b}
	}
	d := changespanel.Data{
		Files: []changespanel.File{file("original")},
		Notes: []changespanel.ReviewNote{{ID: "q", Path: "a", Line: 250, Body: "note"}},
	}
	st := changespanel.State{
		NotesOpen:    true,
		ShowFullFile: map[string]bool{"a": true},
	}
	st.ExpandAll(d.Files)
	tt, src := reviewPanel(t, &st, &d, &changespanel.Prefs{IndexClosed: true}, changespanel.Options{})
	r, ok := tt.AccessByRole(ui.RoleButton, "a:250")
	if !ok || r.Disabled {
		t.Fatal("missing jump button")
	}
	tt.ClickAt(r.Bounds.Center())
	if st.SelectedPath != "a" {
		t.Fatal("jump not accepted")
	}
	src.Set(&changespanel.Data{Files: []changespanel.File{file("replacement")}})
	for range 5 {
		tt.Frame()
	}
	top := hasAccessContaining(tt, "replacement shared line 001")
	deep := hasAccessContaining(tt, "replacement shared line 250")
	if !top || deep {
		t.Fatalf("stale jump scrolled replacement buffer: line1=%v line250=%v", top, deep)
	}
}
