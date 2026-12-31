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

func TestFindRevealsMatchAfterTab(t *testing.T) {
	h, _ := findPointerEditor(t, hitPair)
	p := toolPoint(t, h, "Next match")
	h.ClickAt(p)
	h.Key(0, ui.KeyTab)
	h.MoveTo(ui.Point{X: 100, Y: 240})
	h.Frame()
	if h.MustAccessByRole(ui.RoleGroup, "Find").Bounds.Contains(p) {
		t.Fatal("Tab stranded the match behind Find")
	}
}

func TestFindRevealsMatchOutsideEditor(t *testing.T) {
	for _, x := range []float32{800, 1010} {
		h, _ := findPointerEditor(t, hitPair)
		p := toolPoint(t, h, "Next match")
		h.ClickAt(p)
		h.MoveTo(ui.Point{X: x, Y: p.Y})
		h.Frame()
		if h.MustAccessByRole(ui.RoleGroup, "Find").Bounds.Contains(p) {
			t.Fatalf("leaving at x=%g stranded the match behind Find", x)
		}
	}
}

func TestFindPointerSequence(t *testing.T) {
	rng := rand.New(rand.NewPCG(47, 92))
	h, st := findPointerEditor(t, strings.Repeat(hitPair+"\n"+strings.Repeat(" ", 50)+"tag\nfirst HIT\n", 14))
	panel := func() ui.Rect { return h.MustAccessByRole(ui.RoleGroup, "Find").Bounds }
	code := h.MustAccessByRole(ui.RoleTextField, "Source").Bounds
	body := ui.Point{X: code.X + 92, Y: code.Y + 8}
	outside := ui.Point{X: 810, Y: body.Y}
	at := body
	for i := range 2100 {
		action := rng.IntN(17)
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
			at = panel().Center()
			h.MoveTo(at)
		case 11:
			at = body
			h.MoveTo(at)
		case 12:
			at = outside
			h.MoveTo(at)
		case 13:
			before := panel()
			at = ui.Point{X: 180, Y: 12}
			h.Press(at, 0)
			h.MoveTo(outside)
			h.Frame()
			if panel() != before {
				t.Fatalf("step %d moved during press", i)
			}
			h.Release(outside)
			at = outside
		case 14:
			line := int(st.ScrollY()/st.LineTop(1)) + 1 + rng.IntN(5)
			line = min(line, st.Buffer.LineCount()-2)
			at = ui.Point{X: body.X, Y: code.Y + float32(st.LineTop(line)-st.ScrollY()) + 8}
			h.ClickAt(at)
			if got := st.CursorPos().Line; got != line {
				t.Fatalf("step %d clicked %d, caret %d", i, line, got)
			}
		case 15:
			click("Next match", true)
		case 16:
			at = body
			h.Scroll(at, 0, float32(rng.IntN(9)-4)*20)
		}
		h.Frame()
		h.Frame()
		b := panel()
		if count, _ := st.FindMatches(); b.Contains(at) || count == 0 || st.Selection().Empty() {
			continue
		}
		a, _ := st.Rect(st.Selection().Start())
		z, _ := st.Rect(st.Selection().End())
		hit := ui.Rect{X: code.X + a.X, Y: code.Y + a.Y, W: z.X - a.X, H: a.H}
		if !hit.Intersect(b).Empty() {
			t.Fatalf("step %d action %d pointer %v match %v at %v behind %v", i, action, at, st.Selection(), hit, b)
		}
	}
}
