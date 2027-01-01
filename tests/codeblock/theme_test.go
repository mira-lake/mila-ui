package codeblock_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/prop"
	themeui "github.com/mira-lake/mila-ui/ui/theme"
)

func TestCodeBlockPresetModesPreserveReadingAndScope(t *testing.T) {
	for _, windowDark := range []bool{false, true} {
		t.Run(fmt.Sprint(windowDark), func(t *testing.T) {
			var st codeblock.State
			source := strings.Repeat("// original source\r\n", 300)
			mode := themeui.AppearanceLight
			if windowDark {
				mode = themeui.AppearanceDark
			}
			var outerNative *ui.Theme
			tt := testkit.New(t, func() {
				outerBefore := ui.Untrack(ui.Current().Theme)
				codeblock.CodeBlock(&st, source, codeblock.Options{
					Title:       prop.Str("sample.go"),
					Language:    prop.Str("go"),
					Height:      180,
					Controls:    true,
					Copy:        true,
					Collapsible: true,
				})
				outerAfter := ui.Untrack(ui.Current().Theme)
				if outerAfter != outerBefore {
					t.Fatal("code theme escaped its native scope")
				}
				outerNative = outerAfter
			}, testkit.WithSize(480, 300), testkit.WithMode(mode))
			_ = outerNative
			st.Select(4, 12)
			tt.Frame()
			st.Editor().SetScrollY(900)
			tt.Frame()
			selected, buffer := st.SelectedSource(), st.Editor().Buffer
			for _, style := range codeblock.CodeStyles() {
				for _, colorMode := range []codeblock.CodeColorMode{codeblock.CodeColorAuto, codeblock.CodeColorLight, codeblock.CodeColorDark} {
					st.SetStyle(style)
					st.SetColorMode(colorMode)
					tt.Frame()
					wantDark := windowDark
					if colorMode == codeblock.CodeColorLight {
						wantDark = false
					}
					if colorMode == codeblock.CodeColorDark {
						wantDark = true
					}
					if st.ResolvedTheme().Dark != wantDark || st.Editor().Buffer != buffer || st.SelectedSource() != selected || st.Editor().ScrollY() <= 0 {
						t.Fatal("theme adoption lost native reading state or resolved wrong appearance")
					}
					firstFace, firstSyntax := st.ResolvedTheme(), st.Editor().Theme
					tt.Frame()
					if st.ResolvedTheme() != firstFace || st.Editor().Theme != firstSyntax {
						t.Fatal("unchanged palette was rebuilt")
					}
					if err := tt.Click("查找代码"); err != nil {
						t.Fatal(err)
					}
					tt.Type("source")
					if n, _ := st.Editor().FindMatches(); n != 300 {
						t.Fatalf("native query under %s/%s found %d", style, colorMode, n)
					}
					saveCodeBlockRender(t, tt.Tester, fmt.Sprintf("theme-find-%s-%s-window-%t", style, colorMode, windowDark))
					tt.Key(0, ui.KeyEscape)
					st.Select(4, 12)
					tt.Frame()
					st.Editor().SetScrollY(900)
					tt.Frame()
				}
			}
			if err := tt.Click("收起代码"); err != nil {
				t.Fatal(err)
			}
			st.SetStyle(codeblock.CodeStyleCatppuccin)
			st.SetColorMode(codeblock.CodeColorDark)
			tt.Frame()
			if err := tt.Click("复制原文"); err != nil {
				t.Fatal(err)
			}
			if tt.Clipboard() != source || st.SelectedSource() != selected {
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
		if light.Background != s.Hex(preset.light) || dark.Background != s.Hex(preset.dark) {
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
	check := func(role string, ink, background s.Color, floor float64) {
		t.Helper()
		if ratio := themeui.ContrastRatio(ink, background); ratio < floor {
			t.Errorf("%s %v on %v contrast = %.4f, want at least %.1f", role, ink, background, ratio, floor)
		}
	}
	for _, background := range []s.Color{face.Background, face.Surface, face.SurfaceHover, face.SurfacePressed} {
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
	for _, background := range []s.Color{face.Accent, face.AccentHover, face.AccentPressed, face.InactiveAccent} {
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
	custom := &editor.Theme{LineNumber: s.Hex("#b3c1d2")}
	var appearance codeblock.AppearanceState
	face, syntax := resolveFace(&appearance, parent, codeblock.CodeStyleMila, codeblock.CodeColorDark, custom)
	if !themeui.TokensFor(face).HighContrast || face.TextMuted != custom.LineNumber || syntax != custom {
		t.Fatal("custom metadata ink lost the high-contrast chrome or replaced the native palette")
	}
}

func TestCodeBlockNativeCustomThemeScopesChrome(t *testing.T) {
	var st codeblock.State
	custom := codeblock.CodeThemeFor(themeui.Theme(true), codeblock.CodeStyleCatppuccin)
	custom.Match, custom.CurrentMatch = custom.Selection, custom.Cursor
	customRev := ui.NewSignal(0)
	tt := testkit.New(t, func() {
		ui.DynamicOn(customRev.Get, func(_ int) {
			codeblock.CodeBlock(&st, "let value = 42;", codeblock.Options{
				Title: prop.Str("custom.ts"), Language: prop.Str("typescript"), Theme: custom, Controls: true,
			})
		})
	}, testkit.WithSize(420, 300), testkit.WithMode(themeui.AppearanceLight))
	if !st.ResolvedTheme().Dark || st.ResolvedTheme().Background != custom.Background || st.ResolvedTheme().Text != custom.Text || st.Editor().Theme != custom {
		t.Fatal("custom dark palette kept light window chrome or mutated caller theme")
	}
	if custom.Match != custom.Selection || custom.CurrentMatch != custom.Cursor {
		t.Fatal("custom search colors were replaced")
	}
	if err := tt.Click("查找代码"); err != nil {
		t.Fatal(err)
	}
	tt.Type("value")
	if n, _ := st.Editor().FindMatches(); n != 1 {
		t.Fatal("custom palette broke native query")
	}
	saveCodeBlockRender(t, tt.Tester, "custom-dark-on-light-find")
	tt.Key(0, ui.KeyEscape)
	custom.Text = s.Hex("#eeeeee")
	customRev.Set(1)
	tt.Frame()
	if st.ResolvedTheme().Text != custom.Text {
		t.Fatal("in-place native theme update did not reach chrome")
	}
}

func TestCodeBlockUnknownStyleAndPartialNativeTheme(t *testing.T) {
	var st codeblock.State
	custom := &editor.Theme{}
	tt := testkit.New(t, func() {
		codeblock.CodeBlock(&st, "plain", codeblock.Options{Theme: custom, Style: "unknown", ColorMode: "unknown"})
	}, testkit.WithSize(400, 220), testkit.WithMode(themeui.AppearanceLight))
	tt.Frame()
	if st.ResolvedTheme().Background != themeui.TokensFor(themeui.Theme(false)).Surface.Inset || st.ResolvedTheme().Dark || st.Editor().Theme != custom {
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
		for _, colorMode := range []codeblock.CodeColorMode{codeblock.CodeColorLight, codeblock.CodeColorDark} {
			for _, windowDark := range []bool{false, true} {
				for _, width := range []float32{320, 720} {
					for language, source := range samples {
						t.Run(fmt.Sprintf("%s/%s/%t/%g/%s", style, colorMode, windowDark, width, language), func(t *testing.T) {
							var st codeblock.State
							st.SetLineNumbers(true)
							st.SetWrap(true)
							mode := themeui.AppearanceLight
							if windowDark {
								mode = themeui.AppearanceDark
							}
							tt := testkit.New(t, func() {
								codeblock.CodeBlock(&st, source, codeblock.Options{
									Title: prop.Str("sample." + language), Language: prop.Str(language), Style: style, ColorMode: colorMode,
									Copy: true, Controls: true, Collapsible: true, Height: 240,
									Highlights: []codeblock.CodeLineRange{{First: 4, Last: 5}},
								})
							}, testkit.WithSize(width, 340), testkit.WithMode(mode))
							body, ok := tt.AccessByRole(ui.RoleTextField, "sample."+language)
							if !ok || !body.ReadOnly || body.Bounds.X < 0 || body.Bounds.X+body.Bounds.W > width {
								t.Fatal("preset reader escaped its viewport")
							}
							saveCodeBlockRender(t, tt.Tester, fmt.Sprintf("palette-%s-%s-%t-%g-%s", style, colorMode, windowDark, width, language))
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
	var st codeblock.State
	testkit.New(t, func() {
		ui.Current().SetTheme(parent)
		codeblock.CodeBlock(&st, "plain", codeblock.Options{Style: codeblock.CodeStyleClassic, ColorMode: codeblock.CodeColorDark})
	}, testkit.WithSize(400, 220), testkit.WithoutTheme())
	if st.ResolvedTheme().Font != parent.Font || st.ResolvedTheme().FontSize != parent.FontSize || st.ResolvedTheme().Spacing != parent.Spacing || st.ResolvedTheme().Radius != parent.Radius || st.ResolvedTheme().FocusRingWidth != parent.FocusRingWidth || st.ResolvedTheme().FocusRingOffset != parent.FocusRingOffset || st.ResolvedTheme().ScrollbarWidth != parent.ScrollbarWidth {
		t.Fatal("local appearance replaced host metrics")
	}
}

func TestCodeAppearanceCustomPresenceInvalidatesCache(t *testing.T) {
	parent := themeui.Theme(false)
	parent.Focus = s.Hex("#c02060")
	empty := &editor.Theme{}
	tokenOnly := &editor.Theme{}
	tokenOnly.Tokens[editor.TokenKeyword].Color = s.Hex("#123456")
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
	first.Tokens[editor.TokenKeyword] = editor.TokenStyle{Color: s.Hex("#123456")}
	second := codeblock.CodeTheme(parent)
	if second == first || second.Tokens[editor.TokenKeyword] != original || *parent != before {
		t.Fatal("caller-owned theme mutation escaped into another palette or parent")
	}
	var appearance codeblock.AppearanceState
	face, syntax := resolveFace(&appearance, parent, codeblock.CodeStyleMila, codeblock.CodeColorAuto, nil)
	parent.Text = s.Hex("#123456")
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
		want  s.Color
	}{
		{codeblock.CodeStyleMila, codeblock.CodeColorAuto, inset},
		{codeblock.CodeStyleMila, codeblock.CodeColorDark, themeui.TokensFor(themeui.Theme(true)).Surface.Inset},
		{codeblock.CodeStyleMila, codeblock.CodeColorLight, themeui.TokensFor(themeui.Theme(false)).Surface.Inset},
		{codeblock.CodeStyleClassic, codeblock.CodeColorAuto, s.Hex("#1e1e1e")},
		{codeblock.CodeStyleCatppuccin, codeblock.CodeColorAuto, s.Hex("#1e1e2e")},
		{codeblock.CodeStyleMila, codeblock.CodeColorAuto, inset},
	} {
		face, syntax := resolveFace(&state, parent, test.style, test.mode, nil)
		if face.Background != test.want || syntax.Background != test.want {
			t.Errorf("%s/%q chrome %v and syntax %v, want %v", test.style, test.mode, face.Background, syntax.Background, test.want)
		}
	}
}

func TestCodeBlockSwitchCustomThemeScopesActions(t *testing.T) {
	parent := themeui.Theme(false)
	parent.Focus = s.Hex("#c02060")
	var block codeblock.State
	customSig := ui.NewSignal[*editor.Theme](nil)
	var focus s.Color
	tt := testkit.New(t, func() {
		ui.Current().SetTheme(parent)
		ui.DynamicOn(customSig.Get, func(custom *editor.Theme) {
			codeblock.CodeBlock(&block, "source", codeblock.Options{
				Theme: custom,
				Actions: func() {
					toks := themeui.TokensOf()
					ui.Watch(func() s.Color {
						return toks.Get().Native.Focus
					}, func(v, _ s.Color) {
						focus = v
					})
				},
			})
		})
	}, testkit.WithSize(420, 350), testkit.WithoutTheme())
	tokenOnly := &editor.Theme{}
	tokenOnly.Tokens[editor.TokenKeyword].Color = s.Hex("#123456")
	for _, custom := range []*editor.Theme{nil, {}, tokenOnly, nil} {
		customSig.Set(custom)
		tt.Frame()
		want := parent.Focus
		if custom != nil {
			want = parent.Accent
		}
		if focus != want {
			t.Errorf("custom=%t focus=%v, want %v", custom != nil, focus, want)
		}
	}
}

func resolveFace(state *codeblock.AppearanceState, parent *ui.Theme, style codeblock.CodeStyle, mode codeblock.CodeColorMode, custom *editor.Theme) (*ui.Theme, *editor.Theme) {
	tok := themeui.TokensPtrFor(parent)
	app, ed := state.ResolveFor(tok, style, mode, custom)
	return app.Theme, ed
}

func TestScopedCodeAppearanceFollowsTargetPresetAndMaterial(t *testing.T) {
	o := themeui.AppearanceOptions{LightPreset: themeui.PresetMistSlate, DarkPreset: themeui.PresetMidnightSlate, PanelMaterial: themeui.PanelTranslucent}
	app := themeui.NewAppearance(o)
	o.Mode = themeui.AppearanceDark
	dark := themeui.NewAppearance(o)
	var lightState, darkState codeblock.AppearanceState
	local, first := lightState.ResolveAppearance(*app, codeblock.CodeStyleAuto, codeblock.CodeColorAuto, nil)
	other, _ := darkState.ResolveAppearance(*app, codeblock.CodeStyleAuto, codeblock.CodeColorDark, nil)
	if local.Tokens().Preset != o.LightPreset || other.Tokens().Preset != o.DarkPreset {
		t.Fatal("local code appearance lost its target preset")
	}
	app.Overlay = s.RGB(1, 2, 3)
	localNext, next := lightState.ResolveAppearance(*app, codeblock.CodeStyleAuto, codeblock.CodeColorAuto, nil)
	otherNext, _ := darkState.ResolveAppearance(*app, codeblock.CodeStyleAuto, codeblock.CodeColorDark, nil)
	if localNext.Overlay != app.Overlay || otherNext.Overlay != dark.Overlay || next != first {
		t.Fatal("overlay update replaced cached syntax or crossed polarity")
	}
	if codeblock.ResolveStyleFor("", o.LightPreset) != codeblock.CodeStyleGitHub || codeblock.ResolveStyleFor("", o.DarkPreset) != codeblock.CodeStyleTokyoNight {
		t.Fatal("automatic style did not follow preset")
	}
}

func TestCodeSearchContrast(t *testing.T) {
	for _, mode := range []themeui.AppearanceMode{themeui.AppearanceLight, themeui.AppearanceDark, themeui.AppearanceBlack} {
		app := themeui.NewAppearance(themeui.AppearanceOptions{Mode: mode})
		var st codeblock.AppearanceState
		_, code := st.ResolveAppearance(*app, codeblock.CodeStyleAuto, codeblock.CodeColorAuto, nil)
		for _, bg := range []s.Color{code.Background, themeui.Composite(code.ActiveLine, code.Background)} {
			current := themeui.Composite(code.CurrentMatch, bg)
			other := themeui.Composite(code.Match, bg)
			// Compare the warm and cool washes after compositing, including
			// on dark backgrounds where their luminance can be similar.
			if int(current.R)-int(current.B)-(int(other.R)-int(other.B)) < 24 {
				t.Errorf("%v search washes too similar: current %v, other %v", mode, current, other)
			}
			for _, hit := range []s.Color{current, other} {
				comment := themeui.ContrastRatio(code.Tokens[editor.TokenComment].Color, hit)
				text := themeui.ContrastRatio(code.Text, hit)
				if hit == bg || comment < 3 || text < themeui.ContrastNormalText {
					t.Errorf("%v search contrast on %v: comment %.2f text %.2f", mode, hit, comment, text)
				}
			}
		}
	}
}
