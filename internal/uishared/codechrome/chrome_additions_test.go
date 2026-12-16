package codechrome

import (
	"reflect"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uishared/clipboard"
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

func TestCopyActionCopiesAndTracksReceipt(t *testing.T) {
	payload := "fmt.Println(1)"
	var copied string
	var status ui.Reader[clipboard.Status]
	tt := newChromeTester(t, 240, 80, theme.AppearanceLight, func() {
		_, status = copyAction(copyActionOptions{
			Source:   func() string { return payload },
			Label:    prop.Str("Copy"),
			Compact:  true,
			Duration: 1500 * time.Millisecond,
			OnCopied: func(v string) { copied = v },
		})
	})
	tt.Frame()
	if status.Peek() != clipboard.Idle {
		t.Fatalf("initial status = %v, want Idle", status.Peek())
	}
	mustClick(t, tt, "Copy")
	tt.Frame()
	if copied != payload {
		t.Fatalf("OnCopied = %q, want %q", copied, payload)
	}
	if status.Peek() != clipboard.Succeeded {
		t.Fatalf("status after copy = %v, want Succeeded", status.Peek())
	}
}

func TestMountEditorPanelsRestoresHostRenderersAndToggles(t *testing.T) {
	st := &editor.State{Buffer: editor.NewBuffer("alpha\nbeta\ngamma\n")}
	hostFindCalled := 0
	origFind := func(bar ui.Element, f *editor.FindBar) {
		hostFindCalled++
		editor.DefaultFindBar(bar, f)
	}
	origLine := func(ui.Element, *editor.GoToLineBar) {}
	origCompletions := func(ui.Element, *editor.CompletionMenu) {}
	st.RenderFindBar = origFind
	st.RenderGoToLine = origLine
	st.RenderCompletions = origCompletions

	mounted := ui.NewSignal(true)
	var disp *editorPanelDispatcher
	tt := newChromeTester(t, 400, 220, theme.AppearanceLight, func() {
		ui.Show(mounted, func() {
			view := editor.View(st)
			disp = mountEditorPanels(st, view, panelOptions{})
		})
	})
	tt.Frame()
	if disp.isFindOpen().Peek() {
		t.Fatal("find should start closed")
	}
	disp.toggle(editor.Find)
	tt.Frame()
	if !disp.isFindOpen().Peek() || hostFindCalled == 0 {
		t.Fatalf("expected find open via host hook: open=%v hostFindCalled=%d", disp.isFindOpen().Peek(), hostFindCalled)
	}
	disp.toggle(editor.Find)
	tt.Frame()
	if disp.isFindOpen().Peek() {
		t.Fatal("second toggle(Find) should close find panel")
	}

	mounted.Set(false)
	tt.Frame()
	if reflect.ValueOf(st.RenderFindBar).Pointer() != reflect.ValueOf(origFind).Pointer() {
		t.Fatal("host RenderFindBar was not restored to exact pre-mount hook on unmount")
	}
	if reflect.ValueOf(st.RenderGoToLine).Pointer() != reflect.ValueOf(origLine).Pointer() {
		t.Fatal("host RenderGoToLine was not restored to exact pre-mount hook on unmount")
	}
	if reflect.ValueOf(st.RenderCompletions).Pointer() != reflect.ValueOf(origCompletions).Pointer() {
		t.Fatal("host RenderCompletions was not restored to exact pre-mount hook on unmount")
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

func TestEditorFontAttrAndStyle(t *testing.T) {
	attr := EditorFontAttr(editor.Font{})
	_ = attr
	tt := newChromeTester(t, 200, 60, theme.AppearanceLight, func() {
		ui.Text("code").Style(editorFontStyle(nil, 1.1))
	})
	tt.Frame()
	if !tt.HasText("code") {
		t.Fatalf("expected text rendered with editorFontStyle")
	}
}

func TestSameFuncDistinguishesClosureInstances(t *testing.T) {
	makeClosure := func(tag int) func() int {
		return func() int { return tag }
	}
	a := makeClosure(1)
	b := makeClosure(2)
	var nilFn func() int

	if !SameFunc(a, a) {
		t.Fatal("expected identical closure to match")
	}
	if SameFunc(a, b) {
		t.Fatal("expected distinct closures from same literal to differ")
	}
	if !SameFunc(nilFn, nilFn) {
		t.Fatal("expected two typed nil functions to match")
	}
	if SameFunc(a, nilFn) {
		t.Fatal("expected non-nil closure and nil function to differ")
	}
}
