package codeeditor_test

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/codeeditor"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestFindStripLayout(t *testing.T) {
	st := editor.State{Buffer: editor.NewBuffer("alpha beta\n")}
	h := testkit.New(t, func() {
		codeeditor.CodeEditor(&st, codeeditor.Options{Title: prop.Str("Source"), HideHeader: true, Height: 310})
	}, testkit.WithSize(730, 500))
	h.SetLocale("en")
	code := func() ui.Rect { return h.MustAccessByRole(ui.RoleTextField, "Source").Bounds }
	base := code()
	focusNativeCode(t, h.Tester, "Source")
	h.Key(ui.Cmd, ui.KeyF)
	h.Type("alpha")
	h.Key(ui.Cmd, ui.KeyF)
	h.Type("beta")
	if st.SelectedText() != "beta" {
		t.Fatalf("reopening find did not select the query: %q", st.FindQuery().Text)
	}
	replaceShortcut(h.Tester)
	for _, width := range []float32{730, 560, 360, 242, 160, 120, 730} {
		h.Resize(width, 500)
		h.Frame()
		panel := h.MustAccessByRole(ui.RoleGroup, "Find in code").Bounds
		field := h.MustAccessByRole(ui.RoleTextField, "Find text").Bounds
		replace := h.MustAccessByRole(ui.RoleTextField, "Replacement text").Bounds
		c := code()
		if panel.X != c.X || panel.W != c.W || panel.Y != base.Y || panel.Y+panel.H != c.Y || c.Y+c.H != base.Y+base.H || st.ScrollY() != 0 {
			t.Errorf("width %g strip %v code %v base %v", width, panel, c, base)
		}
		if field.X != replace.X || field.W != replace.W || replace.Y <= field.Y {
			t.Errorf("fields %v and %v", field, replace)
		}
		var prev ui.Rect
		for _, label := range []string{"Previous match", "Next match", "Close find"} {
			b := h.MustAccessByRole(ui.RoleButton, label).Bounds
			if b.W < 24 || b.H < 24 || b.Intersect(panel) != b || b.X < prev.X+prev.W {
				t.Errorf("width %g %s: %v after %v in %v", width, label, b, prev, panel)
			}
			prev = b
		}
		if width >= 560 {
			b := h.MustAccessByRole(ui.RoleButton, "Replace current").Bounds
			if b.X < replace.X+replace.W || b.X > replace.X+replace.W+8 || b.Center().Y != replace.Center().Y || prev.Center().Y != field.Center().Y {
				t.Errorf("misaligned controls %v %v for %v %v", prev, b, field, replace)
			}
		}
	}
	h.Key(0, ui.KeyEscape)
	if code() != base || !st.Focused() {
		t.Fatalf("closing Find left %v focused=%t", code(), st.Focused())
	}
}

func TestFindStripScrolledLocation(t *testing.T) {
	// A word under the caret would also request a native jump to its match.
	st := editor.State{Buffer: editor.NewBuffer(strings.Repeat("\n", 100))}
	h := testkit.New(t, func() {
		codeeditor.CodeEditor(&st, codeeditor.Options{Title: prop.Str("Source"), Controls: true, Height: 320})
	})
	h.SetLocale("en")
	st.ScrollTo(30)
	h.Frame()
	y := func() float64 {
		return float64(h.MustAccessByRole(ui.RoleTextField, "Source").Bounds.Y) + st.LineTop(36) - st.ScrollY()
	}
	start := y()
	base := h.MustAccessByRole(ui.RoleTextField, "Source").Bounds
	for _, label := range []string{"Find in code", "Find and replace", "Close find"} {
		h.MustClick(label)
		h.Frame()
		if code := h.MustAccessByRole(ui.RoleTextField, "Source").Bounds; label != "Close find" && code.Y == base.Y {
			t.Error("Find did not reserve a row")
		}
		if got := y(); got != start {
			t.Errorf("%s moved visible line from %g to %g", label, start, got)
		}
	}
}

func TestFindStripShortWrappedViewport(t *testing.T) {
	text := strings.Repeat("abcd ", 28) + "needle\n" + strings.Repeat("line\n", 10) + "needle\n"
	st := editor.State{Buffer: editor.NewBuffer(text), SoftWrap: true}
	h := testkit.New(t, func() {
		codeeditor.CodeEditor(&st, codeeditor.Options{Title: prop.Str("Source"), Controls: true, Height: 82})
	}, testkit.WithSize(340, 500))
	h.SetLocale("en")
	h.MustClick("Find and replace")
	h.Type("needle")
	for step := range 3 {
		before := st.Selection().Start()
		if step == 1 {
			nextMatchShortcut(h.Tester)
		} else {
			h.Key(0, ui.KeyEnter)
		}
		if st.Selection().Start() == before {
			t.Fatalf("step %d did not advance the match", step)
		}
		h.Frame()
		r, ok := st.Rect(st.Selection().Start())
		field := h.MustAccessByRole(ui.RoleTextField, "Source").Bounds
		strip := h.MustAccessByRole(ui.RoleGroup, "Find in code").Bounds
		if !ok || st.SelectedText() != "needle" || r.Y < 0 || r.Y+r.H > field.H || field.Y < strip.Y+strip.H {
			t.Fatalf("match %v in %v selection %v", r, field, st.Selection())
		}
		wantOffset := st.Selection().Start()
		want := st.Buffer.Snapshot().LineOf(wantOffset)
		h.ClickAt(ui.Point{X: field.X + r.X + 1, Y: field.Y + r.Y + r.H/2})
		if !st.Focused() || !st.Selection().Empty() || st.CursorPos().Line != want {
			t.Fatalf("wrong visual row: %v", st.CursorPos())
		}
		h.MustFocus("Find text")
		// Restore the match after the click collapsed the selection.
		st.Select(wantOffset, wantOffset+len("needle"))
	}
}

func TestFindNavigationKeepsPointerAligned(t *testing.T) {
	for _, label := range []string{"Find in code", "Find and replace"} {
		t.Run(label, func(t *testing.T) {
			first := "hit alpha" + strings.Repeat(" ", 48) + "hit {"
			source := first + "\n    body\n}\n" + strings.Repeat("line\n", 70)
			hover := -1
			st := editor.State{
				Buffer: editor.NewBuffer(source), KeepFoldMarkers: true, KeepScrollbars: true,
				OnHover: func(r editor.HoverRequest) { hover = r.Offset },
			}
			tt := testkit.New(t, func() {
				codeeditor.CodeEditor(&st, codeeditor.Options{Title: prop.Str("Source"), Controls: true, Height: 360})
			}, testkit.WithSize(720, 540))
			tt.SetLocale("en")
			tt.MustClick(label)
			tt.Type("hit")
			top := tt.MustAccessByRole(ui.RoleButton, "Next match").Bounds
			tt.MustClick("Next match")
			tt.Frame()
			if b := tt.MustAccessByRole(ui.RoleButton, "Next match").Bounds; !b.Contains(top.Center()) || st.Selection().Start() != strings.LastIndex(first, "hit") {
				t.Fatalf("button moved or missed: %v -> %v, %v", top, b, st.Selection())
			}
			code := tt.MustAccessByRole(ui.RoleTextField, "Source").Bounds
			panel := tt.MustAccessByRole(ui.RoleGroup, "Find in code").Bounds
			r, _ := st.Rect(0)
			y := code.Y + r.H/2
			if panel.Y < y && panel.Y+panel.H > y {
				t.Fatalf("still covered by %v at %g", panel, y)
			}
			at := func(i int) ui.Point {
				q, _ := st.Rect(i)
				return ui.Point{X: code.X + q.X + 1, Y: y}
			}
			tt.ClickAt(at(5))
			if st.Cursor() != 5 {
				t.Fatalf("row zero at %v landed on %v", at(5), st.CursorPos())
			}
			tt.ClickAt(ui.Point{X: code.X + 15, Y: y})
			if st.SelectedText() != first+"\n" {
				t.Errorf("line number selected %q", st.SelectedText())
			}
			tt.Drag(at(4), at(9))
			if st.SelectedText() != "alpha" {
				t.Errorf("drag selected %q", st.SelectedText())
			}
			tt.ClickCount(at(1), 2)
			if st.SelectedText() != "hit" {
				t.Errorf("word selected %q", st.SelectedText())
			}
			tt.MoveTo(at(6))
			tt.Advance(time.Second)
			if hover != 6 {
				t.Errorf("hover at %d", hover)
			}
			tt.ClickAt(ui.Point{X: code.X + r.X - 14, Y: y})
			if folded := st.Folded(); len(folded) != 1 || folded[0] != 0 {
				t.Errorf("folded %v", folded)
			}
			thumb := ui.Point{X: code.X + code.W - 5, Y: y}
			tt.Drag(thumb, ui.Point{X: thumb.X, Y: y + 60})
			if st.ScrollY() <= 0 {
				t.Fatal("scrollbar did not move")
			}
		})
	}
}

func TestFindStripNavigationWithLineBar(t *testing.T) {
	h, st := findPointerEditor(t, strings.Repeat("hit\n", 90))
	for _, next := range []struct {
		mods ui.Modifiers
		key  ui.Key
		line int
	}{{0, ui.KeyEnter, 1}, {ui.Shift, ui.KeyEnter, 0}, {ui.Shift, ui.KeyEnter, 89}} {
		h.Key(next.mods, next.key)
		r, _ := st.Rect(st.Selection().Start())
		if st.CursorPos().Line != next.line || r.Y < 0 || r.Y+r.H > float32(st.ViewportHeight()) {
			t.Fatalf("match on line %d at %v, want %d", st.CursorPos().Line, r, next.line)
		}
	}
	focusNativeCode(t, h.Tester, "Source")
	h.Key(ui.Ctrl, ui.KeyG)
	find := h.MustAccessByRole(ui.RoleGroup, "Find in code").Bounds
	jump := h.MustAccessByRole(ui.RoleDialog, "Go to line").Bounds
	if !find.Intersect(jump).Empty() || jump.Y < find.Y+find.H {
		t.Fatalf("line bar %v overlaps strip %v", jump, find)
	}
	h.Key(0, ui.KeyEscape)
	h.MustClick("Close find")
	if !st.Focused() {
		t.Fatal("keyboard did not return to code")
	}
}
