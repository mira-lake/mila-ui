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
			})
		}
	}
}

func TestStyleInputReadOnlyDisabledSequenceAndFirstFrame(t *testing.T) {
	white := color.RGBA{R: 255, G: 255, B: 255, A: 255}

	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode)+"/sequence", func(t *testing.T) {
			val := ui.NewSignal("sample text")
			ro := ui.NewSignal(false)
			dis := ui.NewSignal(false)

			h := testkit.New(t, func() {
				toks := theme.TokensOf()
				ui.Column().Style(
					s.Size(s.Fill),
					s.Padding(16),
					s.Dynamic(func() s.Attr { return s.Background(toks.Get().Surface.Canvas) }),
				).Children(func() {
					input.StyleInput(ui.TextArea(val)).
						ReadOnly(ro).
						Label("StyledArea").
						Disabled(dis).
						Style(s.Height(90), s.Dynamic(func() s.Attr {
							if ro.Get() {
								return s.Background(toks.Get().Surface.Inset)
							}
							return s.Attr{}
						}))
				})
			}, testkit.WithSize(320, 140), testkit.WithMode(mode))

			tok := h.Tokens().Peek()
			editWant := opaqueRGBA(tok.Surface.Inset)
			if mode == theme.AppearanceLight {
				editWant = white
			} else if mode == theme.AppearanceBlack {
				editWant = opaqueRGBA(tok.Surface.Canvas)
			}
			roWant := opaqueRGBA(tok.Surface.Inset)
			disWant := opaqueRGBA(tok.Disabled.Surface)

			sample := func() color.RGBA {
				t.Helper()
				info := h.MustAccessByRole(ui.RoleTextField, "StyledArea")
				return h.Image().RGBAAt(int(info.Bounds.X+info.Bounds.W-10), int(info.Bounds.Y+info.Bounds.H-10))
			}

			// 1. Editable.
			if got := sample(); got != editWant {
				t.Fatalf("editable = %v, want %v", got, editWant)
			}

			// 2. Read-only: keeps Surface.Inset while preserving selection and blocking edits.
			ro.Set(true)
			h.Frame()
			if got := sample(); got != roWant {
				t.Fatalf("read-only = %v, want Surface.Inset %v", got, roWant)
			}
			h.MustFocus("StyledArea")
			h.Key(ui.Ctrl, ui.KeyA)
			info := h.MustAccessByRole(ui.RoleTextField, "StyledArea")
			if !info.ReadOnly || info.Disabled {
				t.Fatalf("read-only flags = readOnly:%v disabled:%v, want readOnly:true disabled:false", info.ReadOnly, info.Disabled)
			}
			if info.SelStart == info.SelEnd {
				t.Fatalf("read-only selection did not select text: %d..%d", info.SelStart, info.SelEnd)
			}
			h.Type("X")
			if val.Peek() != "sample text" {
				t.Fatalf("read-only accepted edit: %q", val.Peek())
			}

			// 3. Disabled while read-only: disabled takes precedence on the first frame.
			dis.Set(true)
			h.Frame()
			if got := sample(); got != disWant {
				t.Fatalf("disabled+read-only first frame = %v, want Disabled.Surface %v", got, disWant)
			}

			// 4. Re-enabled while still read-only: returns to Surface.Inset on the first frame.
			dis.Set(false)
			h.Frame()
			if got := sample(); got != roWant {
				t.Fatalf("read-only after re-enable first frame = %v, want Surface.Inset %v", got, roWant)
			}

			// 5. Editable again: returns to FieldSurface on the first frame.
			ro.Set(false)
			h.Frame()
			if got := sample(); got != editWant {
				t.Fatalf("editable after clearing read-only = %v, want %v", got, editWant)
			}
		})

		t.Run(string(mode)+"/first-frame-and-ancestor-disabled", func(t *testing.T) {
			ancestorDis := ui.NewSignal(true)
			h := testkit.New(t, func() {
				toks := theme.TokensOf()
				ui.Column().Disabled(ancestorDis).DimDisabled(false).Style(
					s.Size(s.Fill),
					s.Padding(16),
					s.Gap(8),
					s.Dynamic(func() s.Attr { return s.Background(toks.Get().Surface.Canvas) }),
				).Children(func() {
					input.StyleInput(ui.TextInputBase(ui.NewSignal(""))).Label("AncestorDisabled")
				})
			}, testkit.WithSize(320, 100), testkit.WithMode(mode))

			tok := h.Tokens().Peek()
			disWant := opaqueRGBA(theme.Composite(tok.Disabled.Surface, tok.Surface.Canvas))
			disBorder := opaqueRGBA(theme.Composite(tok.Disabled.Border, theme.Composite(tok.Disabled.Surface, tok.Surface.Canvas)))
			editWant := opaqueRGBA(tok.Surface.Inset)
			if mode == theme.AppearanceLight {
				editWant = white
			} else if mode == theme.AppearanceBlack {
				editWant = opaqueRGBA(tok.Surface.Canvas)
			}

			// First rendered frame (no extra h.Frame): must already show disabled surface and border.
			info := h.MustAccessByRole(ui.RoleTextField, "AncestorDisabled")
			img1 := h.Image()
			if got := img1.RGBAAt(int(info.Bounds.X+info.Bounds.W-10), int(info.Bounds.Y+info.Bounds.H/2)); got != disWant {
				t.Fatalf("initial ancestor-disabled frame 1 interior = %v, want Disabled.Surface %v", got, disWant)
			}
			if got := img1.RGBAAt(int(info.Bounds.X+info.Bounds.W/2), int(info.Bounds.Y)); got != disBorder {
				t.Fatalf("initial ancestor-disabled frame 1 border = %v, want Disabled.Border %v", got, disBorder)
			}

			// Settled disabled frame.
			h.Frame()
			if got := h.Image().RGBAAt(int(info.Bounds.X+info.Bounds.W-10), int(info.Bounds.Y+info.Bounds.H/2)); got != disWant {
				t.Fatalf("settled ancestor-disabled interior = %v, want Disabled.Surface %v", got, disWant)
			}

			// Restore ancestor: first frame must immediately return to editable surface without stale gray.
			ancestorDis.Set(false)
			h.Frame()
			if got := h.Image().RGBAAt(int(info.Bounds.X+info.Bounds.W-10), int(info.Bounds.Y+info.Bounds.H/2)); got != editWant {
				t.Fatalf("ancestor-restore frame 1 interior = %v, want %v", got, editWant)
			}
		})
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
