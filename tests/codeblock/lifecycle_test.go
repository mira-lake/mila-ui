package codeblock_test

import (
	"fmt"
	"math"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestCodeBlockPanelPaddingKeepsKeysOutOfReader(t *testing.T) {
	for _, tool := range []struct {
		name   string
		alt    string
		role   ui.AccessRole
		key    ui.Key
		docked bool
	}{
		{"Find in code", "查找代码", ui.RoleGroup, ui.KeyF, true},
		{"Go to line", "跳转到行", ui.RoleDialog, ui.KeyG, false},
	} {
		for _, controls := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/controls=%t", tool.name, controls), func(t *testing.T) {
				var state codeblock.State
				const source = "first line\nsecond line\nthird line\nfourth line\n"
				tt := testkit.New(t, func() {
					codeblock.CodeBlock(&state, source, codeblock.Options{Label: prop.Str("Source"), Controls: controls, Height: 240})
				}, testkit.WithSize(700, 420))
				tt.SetLocale("en")
				tt.Frame()
				clickCodeBody(t, tt.Tester, "Source")
				tt.Key(0, ui.KeyHome)
				tt.Key(ui.Ctrl, tool.key)
				panel, ok := tt.AccessByRole(tool.role, tool.name)
				if !ok {
					panel, ok = tt.AccessByRole(tool.role, tool.alt)
				}
				if !ok {
					t.Fatalf("missing %q", tool.name)
				}
				reader := state.Editor()
				if tool.docked {
					clickCodeBody(t, tt.Tester, "Source")
				} else {
					tt.ClickAt(ui.Point{X: panel.Bounds.X + panel.Bounds.W + 8, Y: panel.Bounds.Y + panel.Bounds.H/2})
				}
				tt.Key(0, ui.KeyHome)
				start := reader.Selection()
				tt.Key(0, ui.KeyEnd)
				if !reader.Focused() || reader.Selection() == start {
					t.Fatal("click beside the open panel did not route End to the reader")
				}
				tt.Key(0, ui.KeyHome)
				before := reader.Selection()
				tt.ClickAt(ui.Point{X: panel.Bounds.X + 3, Y: panel.Bounds.Y + panel.Bounds.H/2})
				tt.Key(0, ui.KeyEnd)
				if reader.Focused() || reader.Selection() != before {
					t.Fatalf("padding sent End to the reader: selection %v -> %v", before, reader.Selection())
				}
				tt.Key(0, ui.KeyEscape)
				_, openA := tt.AccessByRole(tool.role, tool.name)
				_, openB := tt.AccessByRole(tool.role, tool.alt)
				if openA || openB || !reader.Focused() {
					t.Fatal("Escape did not close the panel and return focus to the reader")
				}
				tt.Key(0, ui.KeyEnd)
				if reader.Selection() == before {
					t.Fatal("refocused reader did not receive End")
				}
			})
		}
	}
}

func TestCodeBlockEditorQueryBeforeFirstSource(t *testing.T) {
	var st codeblock.State
	// Host code can inspect the retained editor before building its first view.
	view := st.Editor()
	_ = view.Selection()
	buffer := view.Buffer
	tt := testkit.New(t, func() {
		codeblock.CodeBlock(&st, "α needle\r\nneedle", codeblock.Options{
			Title: prop.Str("source"), Controls: true, Height: 160,
		}).Key("reader")
	}, testkit.WithSize(400, 250))
	if !view.ReadOnly || view.Buffer != buffer {
		t.Fatal("first source did not retain the initialized read-only editor and buffer")
	}
	if err := tt.Click("查找代码"); err != nil {
		t.Fatal(err)
	}
	if !tt.Focused("查找内容") {
		t.Fatal("first source did not install the CodeBlock find field")
	}
	tt.Type("needle")
	if count, _ := st.Editor().FindMatches(); count != 2 {
		t.Fatalf("native query got %d matches, want 2", count)
	}
}

func TestCodeBlockFindFocusAfterUnmount(t *testing.T) {
	var st codeblock.State
	mounted := ui.NewSignal(true)
	source := ui.NewSignal(strings.Repeat("α needle\r\n", 100))
	tt := testkit.New(t, func() {
		ui.Show(mounted.Get, func() {
			codeblock.CodeBlock(&st, source, codeblock.Options{
				Title: prop.Str("source"), Controls: true, Height: 160,
			}).Key("reader")
		}, func() {
			ui.Button("Other").Key("other")
		})
	}, testkit.WithSize(400, 250))
	clickCodeBody(t, tt.Tester, "source")
	tt.Key(ui.Ctrl, ui.KeyF)
	if !tt.Focused("查找内容") {
		t.Fatal("keyboard find did not focus its query")
	}
	tt.Type("needle")
	mounted.Set(false)
	tt.Frame()
	if err := tt.Click("Other"); err != nil {
		t.Fatal(err)
	}
	next := source.Peek() + "needle"
	source.Set(next)
	st.SetSource(next)
	mounted.Set(true)
	tt.Frame()
	if count, _ := st.Editor().FindMatches(); count != 101 {
		t.Fatalf("remounted query got %d matches after replacement, want 101", count)
	}
	if tt.Focused("查找内容") {
		t.Fatal("remounted query took focus without an action")
	}
	if err := tt.Click("查找代码"); err != nil {
		t.Fatal(err)
	}
	if !st.Editor().Focused() {
		t.Fatal("closing remounted find did not return focus to code")
	}
	if err := tt.Click("查找代码"); err != nil {
		t.Fatal(err)
	}
	if !tt.Focused("查找内容") {
		t.Fatal("reopened find did not focus the remounted query")
	}
	tt.Key(0, ui.KeyEscape)
	if !st.Editor().Focused() {
		t.Fatal("Escape did not return focus to remounted code")
	}
}

func TestCodeBlockOwnerReplacementDoesNotCarryNativeFocus(t *testing.T) {
	var first, second codeblock.State
	shown := ui.NewSignal(&first)
	tt := testkit.New(t, func() {
		ui.For(func() []*codeblock.State { return []*codeblock.State{shown.Get()} }, func(st *codeblock.State) *codeblock.State { return st }, func(st *codeblock.State) {
			codeblock.CodeBlock(st, "needle\nneedle", codeblock.Options{
				Title:    prop.Str("source"),
				Controls: true,
				Copy:     true,
				Height:   140,
			})
		})
	}, testkit.WithSize(400, 250))
	clickCodeBody(t, tt.Tester, "source")
	tt.Key(ui.Ctrl, ui.KeyF)
	tt.Type("needle")
	if !tt.Focused("查找内容") {
		t.Fatal("original query did not have focus")
	}
	// Prepare the other reader independently with an already-open native query.
	second.SetSource("needle\nneedle")
	second.Editor().Find("needle")
	shown.Set(&second)
	tt.Frame()
	if tt.Focused("查找内容") || second.Editor().Focused() {
		t.Fatalf("replacement reader inherited focus from the previous owner: queryFocused=%t secondEdFocused=%t firstEdFocused=%t", tt.Focused("查找内容"), second.Editor().Focused(), first.Editor().Focused())
	}
	if n, _ := second.Editor().FindMatches(); n != 2 {
		t.Fatalf("replacement reader lost its own query: got %d matches", n)
	}
}

func TestCodeBlockNonfiniteHeightsUseContentDefaults(t *testing.T) {
	for name, value := range map[string]float32{"NaN": float32(math.NaN()), "infinity": float32(math.Inf(1))} {
		t.Run(name, func(t *testing.T) {
			for _, compact := range []bool{false, true} {
				var state codeblock.State
				tt := testkit.New(t, func() {
					codeblock.CodeBlock(&state, "single line", codeblock.Options{
						Label: prop.Str("source"), Compact: compact, Height: value, MaxHeight: value,
					})
				}, testkit.WithSize(260, 300))
				tt.Frame()
				box, ok := tt.Find("source")
				want := float32(84)
				if compact {
					want = 31.5
				}
				if !ok || box.H != want {
					t.Fatalf("compact=%t, bad height: %v (want %g)", compact, box, want)
				}
			}
		})
	}
}

func TestCodeBlockNarrowRTLToolbarKeepsCopyAndCollapseReachable(t *testing.T) {
	const source = "package example\r\n"
	var state codeblock.State
	tt := testkit.New(t, func() {
		codeblock.CodeBlock(&state, source, codeblock.Options{
			Title: prop.Str("Long source name"), Language: prop.Str("go"), Controls: true, Collapsible: true, Copy: true,
			Height: 120,
		})
	}, testkit.WithSize(240, 260))
	tt.SetLocale("en")
	tt.SetDirection(ui.RightToLeft)
	tt.Frame()
	if err := tt.Click("Copy original source"); err != nil {
		t.Fatal(err)
	}
	if tt.Clipboard() != source {
		t.Fatalf("RTL toolbar copy got %q, want %q", tt.Clipboard(), source)
	}
	if err := tt.Click("Collapse code"); err != nil {
		t.Fatal(err)
	}
	if !state.Collapsed() {
		t.Fatal("RTL toolbar collapse button did not collapse code")
	}
}
