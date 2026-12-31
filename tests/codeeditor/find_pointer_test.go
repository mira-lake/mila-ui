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
		checkScroll := checkFindAnchor(t, st, code, i)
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
			nextMatchShortcut(h.Tester)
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
			checkScroll = checkFindAnchor(t, st, code, i)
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
	t.Run("resizing", testFindResizing)
}

// Follow a line on screen across layout changes. The only reasons to move it
// are a document edge, a visible match reaching a viewport edge or a new jump.
func checkFindAnchor(t *testing.T, st *editor.State, code func() ui.Rect, step int) func() {
	first, _ := st.VisibleLines()
	old := code()
	screen := func() float64 { return float64(code().Y) + st.LineTop(first) - st.ScrollY() }
	start := screen()
	sel := st.Selection()
	row, ok := st.Rect(sel.Start())
	visible := ok && !sel.Empty() && row.Y >= 0 && row.Y+row.H <= old.H
	before := st.ScrollY()
	return func() {
		t.Helper()
		r, _ := st.Rect(st.Selection().Start())
		c := code()
		// Opening can select a match outside the old viewport. Only
		// previously visible matches must follow the edge of the strip.
		if st.Selection() != sel {
			y := r.Y + float32(st.ScrollY()-before)
			visible = !st.Selection().Empty() && y >= 0 && y+r.H <= old.H
		}
		if visible {
			if r.Y < 0 || r.Y+r.H > c.H {
				t.Fatalf("step %d: match %v outside %v after %v", step, r, c, old)
			}
			if r.Y == 0 || r.Y+r.H == c.H {
				return
			}
		}
		if st.ScrollY() == 0 && (before == 0 || start >= float64(c.Y)+st.LineTop(first)) {
			return
		}
		if got := screen(); got != start {
			t.Fatalf("step %d: line %d moved from %g to %g, %v -> %v, scroll %g", step, first, start, got, old, c, st.ScrollY())
		}
	}
}

func testFindResizing(t *testing.T) {
	rng := rand.New(rand.NewPCG(62, 19))
	const line = "needle "
	text := line + strings.Repeat("word ", 20) + "\n"
	st := editor.State{Buffer: editor.NewBuffer(strings.Repeat(text, 80)), SoftWrap: true}
	fit := editor.State{Buffer: editor.NewBuffer(strings.Repeat("one\n", 6)), FitContent: true}
	shown := ui.NewSignal(true)
	height := ui.NewSignal(float32(320))
	h := testkit.New(t, func() {
		ui.Show(shown, func() {
			codeeditor.CodeEditor(&st, codeeditor.Options{Title: prop.Str("Source")}).Style(s.Height(height.Get))
		})
		ui.Show(func() bool { return !shown.Get() }, func() {
			codeeditor.CodeEditor(&fit, codeeditor.Options{Title: prop.Str("Preview")}).Style(s.Height(s.Auto))
		})
	}, testkit.WithSize(720, 550))
	h.SetLocale("en")
	code := func() ui.Rect { return h.MustAccessByRole(ui.RoleTextField, "Source").Bounds }
	st.Run(editor.Find)
	h.Frame()
	width := float32(720)
	for i := range 700 {
		check := checkFindAnchor(t, &st, code, i)
		switch rng.IntN(8) {
		case 0, 1:
			h.MustClick("Find and replace")
		case 2:
			width = 1080 - width
			h.Resize(width, 550)
		case 3:
			height.Set([]float32{230, 320, 380}[rng.IntN(3)])
		case 4:
			pos := st.ScrollY()
			shown.Set(false)
			h.Frame()
			if _, open := h.AccessNamed("Find text"); open {
				h.MustClick("Close find")
			} else {
				fit.Run(editor.FindReplace)
			}
			h.Frame()
			b := h.MustAccessByRole(ui.RoleTextField, "Preview").Bounds
			end, _ := fit.Rect(fit.Buffer.Snapshot().Len())
			if end.Y+end.H > b.H || fit.ScrollY() != 0 {
				t.Fatalf("step %d: fitted row %v outside %v", i, end, b)
			}
			shown.Set(true)
			h.Frame()
			if st.ScrollY() != pos {
				t.Fatalf("step %d: remount scrolled %g -> %g", i, pos, st.ScrollY())
			}
		case 5:
			h.MustClick("Close find")
			h.Frame()
			_, last := st.VisibleLines()
			r, _ := st.Rect(last * len(text))
			if r.Y+r.H > code().H {
				last--
			}
			off := last * len(text)
			st.Select(off, off+len("needle"))
			st.Refresh()
			h.Frame()
			check = checkFindAnchor(t, &st, code, i)
			h.Key(ui.Cmd, ui.KeyF)
		case 6:
			st.ScrollTo(rng.IntN(55))
			h.Frame()
			continue
		case 7:
			h.MustClick("Close find")
			st.Select(0, len("needle"))
			h.Frame()
			h.Scroll(code().Center(), 0, float32(450+rng.IntN(500)))
			h.Frame()
			if r, _ := st.Rect(0); r.Y+r.H > 0 {
				t.Fatalf("step %d: wheel left selection in view at %v", i, r)
			}
			check = checkFindAnchor(t, &st, code, i)
			h.Key(ui.Cmd, ui.KeyF)
		}
		h.Frame()
		h.Frame()
		check()
	}
}
