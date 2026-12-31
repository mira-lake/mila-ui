package codeeditor_test

import (
	"math/rand/v2"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/codeeditor"
	"github.com/mira-lake/mila-ui/ui/prop"
)

const hitPair = "hit                                                  hit"

func findPointerEditor(t *testing.T, source string) (*testkit.Harness, *editor.State) {
	st := &editor.State{Buffer: editor.NewBuffer(source)}
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(720)).Children(func() {
			codeeditor.CodeEditor(st, codeeditor.Options{Title: prop.Str("Source"), Height: 360})
		})
	}, testkit.WithSize(940, 510), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	focusNativeCode(t, h.Tester, "Source")
	h.Key(ui.Cmd, ui.KeyHome)
	h.Key(ui.Cmd, ui.KeyF)
	h.Key(ui.Cmd, ui.KeyA)
	h.Type("hit")
	h.Frame()
	return h, st
}

func TestReplaceCurrentKeepsPointerTarget(t *testing.T) {
	h, st := findPointerEditor(t, hitPair)
	h.MustClick("Find and replace")
	h.Type("bye")
	p := toolPoint(t, h, "Replace current")
	h.ClickAt(p)
	h.Frame()
	h.ClickAt(p)
	if st.Buffer.String() != strings.ReplaceAll(hitPair, "hit", "bye") || st.Focused() {
		t.Fatalf("second press missed replacement: %q", st.Buffer.String())
	}
}

func TestFindPointerSequence(t *testing.T) {
	rng := rand.New(rand.NewPCG(47, 92))
	h, st := findPointerEditor(t, strings.Repeat(hitPair+"\n"+strings.Repeat(" ", 50)+"tag\nfirst HIT\n", 14))
	panel := func() ui.Rect { return h.MustAccessByRole(ui.RoleGroup, "Find in code").Bounds }
	code := func() ui.Rect { return h.MustAccessByRole(ui.RoleTextField, "Source").Bounds }
	for i := range 2100 {
		action := rng.IntN(14)
		body := ui.Point{X: code().X + 92, Y: code().Y + 8}
		offset := st.ScrollY()
		top := code().Y
		row, _ := st.Rect(st.Selection().Start())
		checkScroll := func() {
			t.Helper()
			c := code()
			want := max(0, offset+float64(c.Y-top))
			if offset == 0 {
				want = 0
			}
			// Keep a visible selection in view if the new strip takes its row.
			if !st.Selection().Empty() && row.Y >= 0 && row.Y+top < c.Y {
				want = min(want, offset+float64(row.Y))
			}
			if got := st.ScrollY(); got != want {
				t.Fatalf("step %d action %d: top %g -> %g, row %v, scroll %g -> %g, want %g", i, action, top, c.Y, row, offset, got, want)
			}
		}
		var at ui.Point
		click := func(label string, touch bool) {
			t.Helper()
			button, ok := h.AccessNamed(label)
			if !ok || button.Bounds.Empty() {
				t.Fatalf("step %d missing %s", i, label)
			}
			at = button.Bounds.Center()
			if touch {
				h.FingerDown(at)
				h.FingerUp(at)
			} else {
				h.ClickAt(at)
			}
			h.Frame()
			if b, _ := h.AccessNamed(label); b.Bounds.Center() != at {
				t.Fatalf("step %d %s moved from %v to %v", i, label, at, b.Bounds)
			}
		}
		switch action {
		case 0:
			click("Next match", false)
		case 1:
			click("Previous match", false)
		case 2:
			if _, ok := h.AccessNamed("Replacement text"); !ok {
				click("Find and replace", false)
			}
			h.MustFocus("Replacement text")
			h.Key(ui.Cmd, ui.KeyA)
			h.Type("tag")
			click("Replace current", false)
		case 3:
			click("Find and replace", false)
		case 4:
			click("Match case", false)
		case 5:
			h.MustFocus("Find text")
			h.Key(0, ui.KeyEnter)
		case 6:
			h.Key(0, ui.KeyF3)
		case 7:
			h.Key(0, ui.KeyTab)
		case 8:
			h.Key(0, ui.KeyLeft)
		case 9:
			h.MustFocus("Find text")
			h.Key(ui.Cmd, ui.KeyA)
			h.Type([]string{"hit", "tag", "HIT", "first"}[rng.IntN(4)])
		case 10:
			// Reopen with an empty query, so only the strip can move the page.
			h.MustFocus("Find text")
			h.Key(ui.Cmd, ui.KeyA)
			h.Key(0, ui.KeyBackspace)
			h.Key(0, ui.KeyEscape)
			h.Frame()
			checkScroll()
			offset, top = st.ScrollY(), code().Y
			row, _ = st.Rect(st.Selection().Start())
			h.Key(ui.Cmd, ui.KeyF)
		case 11:
			line := int(st.ScrollY()/st.LineTop(1)) + 1 + rng.IntN(5)
			line = min(line, st.Buffer.LineCount()-2)
			at = ui.Point{X: body.X, Y: code().Y + float32(st.LineTop(line)-st.ScrollY()) + 8}
			h.ClickAt(at)
			if got := st.CursorPos().Line; got != line {
				t.Fatalf("step %d clicked %d, caret %d", i, line, got)
			}
		case 12:
			click("Next match", true)
		case 13:
			at = body
			h.Scroll(at, 0, float32(rng.IntN(9)-4)*20)
		}
		h.Frame()
		h.Frame()
		c, b := code(), panel()
		if b.Y+b.H != c.Y || c.H < float32(st.ViewportHeight()) {
			t.Fatalf("step %d action %d: strip %v, code %v", i, action, b, c)
		}
		if action == 3 || action == 10 {
			checkScroll()
		}
		if action == 0 || action == 1 || action == 5 || action == 6 || action == 12 {
			if count, _ := st.FindMatches(); count > 0 && !st.Selection().Empty() {
				r, _ := st.Rect(st.Selection().Start())
				if r.Y < 0 || r.Y+r.H > c.H {
					t.Fatalf("step %d action %d: match %v outside %v", i, action, r, c)
				}
			}
		}
	}
}
