package codeeditor_test

import (
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/codeeditor"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestCodeEditorFindReplaceAnchorsTopRight(t *testing.T) {
	source := strings.Repeat("let count = 1;\n", 14)
	state := editor.State{Buffer: editor.NewBuffer(source)}
	tt := testkit.New(t, func() {
		codeeditor.CodeEditor(&state, codeeditor.Options{
			Title:    prop.Str("editor.ts"),
			Controls: true,
			Height:   360,
		})
	}, testkit.WithSize(720, 520))
	tt.SetLocale("en")
	if err := tt.Click("Find and replace"); err != nil {
		t.Fatal(err)
	}
	panel, ok := tt.AccessByRole(ui.RoleGroup, "Find")
	if !ok {
		t.Fatal("missing Find toolbar")
	}
	if panel.Bounds.X < 300 {
		t.Fatalf("expected Find/Replace panel anchored top-right, got bounds %+v", panel.Bounds)
	}
	if panel.Bounds.X+panel.Bounds.W > 712 {
		t.Fatalf("expected Find/Replace panel clear of right scrollbar edge, got bounds %+v", panel.Bounds)
	}
}

func TestCodeEditorFindReplaceRTLAndNarrowHostStayInsideWithEndGutter(t *testing.T) {
	source := strings.Repeat("let count = 1;\n", 14)
	cases := []struct {
		name string
		dir  ui.Direction
		winW float32
	}{
		{"RTL-wide", ui.RightToLeft, 720},
		{"RTL-narrow", ui.RightToLeft, 280},
		{"LTR-narrow", ui.LeftToRight, 280},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			state := editor.State{Buffer: editor.NewBuffer(source)}
			tt := testkit.New(t, func() {
				ui.Column().Style(s.Size(s.Fill), s.Padding(0, 16)).Children(func() {
					codeeditor.CodeEditor(&state, codeeditor.Options{
						Title:    prop.Str("editor.ts"),
						Controls: true,
						Height:   360,
					})
				})
			}, testkit.WithSize(tc.winW, 520))
			tt.SetLocale("en")
			tt.SetDirection(tc.dir)
			tt.Frame()
			if err := tt.Click("Find and replace"); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			panel, ok := tt.AccessByRole(ui.RoleGroup, "Find")
			if !ok {
				t.Fatal("missing Find toolbar")
			}
			hostLeft := float32(16)
			hostRight := float32(tc.winW - 16)
			if panel.Bounds.X < hostLeft || panel.Bounds.X+panel.Bounds.W > hostRight {
				t.Fatalf("%s: Find/Replace panel escaped host [%.1f, %.1f]: bounds=%+v", tc.name, hostLeft, hostRight, panel.Bounds)
			}
			// Native code panes always render LTR with the vertical scrollbar on the
			// trailing right edge; verify the panel clears that scrollbar gutter and
			// remains clear of the leading edge in wide hosts.
			rightGutter := hostRight - (panel.Bounds.X + panel.Bounds.W)
			if rightGutter < 12 {
				t.Fatalf("%s: scrollbar-side gutter too small: %.1f (bounds=%+v)", tc.name, rightGutter, panel.Bounds)
			}
			if tc.winW >= 700 && panel.Bounds.X < hostLeft+300 {
				t.Fatalf("%s: wide Find/Replace panel covered leading code lines: bounds=%+v", tc.name, panel.Bounds)
			}
		})
	}
}

func TestCodeEditorChainedRTLFlipsFindBarToLogicalEnd(t *testing.T) {
	source := strings.Repeat("let count = 1;\n", 14)
	state := editor.State{Buffer: editor.NewBuffer(source)}
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill), s.Padding(0, 16)).Children(func() {
			codeeditor.CodeEditor(&state, codeeditor.Options{
				Title:    prop.Str("editor.ts"),
				Controls: true,
				Height:   360,
			}).Direction(ui.RightToLeft)
		})
	}, testkit.WithSize(720, 520))
	tt.SetLocale("en")
	tt.Frame()
	if err := tt.Click("Find in code"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	panel, ok := tt.AccessByRole(ui.RoleGroup, "Find")
	if !ok {
		t.Fatal("missing Find toolbar")
	}
	hostLeft := float32(16)
	hostRight := float32(720 - 16)
	if panel.Bounds.X < hostLeft || panel.Bounds.X+panel.Bounds.W > hostRight {
		t.Fatalf("chained RTL Find panel escaped host: %+v", panel.Bounds)
	}
	if leftGutter := panel.Bounds.X - hostLeft; leftGutter < 12 {
		t.Fatalf("chained RTL Find panel missing logical-end gutter: %.1f (bounds=%+v)", leftGutter, panel.Bounds)
	}
	if panel.Bounds.X+panel.Bounds.W > hostRight-200 {
		t.Fatalf("chained RTL Find panel stayed on right instead of flipping to logical end: %+v", panel.Bounds)
	}
	tt.Type("count")
	tt.Frame()
	code := tt.MustAccessByRole(ui.RoleTextField, "editor.ts").Bounds
	hit, _ := state.Rect(state.Selection().Start())
	if got := tt.MustAccessByRole(ui.RoleGroup, "Find").Bounds; got.X != panel.Bounds.X || got.Y < code.Y+hit.Y+hit.H {
		t.Fatalf("logical-end panel %+v covered the match at %+v", got, hit)
	}
}

func TestCodeEditorFindRevealsCoveredMatch(t *testing.T) {
	line := strings.Repeat(" ", 50) + "match"
	state := editor.State{Buffer: editor.NewBuffer(line + strings.Repeat("\n", 15) + line), NoScrollPastEnd: true}
	tt := testkit.New(t, func() {
		codeeditor.CodeEditor(&state, codeeditor.Options{Title: prop.Str("Source"), Controls: true})
	}, testkit.WithSize(720, 480))
	tt.SetLocale("en")
	height := state.ViewportHeight()
	tt.MustClick("Find and replace")
	tt.Type("match")
	// Accessibility can already report the new bounds while the old panel
	// still paints over the match. Check the first image, too.
	first := tt.Image()
	tt.Frame()
	check := func() ui.Rect {
		t.Helper()
		panel := tt.MustAccessByRole(ui.RoleGroup, "Find").Bounds
		code := tt.MustAccessByRole(ui.RoleTextField, "Source").Bounds
		sel := state.Selection()
		start, _ := state.Rect(sel.Start())
		end, _ := state.Rect(sel.End())
		hit := ui.Rect{X: code.X + start.X, Y: code.Y + start.Y, W: end.X - start.X, H: start.H}
		if state.SelectedText() != "match" || hit.Empty() || hit.Intersect(code) != hit || !hit.Intersect(panel).Empty() {
			t.Fatalf("selection %v at %+v, editor %+v, panel %+v", sel, hit, code, panel)
		}
		return panel
	}
	panel := check()
	code := tt.MustAccessByRole(ui.RoleTextField, "Source").Bounds
	start, _ := state.Rect(state.Selection().Start())
	x, y := int(code.X+start.X+start.W), int(code.Y+start.Y+start.H/2)
	if got, want := first.RGBAAt(x, y), tt.Image().RGBAAt(x, y); got != want {
		t.Fatalf("match pixel changed after the panel moved: %v, want %v", got, want)
	}
	if !tt.Focused("Find text") {
		t.Fatal("revealing a match took focus from the query")
	}
	for _, label := range []string{"Next match", "Previous match"} {
		before := state.Selection()
		tt.MustClick(label)
		tt.Frame()
		if state.Selection() == before {
			t.Fatalf("%s did not change the selection", label)
		}
		if got := check(); got != panel {
			t.Fatalf("%s moved the panel from %+v to %+v", label, panel, got)
		}
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if !state.Focused() || state.ViewportHeight() != height {
		t.Fatal("closing Find did not restore the document's focus and viewport")
	}
}

func TestCodeEditorFindScrollsCoveredMatchBeforeMovingPanel(t *testing.T) {
	rows := strings.Repeat("row\n", 25)
	state := editor.State{Buffer: editor.NewBuffer(rows + strings.Repeat(" ", 50) + "hit\n" + rows)}
	tt := testkit.New(t, func() {
		codeeditor.CodeEditor(&state, codeeditor.Options{Title: prop.Str("Source"), Controls: true})
	}, testkit.WithSize(720, 480))
	tt.SetLocale("en")
	tt.MustClick("Find and replace")
	panel := tt.MustAccessByRole(ui.RoleGroup, "Find").Bounds
	code := tt.MustAccessByRole(ui.RoleTextField, "Source").Bounds
	state.ScrollTo(24)
	tt.Type("hit")
	check := func() {
		t.Helper()
		tt.Frame()
		hit, _ := state.Rect(state.Selection().Start())
		if got := tt.MustAccessByRole(ui.RoleGroup, "Find").Bounds; got != panel ||
			state.SelectedText() != "hit" || code.Y+hit.Y < panel.Y+panel.H || hit.Y+hit.H > code.H {
			t.Fatalf("expected visible match below fixed panel %+v, got panel %+v and match %+v", panel, got, hit)
		}
	}
	check()
	step := func(mods ui.Modifiers, key ui.Key) {
		t.Helper()
		state.ScrollTo(24)
		tt.Frame()
		if state.ScrollY() != state.LineTop(24) {
			t.Fatal("Find interfered with manual scrolling")
		}
		tt.Key(mods, key)
		check()
	}
	state.ScrollTo(24)
	tt.MustClick("Find text")
	tt.Frame()
	if state.ScrollY() != state.LineTop(24) {
		t.Fatal("clicking the query field scrolled the document")
	}
	step(0, ui.KeyEnter)
	mods, key := ui.Modifiers(0), ui.KeyF3
	if ui.Cmd == ui.Super {
		mods, key = ui.Cmd, ui.KeyG
	}
	step(mods, key)
	step(mods|ui.Shift, key)
	tt.MustFocus("Next match")
	step(0, ui.KeySpace)
	focusNativeCode(t, tt.Tester, "Source")
	state.ScrollTo(24)
	tt.Frame()
	tt.MustClick("Next match")
	check()
	focusNativeCode(t, tt.Tester, "Source")
	step(mods, key)
	step(ui.Cmd, ui.KeyF)
}

func TestCodeEditorFindLeavesRoomForText(t *testing.T) {
	height := ui.NewSignal(float32(240))
	source := strings.Repeat("\n", 5) + strings.Repeat(" ", 50) + "hit"
	state := editor.State{Buffer: editor.NewBuffer(source), NoScrollPastEnd: true}
	tt := testkit.New(t, func() {
		codeeditor.CodeEditor(&state, codeeditor.Options{Controls: true}).Style(s.Height(height))
	}, testkit.WithSize(720, 480))
	tt.SetLocale("en")
	tt.MustClick("Find and replace")
	top := tt.MustAccessByRole(ui.RoleGroup, "Find").Bounds.Y
	tt.Type("hit")
	tt.Frame()
	hit, _ := state.Rect(state.Selection().Start())
	if hit.Y < 0 || float64(hit.Y+hit.H) > state.ViewportHeight() || state.ScrollY() <= 0 {
		t.Fatalf("match at %+v, viewport %v, scroll %v", hit, state.ViewportHeight(), state.ScrollY())
	}
	height.Set(146)
	tt.Frame()
	if state.ViewportHeight() < float64(hit.H) {
		t.Fatalf("resize left less than one row: %v DIP", state.ViewportHeight())
	}
	if tt.FrameRequested() {
		tt.Frame()
	}
	if state.ViewportHeight() != 146 || tt.MustAccessByRole(ui.RoleGroup, "Find").Bounds.Y != top {
		t.Fatalf("resize did not release the panel inset: %v DIP", state.ViewportHeight())
	}
}

func TestCodeEditorFindRevealsFirstWrappedRow(t *testing.T) {
	match := strings.Repeat("n", 100)
	state := editor.State{Buffer: editor.NewBuffer(strings.Repeat(" ", 50) + match), SoftWrap: true}
	tt := testkit.New(t, func() {
		codeeditor.CodeEditor(&state, codeeditor.Options{Controls: true})
	}, testkit.WithSize(720, 480))
	tt.SetLocale("en")
	tt.MustClick("Find and replace")
	top := tt.MustAccessByRole(ui.RoleGroup, "Find").Bounds.Y
	tt.Type(match)
	tt.Frame()
	start, _ := state.Rect(state.Selection().Start())
	end, _ := state.Rect(state.Selection().End())
	if start.Y == end.Y || state.SelectedText() != match || top+start.Y+start.H >= tt.MustAccessByRole(ui.RoleGroup, "Find").Bounds.Y {
		t.Fatal("first row of the wrapped selection remained under Find")
	}
	state.FitContent = true
	state.Refresh()
	tt.Frame()
	if tt.FrameRequested() {
		tt.Frame()
	}
	if tt.MustAccessByRole(ui.RoleGroup, "Find").Bounds.Y != top {
		t.Fatal("FitContent retained the previous panel offset")
	}
}

func TestFindNavigationKeepsPointerTarget(t *testing.T) {
	source := "hit" + strings.Repeat(" ", 50) + "hit"
	st := editor.State{Buffer: editor.NewBuffer(source)}
	tt := testkit.New(t, func() { codeeditor.CodeEditor(&st, codeeditor.Options{Controls: true}) }, testkit.WithSize(720, 480))
	tt.SetLocale("en")
	tt.MustClick("Find in code")
	top := tt.MustAccessByRole(ui.RoleButton, "Next match").Bounds
	tt.Type("hit")
	tt.Frame()
	b := tt.MustAccessByRole(ui.RoleButton, "Next match").Bounds
	if b != top {
		t.Errorf("uncovered match moved Next from %v to %v", top, b)
	}
	p := ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2}
	for _, offset := range []int{strings.LastIndex(source, "hit"), 0} {
		tt.Press(p, 0)
		tt.Release(p)
		tt.Frame()
		if got := tt.MustAccessByRole(ui.RoleButton, "Next match").Bounds; !got.Contains(p) || st.Selection().Start() != offset || st.SelectedText() != "hit" {
			t.Fatalf("navigation moved button to %v or lost the match %v", got, st.Selection())
		}
	}
	tt.Type("X")
	if st.Buffer.String() != source {
		t.Fatalf("navigation sent typing into code: %q", st.Buffer.String())
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("hit")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if b := tt.MustAccessByRole(ui.RoleButton, "Next match").Bounds; b.Contains(p) || st.Selection().Start() != strings.LastIndex(source, "hit") {
		t.Fatalf("keyboard step left match covered at %v: %v", b, st.Selection())
	}
}

func TestFindKeepsUncoveredHitsFloating(t *testing.T) {
	rows := strings.Repeat("row\n", 24)
	st := editor.State{Buffer: editor.NewBuffer(strings.Repeat("/", 80) + "\n" + rows + "hit\n" + rows + "hit")}
	tt := testkit.New(t, func() { codeeditor.CodeEditor(&st, codeeditor.Options{Controls: true}) }, testkit.WithSize(720, 480))
	tt.SetLocale("en")
	st.ScrollTo(24)
	tt.MustClick("Find and replace")
	panel := tt.MustAccessByRole(ui.RoleGroup, "Find").Bounds
	height := st.ViewportHeight()
	tt.Type("hit")
	tt.Frame()
	if got := tt.MustAccessByRole(ui.RoleGroup, "Find").Bounds; got != panel || st.ViewportHeight() != height || st.SelectedText() != "hit" {
		t.Fatalf("unrelated first line moved Find from %v to %v, height %g to %g, query %v selection %v", panel, got, height, st.ViewportHeight(), st.FindQuery(), st.Selection())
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
			tt.MoveTo(ui.Point{X: 100, Y: 200})
			tt.Frame()
			code := tt.MustAccessByRole(ui.RoleTextField, "Source").Bounds
			panel := tt.MustAccessByRole(ui.RoleGroup, "Find").Bounds
			r, _ := st.Rect(0)
			y := code.Y + r.H/2
			if panel.Y < code.Y+r.H {
				y += code.H - float32(st.ViewportHeight())
			}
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

func TestFindNavigationWaitsForPointerRelease(t *testing.T) {
	for _, touch := range []bool{false, true} {
		st := editor.State{Buffer: editor.NewBuffer("hit" + strings.Repeat(" ", 50) + "hit")}
		tt := testkit.New(t, func() { codeeditor.CodeEditor(&st, codeeditor.Options{Controls: true}) }, testkit.WithSize(720, 480))
		tt.SetLocale("en")
		tt.MustClick("Find in code")
		tt.Type("hit")
		tt.Frame()
		button := func() ui.Rect { return tt.MustAccessByRole(ui.RoleButton, "Next match").Bounds }
		top := button()
		press, release := func(p ui.Point) { tt.Press(p, 0) }, tt.Release
		if touch {
			press, release = tt.FingerDown, tt.FingerUp
		}
		press(top.Center())
		release(top.Center())
		tt.Frame()
		if !button().Contains(top.Center()) || st.Selection().Start() == 0 {
			t.Fatalf("touch=%t navigation %v -> %v, selection=%v", touch, top, button(), st.Selection())
		}
		outside := ui.Point{X: 180, Y: 12}
		press(outside)
		if !touch {
			tt.MoveTo(ui.Point{X: outside.X + 5, Y: outside.Y})
		}
		tt.Frame()
		if !button().Contains(top.Center()) {
			t.Fatalf("touch=%t moved during press", touch)
		}
		release(outside)
		tt.Frame()
		if button().Contains(top.Center()) {
			t.Fatalf("touch=%t did not move after release", touch)
		}
	}
}
