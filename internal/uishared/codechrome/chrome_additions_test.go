package codechrome

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestHeaderRendersTitleSubtitleBadgeAndActions(t *testing.T) {
	title := ui.NewSignal("main.go")
	badge := ui.NewSignal("Go")
	tt := newChromeTester(t, 420, 80, theme.AppearanceLight, func() {
		Header(HeaderOptions{
			Title:    title.Get,
			Subtitle: prop.Str("42 lines"),
			Badge:    badge.Get,
			Tools: func() {
				ui.Text("Tool")
			},
			Actions: func() {
				ui.Text("Save")
			},
		})
	})
	tt.Frame()
	if !tt.HasText("main.go") || !tt.HasText("42 lines") || !tt.HasText("Go") || !tt.HasText("Tool") || !tt.HasText("Save") {
		t.Fatalf("missing header texts: %q", tt.Texts())
	}
	title.Set("server.go")
	badge.Set("")
	tt.Frame()
	if !tt.HasText("server.go") || tt.HasText("Go") {
		t.Fatalf("header did not update reactively: %q", tt.Texts())
	}
}

func TestHeaderTooltipOnlyWhenTruncated(t *testing.T) {
	width := ui.NewSignal(float32(560))
	title := ui.NewSignal("main.go")
	sub := ui.NewSignal("TypeScript")
	tt := newChromeTester(t, 600, 160, theme.AppearanceLight, func() {
		ui.Column().Style(s.Padding(20), s.Dynamic(func() s.Attr { return s.Width(width.Get()) })).Children(func() {
			Header(HeaderOptions{
				Title:    title.Get,
				Subtitle: sub.Get,
			})
		})
	})
	tt.Frame()

	hoverTip := func(target string) (ui.AccessInfo, bool) {
		r, ok := tt.Find(target)
		if !ok {
			t.Fatalf("missing header text %q", target)
		}
		tt.MoveTo(r.Center())
		tt.Advance(time.Second)
		return tt.AccessByRole(ui.RoleTooltip, "")
	}

	// Untruncated title and subtitle must not pop up redundant tooltips.
	if tip, ok := hoverTip("main.go"); ok {
		t.Fatalf("untruncated header title showed redundant tooltip: %+v", tip)
	}
	tt.MoveTo(ui.Point{X: 2, Y: 2})
	if tip, ok := hoverTip("TypeScript"); ok {
		t.Fatalf("untruncated header subtitle showed redundant tooltip: %+v", tip)
	}

	// Narrow width truncates long title and long subtitle; both must show full tooltips.
	tt.MoveTo(ui.Point{X: 2, Y: 2})
	longTitle := "internal/gallery/very-long-component-header-filename.go"
	longSub := "TypeScript React Extended Metadata Subtitle"
	title.Set(longTitle)
	sub.Set(longSub)
	width.Set(220)
	tt.Frame()

	if tip, ok := hoverTip(longTitle); !ok || tip.Name != longTitle {
		t.Fatalf("truncated header title missing full tooltip: ok=%t tip=%+v", ok, tip)
	}
	tt.MoveTo(ui.Point{X: 2, Y: 2})
	if tip, ok := hoverTip(longSub); !ok || tip.Name != longSub {
		t.Fatalf("truncated header subtitle missing full tooltip: ok=%t tip=%+v", ok, tip)
	}
}

func TestHeaderTooltipUpdatesOnWidthChangeWithoutPointerMove(t *testing.T) {
	width := ui.NewSignal(float32(220))
	longTitle := "internal/gallery/very-long-component-header-filename.go"
	tt := newChromeTester(t, 760, 160, theme.AppearanceLight, func() {
		ui.Column().Style(s.Padding(20), s.Dynamic(func() s.Attr { return s.Width(width.Get()) })).Children(func() {
			Header(HeaderOptions{
				Title:    prop.Str(longTitle),
				Subtitle: prop.Str("Go"),
			})
		})
	})
	tt.Frame()

	r, ok := tt.Find(longTitle)
	if !ok {
		t.Fatalf("missing header title %q", longTitle)
	}
	// Hover once inside the narrow title box; keep pointer completely stationary.
	tt.MoveTo(r.Center())
	tt.Advance(time.Second)
	if tip, ok := tt.AccessByRole(ui.RoleTooltip, ""); !ok || tip.Name != longTitle {
		t.Fatalf("truncated title missing initial tooltip: ok=%t tip=%+v", ok, tip)
	}

	// Widen without moving pointer: title fits, tooltip must disappear.
	width.Set(680)
	tt.Frame()
	tt.Frame()
	if tip, ok := tt.AccessByRole(ui.RoleTooltip, ""); ok {
		t.Fatalf("tooltip stayed visible after widening without pointer move: %+v", tip)
	}

	// Narrow again without moving pointer: title truncates again, tooltip must reappear.
	width.Set(220)
	tt.Frame()
	tt.Frame()
	tt.Advance(time.Second)
	if tip, ok := tt.AccessByRole(ui.RoleTooltip, ""); !ok || tip.Name != longTitle {
		t.Fatalf("tooltip did not reappear after narrowing without pointer move: ok=%t tip=%+v", ok, tip)
	}
}

func TestHeaderTooltipUpdatesOnCopyChangeWithoutPointerMove(t *testing.T) {
	longA := "internal/services/very-long-header-filename-alpha.go"
	longB := "internal/services/very-long-header-filename-beta.go"
	longC := "internal/services/very-long-header-filename-gamma.go"
	title := ui.NewSignal(longA)
	tt := newChromeTester(t, 280, 160, theme.AppearanceLight, func() {
		ui.Column().Style(s.Padding(20), s.Width(220)).Children(func() {
			Header(HeaderOptions{
				Title:    title.Get,
				Subtitle: prop.Str("Go"),
			})
		})
	})
	tt.Frame()

	r, ok := tt.Find(longA)
	if !ok {
		t.Fatalf("missing header title %q", longA)
	}
	// Hover once and keep pointer stationary across all copy transitions.
	tt.MoveTo(r.Center())
	tt.Advance(time.Second)
	if tip, ok := tt.AccessByRole(ui.RoleTooltip, ""); !ok || tip.Name != longA {
		t.Fatalf("initial truncated title tooltip missing: ok=%t tip=%+v", ok, tip)
	}

	// Changing to another truncated title must live-update the shown tooltip text.
	title.Set(longB)
	tt.Frame()
	if tip, ok := tt.AccessByRole(ui.RoleTooltip, ""); !ok || tip.Name != longB {
		t.Fatalf("shown tooltip did not update on title change without pointer move: ok=%t tip=%+v", ok, tip)
	}

	// Changing to a short untruncated title must hide the tooltip.
	title.Set("a.go")
	tt.Frame()
	tt.Frame()
	if tip, ok := tt.AccessByRole(ui.RoleTooltip, ""); ok {
		t.Fatalf("tooltip stayed visible after switching to short title without pointer move: %+v", tip)
	}

	// Changing back to a truncated title must show the new tooltip without pointer move.
	title.Set(longC)
	tt.Frame()
	tt.Frame()
	tt.Advance(time.Second)
	if tip, ok := tt.AccessByRole(ui.RoleTooltip, ""); !ok || tip.Name != longC {
		t.Fatalf("tooltip did not appear after switching back to long title without pointer move: ok=%t tip=%+v", ok, tip)
	}
}

func TestSearchFindBarNavigationAndShortcuts(t *testing.T) {
	query := ui.NewSignal("foo")
	count := ui.NewSignal(3)
	active := ui.NewSignal(1)
	busy := ui.NewSignal(false)
	var nexts, prevs, closes int
	tt := newChromeTester(t, 360, 120, theme.AppearanceLight, func() {
		SearchFindBar(SearchFindBarOptions{
			Query:     query,
			Count:     count.Get,
			Active:    active.Get,
			Busy:      busy.Get,
			AutoFocus: true,
			OnNext:    func() { nexts++ },
			OnPrev:    func() { prevs++ },
			OnClose:   func() { closes++ },
		})
	})
	tt.Frame()
	if !tt.HasText("1/3") {
		t.Fatalf("expected match counter 1/3, texts=%q", tt.Texts())
	}
	tt.Key(0, ui.KeyEnter)
	tt.Key(ui.Shift, ui.KeyEnter)
	tt.Frame()
	if nexts != 1 || prevs != 1 {
		t.Fatalf("enabled shortcut counts = (%d,%d), want (1,1)", nexts, prevs)
	}

	// Enter and Shift+Enter must be suppressed while Busy is true.
	busy.Set(true)
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	tt.Key(ui.Shift, ui.KeyEnter)
	tt.Frame()
	if nexts != 1 || prevs != 1 {
		t.Fatalf("Enter/Shift+Enter fired while Busy: (%d,%d), want (1,1)", nexts, prevs)
	}

	// Enter and Shift+Enter must also be suppressed when match count is 0.
	busy.Set(false)
	count.Set(0)
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	tt.Key(ui.Shift, ui.KeyEnter)
	tt.Frame()
	if nexts != 1 || prevs != 1 {
		t.Fatalf("Enter/Shift+Enter fired with 0 matches: (%d,%d), want (1,1)", nexts, prevs)
	}

	// Escape still closes even with 0 matches.
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if closes != 1 {
		t.Fatalf("Escape close count = %d, want 1", closes)
	}
}

func TestSearchFindBarBlocksMidPressAncestorDisabledRelease(t *testing.T) {
	query := ui.NewSignal("foo")
	count := ui.NewSignal(3)
	active := ui.NewSignal(1)
	parentDisabled := ui.NewSignal(false)
	var nexts, prevs, closes int
	tt := newChromeTester(t, 360, 120, theme.AppearanceLight, func() {
		ui.Column().Style(s.Width(s.Fill)).Disabled(parentDisabled).Children(func() {
			SearchFindBar(SearchFindBarOptions{
				Query:   query,
				Count:   count.Get,
				Active:  active.Get,
				OnNext:  func() { nexts++ },
				OnPrev:  func() { prevs++ },
				OnClose: func() { closes++ },
			})
		})
	})
	tt.SetLocale("en")
	tt.Frame()

	for _, tc := range []struct {
		name  string
		count *int
	}{
		{"Close find", &closes},
		{"Previous match", &prevs},
		{"Next match", &nexts},
	} {
		pt := mustAccessByRole(t, tt, ui.RoleButton, tc.name).Bounds.Center()
		tt.Press(pt, 0)
		parentDisabled.Set(true)
		tt.Release(pt)
		tt.Frame()
		if *tc.count != 0 {
			t.Fatalf("%s fired on mid-press ancestor-disabled release: count=%d", tc.name, *tc.count)
		}

		parentDisabled.Set(false)
		tt.Frame()
		tt.ClickAt(pt)
		tt.Frame()
		if *tc.count != 1 {
			t.Fatalf("%s did not fire after re-enabling ancestor: count=%d", tc.name, *tc.count)
		}
	}
}

func TestEditorFontAttr(t *testing.T) {
	attr := EditorFontAttr(editor.Font{})
	_ = attr
}

func TestSameFuncDistinguishesClosureInstances(t *testing.T) {
	makeClosure := func(tag int) func() int {
		return func() int { return tag }
	}
	a := makeClosure(1)
	b := makeClosure(2)
	var nilFn func() int
	var otherNilFn func(string)

	if !SameFunc(a, a) {
		t.Fatal("expected identical closure to match")
	}
	if SameFunc(a, b) {
		t.Fatal("expected distinct closures from same factory to differ")
	}
	if !SameFunc(nil, nil) {
		t.Fatal("expected two untyped nils to match")
	}
	if !SameFunc(nilFn, nilFn) {
		t.Fatal("expected two typed nil functions to match")
	}
	if !SameFunc(nil, nilFn) || !SameFunc(nilFn, nil) {
		t.Fatal("expected untyped nil and typed nil function to match")
	}
	if !SameFunc(nilFn, otherNilFn) {
		t.Fatal("expected typed nil functions to match")
	}
	if SameFunc(a, nilFn) || SameFunc(a, nil) || SameFunc(nil, a) {
		t.Fatal("expected non-nil closure and nil to differ")
	}
}

func TestViewWithPanelsDistinguishesFactoryClosures(t *testing.T) {
	makeHostFind := func(tag int, hits *int) func(ui.Element, *editor.FindBar) {
		return func(bar ui.Element, f *editor.FindBar) {
			*hits += tag
			PanelRenderer{}.OverlayFindBar(bar, f, nil)
		}
	}
	var hits1, hits2 int
	origFind := makeHostFind(1, &hits1)
	otherHostFind := makeHostFind(10, &hits2)
	if SameFunc(origFind, otherHostFind) {
		t.Fatal("SameFunc treated distinct factory closures as equal")
	}

	st1 := editor.State{
		Buffer:        editor.NewBuffer("alpha\nbeta"),
		RenderFindBar: origFind,
	}
	st2 := editor.State{
		Buffer:        editor.NewBuffer("gamma\ndelta"),
		RenderFindBar: otherHostFind,
	}
	show1 := ui.NewSignal(true)
	show2 := ui.NewSignal(true)

	tt := newChromeTester(t, 480, 220, theme.AppearanceLight, func() {
		ui.Show(show1, func() {
			el, _ := ViewWithPanels(&st1)
			el.Style(s.Size(s.Fill))
		})
		ui.Show(show2, func() {
			el, _ := ViewWithPanels(&st2)
			el.Style(s.Size(s.Fill))
		})
	})
	tt.SetLocale("en")
	tt.Frame()

	// Both ViewWithPanels mounts install closures from the exact same literal.
	// Replacing st1.RenderFindBar with st2.RenderFindBar must be detected as a
	// distinct closure instance so unmounting st1 does not clobber it.
	if SameFunc(st1.RenderFindBar, st2.RenderFindBar) {
		t.Fatal("ViewWithPanels dispatchers for distinct states compared equal")
	}
	replacement := st2.RenderFindBar
	st1.RenderFindBar = replacement
	show1.Set(false)
	tt.Frame()
	if !SameFunc(st1.RenderFindBar, replacement) {
		t.Fatal("unmounting st1 clobbered replacement closure sharing the same code entry point")
	}
	show2.Set(false)
	tt.Frame()
}

func TestViewWithPanelsUntracksEditorMountSignals(t *testing.T) {
	t.Run("dynamic-scope-ignores-editor-mount-signals", func(t *testing.T) {
		st := editor.State{
			Buffer: editor.NewBuffer("alpha\nbeta\ngamma"),
		}
		outerKey := ui.NewSignal(0)
		mounts := 0
		var parts *PanelParts

		tt := newChromeTester(t, 480, 220, theme.AppearanceLight, func() {
			ui.Dynamic(func() {
				_ = outerKey.Get()
				mounts++
				var el ui.Element
				el, parts = ViewWithPanels(&st)
				el.Style(s.Size(s.Fill))
			})
		})
		tt.SetLocale("en")
		tt.Frame()
		if mounts != 1 {
			t.Fatalf("initial mounts = %d, want 1", mounts)
		}

		// Locale, theme, buffer edits, and native find panel transitions must
		// not re-run the outer tracking scope that mounted ViewWithPanels.
		tt.SetLocale("zh-Hans")
		tt.Frame()
		tt.SetLocale("en")
		tt.Frame()
		st.Buffer.Set("prefix alpha\nbeta\ngamma")
		st.Run(editor.Find)
		tt.Frame()
		if !parts.FindOpen().Peek() {
			t.Fatal("expected native find bar to open")
		}
		if f := parts.FindBar().Peek(); f != nil {
			f.Close()
		}
		tt.Frame()
		if mounts != 1 {
			t.Fatalf("outer Dynamic reran on editor internal signals: mounts=%d, want 1", mounts)
		}

		// Explicit outer signal change still remounts normally.
		outerKey.Set(1)
		tt.Frame()
		if mounts != 2 {
			t.Fatalf("mounts after explicit outer signal change = %d, want 2", mounts)
		}
	})

	t.Run("body-mount-preserves-window-on-locale-switch", func(t *testing.T) {
		st := editor.State{
			Buffer: editor.NewBuffer("hello\nworld"),
		}
		rootMounts := 0
		tt := newChromeTester(t, 480, 220, theme.AppearanceLight, func() {
			rootMounts++
			el, _ := ViewWithPanels(&st)
			el.Style(s.Size(s.Fill))
		})
		tt.SetLocale("en")
		tt.Frame()
		tt.SetLocale("zh-Hans")
		tt.Frame()
		if rootMounts != 1 {
			t.Fatalf("SetLocale rebuilt window root after ViewWithPanels: rootMounts=%d, want 1", rootMounts)
		}
	})
}
