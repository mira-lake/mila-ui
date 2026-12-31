package codeeditor_test

import (
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/codeeditor"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func replaceShortcut(tt *ui.Tester) {
	if ui.Cmd == ui.Super {
		tt.Key(ui.Cmd|ui.Alt, ui.KeyF)
	} else {
		tt.Key(ui.Ctrl, ui.KeyH)
	}
}

func nextMatchShortcut(tt *ui.Tester) {
	if ui.Cmd == ui.Super {
		tt.Key(ui.Cmd, ui.KeyG)
	} else {
		tt.Key(0, ui.KeyF3)
	}
}

func TestFindWrapKeepsReadingLine(t *testing.T) {
	st := editor.State{Buffer: editor.NewBuffer(strings.Repeat(strings.Repeat("word ", 21)+"\n", 80)), SoftWrap: true}
	h := testkit.New(t, func() { codeeditor.CodeEditor(&st, codeeditor.Options{Controls: true}) }, testkit.WithSize(720, 500))
	h.SetLocale("en")
	h.MustClick("Find in code")
	for _, w := range []float32{360, 720} {
		st.ScrollTo(40)
		h.Frame()
		first, _ := st.VisibleLines()
		old := h.MustAccessByRole(ui.RoleGroup, "Find in code").Bounds
		h.Resize(w, 500)
		h.Frame()
		bar := h.MustAccessByRole(ui.RoleGroup, "Find in code").Bounds
		if got := st.ScrollY() - st.LineTop(first); got != float64(bar.H-old.H) {
			t.Errorf("width %g: line %d at offset %g after strip height %g -> %g", w, first, got, old.H, bar.H)
		}
	}
}

func TestFindKeepsLastVisibleMatch(t *testing.T) {
	for _, tc := range []struct {
		name   string
		height float32
		line   int
	}{
		{"expand", 320, 13}, {"short", 100, 2}, {"wrap", 320, 13}, {"selected", 320, 15}, {"caret", 320, 15},
	} {
		t.Run(tc.name, func(t *testing.T) {
			text := strings.Repeat("row\n", tc.line) + "needle\n" + strings.Repeat("row\n", 12)
			st := editor.State{Buffer: editor.NewBuffer(text)}
			h := testkit.New(t, func() { codeeditor.CodeEditor(&st, codeeditor.Options{Title: prop.Str("Source"), Height: tc.height}) }, testkit.WithSize(720, 500))
			h.SetLocale("en")
			focusNativeCode(t, h.Tester, "Source")
			if tc.name == "selected" || tc.name == "caret" {
				body := h.MustAccessByRole(ui.RoleTextField, "Source").Bounds
				r, _ := st.Rect(strings.Index(text, "needle"))
				at := ui.Point{X: body.X + r.X + 4, Y: body.Y + r.Y + r.H/2}
				if tc.name == "caret" {
					h.ClickAt(at)
				} else {
					h.ClickCount(at, 2)
				}
				h.Key(ui.Cmd, ui.KeyF)
			} else {
				h.Key(ui.Cmd, ui.KeyF)
				h.Key(ui.Cmd, ui.KeyA)
				h.Type("needle")
				if tc.name == "wrap" {
					h.Resize(360, 500)
				} else {
					replaceShortcut(h.Tester)
				}
			}
			h.Frame()
			r, ok := st.Rect(st.Selection().Start())
			if !ok || st.SelectedText() != "needle" || r.Y < 0 || float64(r.Y+r.H) != st.ViewportHeight() {
				t.Fatalf("bottom match %q at %v, height %g, scroll %g", st.SelectedText(), r, st.ViewportHeight(), st.ScrollY())
			}
		})
	}
}

func TestFindKeepsWrappedSelection(t *testing.T) {
	prefix, query := strings.Repeat("row\n", 12), strings.Repeat("word ", 18)+"end"
	st := editor.State{Buffer: editor.NewBuffer(prefix + query + "\n" + prefix), SoftWrap: true}
	h := testkit.New(t, func() { codeeditor.CodeEditor(&st, codeeditor.Options{Title: prop.Str("Source")}) }, testkit.WithSize(720, 500))
	h.SetLocale("en")
	focusNativeCode(t, h.Tester, "Source")
	st.Select(len(prefix), len(prefix)+len(query))
	h.Key(ui.Cmd, ui.KeyF)
	replaceShortcut(h.Tester)
	start, _ := st.Rect(st.Selection().Start())
	end, _ := st.Rect(st.Selection().End())
	if st.SelectedText() != query || start.Y < 0 || end.Y <= start.Y || float64(end.Y+end.H) > st.ViewportHeight() {
		t.Fatalf("match from %v to %v in viewport %g", start, end, st.ViewportHeight())
	}
}

func TestFindFitsAllContent(t *testing.T) {
	st := editor.State{Buffer: editor.NewBuffer(strings.Repeat("line\n", 6)), FitContent: true}
	h := testkit.New(t, func() {
		codeeditor.CodeEditor(&st, codeeditor.Options{Title: prop.Str("Source"), Controls: true}).Style(s.Height(s.Auto))
	}, testkit.WithSize(720, 500))
	h.SetLocale("en")
	body := func() ui.Rect { return h.MustAccessByRole(ui.RoleTextField, "Source").Bounds }
	start := body()
	for _, label := range []string{"Find in code", "Find and replace", "Close find"} {
		h.MustClick(label)
		end, _ := st.Rect(st.Buffer.Snapshot().Len())
		if b := body(); b.H != start.H || end.Y+end.H > b.H {
			t.Errorf("%s: body %v was %v, last row %v", label, b, start, end)
		}
	}
}

func TestFindPreservesNativeScroll(t *testing.T) {
	for _, action := range []string{"remount", "scroll and open", "find", "jump"} {
		t.Run(action, func(t *testing.T) {
			shown := ui.NewSignal(true)
			st := editor.State{Buffer: editor.NewBuffer(strings.Repeat("\n", 80) + "needle\n" + strings.Repeat("\n", 30))}
			h := testkit.New(t, func() {
				ui.Show(shown, func() { codeeditor.CodeEditor(&st, codeeditor.Options{}) })
			})
			h.SetLocale("en")
			switch action {
			case "remount":
				st.Run(editor.Find)
				h.Frame()
				st.ScrollTo(30)
				h.Frame()
				shown.Set(false)
				h.Frame()
				shown.Set(true)
			case "scroll and open":
				st.ScrollTo(30)
				st.Run(editor.Find)
			case "find":
				st.Find("needle")
			case "jump":
				st.Run(editor.Find)
				st.GoTo(editor.Pos{Line: 80})
			}
			h.Frame()
			h.Frame()
			h.MustAccessByRole(ui.RoleTextField, "Find text")
			if action == "find" || action == "jump" {
				r, _ := st.Rect(st.Selection().Start())
				if st.CursorPos().Line != 80 || r.Y < 0 || float64(r.Y+r.H) > st.ViewportHeight() {
					t.Fatalf("jump to %v at %v, viewport %g", st.CursorPos(), r, st.ViewportHeight())
				}
			} else if st.ScrollY() != st.LineTop(30) {
				t.Fatalf("scroll %g want %g", st.ScrollY(), st.LineTop(30))
			}
		})
	}
}

func TestFindKeepsReadingPositionUntilNavigation(t *testing.T) {
	for _, action := range []string{"next", "previous", "enter", "shortcut", "replace", "query"} {
		t.Run(action, func(t *testing.T) {
			text := "export\n" + strings.Repeat("row\n", 80) + "export\nother\n"
			st := editor.State{Buffer: editor.NewBuffer(text)}
			h := testkit.New(t, func() {
				codeeditor.CodeEditor(&st, codeeditor.Options{Title: prop.Str("Source"), Controls: true})
			})
			h.SetLocale("en")
			focusNativeCode(t, h.Tester, "Source")
			h.Key(0, ui.KeyHome)
			code := func() ui.Rect { return h.MustAccessByRole(ui.RoleTextField, "Source").Bounds }
			h.Scroll(code().Center(), 0, 600)
			h.Frame()
			if st.ScrollY() != 600 || st.CursorPos().Line != 0 {
				t.Fatalf("wheel left scroll %g and caret %v", st.ScrollY(), st.CursorPos())
			}
			y := func() float64 { return float64(code().Y) + st.LineTop(36) - st.ScrollY() }
			start := y()
			if action == "enter" || action == "shortcut" {
				h.Key(ui.Cmd, ui.KeyF)
			} else {
				h.MustClick("Find in code")
			}
			h.Frame()
			q := h.MustAccessByRole(ui.RoleTextField, "Find text")
			if n, _ := st.FindMatches(); q.Value != "export" || n != 2 || y() != start {
				t.Fatalf("opening %q with %d matches moved line from %g to %g", q.Value, n, start, y())
			}
			want := "export"
			switch action {
			case "next":
				h.MustClick("Next match")
			case "previous":
				h.MustClick("Previous match")
			case "enter":
				h.Key(0, ui.KeyEnter)
			case "shortcut":
				nextMatchShortcut(h.Tester)
			case "replace":
				h.MustClick("Find and replace")
				if y() != start {
					t.Fatalf("expanding replacement moved line from %g to %g", start, y())
				}
				h.MustFocus("Replacement text")
				h.Type("changed")
				h.MustClick("Replace current")
				if !strings.HasPrefix(st.Buffer.String(), "changed") {
					t.Fatal("the seeded match was not replaced")
				}
			case "query":
				want = "other"
				h.Key(ui.Cmd, ui.KeyA)
				h.Type(want)
			}
			h.Frame()
			row, ok := st.Rect(st.Selection().Start())
			if !ok || st.CursorPos().Line < 81 || st.SelectedText() != want || row.Y < 0 || row.Y+row.H > code().H {
				t.Fatalf("match %q at %v, row %v outside %v", st.SelectedText(), st.CursorPos(), row, code())
			}
		})
	}
}

func TestFindImmediateDisable(t *testing.T) {
	for _, action := range []string{"next", "replace", "close", "text"} {
		t.Run(action, func(t *testing.T) {
			disabled := ui.NewSignal(false)
			st := editor.State{Buffer: editor.NewBuffer("hit hit")}
			h := testkit.New(t, func() { codeeditor.CodeEditor(&st, codeeditor.Options{Title: prop.Str("Source")}).Disabled(disabled) })
			h.SetLocale("en")
			focusNativeCode(t, h.Tester, "Source")
			h.Key(ui.Cmd, ui.KeyF)
			h.Key(ui.Cmd, ui.KeyA)
			h.Type("hit")
			sel := st.Selection()
			disabled.Set(true)
			switch action {
			case "next":
				nextMatchShortcut(h.Tester)
			case "replace":
				replaceShortcut(h.Tester)
			case "close":
				h.Key(0, ui.KeyEscape)
			case "text":
				h.Type("x")
			}
			q, open := h.AccessByRole(ui.RoleTextField, "Find text")
			_, replace := h.AccessByRole(ui.RoleTextField, "Replacement text")
			if !open || replace || q.Value != "hit" || st.Selection() != sel {
				t.Fatalf("open %v, replacing %v, query %q, selection %v was %v", open, replace, q.Value, st.Selection(), sel)
			}
		})
	}
}

func TestReplaceShortcutRefocusesField(t *testing.T) {
	h, _ := findPointerEditor(t, hitPair)
	replaceShortcut(h.Tester)
	h.Type("first")
	h.MustFocus("Find text")
	replaceShortcut(h.Tester)
	h.Type("next")
	if r := h.MustAccessByRole(ui.RoleTextField, "Replacement text"); !r.Focused || r.Value != "next" {
		t.Fatalf("replacement %q focused %v", r.Value, r.Focused)
	}
}
