package codeblock_test

import (
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestCodeBlockHeaderSecondaryClickDoesNotBlockKeyboard(t *testing.T) {
	var st codeblock.State
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12)).Children(func() {
			codeblock.CodeBlock(&st, "line1\nline2\n", codeblock.Options{
				Title:    prop.Str("sample.go"),
				Controls: true,
			})
		})
	}, testkit.WithSize(480, 260), testkit.WithMode(theme.AppearanceLight))
	tt.SetLocale("en")
	tt.Frame()

	pt := tt.MustFind("Soft wrap").Center()
	tt.PressButton(pt, 1, 1)
	tt.ReleaseButton(pt, 1)
	tt.Frame()

	tt.MustFocus("Soft wrap")
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if !st.Wrap() {
		t.Fatal("secondary click on Soft wrap suppressed subsequent keyboard Enter activation")
	}
}

func TestCodeBlockOverlappingGutterMarksDeduplicated(t *testing.T) {
	var st codeblock.State
	src := strings.Repeat("line\n", 40)
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12)).Children(func() {
			codeblock.CodeBlock(&st, src, codeblock.Options{
				Highlights: []codeblock.CodeLineRange{
					{First: 1, Last: 20},
					{First: 10, Last: 30},
					{First: 1, Last: 20},
				},
			})
		})
	}, testkit.WithSize(480, 260), testkit.WithMode(theme.AppearanceBlack))
	tt.Frame()

	if got := len(st.Editor().GutterMarks); got != 30 {
		t.Fatalf("overlapping gutter highlights produced %d marks, want deduplicated 30", got)
	}

	// Reverse-ordered non-overlapping ranges must sort cleanly into ascending marks.
	rev := make([]codeblock.CodeLineRange, 20)
	for i := range rev {
		line := 40 - i*2
		rev[i] = codeblock.CodeLineRange{First: line, Last: line}
	}
	st.SetHighlights(rev)
	tt.Frame()
	marks := st.Editor().GutterMarks
	if len(marks) != 20 {
		t.Fatalf("reverse-ordered gutter highlights produced %d marks, want 20", len(marks))
	}
	for i := 1; i < len(marks); i++ {
		if marks[i].Line <= marks[i-1].Line {
			t.Fatalf("gutter marks not strictly ascending at %d: %v", i, marks)
		}
	}
}

func TestCodeBlockCopyToolCompetingPressDoesNotBlockImmediateEnter(t *testing.T) {
	var st codeblock.State
	var ctx *ui.Context
	tt := testkit.New(t, func() {
		ctx = ui.Current()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12)).Children(func() {
			codeblock.CodeBlock(&st, "hello copy\n", codeblock.Options{
				Title:    prop.Str("sample.go"),
				Controls: true,
				Copy:     true,
			})
		})
	}, testkit.WithSize(480, 260), testkit.WithMode(theme.AppearanceLight))
	tt.SetLocale("en")
	tt.Frame()

	copyNode, ok := tt.AccessByRole(ui.RoleButton, "Copy original source")
	if !ok {
		t.Fatalf("Copy button not found; texts=%v", tt.Texts())
	}
	copyPt := copyNode.Bounds.Center()
	tt.MustFocus("Copy original source")

	tt.Press(copyPt, 0)
	tt.PressButton(copyPt, 1, 1)
	clipBeforeEnter := "unset"
	ctx.Post(func() {
		clipBeforeEnter = tt.Clipboard()
		tt.Key(0, ui.KeyEnter)
	})
	tt.Release(copyPt)
	tt.ReleaseButton(copyPt, 1)
	if clipBeforeEnter != "" {
		t.Fatalf("competing secondary press hijack copied %q", clipBeforeEnter)
	}
	if got := tt.Clipboard(); got != "hello copy\n" {
		t.Fatalf("immediate Enter before Post cleanup gave clipboard %q, want %q", got, "hello copy\n")
	}
}
