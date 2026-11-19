package codeblock_test

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/codeblock"
)

func TestCodeBlockEditorQueryBeforeFirstSource(t *testing.T) {
	var s codeblock.CodeBlockState
	// Host code can inspect the retained editor before building its first view.
	view := s.Editor()
	_ = view.Selection()
	buffer := view.Buffer
	tt := ui.NewTester(func(c *ui.Context) {
		codeblock.CodeBlock(c.Key("reader"), &s, "α needle\r\nneedle", codeblock.CodeBlockOptions{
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
	var s codeblock.CodeBlockState
	mounted := true
	source := strings.Repeat("α needle\r\n", 100)
	tt := ui.NewTester(func(c *ui.Context) {
		if mounted {
			codeblock.CodeBlock(c.Key("reader"), &s, source, codeblock.CodeBlockOptions{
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
