package markdown_test

import (
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
	"github.com/egoist/mygo/ui/markdown/parser"
	markdownui "github.com/mira-lake/mila-ui/ui/markdown"
	"github.com/mira-lake/mila-ui/ui/theme"
	"strings"
	"testing"
)

func TestJSONLexicalPreservation(t *testing.T) {
	for _, src := range []string{`{"a":1,"a":2,"n":123456789012345678901234567890,"d":1.230000000000000000001,"e":1e+99,"s":"\u4e2d\n"}`, "{\"a\":", "", "{} trailing"} {
		got, err := markdownui.FormatJSON(src)
		if err != nil {
			if got != src {
				t.Fatalf("invalid source altered: %q", got)
			}
			continue
		}
		// Indentation may only add whitespace outside strings in this fixture.
		if strings.ReplaceAll(strings.ReplaceAll(got, "\n", ""), " ", "") != src {
			t.Fatalf("lexemes changed: %q", got)
		}
	}
}
func TestChineseMarkdownSemantics(t *testing.T) {
	for _, tc := range []struct{ src, want string }{
		{"**结论。**后文", "<p><strong>结论。</strong>后文</p>\n"},
		{"针对**“简单”**，保留", "<p>针对<strong>“简单”</strong>，保留</p>\n"},
		{"`**结论。**后文`", "<p><code>**结论。**后文</code></p>\n"},
		{`\*\*结论。\*\*后文`, "<p>**结论。**后文</p>\n"},
		{"[**结论。**后文](sample:x)", "<p><a href=\"sample:x\"><strong>结论。</strong>后文</a></p>\n"},
	} {
		if got := parser.Parse(tc.src).HTML(); got != tc.want {
			t.Errorf("%q: got %q want %q", tc.src, got, tc.want)
		}
	}
}
func TestRawSelectionCopyAndScroll(t *testing.T) {
	source := "甲\r\n\t  保留空白  \n" + strings.Repeat("long_", 100) + "\nEND"
	var scroll ui.ScrollState
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		c.Key("raw")
		markdownui.RawBlock(c, source, &scroll, 180)
	}, 390, 300)
	r, ok := tt.Find(source)
	if !ok {
		t.Fatal("missing selectable source")
	}
	tt.ClickAt(r.X+2, r.Y+8)
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Key(ui.Cmd, ui.KeyC)
	if got := tt.Clipboard(); got != source {
		t.Fatalf("raw copy got %q want %q", got, source)
	}
	tt.Scroll(180, 90, 400, 0)
	tt.Frame()
	if scroll.MaxX <= 0 {
		t.Fatal("long line did not stay in local horizontal scroll")
	}
}
func TestMarkdownRealCopy(t *testing.T) {
	opts := markdownui.ReadingMarkdown()
	source := "# 标题\n\n**结论。**后文\n\n- 甲\n- 乙\n\n| 列 | 值 |\n|---|---|\n| a | b |"
	tt := ui.NewTester(func(c *ui.Context) { markdown.View(c, source, &opts) }, 600, 600)
	r, ok := tt.Find("结论。后文")
	if !ok {
		t.Fatal("no CJK body")
	}
	tt.ClickAt(r.X+2, r.Y+r.H/2)
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Key(ui.Cmd, ui.KeyC)
	want := "标题\n\n结论。后文\n\n甲\n乙\n\n列\t值\na\tb"
	if got := tt.Clipboard(); got != want {
		t.Fatalf("rendered copy got %q want %q", got, want)
	}
}

func TestRawAppendObservation(t *testing.T) {
	source := "甲乙丙丁\nsecond line"
	var scroll ui.ScrollState
	tt := ui.NewTester(func(c *ui.Context) { c.Key("raw"); markdownui.RawBlock(c, source, &scroll, 180) }, 390, 300)
	r, _ := tt.Find(source)
	y := r.Y + 8
	tt.Press(r.X, y)
	tt.Move(r.X+26, y)
	tt.Release(r.X+26, y)
	tt.Key(ui.Cmd, ui.KeyC)
	before := tt.Clipboard()
	if before == "" {
		t.Fatal("no raw selection")
	}
	source += "\nappend"
	tt.Frame()
	tt.SetClipboard("")
	tt.Key(ui.Cmd, ui.KeyC)
	if got := tt.Clipboard(); got != before {
		t.Fatalf("raw append selection changed: %q -> %q", before, got)
	}
}
