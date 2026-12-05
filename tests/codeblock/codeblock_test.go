package codeblock_test

import (
	"errors"
	"fmt"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	themeui "github.com/mira-lake/mila-ui/ui/theme"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestCodeBlockOriginalBytesAndSelectionMapping(t *testing.T) {
	for _, source := range []string{"", "a\nb\n", "\t中文  \r\nnext\nlast\r\n", "a\r\nb\r\nc", "a\rb\r\r\nc", "literal \\n and \\t  "} {
		t.Run(fmt.Sprintf("%q", source), func(t *testing.T) {
			var s codeblock.State
			s.SetSource(source)
			s.Select(0, len(source))
			if s.Source() != source || s.SelectedSource() != source {
				t.Fatalf("original bytes changed: %q / %q", s.Source(), s.SelectedSource())
			}
			for offset := 0; offset <= len(source); offset++ {
				// A CRLF is one atomic displayed newline.
				if offset > 0 && offset < len(source) && source[offset-1] == '\r' && source[offset] == '\n' {
					continue
				}
				if got := s.RawOffset(s.ViewOffset(offset)); got != offset {
					t.Fatalf("byte mapping %d became %d", offset, got)
				}
			}
		})
	}
	var s codeblock.State
	s.SetSource("first\r\n中文\nlast")
	s.Select(7, 13)
	if s.SelectedSource() != "中文" {
		t.Fatalf("Unicode selection moved: %q", s.SelectedSource())
	}
	s.Editor().SetSelections(editor.Selection{Anchor: 0, Head: 6}, editor.Selection{Anchor: 17, Head: 14})
	if got := s.SelectedSource(); got != "first\r\n\nast" {
		t.Fatalf("disjoint original selections changed: %q", got)
	}
}

func clickCodeBody(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	a, ok := tt.AccessByRole(ui.RoleTextField, label)
	if !ok {
		t.Fatalf("missing native code field %q", label)
	}
	tt.Press(a.Bounds.X+60, a.Bounds.Y+12)
	tt.Release(a.Bounds.X+60, a.Bounds.Y+12)
}

func TestCodeBlockReadonlyAndOriginalClipboard(t *testing.T) {
	var s codeblock.State
	source := "\tpackage sample  \r\n\n// 中文\r\n"
	tt := ui.NewTester(func(c *ui.Context) {
		codeblock.CodeBlock(c, &s, source, codeblock.Options{Title: "sample.go", Language: "go", Copy: true})
	}, 480, 300)
	clickCodeBody(t, tt, "sample.go")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("overwrite")
	tt.Key(0, ui.KeyBackspace)
	tt.Key(ui.Ctrl, ui.KeyX)
	if s.Source() != source || s.Editor().Buffer.String() != strings.ReplaceAll(source, "\r\n", "\n") {
		t.Fatal("read-only code accepted an edit")
	}
	s.Select(0, len(source))
	tt.Frame()
	if err := tt.Click("复制原文"); err != nil {
		t.Fatal(err)
	}
	if tt.Clipboard() != source || s.SelectedSource() != source || !tt.HasText("已复制原文") {
		t.Fatal("copy changed bytes, selection or its feedback")
	}
	source += "// new snapshot\n"
	tt.Frame()
	if tt.HasText("已复制原文") {
		t.Fatal("new source inherited old copy confirmation")
	}
	tt.Click("复制原文")
	tt.Advance(3 * time.Second)
	if tt.HasText("已复制原文") || tt.FramePending() {
		t.Fatal("copy feedback did not settle")
	}
}

func TestCodeBlockPresentationKeepsNativeReadingState(t *testing.T) {
	var s codeblock.State
	source := strings.Repeat("// A long original line stays readable without editing it.\n", 300)
	dark, hiddenHeader := false, false
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(themeui.Theme(dark))
		codeblock.CodeBlock(c, &s, source, codeblock.Options{Title: "sample.go", Language: "go", Copy: true, Collapsible: true, HideHeader: hiddenHeader, Height: 160})
	}, 480, 400)
	s.Select(10, 30)
	tt.Frame()
	s.Editor().SetScrollY(1000)
	tt.Frame()
	selected, buffer := s.SelectedSource(), s.Editor().Buffer
	tt.Click("收起代码")
	if !s.Collapsed || s.SelectedSource() != selected {
		t.Fatal("collapse discarded native selection")
	}
	if _, ok := tt.AccessByRole(ui.RoleTextField, "sample.go"); ok {
		t.Fatal("collapsed code remains exposed")
	}
	saveCodeBlockRender(t, tt, "collapsed")
	tt.Click("复制原文")
	if tt.Clipboard() != source {
		t.Fatal("collapsed copy used an excerpt")
	}
	tt.Click("展开代码")
	s.Wrap, s.LineNumbers, dark = true, true, true
	tt.Frame()
	hiddenHeader = true
	tt.Frame()
	if s.SelectedSource() != selected || s.Editor().Buffer != buffer || s.Editor().ScrollY() <= 0 {
		t.Fatalf("presentation changed selection=%q expected=%q sameBuffer=%t scroll=%v", s.SelectedSource(), selected, s.Editor().Buffer == buffer, s.Editor().ScrollY())
	}
	saveCodeBlockRender(t, tt, "reading-state-dark-wrap")
}

func TestCodeBlockSnapshotsKeepPositionWithoutDocumentUndo(t *testing.T) {
	var s codeblock.State
	source := strings.Repeat("// original\r\n", 200)
	tt := ui.NewTester(func(c *ui.Context) { codeblock.CodeBlock(c, &s, source, codeblock.Options{Height: 160}) }, 400, 250)
	s.Select(3, 22)
	tt.Frame()
	s.Editor().SetScrollY(800)
	tt.Frame()
	selected := s.SelectedSource()
	for i := range 100 {
		source += fmt.Sprintf("// appended %d\r\n", i)
		s.SetSource(source)
	}
	tt.Frame()
	if s.SelectedSource() != selected || s.Editor().ScrollY() <= 0 || s.Editor().Buffer.CanUndo() {
		t.Fatalf("snapshot selection=%q expected=%q scroll=%v undo=%t", s.SelectedSource(), selected, s.Editor().ScrollY(), s.Editor().Buffer.CanUndo())
	}
	source = ""
	tt.Frame()
	if s.Source() != "" || s.SelectedSource() != "" || s.Editor().Buffer.Len() != 0 {
		t.Fatal("successful empty snapshot kept old code")
	}
}

func TestCodeBlockFollowsOutputUntilReading(t *testing.T) {
	for _, ending := range []string{"\r\n", "\r"} {
		t.Run(fmt.Sprintf("%q", ending), func(t *testing.T) {
			var s codeblock.State
			s.Wrap = true
			source := ""
			tt := ui.NewTester(func(c *ui.Context) {
				codeblock.CodeBlock(c, &s, source, codeblock.Options{
					Title: "Output", Compact: true, Controls: true, Copy: true, MaxHeight: 140, FollowOutput: true,
				})
			}, 360, 320)
			tt.SetLocale("en")
			nearEnd := func() bool {
				ed := s.Editor()
				return ed.LineTop(ed.Buffer.LineCount())-ed.ViewportHeight()-ed.ScrollY() <= 1
			}
			for i := range 35 {
				source += fmt.Sprintf("line %02d\r\n", i)
				tt.Frame()
			}
			if !nearEnd() || s.Editor().ScrollY() < 100 {
				t.Fatalf("output stopped following at %v", s.Editor().ScrollY())
			}
			s.Editor().SetScrollY(80)
			tt.Frame()
			source += "new output\n"
			tt.Frame()
			if s.Editor().ScrollY() != 80 {
				t.Fatalf("reading position moved to %v", s.Editor().ScrollY())
			}
			start := strings.Index(source, "line 05")
			s.Select(start, start+7)
			tt.Frame()
			scroll := s.Editor().ScrollY()
			source = "earlier line" + ending + source + "last receipt line\n"
			tt.Frame()
			if got := s.SelectedSource(); got != "line 05" || s.Editor().ScrollY() <= scroll {
				t.Fatalf("completion displaced selected line: %q, scroll %v -> %v", got, scroll, s.Editor().ScrollY())
			}
			if err := tt.Click("Latest output · Output"); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			source += "last\n"
			tt.Frame()
			if !nearEnd() || s.SelectedSource() != "" || s.Source() != source {
				t.Fatalf("reader failed to resume at %v", s.Editor().ScrollY())
			}
			// A selection at the bottom still pauses the next append.
			start = strings.Index(source, "last")
			s.Select(start, start+4)
			tt.Frame()
			source += strings.Repeat("more\n", 20)
			tt.Frame()
			if nearEnd() || s.SelectedSource() != "last" {
				t.Fatal("selection failed to suspend follow")
			}
		})
	}
}

func TestCodeBlockLanguageAndSharedTheme(t *testing.T) {
	var s codeblock.State
	language, dark := "go", false
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(themeui.Theme(dark))
		codeblock.CodeBlock(c, &s, "package sample\n", codeblock.Options{Language: language})
	}, 320, 220)
	buffer := s.Editor().Buffer
	s.Select(0, 7)
	firstTheme := s.Editor().Theme
	tt.Frame()
	if s.Editor().Theme != firstTheme {
		t.Fatal("unchanged theme was reconstructed")
	}
	language = "unknown-language"
	tt.Frame()
	if s.Editor().Buffer.Language() != nil || s.SelectedSource() != "package" {
		t.Fatal("unknown language guessed a lexer or changed selection")
	}
	language, dark = "tsx", true
	tt.Frame()
	if s.Editor().Buffer != buffer || s.Editor().Buffer.Language() != editor.LanguageNamed("typescript") || s.Editor().Theme.Background != themeui.TokensFor(themeui.Theme(true)).Surface.Inset || s.Editor().Theme == firstTheme {
		t.Fatal("language/theme change replaced code or failed to update palette")
	}
}

func TestCodeBlockNarrowToolbarAndNativeFind(t *testing.T) {
	for _, width := range []int{240, 280, 390, 720} {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			var s codeblock.State
			title := "a-very-long-original-file-name-that-does-not-fit.tsx"
			tt := ui.NewTester(func(c *ui.Context) {
				codeblock.CodeBlock(c, &s, "const a = 1;\nreturn a;\nreturn a + 1;\n", codeblock.Options{Title: title, Language: "typescript", Height: 220, Copy: true, Collapsible: true, Controls: true})
			}, width, 320)
			for _, label := range []string{"查找代码", "自动换行", "显示行号", "复制原文", "收起代码"} {
				a, ok := tt.AccessByRole(ui.RoleButton, label)
				if !ok || a.Bounds.W != 24 || a.Bounds.H != 24 || a.Bounds.X < 0 || a.Bounds.X+a.Bounds.W > float32(width) {
					t.Fatalf("unreachable toolbar action %q: %+v", label, a)
				}
			}
			tt.Click("查找代码")
			query, ok := tt.Find("查找内容")
			if !ok || query.W < 20 || query.H != 28 || query.X < 0 || query.X+query.W > float32(width) {
				t.Fatalf("native find field exceeds code width: %+v", query)
			}
			saveCodeBlockRender(t, tt, fmt.Sprintf("find-%d", width))
			tt.Type("return")
			if count, _ := s.Editor().FindMatches(); count != 2 {
				t.Fatalf("native query did not find both matches: %d", count)
			}
			saveCodeBlockRender(t, tt, fmt.Sprintf("find-results-%d", width))
			tt.Click("下一个匹配")
			if s.SelectedSource() != "return" {
				t.Fatal("native match navigation did not select original text")
			}
			tt.Key(0, ui.KeyEscape)
			if _, open := tt.Find("查找内容"); open {
				t.Fatal("Escape did not close native find")
			}
			tt.Click("查找代码")
			tt.Click("查找代码")
			if _, open := tt.Find("查找内容"); open {
				t.Fatal("second toolbar click did not close native find")
			}
		})
	}
}

func BenchmarkCodeBlockReading(b *testing.B) {
	for _, lines := range []int{100, 10000} {
		b.Run(fmt.Sprint(lines), func(b *testing.B) {
			var s codeblock.State
			source := strings.Repeat("const value = 42; // original code\n", lines)
			tt := ui.NewTester(func(c *ui.Context) {
				codeblock.CodeBlock(c, &s, source, codeblock.Options{Language: "typescript", Height: 260, Copy: true})
			}, 600, 340)
			tt.Frame()
			b.ReportAllocs()
			b.ResetTimer()
			for range b.N {
				tt.Frame()
			}
		})
	}
}

func saveCodeBlockRender(t *testing.T, tt *ui.Tester, name string) {
	t.Helper()
	if dir := os.Getenv("MILA_CODE_BLOCK_EVIDENCE"); dir != "" {
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatal(err)
		}
		f, err := os.Create(filepath.Join(dir, name+".png"))
		if err != nil {
			t.Fatal(err)
		}
		err = png.Encode(f, tt.Image())
		f.Close()
		if err != nil {
			t.Fatal(err)
		}
	}
}
func TestCodeBlockPaletteContrast(t *testing.T) {
	for _, dark := range []bool{false, true} {
		theme := codeblock.CodeTheme(themeui.Theme(dark))
		for kind, style := range theme.Tokens {
			if style.Color.A == 255 && codeBlockTestContrast(style.Color, theme.Background) < 4.5 {
				t.Errorf("dark=%t token=%d contrast=%v", dark, kind, codeBlockTestContrast(style.Color, theme.Background))
			}
		}
	}
}

func codeBlockTestContrast(a, b ui.Color) float64 {
	x, y := themeui.RelativeLuminance(a), themeui.RelativeLuminance(b)
	return (max(x, y) + .05) / (min(x, y) + .05)
}

func TestCodeBlockExplicitRevealAfterSnapshot(t *testing.T) {
	var s codeblock.State
	source := strings.Repeat("// original\n", 500)
	tt := ui.NewTester(func(c *ui.Context) { codeblock.CodeBlock(c, &s, source, codeblock.Options{Height: 160}) }, 400, 250)
	s.Select(0, 10)
	tt.Frame()
	source += "// appended\n"
	s.SetSource(source)
	s.ScrollTo(450)
	tt.Frame()
	if s.Editor().ScrollY() < 1000 {
		t.Fatal("snapshot restoration overrode explicit reveal")
	}
	source += "// another\n"
	s.SetSource(source)
	s.Select(0, 5)
	tt.Frame()
	if s.Editor().ScrollY() > 100 {
		t.Fatal("snapshot restoration overrode explicit selection")
	}
}

func TestCodeBlockFindUsesNativeQueryPolicy(t *testing.T) {
	var s codeblock.State
	source := "const a = 1;\nreturn a;\n"
	tt := ui.NewTester(func(c *ui.Context) {
		codeblock.CodeBlock(c, &s, source, codeblock.Options{Controls: true, Height: 180})
	}, 400, 260)
	s.Select(0, len(source))
	tt.Frame()
	tt.Click("查找代码")
	if count, _ := s.Editor().FindMatches(); count != 0 {
		t.Fatal("multiline selection was copied into a single-line find query")
	}
	tt.Type("return")
	if count, _ := s.Editor().FindMatches(); count != 1 {
		t.Fatal("native find query did not take focus")
	}
}

func TestCodeBlockCollapsedCopyUsesCurrentSnapshot(t *testing.T) {
	s := codeblock.State{Collapsed: true}
	source := "old\r\n"
	tt := ui.NewTester(func(c *ui.Context) {
		codeblock.CodeBlock(c, &s, source, codeblock.Options{Title: "source", Copy: true, Collapsible: true})
	}, 420, 240)
	for _, snapshot := range []string{"old\r\n", "\t中文  \r\n9007199254740993\n", ""} {
		source = snapshot
		tt.Frame()
		if tt.HasText("已复制原文") {
			t.Fatal("replacement inherited a previous copy confirmation")
		}
		s.Select(0, min(1, len(source)))
		selected := s.SelectedSource()
		tt.SetClipboard("previous")
		tt.FailClipboard(errors.New("write refused"))
		if err := tt.Click("复制原文"); err != nil {
			t.Fatal(err)
		}
		if tt.Clipboard() != "previous" || tt.HasText("已复制原文") || !tt.HasText("复制失败") {
			t.Fatalf("refused collapsed copy: clipboard %q, feedback %q", tt.Clipboard(), tt.Texts())
		}
		tt.FailClipboard(nil)
		if err := tt.Click("复制失败"); err != nil {
			t.Fatal(err)
		}
		if s.SelectedSource() != selected || !s.Collapsed {
			t.Fatal("copy or retry changed the collapsed selection")
		}
		if tt.Clipboard() != source || !tt.HasText("已复制原文") {
			t.Fatalf("collapsed copy did not export the current full source: %q", tt.Clipboard())
		}
		if _, ok := tt.AccessByRole(ui.RoleTextField, "source"); ok {
			t.Fatal("collapsed copy exposed the native body")
		}
	}
	tt.Advance(3 * time.Second)
	if tt.HasText("已复制原文") || tt.FramePending() {
		t.Fatal("collapsed empty-source copy feedback did not settle")
	}
}

func TestCompactBlockSizesShortAndLongContent(t *testing.T) {
	var s codeblock.State
	source := "ok"
	tt := ui.NewTester(func(c *ui.Context) {
		codeblock.CodeBlock(c, &s, source, codeblock.Options{Compact: true, Controls: true, Title: "Result", MaxHeight: 140})
	}, 360, 360)
	body, ok := tt.AccessByRole(ui.RoleTextField, "Result")
	if !ok || body.Bounds.H < 19 || body.Bounds.H > 40 {
		t.Fatalf("single-line compact viewport: %v", body.Bounds)
	}
	atRest := body.Bounds.H
	tt.Click("查找代码 · Result")
	panel, found := tt.Find("下一个匹配")
	body, ok = tt.AccessByRole(ui.RoleTextField, "Result")
	if !ok || !found || panel.Y+panel.H > body.Bounds.Y+body.Bounds.H {
		t.Fatalf("find controls clipped in a single-line reader: %v in %v", panel, body.Bounds)
	}
	tt.Type("ok")
	if n, _ := s.Editor().FindMatches(); n != 1 {
		t.Fatalf("short result has %d matches", n)
	}
	tt.Key(0, ui.KeyEscape)
	body, _ = tt.AccessByRole(ui.RoleTextField, "Result")
	if body.Bounds.H != atRest {
		t.Fatal("short result kept the find panel space after dismissal")
	}
	source = strings.Repeat("result\n", 100)
	tt.Frame()
	body, ok = tt.AccessByRole(ui.RoleTextField, "Result")
	if !ok || body.Bounds.H != 140 {
		t.Fatalf("long compact viewport: %v", body.Bounds)
	}
}

func TestCompactBlockChoicesKeepReadingFocus(t *testing.T) {
	var s codeblock.State
	tt := ui.NewTester(func(c *ui.Context) {
		codeblock.CodeBlock(c, &s, "sample", codeblock.Options{Compact: true, Controls: true, Title: "Result"})
	}, 360, 160)
	body, ok := tt.AccessByRole(ui.RoleTextField, "Result")
	if !ok {
		t.Fatal("missing reader")
	}
	tt.ClickAt(body.Bounds.X+body.Bounds.W/2, body.Bounds.Y+body.Bounds.H/2)
	readerFocused := func() bool {
		body, _ := tt.AccessByRole(ui.RoleTextField, "Result")
		return body.Focused
	}
	if !readerFocused() {
		t.Fatal("expected the reader to have focus")
	}
	for _, label := range []string{"自动换行 · Result", "显示行号 · Result"} {
		choice, ok := tt.AccessByRole(ui.RoleCheckBox, label)
		if !ok || choice.Checked || !choice.Focusable {
			t.Fatalf("%s: expected an unchecked, focusable checkbox, got %+v", label, choice)
		}
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
		choice, _ = tt.AccessByRole(ui.RoleCheckBox, label)
		if !choice.Checked || !readerFocused() {
			t.Fatalf("%s: checked=%t, reader focused=%t", label, choice.Checked, readerFocused())
		}
	}
	if !s.Wrap || !s.LineNumbers {
		t.Fatalf("wrap=%t, line numbers=%t", s.Wrap, s.LineNumbers)
	}
}

func TestEmbeddedBlockSizesContentAndKeepsStandardButtonRoles(t *testing.T) {
	var s codeblock.State
	source := "go test ./tests/export"
	tt := ui.NewTester(func(c *ui.Context) {
		codeblock.CodeBlock(c, &s, source, codeblock.Options{Embedded: true, Controls: true, Copy: true, Title: "Input", Language: "sh", MaxHeight: 160})
	}, 360, 360)
	body, ok := tt.AccessByRole(ui.RoleTextField, "Input")
	if !ok || body.Bounds.H < 19 || body.Bounds.H > 40 {
		t.Fatalf("single-line embedded viewport: %v", body.Bounds)
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "显示行号"); !ok {
		t.Fatal("embedded block should retain standard button role for line numbers")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "自动换行"); !ok {
		t.Fatal("embedded block should retain standard button role for wrap")
	}
	tt.Click("查找代码")
	panel, found := tt.Find("下一个匹配")
	body, ok = tt.AccessByRole(ui.RoleTextField, "Input")
	if !ok || !found || panel.Y+panel.H > body.Bounds.Y+body.Bounds.H {
		t.Fatalf("find controls clipped in embedded reader: %v in %v", panel, body.Bounds)
	}
}

func TestEmbeddedCodeBlockDiffHunkAndOLEDAdaptiveBorder(t *testing.T) {
	var s codeblock.State
	diff := "@@ -1,2 +1,2 @@\n-old\n+new\n"
	oled := ui.DarkTheme()
	oled.Background = ui.RGB(0, 0, 0)
	oled.Surface = ui.RGB(0, 0, 0)
	oled.Border = ui.RGB(120, 120, 120)
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(oled)
		ui.Column(c).Fill().Background(oled.Background).Padding(12).Children(func() {
			codeblock.CodeBlock(c, &s, diff, codeblock.Options{
				Embedded: true, Controls: true, Copy: true, Title: "patch.diff", Language: "diff", MaxHeight: 160,
			})
		})
	}, 400, 220)
	// Managed diff theme should tint @@ hunk headers (TokenKeyword) cool blue rather than red.
	hunkColor := s.Editor().Theme.Tokens[editor.TokenKeyword].Color
	if hunkColor.B <= hunkColor.R {
		t.Fatalf("diff @@ hunk color should be cool blue, got %v", hunkColor)
	}
	// Unfocused read-only CodeBlock suppresses stray MatchingBracket outline (alpha 0, non-zero sentinel).
	if s.Editor().Theme.MatchingBracket.A != 0 || s.Editor().Theme.MatchingBracket == (ui.Color{}) {
		t.Fatalf("unfocused read-only MatchingBracket should be transparent sentinel, got %v", s.Editor().Theme.MatchingBracket)
	}
	// Pointer identity stays stable across unchanged frames.
	firstSyntax := s.Editor().Theme
	tt.Frame()
	if s.Editor().Theme != firstSyntax {
		t.Fatal("derived diff/unfocused syntax theme was rebuilt on unchanged frame")
	}
	// Embedded block on pure-black OLED canvas must paint a visible outer hairline.
	img := tt.Image()
	bg := img.RGBAAt(2, 2)
	if img.RGBAAt(200, 12) == bg {
		t.Fatal("embedded CodeBlock lost its adaptive hairline border on pure-black OLED background")
	}
}
