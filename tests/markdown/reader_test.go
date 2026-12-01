package markdown_test

import (
	"fmt"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	markdownui "github.com/mira-lake/mila-ui/ui/markdown"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestMarkdownReaderUsesSemanticReadingSurfaces(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			parent := theme.NewAppearance(theme.AppearanceOptions{Mode: mode, HighContrast: true}).Theme
			tok := theme.TokensFor(parent)
			var s markdownui.State
			ui.NewTester(func(c *ui.Context) {
				c.SetTheme(parent)
				markdownui.MarkdownReader(c, &s, "Inline `value`.\n\n~~~go\nvalue := 42\n~~~\n", markdownui.MarkdownReaderOptions{})
			}, 400, 180)
			if th := s.Native.Theme; th.CodeBackground != tok.Surface.Inset || th.TableHeader != tok.Surface.Base ||
				th.CodeBlockBackground != tok.Surface.Inset || th.CodeBlockBorder != tok.Border.Base {
				t.Fatalf("inline code, table, and fence did not adopt reading surfaces: %+v", th)
			}
		})
	}
}

func TestMarkdownReaderSourceAndNativeCopy(t *testing.T) {
	source := "# 标题\r\n\r\n**结论。**后文  \r\n\r\n- 甲\r\n- 乙\r\n\r\n```go\r\n\tvalue := 42\r\n```\r\n"
	state := markdownui.State{}
	tt := ui.NewTester(func(c *ui.Context) {
		markdownui.MarkdownReader(c, &state, source, markdownui.MarkdownReaderOptions{CopySource: true, CopyCode: true})
	}, 620, 600)
	r, ok := tt.Find("结论。后文")
	if !ok {
		t.Fatal("CJK emphasis body missing")
	}
	tt.ClickAt(r.X+2, r.Y+r.H/2)
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Key(ui.Cmd, ui.KeyC)
	copied := tt.Clipboard()
	if !strings.Contains(copied, "结论。后文") || !strings.Contains(copied, "value := 42") || strings.Contains(copied, "```go") {
		t.Fatalf("native copy lost document/code selection: %q", copied)
	}
	if err := tt.Click("复制原始Markdown"); err != nil {
		t.Fatal(err)
	}
	if tt.Clipboard() != source {
		t.Fatal("original-source copy normalized CRLF or whitespace")
	}
	tt.Advance(3 * time.Second)
	if err := tt.Click("Copy code"); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(tt.Clipboard(), "value := 42") || strings.Contains(tt.Clipboard(), "```go") {
		t.Fatal("native code action did not copy just code")
	}
}
func TestMarkdownReaderAppendThemeAndStreamCompletion(t *testing.T) {
	source := "甲乙丙丁 English text.\n\n"
	state := markdownui.State{}
	state.Native.Reveal = &markdown.Reveal{Unit: markdown.AtOnce, Fade: -1}
	o := markdownui.MarkdownReaderOptions{Streaming: true}
	var revealed bool
	tt := ui.NewTester(func(c *ui.Context) { revealed = markdown.Revealed(markdownui.MarkdownReader(c, &state, source, o)) }, 620, 460)
	r, _ := tt.Find("甲乙丙丁 English text.")
	tt.Press(r.X, r.Y+8)
	tt.Move(r.X+28, r.Y+8)
	tt.Release(r.X+28, r.Y+8)
	tt.Key(ui.Cmd, ui.KeyC)
	before := tt.Clipboard()
	if before == "" {
		t.Fatal("no native selection")
	}
	source += "追加的 **后文**。\n"
	tt.Frame()
	tt.SetClipboard("")
	tt.Key(ui.Cmd, ui.KeyC)
	if tt.Clipboard() != before {
		t.Fatal("visible stream append lost original selection")
	}
	o.Style, o.ColorMode, o.BodySize = codeblock.CodeStyleCatppuccin, codeblock.CodeColorDark, 16
	tt.Frame()
	tt.SetClipboard("")
	tt.Key(ui.Cmd, ui.KeyC)
	if tt.Clipboard() != before {
		t.Fatal("appearance change lost native selection")
	}
	o.Streaming = false
	tt.Frame()
	tt.SetClipboard("")
	tt.Key(ui.Cmd, ui.KeyC)
	if tt.Clipboard() != before || !revealed {
		t.Fatal("completion replaced native identity/selection")
	}
	if state.Native.Reveal.Unit != markdown.AtOnce {
		t.Fatal("caller reveal configuration overwritten")
	}
}
func TestMarkdownReaderPacingPauseAndHiddenSettling(t *testing.T) {
	state := markdownui.State{}
	state.Native.Reveal = &markdown.Reveal{Unit: markdown.ByWord, CatchUp: time.Second, Fade: time.Second}
	source := strings.Repeat("Some words of a reply. ", 20)
	hidden, done := false, false
	builds := 0
	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		ui.Column(c).FillWidth().Hidden(hidden).Children(func() {
			view := markdownui.MarkdownReader(c, &state, source, markdownui.MarkdownReaderOptions{Streaming: !done, Paused: hidden})
			if done && markdown.Revealed(view) {
				ui.Text(c, "visually delivered")
			}
		})
	}, 620, 500)
	if tt.HasText("visually delivered") {
		t.Fatal("visual delivery invented host completion")
	}
	done = true
	tt.Frame()
	if tt.HasText("visually delivered") {
		t.Fatal("visual delivery skipped native pacing/fade")
	}
	tt.Advance(3 * time.Second)
	if !tt.HasText("visually delivered") {
		t.Fatal("native reveal never settled")
	}
	done = false
	source += "More text waiting to reveal. "
	tt.Frame()
	hidden = true
	tt.Frame()
	tt.Advance(time.Second)
	before := builds
	tt.Advance(2 * time.Second)
	if builds != before || tt.FramePending() {
		t.Fatal("hidden streaming reader kept requesting frames")
	}
	if state.Native.Reveal.Unit != markdown.ByWord {
		t.Fatal("pause replaced host reveal config")
	}
}
func TestMarkdownReaderCallbacksAnchorsAndUnknownCode(t *testing.T) {
	state := markdownui.State{}
	last := ""
	calls := 0
	state.Native.OnLink = func(dest string) { last = dest }
	state.Native.CodeBlock = func(c *ui.Context, b *markdown.CodeBlockView) { calls++; b.Body(c) }
	source := "[Host link](https://example.test/original)\n\n```unknown-language\nplain content\n```\n\n" + strings.Repeat("Paragraph.\n\n", 30) + "## Target heading\n\nAt the target.\n"
	tt := ui.NewTester(func(c *ui.Context) {
		markdownui.MarkdownReader(c, &state, source, markdownui.MarkdownReaderOptions{Height: 220})
	}, 620, 300)
	link, ok := tt.Find("Host link")
	if !ok {
		t.Fatal("host link missing")
	}
	tt.ClickAt(link.X+4, link.Y+link.H/2)
	tt.Frame()
	if last != "https://example.test/original" || calls == 0 {
		t.Fatalf("host native callbacks overwritten: link=%q code calls=%d", last, calls)
	}
	state.Native.Anchor = "target-heading"
	state.Native.AnchorVersion++
	tt.Frame()
	tt.Frame()
	if state.Scroll.Y <= 0 {
		t.Fatal("native heading request did not scroll original owner")
	}
}
func TestMarkdownReaderFenceCopyWaitsForClose(t *testing.T) {
	state := markdownui.State{}
	state.Native.Reveal = &markdown.Reveal{Unit: markdown.AtOnce, Fade: -1}
	source := "```go\nvalue := 42\n"
	streaming := true
	tt := ui.NewTester(func(c *ui.Context) {
		markdownui.MarkdownReader(c, &state, source, markdownui.MarkdownReaderOptions{CopyCode: true, Streaming: streaming})
	}, 620, 400)
	a, ok := tt.AccessByRole(ui.RoleButton, "Copy code")
	if !ok || !a.Disabled {
		t.Fatal("unfinished fence offered a complete-code copy")
	}
	source += "```\n"
	streaming = false
	tt.Frame()
	a, ok = tt.AccessByRole(ui.RoleButton, "Copy code")
	if !ok || a.Disabled {
		t.Fatal("closed fence copy stayed disabled")
	}
}
func BenchmarkMarkdownReaderCached(b *testing.B) {
	for _, n := range []int{20, 200} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			state := markdownui.State{}
			source := strings.Repeat("## Heading\n\nA paragraph with **strong text**, 中文🙂 and `code`.\n\n", n)
			tt := ui.NewTester(func(c *ui.Context) {
				markdownui.MarkdownReader(c, &state, source, markdownui.MarkdownReaderOptions{Height: 280})
			}, 620, 420)
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				tt.Frame()
			}
		})
	}
}

func TestMarkdownReaderNormalizesInvalidMeasurementsBeforeCaching(t *testing.T) {
	for _, invalid := range []float32{float32(math.NaN()), float32(math.Inf(1)), float32(math.Inf(-1))} {
		var state markdownui.State
		custom := markdown.Theme{FontSize: invalid, LineHeight: invalid, CodeLineHeight: invalid, CodeBlockPadding: invalid}
		custom.Headings[0].Size = invalid
		source := "# Heading\n\nBody text.\n\n~~~text\ncode block\n~~~"
		tt := ui.NewTester(func(c *ui.Context) {
			markdownui.MarkdownReader(c, &state, source, markdownui.MarkdownReaderOptions{Height: invalid, BodySize: invalid, Theme: &custom})
		}, 400, 400)
		resolved := state.Native.Theme
		tt.Frame()
		bounds, ok := tt.Find("Body text.")
		if !ok || !(bounds.H > 0 && bounds.H < 100) || state.Native.Theme != resolved ||
			resolved.FontSize != theme.TokensFor(nil).Typography.ReadingSize || resolved.LineHeight != 0 ||
			resolved.CodeLineHeight != 0 || resolved.CodeBlockPadding != 0 || resolved.Headings[0].Size != 0 {
			t.Fatalf("input %v produced invalid or uncached typography: bounds=%+v theme=%+v", invalid, bounds, resolved)
		}
	}
}

func TestMarkdownFenceRadiusDefaultsAcrossAppearances(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		var state markdownui.State
		var custom *markdown.Theme
		appearance := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(appearance.Theme)
			markdownui.MarkdownReader(c, &state, "~~~text\ncode block\n~~~", markdownui.MarkdownReaderOptions{Theme: custom})
		}, 360, 160)
		if got := state.Native.Theme.CodeBlockRadius; got != theme.TokensFor(nil).Radius.Card {
			t.Fatalf("%s unset theme radius=%v, want %v", mode, got, theme.TokensFor(nil).Radius.Card)
		}
		custom = &markdown.Theme{}
		tt.Frame()
		if got := state.Native.Theme.CodeBlockRadius; got != theme.TokensFor(nil).Radius.Card {
			t.Fatalf("%s empty theme radius=%v, want %v", mode, got, theme.TokensFor(nil).Radius.Card)
		}
		custom = &markdown.Theme{CodeBlockRadius: 12}
		tt.Frame()
		if got := state.Native.Theme.CodeBlockRadius; got != 12 {
			t.Fatalf("%s explicit theme radius=%v, want 12", mode, got)
		}
	}
}
