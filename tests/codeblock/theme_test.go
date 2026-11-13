package codeblock_test

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	themeui "github.com/mira-lake/mila-ui/ui/theme"
	"strings"
	"testing"
)

func TestCodeBlockPresetModesPreserveReadingAndScope(t *testing.T) {
	for _, windowDark := range []bool{false, true} {
		t.Run(fmt.Sprint(windowDark), func(t *testing.T) {
			var s codeblock.CodeBlockState
			parent := themeui.Theme(windowDark)
			o := codeblock.CodeBlockOptions{Title: "sample.go", Language: "go", Height: 180, Controls: true, Copy: true, Collapsible: true}
			source := strings.Repeat("// original source\r\n", 300)
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(parent)
				codeblock.CodeBlock(c, &s, source, o)
				if c.Theme() != parent {
					t.Fatal("code theme escaped its native scope")
				}
			}, 480, 300)
			s.Select(4, 12)
			tt.Frame()
			s.Editor().SetScrollY(900)
			tt.Frame()
			selected, buffer := s.SelectedSource(), s.Editor().Buffer
			for _, style := range []codeblock.CodeStyle{codeblock.CodeStyleMila, codeblock.CodeStyleClassic, codeblock.CodeStyleCatppuccin} {
				for _, mode := range []codeblock.CodeColorMode{codeblock.CodeColorAuto, codeblock.CodeColorLight, codeblock.CodeColorDark} {
					o.Style, o.ColorMode = style, mode
					tt.Frame()
					wantDark := windowDark
					if mode == codeblock.CodeColorLight {
						wantDark = false
					}
					if mode == codeblock.CodeColorDark {
						wantDark = true
					}
					if s.ResolvedTheme().Dark != wantDark || s.Editor().Buffer != buffer || s.SelectedSource() != selected || s.Editor().ScrollY() <= 0 {
						t.Fatal("theme adoption lost native reading state or resolved wrong appearance")
					}
					firstFace, firstSyntax := s.ResolvedTheme(), s.Editor().Theme
					tt.Frame()
					if s.ResolvedTheme() != firstFace || s.Editor().Theme != firstSyntax {
						t.Fatal("unchanged palette was rebuilt")
					}
					// Native query opens under the code block's theme, then returns focus.
					tt.Click("查找代码")
					tt.Type("source")
					if n, _ := s.Editor().FindMatches(); n != 300 {
						t.Fatalf("native query under %s/%s found %d", style, mode, n)
					}
					saveCodeBlockRender(t, tt, fmt.Sprintf("theme-find-%s-%s-window-%t", style, mode, windowDark))
					tt.Key(0, ui.KeyEscape)
					s.Select(4, 12)
					tt.Frame()
					s.Editor().SetScrollY(900)
					tt.Frame()
				}
			}
			tt.Click("收起代码")
			o.Style, o.ColorMode = codeblock.CodeStyleCatppuccin, codeblock.CodeColorDark
			tt.Frame()
			tt.Click("复制原文")
			if tt.Clipboard() != source || s.SelectedSource() != selected {
				t.Fatal("collapsed theme adoption changed copy or selection")
			}
		})
	}
}

func TestCodeBlockPresetTokenContrast(t *testing.T) {
	for _, dark := range []bool{false, true} {
		for _, style := range []codeblock.CodeStyle{codeblock.CodeStyleMila, codeblock.CodeStyleClassic, codeblock.CodeStyleCatppuccin} {
			theme := codeblock.CodeThemeFor(themeui.Theme(dark), style)
			for kind, s := range theme.Tokens {
				if s.Color.A == 255 && codeBlockTestContrast(s.Color, theme.Background) < 4.5 {
					t.Errorf("%s dark=%t token=%d contrast=%v", style, dark, kind, codeBlockTestContrast(s.Color, theme.Background))
				}
			}
		}
	}
}

func TestCodeBlockNativeCustomThemeScopesChrome(t *testing.T) {
	var s codeblock.CodeBlockState
	custom := codeblock.CodeThemeFor(themeui.Theme(true), codeblock.CodeStyleCatppuccin)
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(themeui.Theme(false))
		codeblock.CodeBlock(c, &s, "let value = 42;", codeblock.CodeBlockOptions{Title: "custom.ts", Language: "typescript", Theme: custom, Controls: true})
	}, 420, 300)
	if !s.ResolvedTheme().Dark || s.ResolvedTheme().Background != custom.Background || s.ResolvedTheme().Text != custom.Text || s.Editor().Theme != custom {
		t.Fatal("custom dark palette kept light window chrome or mutated caller theme")
	}
	tt.Click("查找代码")
	tt.Type("value")
	if n, _ := s.Editor().FindMatches(); n != 1 {
		t.Fatal("custom palette broke native query")
	}
	saveCodeBlockRender(t, tt, "custom-dark-on-light-find")
	tt.Key(0, ui.KeyEscape)
	custom.Text = ui.Hex("#eeeeee")
	tt.Frame()
	if s.ResolvedTheme().Text != custom.Text {
		t.Fatal("in-place native theme update did not reach chrome")
	}
}

func TestCodeBlockUnknownStyleAndPartialNativeTheme(t *testing.T) {
	var s codeblock.CodeBlockState
	custom := &editor.Theme{}
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(themeui.Theme(false))
		codeblock.CodeBlock(c, &s, "plain", codeblock.CodeBlockOptions{Theme: custom, Style: "unknown", ColorMode: "unknown"})
	}, 400, 220)
	tt.Frame()
	if s.ResolvedTheme().Background != themeui.Colors(false).Inset || s.ResolvedTheme().Dark || s.Editor().Theme != custom {
		t.Fatal("unknown preset or partial native palette lost fallback")
	}
}

func TestCodeBlockThemesNativeRenders(t *testing.T) {
	samples := map[string]string{
		"go":     "package sample\n\n// Original Unicode stays in this block.\nfunc Greet(name string) string {\n\tif name == \"\" { return \"你好，世界\" }\n\treturn \"Hello, \" + name\n}\n",
		"python": "from pathlib import Path\n\n# Original Unicode stays in this block.\ndef greet(name: str) -> str:\n    return f\"Hello, {name}\"\n\nprint(greet(\"世界\"))\n",
		"json":   "{\r\n  \"name\": \"代码展示\",\r\n  \"enabled\": true,\r\n  \"count\": 9007199254740993,\r\n  \"tags\": [\"原文\", \"code\"]\r\n}\r\n",
	}
	for _, style := range []codeblock.CodeStyle{codeblock.CodeStyleMila, codeblock.CodeStyleClassic, codeblock.CodeStyleCatppuccin} {
		for _, mode := range []codeblock.CodeColorMode{codeblock.CodeColorLight, codeblock.CodeColorDark} {
			for _, windowDark := range []bool{false, true} {
				for _, width := range []int{320, 720} {
					for language, source := range samples {
						t.Run(fmt.Sprintf("%s/%s/%t/%d/%s", style, mode, windowDark, width, language), func(t *testing.T) {
							s := codeblock.CodeBlockState{LineNumbers: true, Wrap: true}
							tt := ui.NewTester(func(c *ui.Context) {
								c.SetTheme(themeui.Theme(windowDark))
								codeblock.CodeBlock(c, &s, source, codeblock.CodeBlockOptions{Title: "sample." + language, Language: language, Style: style, ColorMode: mode, Copy: true, Controls: true, Collapsible: true, Height: 240, Highlights: []codeblock.CodeLineRange{{First: 4, Last: 5}}})
							}, width, 340)
							body, ok := tt.AccessByRole(ui.RoleTextField, "sample."+language)
							if !ok || !body.ReadOnly || body.Bounds.X < 0 || body.Bounds.X+body.Bounds.W > float32(width) {
								t.Fatal("preset reader escaped its viewport")
							}
							saveCodeBlockRender(t, tt, fmt.Sprintf("palette-%s-%s-%t-%d-%s", style, mode, windowDark, width, language))
						})
					}
				}
			}
		}
	}
}

func TestCodeBlockPaletteKeepsHostMetrics(t *testing.T) {
	parent := themeui.Theme(false)
	parent.Font, parent.FontSize, parent.Spacing, parent.Radius = "serif", 16, 5, 8
	parent.FocusRingWidth, parent.FocusRingOffset, parent.ScrollbarWidth = 3, 1, 7
	var s codeblock.CodeBlockState
	ui.NewTester(func(c *ui.Context) {
		c.SetTheme(parent)
		codeblock.CodeBlock(c, &s, "plain", codeblock.CodeBlockOptions{Style: codeblock.CodeStyleClassic, ColorMode: codeblock.CodeColorDark})
	}, 400, 220)
	if s.ResolvedTheme().Font != parent.Font || s.ResolvedTheme().FontSize != parent.FontSize || s.ResolvedTheme().Spacing != parent.Spacing || s.ResolvedTheme().Radius != parent.Radius || s.ResolvedTheme().FocusRingWidth != parent.FocusRingWidth || s.ResolvedTheme().FocusRingOffset != parent.FocusRingOffset || s.ResolvedTheme().ScrollbarWidth != parent.ScrollbarWidth {
		t.Fatal("local appearance replaced host metrics")
	}
}
