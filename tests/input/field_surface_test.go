package input_test

import (
	"fmt"
	"image/color"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func opaqueRGBA(c s.Color) color.RGBA {
	return color.RGBA{R: c.R, G: c.G, B: c.B, A: 255}
}

func TestInputEditableLightWhiteAndVariants(t *testing.T) {
	white := color.RGBA{R: 255, G: 255, B: 255, A: 255}
	for _, preset := range theme.PresetsFor(theme.AppearanceLight) {
		for _, hc := range []bool{false, true} {
			name := fmt.Sprintf("light/%s/hc=%t", preset.Name, hc)
			t.Run(name, func(t *testing.T) {
				outVal := ui.NewSignal("")
				fillVal := ui.NewSignal("")
				underVal := ui.NewSignal("")
				borderlessVal := ui.NewSignal("")
				roVal := ui.NewSignal("locked")
				disVal := ui.NewSignal("off")
				styledVal := ui.NewSignal("")
				searchVal := ui.NewSignal("query")
				selChoice := ui.NewSignal("Alpha")
				selVal := ui.NewSignal("")

				h := testkit.New(t, func() {
					toks := theme.TokensOf()
					ui.Column().Style(
						s.Size(s.Fill),
						s.Padding(12),
						s.Gap(6),
						s.Dynamic(func() s.Attr { return s.Background(toks.Get().Surface.Canvas) }),
					).Children(func() {
						input.Input(outVal, input.Options{Label: prop.Str("Outlined")})
						input.Input(fillVal, input.Options{Label: prop.Str("Filled"), Appearance: input.Filled})
						input.Input(underVal, input.Options{Label: prop.Str("Underlined"), Appearance: input.Underlined})
						input.Input(borderlessVal, input.Options{Label: prop.Str("Borderless"), Appearance: input.Borderless})
						input.Input(roVal, input.Options{Label: prop.Str("ReadOnly"), ReadOnly: prop.True})
						input.Input(disVal, input.Options{Label: prop.Str("Disabled")}).Disabled(true)
						input.StyleInput(ui.TextInputBase(styledVal)).Label("Styled")
						input.SearchInput(searchVal, input.SearchOptions{Label: prop.Str("Search")})
						input.SelectInput(selChoice, selVal, input.SelectInputOptions{
							Input:       input.Options{Label: prop.Str("SelectIn")},
							SelectLabel: prop.Str("Kind"),
							Choices:     func() []string { return []string{"Alpha", "Beta"} },
						})
					})
				}, testkit.WithSize(320, 460), testkit.WithAppearanceOptions(theme.AppearanceOptions{
					Mode:         theme.AppearanceLight,
					LightPreset:  preset.ID,
					HighContrast: hc,
				}))

				tok := h.Tokens().Peek()
				h.Frame()
				img := h.Image()
				sampleRight := func(label string) color.RGBA {
					t.Helper()
					info := h.MustAccessNamed(label)
					return img.RGBAAt(int(info.Bounds.X+info.Bounds.W-10), int(info.Bounds.Y+info.Bounds.H/2))
				}

				if got := sampleRight("Outlined"); got != white {
					t.Errorf("Outlined interior = %v, want white %v", got, white)
				}
				if got, want := sampleRight("Filled"), opaqueRGBA(theme.Composite(tok.FilledSurface(), tok.Surface.Canvas)); got != want {
					t.Errorf("Filled interior = %v, want %v", got, want)
				}
				if got, want := sampleRight("Underlined"), opaqueRGBA(tok.Surface.Canvas); got != want {
					t.Errorf("Underlined interior = %v, want canvas %v", got, want)
				}
				if got, want := sampleRight("Borderless"), opaqueRGBA(tok.Surface.Canvas); got != want {
					t.Errorf("Borderless interior = %v, want canvas %v", got, want)
				}
				if got, want := sampleRight("ReadOnly"), opaqueRGBA(tok.Disabled.Surface); got != want {
					t.Errorf("ReadOnly interior = %v, want Disabled.Surface %v", got, want)
				}
				if got, want := sampleRight("Disabled"), opaqueRGBA(tok.Disabled.Surface); got != want {
					t.Errorf("Disabled interior = %v, want Disabled.Surface %v", got, want)
				}
				if got := sampleRight("Styled"); got != white {
					t.Errorf("StyleInput interior = %v, want white %v", got, white)
				}
				if got := sampleRight("Search"); got != white {
					t.Errorf("SearchInput interior = %v, want white %v", got, white)
				}
				if got := sampleRight("SelectIn"); got != white {
					t.Errorf("SelectInput interior = %v, want white %v", got, white)
				}
				if ratio := theme.ContrastRatio(tok.Border.Control, s.RGB(255, 255, 255)); ratio < theme.ContrastNonText {
					t.Errorf("Border.Control on white contrast = %.2f:1 < 3.0:1", ratio)
				}
				if ratio := theme.ContrastRatio(tok.Text.Muted, s.RGB(255, 255, 255)); ratio < theme.ContrastNormalText {
					t.Errorf("Text.Muted placeholder on white contrast = %.2f:1 < 4.5:1", ratio)
				}
			})
		}
	}
}

func TestInputDarkAndOLEDKeepInsetAndScopedThemesFollowMode(t *testing.T) {
	white := color.RGBA{R: 255, G: 255, B: 255, A: 255}
	for _, mode := range []theme.AppearanceMode{theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			val := ui.NewSignal("")
			h := testkit.New(t, func() {
				ui.Column().Style(s.Size(s.Fill), s.Padding(16), s.Gap(12)).Children(func() {
					input.Input(val, input.Options{Label: prop.Str("HostField")})
					theme.WithOptions(ui.NewSignal(theme.AppearanceOptions{Mode: theme.AppearanceLight}), func() {
						ui.Box().Style(s.Padding(8), theme.Style(func(tok *theme.Tokens) s.Attr {
							return s.Background(tok.Surface.Overlay)
						})).Children(func() {
							input.Input(ui.NewSignal(""), input.Options{Label: prop.Str("ScopedLightField")})
						})
					})
				})
			}, testkit.WithSize(320, 180), testkit.WithMode(mode))

			tok := h.Tokens().Peek()
			img := h.Image()
			hostInfo := h.MustAccessNamed("HostField")
			wantHost := opaqueRGBA(tok.Surface.Inset)
			if got := img.RGBAAt(int(hostInfo.Bounds.X+hostInfo.Bounds.W-10), int(hostInfo.Bounds.Y+hostInfo.Bounds.H/2)); got != wantHost {
				t.Errorf("%s host input interior = %v, want Surface.Inset %v", mode, got, wantHost)
			}

			scopedInfo := h.MustAccessNamed("ScopedLightField")
			if got := img.RGBAAt(int(scopedInfo.Bounds.X+scopedInfo.Bounds.W-10), int(scopedInfo.Bounds.Y+scopedInfo.Bounds.H/2)); got != white {
				t.Errorf("local Light scope inside %s interior = %v, want white %v", mode, got, white)
			}
			// On a pure-white overlay surface, Border.Control remains clearly painted along the top edge.
			lightTok := theme.Resolve(theme.AppearanceLight, false)
			wantBorder := opaqueRGBA(lightTok.Border.Control)
			if got := img.RGBAAt(int(scopedInfo.Bounds.X+scopedInfo.Bounds.W/2), int(scopedInfo.Bounds.Y)-1); got != wantBorder {
				t.Errorf("white-on-white dialog/overlay input border = %v, want Border.Control %v", got, wantBorder)
			}
		})
	}
}
