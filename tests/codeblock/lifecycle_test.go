package codeblock_test

import (
	"fmt"
	"math"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/codeblock"
)

func TestCodeBlockPanelPaddingKeepsKeysOutOfReader(t *testing.T) {
	for _, tool := range []struct {
		name string
		role ui.Role
		key  ui.Key
	}{
		{"Find", ui.RoleToolbar, ui.KeyF},
		{"Go to line", ui.RoleDialog, ui.KeyG},
	} {
		for _, controls := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/controls=%t", tool.name, controls), func(t *testing.T) {
				var state codeblock.State
				const source = "first line\nsecond line\nthird line\nfourth line\n"
				tt := ui.NewTester(func(c *ui.Context) {
					codeblock.CodeBlock(c, &state, source, codeblock.Options{Label: "Source", Controls: controls, Height: 240})
				}, 700, 420)
				tt.SetLocale("en")
				clickCodeBody(t, tt, "Source")
				tt.Key(0, ui.KeyHome)
				tt.Key(ui.Ctrl, tool.key)
				panel, ok := tt.AccessByRole(tool.role, tool.name)
				if !ok {
					t.Fatalf("missing %q", tool.name)
				}
				reader := state.Editor()
				tt.ClickAt(panel.Bounds.X+panel.Bounds.W+8, panel.Bounds.Y+panel.Bounds.H/2)
				tt.Key(0, ui.KeyHome)
				start := reader.Selection()
				tt.Key(0, ui.KeyEnd)
				if !reader.Focused() || reader.Selection() == start {
					t.Fatal("click beside the open panel did not route End to the reader")
				}
				tt.Key(0, ui.KeyHome)
				before := reader.Selection()
				tt.ClickAt(panel.Bounds.X+3, panel.Bounds.Y+panel.Bounds.H/2)
				tt.Key(0, ui.KeyEnd)
				if reader.Focused() || reader.Selection() != before {
					t.Fatalf("padding sent End to the reader: selection %v -> %v", before, reader.Selection())
				}
				tt.Key(0, ui.KeyEscape)
				if _, open := tt.AccessByRole(tool.role, tool.name); open || !reader.Focused() {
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
	var s codeblock.State
	// Host code can inspect the retained editor before building its first view.
	view := s.Editor()
	_ = view.Selection()
	buffer := view.Buffer
	tt := ui.NewTester(func(c *ui.Context) {
		codeblock.CodeBlock(c.Key("reader"), &s, "α needle\r\nneedle", codeblock.Options{
			Title: "source", Controls: true, Height: 160,
		})
	}, 400, 250)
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
	if count, _ := s.Editor().FindMatches(); count != 2 {
		t.Fatalf("native query got %d matches, want 2", count)
	}
}

func TestCodeBlockFindFocusAfterUnmount(t *testing.T) {
	var s codeblock.State
	mounted := true
	source := strings.Repeat("α needle\r\n", 100)
	tt := ui.NewTester(func(c *ui.Context) {
		if mounted {
			codeblock.CodeBlock(c.Key("reader"), &s, source, codeblock.Options{
				Title: "source", Controls: true, Height: 160,
			})
		} else {
			ui.Button(c.Key("other"), "Other")
		}
	}, 400, 250)
	clickCodeBody(t, tt, "source")
	tt.Key(ui.Ctrl, ui.KeyF)
	if !tt.Focused("查找内容") {
		t.Fatal("keyboard find did not focus its query")
	}
	tt.Type("needle")
	mounted = false
	tt.Frame()
	if err := tt.Click("Other"); err != nil {
		t.Fatal(err)
	}
	source += "needle"
	s.SetSource(source)
	mounted = true
	tt.Frame()
	if count, _ := s.Editor().FindMatches(); count != 101 {
		t.Fatalf("remounted query got %d matches after replacement, want 101", count)
	}
	if tt.Focused("查找内容") {
		t.Fatal("remounted query took focus without an action")
	}
	if err := tt.Click("查找代码"); err != nil {
		t.Fatal(err)
	}
	if !s.Editor().Focused() {
		t.Fatal("closing remounted find did not return focus to code")
	}
	if err := tt.Click("查找代码"); err != nil {
		t.Fatal(err)
	}
	if !tt.Focused("查找内容") {
		t.Fatal("reopened find did not focus the remounted query")
	}
	tt.Key(0, ui.KeyEscape)
	if !s.Editor().Focused() {
		t.Fatal("Escape did not return focus to remounted code")
	}
}

func TestCodeBlockOwnerReplacementDoesNotCarryNativeFocus(t *testing.T) {
	var first, second codeblock.State
	shown := &first
	tt := ui.NewTester(func(c *ui.Context) {
		codeblock.CodeBlock(c.Key("reader"), shown, "needle\nneedle", codeblock.Options{
			Title: "source", Controls: true, Copy: true, Height: 140,
		})
	}, 400, 250)
	clickCodeBody(t, tt, "source")
	tt.Key(ui.Ctrl, ui.KeyF)
	tt.Type("needle")
	if !tt.Focused("查找内容") {
		t.Fatal("original query did not have focus")
	}
	// Prepare the other reader independently with an already-open native query.
	second.SetSource("needle\nneedle")
	second.Editor().Find("needle")
	shown = &second
	tt.Frame()
	if tt.Focused("查找内容") || second.Editor().Focused() {
		t.Fatal("replacement reader inherited focus from the previous owner")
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
				tt := ui.NewTester(func(c *ui.Context) {
					codeblock.CodeBlock(c, &state, "single line", codeblock.Options{
						Label: "source", Compact: compact, Height: value, MaxHeight: value,
					})
				}, 260, 300)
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
	tt := ui.NewTester(func(c *ui.Context) {
		codeblock.CodeBlock(c, &state, source, codeblock.Options{
			Title: "Long source name", Language: "go", Controls: true, Collapsible: true, Copy: true,
			Height: 120,
		})
	}, 134, 280)
	tt.SetLocale("en")
	tt.SetDirection(ui.RightToLeft)
	if err := tt.Click("Copy original source"); err != nil {
		t.Fatal(err)
	}
	if tt.Clipboard() != source {
		t.Fatal("copy was clipped or changed the exact source")
	}
	if err := tt.Click("Collapse code"); err != nil {
		t.Fatal(err)
	}
	if !state.Collapsed {
		t.Fatal("collapse was clipped by the narrow header")
	}
}
