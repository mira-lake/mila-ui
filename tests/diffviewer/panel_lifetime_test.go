package diffviewer_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/ui/diffviewer"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestPaneRemountKeepsDisabledWorkBounded(t *testing.T) {
	d := editor.DiffState{Old: editor.NewBuffer("old"), New: editor.NewBuffer("new")}
	layout := ui.NewSignal(editor.DiffSplit)
	disabled := ui.NewSignal(false)
	tt := tester(t, func() {
		diffviewer.DiffViewer(&d, diffviewer.Options{Height: 140, Layout: layout.Get}).Disabled(disabled.Get)
	}, 640, 240)
	cost := func() int {
		tt.Frame()
		before := tt.Stats().Restyled
		disabled.Set(true)
		tt.Frame()
		measured := tt.Stats().Restyled - before
		disabled.Set(false)
		tt.Frame()
		return measured
	}
	cost()
	first := cost()
	for range 8 {
		layout.Set(editor.DiffUnified)
		tt.Frame()
		layout.Set(editor.DiffSplit)
		tt.Frame()
	}
	if got := cost(); got > first {
		t.Fatalf("disabled restyled %d nodes after pane remounts, initially %d", got, first)
	}
}

func TestOpenFindFollowsEditingPermission(t *testing.T) {
	d := editor.DiffState{Old: editor.NewBuffer("old"), New: editor.NewBuffer("new")}
	edit := ui.NewSignal(false)
	tt := tester(t, func() { diffviewer.DiffViewer(&d, diffviewer.Options{Height: 180, Editable: edit.Get}) }, 720, 300)
	tt.SetLocale("en")
	focusNativeCode(t, tt, "New text")
	tt.Key(ui.Cmd, ui.KeyF)
	tt.Type("new")
	client := tt.TextInputState().Client
	for _, want := range []bool{false, true, false} {
		edit.Set(want)
		tt.Frame()
		tt.Frame()
		tt.Frame()
		if tt.TextInputState().Client != client {
			t.Error("permission change replaced the query input")
		}
		if _, ok := tt.AccessNamed("Find and replace"); ok != want || !d.BarOpen() || !tt.Focused("Find text") {
			t.Errorf("editable=%t: replace=%t, focused=%t, texts=%v", want, ok, tt.Focused("Find text"), tt.Texts())
		}
		if want {
			if err := tt.Click("Find and replace"); err != nil {
				t.Fatal(err)
			}
			if !tt.Focused("Replacement text") {
				t.Fatal("replacement did not open")
			}
		} else if _, ok := tt.AccessNamed("Replacement text"); ok {
			t.Error("replacement remained open in read-only mode")
		}
	}
}

func TestEmptyComparisonShowsNativeBars(t *testing.T) {
	for _, cmd := range []editor.Command{editor.Find, editor.GoToLine} {
		for _, fit := range []bool{false, true} {
			t.Run(fmt.Sprint(cmd, fit), func(t *testing.T) {
				d := editor.DiffState{Old: editor.NewBuffer(""), New: editor.NewBuffer(""), FitContent: fit}
				tt := tester(t, func() { diffviewer.DiffViewer(&d, diffviewer.Options{Height: 220}) }, 740, 340)
				tt.SetLocale("en")
				focusNativeCode(t, tt, "New text")
				d.Run(cmd)
				tt.Frame()
				tt.Frame()
				name := "Find text"
				if cmd == editor.GoToLine {
					name = "Go to line"
				}
				field, ok := tt.AccessByRole(ui.RoleTextField, name)
				r := field.Bounds
				if !ok || r.Empty() {
					t.Fatalf("missing %s: %v texts=%v height=%v", name, r, tt.Texts(), d.ViewportHeight())
				}
				im := tt.Image()
				distinct := 0
				for y := int(r.Y); y < int(r.Y+r.H); y++ {
					for x := int(r.X); x < int(r.X+r.W); x++ {
						if im.RGBAAt(x, y) != im.RGBAAt(int(r.X+5), int(r.Y+5)) {
							distinct++
						}
					}
				}
				if distinct < 20 {
					t.Errorf("empty comparison covered %s at %v (%d differing pixels)", name, r, distinct)
				}
			})
		}
	}
}

func TestViewerThemeOwnership(t *testing.T) {
	original := new(editor.Theme)
	d := editor.DiffState{Old: editor.NewBuffer("()"), New: editor.NewBuffer("()"), Theme: original}
	edit := ui.NewSignal(false)
	show := ui.NewSignal(true)
	tt := tester(t, func() {
		theme.AdoptAppearance(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight, HighContrast: true}))
		ui.Show(show.Get, func() { diffviewer.DiffViewer(&d, diffviewer.Options{Height: 140, Editable: edit.Get}) })
	}, 600, 240)

	if c := d.Theme.MatchingBracket; c.A != 0 || !c.IsSet() {
		t.Errorf("read-only matching bracket ink=%v", c)
	}
	show.Set(false)
	tt.Frame()
	if d.Theme != original {
		t.Error("unmount kept derived syntax theme")
	}
	show.Set(true)
	tt.Frame()
	host := new(editor.Theme)
	d.Theme = host
	edit.Set(true)
	tt.Frame()
	tt.Frame()
	if d.Theme != host {
		t.Error("appearance refresh overwrote host theme")
	}
	show.Set(false)
	tt.Frame()
	if d.Theme != host {
		t.Error("unmount overwrote host theme")
	}
}

func TestCollapsedSeparatorOwnership(t *testing.T) {
	for _, connectors := range []bool{false, true} {
		gap := strings.Repeat("same\n", 30)
		d := editor.DiffState{Old: editor.NewBuffer("a\n" + gap + "b"), New: editor.NewBuffer("c\n" + gap + "d"), Connectors: connectors}
		revision := ui.NewSignal(uint64(0))
		tt := tester(t, func() { diffviewer.DiffViewer(&d, diffviewer.Options{Height: 210, Revision: revision.Get}) }, 960, 320)
		tt.SetLocale("en")
		tt.Frame()
		var buttons []string
		for _, n := range tt.AccessAll() {
			if n.Role == ui.RoleButton && strings.Contains(n.Name, "unmodified") {
				buttons = append(buttons, n.Name)
			}
		}
		if len(buttons) != 1 {
			t.Errorf("connectors=%t, expand buttons=%v", connectors, buttons)
		}
		if len(buttons) == 0 {
			continue
		}
		if err := tt.Focus(buttons[0]); err != nil {
			t.Fatal(err)
		}
		tt.KeyPress(0, ui.KeySpace)
		revision.Set(1)
		tt.Frame()
		tt.KeyRelease(0, ui.KeySpace)
		if d.Expanded() {
			t.Errorf("Space crossed revision (connectors=%t)", connectors)
			continue
		}
		tt.Key(0, ui.KeySpace)
		if !d.Expanded() {
			t.Errorf("fresh Space failed (connectors=%t)", connectors)
		}
	}
}

func BenchmarkPaneDisabled(b *testing.B) {
	d := editor.DiffState{Old: editor.NewBuffer("old"), New: editor.NewBuffer("new")}
	layout := ui.NewSignal(editor.DiffSplit)
	disabled := ui.NewSignal(false)
	tt := tester(b, func() {
		diffviewer.DiffViewer(&d, diffviewer.Options{Height: 140, Layout: layout.Get}).Disabled(disabled.Get)
	}, 640, 240)
	for range 100 {
		layout.Set(editor.DiffUnified)
		tt.Frame()
		layout.Set(editor.DiffSplit)
		tt.Frame()
	}
	b.ReportAllocs()
	for b.Loop() {
		disabled.Set(!disabled.Peek())
		tt.Frame()
	}
}

func TestFindMissingPeerBandLeavesManualScroll(t *testing.T) {
	pad := strings.Repeat("line\n", 50)
	d := editor.DiffState{Old: editor.NewBuffer(pad + "before\n" + pad), New: editor.NewBuffer(pad + "needle\n" + pad), Editable: true, NoCaretFind: true, ExpandUnchanged: true}
	tt := tester(t, func() { diffviewer.DiffViewer(&d, diffviewer.Options{Height: 240}) }, 720, 350)
	tt.SetLocale("en")
	focusNativeCode(t, tt, "New text")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Key(ui.Cmd, ui.KeyF)
	tt.Type("needle")
	if err := tt.Click("Find in selection"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText("1 of 1") {
		t.Fatal(tt.Texts())
	}
	start := d.ScrollY()
	d.GoToHunk(0)
	tt.Frame()
	y := start - d.ViewportHeight() + 12
	if y <= 0 {
		t.Fatalf("expected scrolled match, got %g", start)
	}
	d.SetScrollY(y)
	tt.Frame()
	if err := tt.Click("Find and replace"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if got := d.ScrollY(); got != y {
		t.Fatalf("empty peer band scrolled from %g to %g (match viewport started at %g)", y, got, start)
	}
}

func BenchmarkFindViewportShrink(b *testing.B) {
	d := notedDiff()
	d.New = editor.NewBuffer("needle\n" + strings.Repeat("other row of text\n", 10000))
	d.ExpandUnchanged = true
	rev := ui.NewSignal(uint64(0))
	tt := tester(b, func() { diffviewer.DiffViewer(&d, diffviewer.Options{Height: 270, Revision: rev.Get}) }, 700, 400)
	tt.SetLocale("en")
	d.Run(editor.Find)
	tt.Frame()
	d.SetFindQuery(editor.FindQuery{Text: "need.e", Regexp: true})
	tt.Frame()
	tt.Frame()
	if !tt.HasText("1 of 1") {
		b.Fatal(tt.Texts())
	}
	b.ReportAllocs()
	for b.Loop() {
		prev := d.ViewportHeight()
		d.Annotations[0].Height = 120 - d.Annotations[0].Height
		rev.Set(rev.Peek() + 1)
		tt.Frame()
		if d.ViewportHeight() == prev {
			b.Fatal("viewport height unchanged")
		}
	}
}

func TestFindNoteResizePreservesScroll(t *testing.T) {
	d := notedDiff()
	d.New = editor.NewBuffer(strings.Repeat("line\n", 8) + "needle\n" + strings.Repeat("row\n", 80))
	d.ExpandUnchanged = true
	rev := ui.NewSignal(uint64(0))
	tt := tester(t, func() { diffviewer.DiffViewer(&d, diffviewer.Options{Height: 310, Revision: rev.Get}) }, 700, 400)
	tt.SetLocale("en")
	d.Run(editor.Find)
	tt.Frame()
	d.SetFindQuery(editor.FindQuery{Text: "need.e", Regexp: true})
	tt.Frame()
	tt.Frame()
	if !tt.HasText("1 of 1") {
		t.Fatal(tt.Texts())
	}
	start := d.ScrollY()
	d.Annotations[0].Height = 130
	rev.Set(1)
	tt.Frame()
	if d.ScrollY() != start {
		t.Fatalf("annotation resize scrolled from %g to %g", start, d.ScrollY())
	}
}

func TestScopeRechecksExpansionFromNativePart(t *testing.T) {
	source := func(call string) *editor.Buffer {
		return editor.NewBuffer("package demo\n\nfunc process() {\n\t" + call + "\n" + strings.Repeat("\twork()\n", 25) + "\t" + call + "\n" + strings.Repeat("\twork()\n", 18) + "\t" + call + "\n}")
	}
	d := editor.DiffState{Old: source("before()"), New: source("after()"), ContextLines: 2, ExpansionLines: 7}
	rev := ui.NewSignal(uint64(0))
	var first *editor.DiffSeparator
	tt := tester(t, func() {
		diffviewer.DiffViewer(&d, diffviewer.Options{Height: 560, Revision: rev.Get, ShowScopeContext: true})
		render := d.RenderSeparator
		d.RenderSeparator = func(bar ui.Element, part *editor.DiffSeparator) {
			if part.Lines == 21 {
				first = part
			}
			render(bar, part)
		}
	}, 900, 700)
	tt.Frame()
	if first == nil || !tt.HasText("func process() {") {
		t.Fatal(tt.Texts())
	}
	first.ExpandDown()
	tt.Frame()
	rev.Set(1)
	tt.Frame()
	tt.Frame()
	if tt.HasText("func process() {") {
		t.Fatalf("partial expansion left stale scope hints: %v", tt.Texts())
	}
}
