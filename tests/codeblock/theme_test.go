package codeblock_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/codeeditor"
	"github.com/mira-lake/mila-ui/ui/diffviewer"
	themeui "github.com/mira-lake/mila-ui/ui/theme"
)

func TestCodeBlockPresetModesPreserveReadingAndScope(t *testing.T) {
	for _, windowDark := range []bool{false, true} {
		t.Run(fmt.Sprint(windowDark), func(t *testing.T) {
			var s codeblock.State
			parent := themeui.Theme(windowDark)
			o := codeblock.Options{Title: "sample.go", Language: "go", Height: 180, Controls: true, Copy: true, Collapsible: true}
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
			for _, style := range codeblock.CodeStyles() {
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

func TestCodeStyles(t *testing.T) {
	want := []codeblock.CodeStyle{"mila", "classic", "catppuccin", "github", "tokyo-night", "dracula"}
	styles := codeblock.CodeStyles()
	if !slices.Equal(styles, want) {
		t.Fatalf("CodeStyles() = %v, want %v", styles, want)
	}
	for _, style := range styles {
		if got := codeblock.ResolveStyle(style); got != style {
			t.Errorf("ResolveStyle(%q) = %q", style, got)
		}
	}
	for _, style := range []codeblock.CodeStyle{"", "unknown"} {
		if got := codeblock.ResolveStyle(style); got != codeblock.CodeStyleMila {
			t.Errorf("ResolveStyle(%q) = %q, want Mila", style, got)
		}
	}
	styles[0] = "modified"
	if got := codeblock.CodeStyles(); !slices.Equal(got, want) {
		t.Errorf("mutating the returned slice changed CodeStyles() to %v", got)
	}
}

func TestCodeBlockIDEStyleBackgrounds(t *testing.T) {
	for _, preset := range []struct {
		style       codeblock.CodeStyle
		light, dark string
	}{
		{codeblock.CodeStyleGitHub, "#ffffff", "#0d1117"},
		{codeblock.CodeStyleTokyoNight, "#e1e2e7", "#1a1b26"},
		{codeblock.CodeStyleDracula, "#fffbeb", "#282a36"},
	} {
		light := codeblock.CodeThemeFor(themeui.Theme(false), preset.style)
		dark := codeblock.CodeThemeFor(themeui.Theme(true), preset.style)
		if light.Background != ui.Hex(preset.light) || dark.Background != ui.Hex(preset.dark) {
			t.Errorf("%s has unexpected light/dark backgrounds %v and %v", preset.style, light.Background, dark.Background)
		}
		if light.Tokens == dark.Tokens {
			t.Errorf("%s uses the same syntax palette in light and dark", preset.style)
		}
	}
}

func TestCodeBlockPresetTokenContrast(t *testing.T) {
	for _, mode := range []themeui.AppearanceMode{themeui.AppearanceLight, themeui.AppearanceDark, themeui.AppearanceBlack} {
		for _, highContrast := range []bool{false, true} {
			parent := themeui.NewAppearance(themeui.AppearanceOptions{Mode: mode, HighContrast: highContrast}).Theme
			before := *parent
			for _, colorMode := range []codeblock.CodeColorMode{codeblock.CodeColorAuto, codeblock.CodeColorLight, codeblock.CodeColorDark} {
				t.Run(fmt.Sprintf("%s/hc=%t/mode=%q", mode, highContrast, colorMode), func(t *testing.T) {
					dark := colorMode == codeblock.CodeColorDark || colorMode == codeblock.CodeColorAuto && parent.Dark
					seen := make(map[[editor.TokenInvalid + 1]editor.TokenStyle]codeblock.CodeStyle)
					var appearance codeblock.AppearanceState
					for _, style := range codeblock.CodeStyles() {
						t.Run(string(style), func(t *testing.T) {
							face, code := resolveFace(&appearance, parent, style, colorMode, nil)
							if face.Dark != dark || face.Background != code.Background {
								t.Fatal("native palette and local face disagree")
							}
							if ratio := themeui.ContrastRatio(code.LineNumber, code.Background); ratio < themeui.ContrastNormalText {
								t.Errorf("resting gutter ink contrast = %.4f, want at least %.1f", ratio, themeui.ContrastNormalText)
							}
							wantFace := codeblock.ApplyFace(parent, style, dark)
							if mode == themeui.AppearanceBlack && colorMode == codeblock.CodeColorDark && style == codeblock.CodeStyleMila {
								wantFace.Background = themeui.TokensFor(themeui.Theme(true)).Surface.Inset
							}
							if *face != *wantFace {
								t.Fatal("cached face differs from ApplyFace")
							}
							if colorMode == codeblock.CodeColorAuto && *code != *codeblock.CodeThemeFor(parent, style) {
								t.Fatal("automatic palette differs from CodeThemeFor")
							}
							if other, ok := seen[code.Tokens]; ok {
								t.Errorf("syntax palette duplicates %s", other)
							}
							seen[code.Tokens] = style
							minimum := 21.0
							for kind, token := range code.Tokens {
								if token.Color.A != 0 {
									ratio := themeui.ContrastRatio(token.Color, code.Background)
									minimum = min(minimum, ratio)
									if ratio < 4.5 {
										t.Errorf("token %d contrast = %.4f, want at least 4.5", kind, ratio)
									}
								}
							}
							t.Logf("minimum populated token contrast %.4f:1", minimum)
							if highContrast || style != codeblock.CodeStyleMila {
								checkCodeFaceContrast(t, face, highContrast)
							}
						})
					}
					if *parent != before {
						t.Fatal("palette resolution mutated the parent theme")
					}
				})
			}
		}
	}
}

func checkCodeFaceContrast(t *testing.T, face *ui.Theme, highContrast bool) {
	t.Helper()
	if themeui.TokensFor(face).HighContrast != highContrast {
		t.Fatalf("local face high contrast does not match %t", highContrast)
	}
	check := func(role string, ink, background ui.Color, floor float64) {
		t.Helper()
		if ratio := themeui.ContrastRatio(ink, background); ratio < floor {
			t.Errorf("%s %v on %v contrast = %.4f, want at least %.1f", role, ink, background, ratio, floor)
		}
	}
	for _, background := range []ui.Color{face.Background, face.Surface, face.SurfaceHover, face.SurfacePressed} {
		check("text", face.Text, background, 4.5)
		check("muted text", face.TextMuted, background, 4.5)
		check("accent", face.Accent, background, 4.5)
		check("focus", face.Focus, background, 3)
		if highContrast {
			check("danger", face.Danger, background, 4.5)
			check("warning", face.Warning, background, 4.5)
			check("success", face.Success, background, 4.5)
			check("border", face.Border, background, 3)
			check("scrollbar", face.Scrollbar, background, 3)
		}
	}
	for _, background := range []ui.Color{face.Accent, face.AccentHover, face.AccentPressed, face.InactiveAccent} {
		check("accent text", face.AccentText, background, 4.5)
	}
}

func TestCodeFaceKeepsHighContrastInLocalPresets(t *testing.T) {
	parent := themeui.NewAppearance(themeui.AppearanceOptions{Mode: themeui.AppearanceBlack, HighContrast: true}).Theme
	for _, style := range codeblock.CodeStyles() {
		for _, dark := range []bool{false, true} {
			face := codeblock.ApplyFace(parent, style, dark)
			if face.Dark != dark || !themeui.TokensFor(face).HighContrast {
				t.Errorf("%s dark=%t lost high contrast in the local appearance", style, dark)
			}
		}
	}
	custom := &editor.Theme{LineNumber: ui.Hex("#b3c1d2")}
	var appearance codeblock.AppearanceState
	face, syntax := resolveFace(&appearance, parent, codeblock.CodeStyleMila, codeblock.CodeColorDark, custom)
	if !themeui.TokensFor(face).HighContrast || face.TextMuted != custom.LineNumber || syntax != custom {
		t.Fatal("custom metadata ink lost the high-contrast chrome or replaced the native palette")
	}
}

func TestCodeBlockNativeCustomThemeScopesChrome(t *testing.T) {
	var s codeblock.State
	custom := codeblock.CodeThemeFor(themeui.Theme(true), codeblock.CodeStyleCatppuccin)
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(themeui.Theme(false))
		codeblock.CodeBlock(c, &s, "let value = 42;", codeblock.Options{Title: "custom.ts", Language: "typescript", Theme: custom, Controls: true})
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
	var s codeblock.State
	custom := &editor.Theme{}
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(themeui.Theme(false))
		codeblock.CodeBlock(c, &s, "plain", codeblock.Options{Theme: custom, Style: "unknown", ColorMode: "unknown"})
	}, 400, 220)
	tt.Frame()
	if s.ResolvedTheme().Background != themeui.TokensFor(themeui.Theme(false)).Surface.Inset || s.ResolvedTheme().Dark || s.Editor().Theme != custom {
		t.Fatal("unknown preset or partial native palette lost fallback")
	}
}

func TestCodeBlockThemesNativeRenders(t *testing.T) {
	samples := map[string]string{
		"go":     "package sample\n\n// Original Unicode stays in this block.\nfunc Greet(name string) string {\n\tif name == \"\" { return \"你好，世界\" }\n\treturn \"Hello, \" + name\n}\n",
		"python": "from pathlib import Path\n\n# Original Unicode stays in this block.\ndef greet(name: str) -> str:\n    return f\"Hello, {name}\"\n\nprint(greet(\"世界\"))\n",
		"json":   "{\r\n  \"name\": \"代码展示\",\r\n  \"enabled\": true,\r\n  \"count\": 9007199254740993,\r\n  \"tags\": [\"原文\", \"code\"]\r\n}\r\n",
	}
	for _, style := range codeblock.CodeStyles() {
		for _, mode := range []codeblock.CodeColorMode{codeblock.CodeColorLight, codeblock.CodeColorDark} {
			for _, windowDark := range []bool{false, true} {
				for _, width := range []int{320, 720} {
					for language, source := range samples {
						t.Run(fmt.Sprintf("%s/%s/%t/%d/%s", style, mode, windowDark, width, language), func(t *testing.T) {
							s := codeblock.State{LineNumbers: true, Wrap: true}
							tt := ui.NewTester(func(c *ui.Context) {
								c.SetTheme(themeui.Theme(windowDark))
								codeblock.CodeBlock(c, &s, source, codeblock.Options{Title: "sample." + language, Language: language, Style: style, ColorMode: mode, Copy: true, Controls: true, Collapsible: true, Height: 240, Highlights: []codeblock.CodeLineRange{{First: 4, Last: 5}}})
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
	var s codeblock.State
	ui.NewTester(func(c *ui.Context) {
		c.SetTheme(parent)
		codeblock.CodeBlock(c, &s, "plain", codeblock.Options{Style: codeblock.CodeStyleClassic, ColorMode: codeblock.CodeColorDark})
	}, 400, 220)
	if s.ResolvedTheme().Font != parent.Font || s.ResolvedTheme().FontSize != parent.FontSize || s.ResolvedTheme().Spacing != parent.Spacing || s.ResolvedTheme().Radius != parent.Radius || s.ResolvedTheme().FocusRingWidth != parent.FocusRingWidth || s.ResolvedTheme().FocusRingOffset != parent.FocusRingOffset || s.ResolvedTheme().ScrollbarWidth != parent.ScrollbarWidth {
		t.Fatal("local appearance replaced host metrics")
	}
}

func TestCodeAppearanceCustomPresenceInvalidatesCache(t *testing.T) {
	parent := themeui.Theme(false)
	parent.Focus = ui.Hex("#c02060")
	empty := &editor.Theme{}
	tokenOnly := &editor.Theme{}
	tokenOnly.Tokens[editor.TokenKeyword].Color = ui.Hex("#123456")
	for _, themes := range [][]*editor.Theme{
		{nil, empty, tokenOnly, nil},
		{empty, nil, tokenOnly, nil},
	} {
		var warm codeblock.AppearanceState
		for _, custom := range themes {
			var fresh codeblock.AppearanceState
			wantFace, _ := resolveFace(&fresh, parent, codeblock.CodeStyleMila, codeblock.CodeColorAuto, custom)
			gotFace, gotSyntax := resolveFace(&warm, parent, codeblock.CodeStyleMila, codeblock.CodeColorAuto, custom)
			if *gotFace != *wantFace {
				t.Errorf("custom=%t: cached focus=%v, fresh focus=%v", custom != nil, gotFace.Focus, wantFace.Focus)
			}
			if custom != nil && gotSyntax != custom {
				t.Fatal("custom syntax theme was copied or replaced")
			}
			nextFace, nextSyntax := resolveFace(&warm, parent, codeblock.CodeStyleMila, codeblock.CodeColorAuto, custom)
			if nextFace != gotFace || nextSyntax != gotSyntax {
				t.Fatal("unchanged appearance was reconstructed")
			}
		}
	}
}

func TestCodeThemeOwnershipAndParentMutation(t *testing.T) {
	parent := themeui.Theme(false)
	before := *parent
	first := codeblock.CodeTheme(parent)
	original := first.Tokens[editor.TokenKeyword]
	first.Tokens[editor.TokenKeyword] = editor.TokenStyle{Color: ui.Hex("#123456")}
	second := codeblock.CodeTheme(parent)
	if second == first || second.Tokens[editor.TokenKeyword] != original || *parent != before {
		t.Fatal("caller-owned theme mutation escaped into another palette or parent")
	}
	var appearance codeblock.AppearanceState
	face, syntax := resolveFace(&appearance, parent, codeblock.CodeStyleMila, codeblock.CodeColorAuto, nil)
	parent.Text = ui.Hex("#123456")
	updatedFace, updatedSyntax := resolveFace(&appearance, parent, codeblock.CodeStyleMila, codeblock.CodeColorAuto, nil)
	if face == updatedFace || syntax == updatedSyntax || updatedFace.Text != parent.Text || updatedSyntax.Text != parent.Text {
		t.Fatal("in-place parent theme update did not invalidate the cached appearance")
	}
}

func TestCodeSurfaceFollowsBlackWindowAndHonorsLocalOverrides(t *testing.T) {
	parent := themeui.NewAppearance(themeui.AppearanceOptions{Mode: themeui.AppearanceBlack}).Theme
	inset := themeui.TokensFor(parent).Surface.Inset
	if got := codeblock.CodeTheme(parent).Background; got != inset {
		t.Errorf("standalone code theme background = %v, want OLED inset %v", got, inset)
	}
	var state codeblock.AppearanceState
	for _, test := range []struct {
		style codeblock.CodeStyle
		mode  codeblock.CodeColorMode
		want  ui.Color
	}{
		{codeblock.CodeStyleMila, codeblock.CodeColorAuto, inset},
		{codeblock.CodeStyleMila, codeblock.CodeColorDark, themeui.TokensFor(themeui.Theme(true)).Surface.Inset},
		{codeblock.CodeStyleMila, codeblock.CodeColorLight, themeui.TokensFor(themeui.Theme(false)).Surface.Inset},
		{codeblock.CodeStyleClassic, codeblock.CodeColorAuto, ui.Hex("#1e1e1e")},
		{codeblock.CodeStyleCatppuccin, codeblock.CodeColorAuto, ui.Hex("#1e1e2e")},
		{codeblock.CodeStyleMila, codeblock.CodeColorAuto, inset},
	} {
		face, syntax := resolveFace(&state, parent, test.style, test.mode, nil)
		if face.Background != test.want || syntax.Background != test.want {
			t.Errorf("%s/%q chrome %v and syntax %v, want %v", test.style, test.mode, face.Background, syntax.Background, test.want)
		}
	}
}

func TestCodeAppearanceConsumersSwitchCustomTheme(t *testing.T) {
	for _, name := range []string{"block", "editor", "diff"} {
		t.Run(name, func(t *testing.T) {
			parent := themeui.Theme(false)
			parent.Focus = ui.Hex("#c02060")
			var block codeblock.State
			var view editor.State
			var diff editor.DiffState
			var custom *editor.Theme
			var focus ui.Color
			actions := func(c *ui.Context) { focus = c.Theme().Focus }
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(parent)
				switch name {
				case "block":
					codeblock.CodeBlock(c, &block, "source", codeblock.Options{Theme: custom, Actions: actions})
				case "editor":
					codeeditor.CodeEditor(c, &view, codeeditor.Options{Theme: custom, Actions: actions})
				case "diff":
					diffviewer.DiffViewer(c, &diff, diffviewer.Options{Theme: custom, Actions: actions})
				}
			}, 420, 350)
			tokenOnly := &editor.Theme{}
			tokenOnly.Tokens[editor.TokenKeyword].Color = ui.Hex("#123456")
			for _, theme := range []*editor.Theme{nil, {}, tokenOnly, nil} {
				custom = theme
				tt.Frame()
				want := parent.Focus
				if custom != nil {
					want = parent.Accent
				}
				if focus != want {
					t.Errorf("custom=%t focus=%v, want %v", custom != nil, focus, want)
				}
			}
		})
	}
}

func resolveFace(state *codeblock.AppearanceState, parent *ui.Theme, style codeblock.CodeStyle, mode codeblock.CodeColorMode, custom *editor.Theme) (*ui.Theme, *editor.Theme) {
	var face *ui.Theme
	var syntax *editor.Theme
	ui.NewTester(func(c *ui.Context) {
		c.SetTheme(parent)
		app, ed := state.Resolve(c, style, mode, custom)
		face, syntax = app.Theme, ed
	}, 4, 4)
	return face, syntax
}

func TestScopedCodeAppearanceFollowsTargetPresetAndMaterial(t *testing.T) {
	o := themeui.AppearanceOptions{LightPreset: themeui.PresetMistSlate, DarkPreset: themeui.PresetMidnightSlate, PanelMaterial: themeui.PanelTranslucent}
	app := themeui.NewAppearance(o)
	o.Mode = themeui.AppearanceDark
	dark := themeui.NewAppearance(o)
	var lightState, darkState codeblock.AppearanceState
	var lightOverlay, darkOverlay ui.Color
	var first, next *editor.Theme
	tt := ui.NewTester(func(c *ui.Context) {
		themeui.Adopt(c, app)
		local, syntax := lightState.Resolve(c, codeblock.CodeStyleAuto, codeblock.CodeColorAuto, nil)
		lightOverlay, next = local.Overlay, syntax
		other, _ := darkState.Resolve(c, codeblock.CodeStyleAuto, codeblock.CodeColorDark, nil)
		darkOverlay = other.Overlay
		if local.Tokens().Preset != o.LightPreset || other.Tokens().Preset != o.DarkPreset {
			t.Fatal("local code appearance lost its target preset")
		}
	}, 40, 40)
	first = next
	app.Overlay = ui.RGB(1, 2, 3)
	tt.Frame()
	if lightOverlay != app.Overlay || darkOverlay != dark.Overlay || next != first {
		t.Fatal("overlay update replaced cached syntax or crossed polarity")
	}
	if codeblock.ResolveStyleFor("", o.LightPreset) != codeblock.CodeStyleGitHub || codeblock.ResolveStyleFor("", o.DarkPreset) != codeblock.CodeStyleTokyoNight {
		t.Fatal("automatic style did not follow preset")
	}
}
