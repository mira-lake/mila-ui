package overlaychrome_test

import (
	"fmt"
	"image/color"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/internaltest"
	"github.com/mira-lake/mila-ui/internal/uishared/overlaychrome"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestOverlayChromePrimitives(t *testing.T) {
	ui.TakeTurn(t)
	mode := ui.NewSignal(theme.AppearanceDark)
	title := ui.NewSignal("Confirm action")
	subtitle := ui.NewSignal("")
	scroll := ui.NewScrollState()
	closed := 0
	var closeBtn ui.Element

	tt := ui.NewTester(func() {
		tokens := theme.Adopt(mode)
		ui.Column().Style(s.Width(360), s.Height(280)).Children(func() {
			header := ui.Row().Style(s.Width(s.Fill), s.Padding(12, 16), s.Gap(10), s.Align(s.Center))
			header.Children(func() {
				overlaychrome.IconTile(tokens, icons.TriangleAlert(), true, 0)
				overlaychrome.IconTile(tokens, icons.Info(), false, 28)
				overlaychrome.TitleStack(title.Get, subtitle.Get, tokens)
				closeBtn = overlaychrome.CloseButton(ui.Current(), "dialogClose", func() { closed++ })
			})
			overlaychrome.ScrolledHairline(header, scroll, tokens)

			ui.ScrollView().TrackScroll(scroll).Style(s.Grow(1), s.MinHeight(0)).Children(func() {
				ui.Box().Style(s.Width(320), s.Height(600))
			})

			overlaychrome.ActionFooter(tokens, func() float32 { return 16 }, func() {
				button.Button("Cancel", button.Options{Style: button.Style{Variant: button.Quiet, Size: button.Small}})
			})
		})
	}, 400, 320)
	defer tt.Close()
	tt.Frame()

	if !closeBtn.Valid() {
		t.Fatal("CloseButton returned invalid element")
	}
	b := closeBtn.Bounds()
	tt.ClickAt(ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2})
	if closed != 1 {
		t.Fatalf("CloseButton clicks = %d, want 1", closed)
	}

	// Reveal subtitle, scroll body, and switch theme to exercise reactive updates.
	subtitle.Set("Additional context")
	scroll.ScrollTo(0, 24)
	mode.Set(theme.AppearanceBlack)
	tt.Frame()

	// Exercise nil title/subtitle and nil padH defaults safely.
	tt2 := ui.NewTester(func() {
		tokens := theme.Adopt(mode)
		overlaychrome.TitleStack(nil, prop.Str("Only subtitle"), tokens)
		overlaychrome.ActionFooter(tokens, nil, nil)
	}, 320, 200)
	defer tt2.Close()
	tt2.Frame()
}

func TestOverlayChromeCloseButtonBlocksMidPressAncestorDisabledRelease(t *testing.T) {
	ui.TakeTurn(t)
	mode := ui.NewSignal(theme.AppearanceDark)
	parentDisabled := ui.NewSignal(false)
	closed := 0
	var closeBtn ui.Element

	tt := ui.NewTester(func() {
		theme.Adopt(mode)
		ui.Column().Style(s.Width(200), s.Padding(12)).Disabled(parentDisabled).Children(func() {
			closeBtn = overlaychrome.CloseButton(ui.Current(), "dialogClose", func() { closed++ })
		})
	}, 240, 120)
	defer tt.Close()
	tt.Frame()

	center := closeBtn.Bounds().Center()
	tt.Press(center, 0)
	parentDisabled.Set(true)
	tt.Release(center)
	tt.Frame()
	if closed != 0 {
		t.Fatalf("mid-press ancestor-disabled release fired CloseButton: closed=%d", closed)
	}

	parentDisabled.Set(false)
	tt.Frame()
	tt.ClickAt(center)
	tt.Frame()
	if closed != 1 {
		t.Fatalf("click after re-enabling ancestor failed: closed=%d", closed)
	}
}

func TestOverlayChromeSemanticBordersAcrossModes(t *testing.T) {
	rgbaOf := func(c s.Color) color.RGBA {
		return color.RGBA{R: c.R, G: c.G, B: c.B, A: 255}
	}
	nearRGBA := func(a, b color.RGBA, tol int) bool {
		diff := func(x, y uint8) int {
			if x > y {
				return int(x - y)
			}
			return int(y - x)
		}
		return diff(a.R, b.R) <= tol && diff(a.G, b.G) <= tol && diff(a.B, b.B) <= tol
	}
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, hc := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/hc=%t", mode, hc), func(t *testing.T) {
				ui.TakeTurn(t)
				modeSig := ui.NewSignal(mode)
				scroll := ui.NewScrollState()
				var header, normalTile, dangerTile, footer ui.Element
				var tok *theme.Tokens

				tt := ui.NewTesterWith(func() {
					tokens := theme.Adopt(modeSig)
					tok = tokens.Peek()
					ui.Column().Style(
						s.Width(s.Fill),
						s.Height(s.Fill),
						s.Background(func() s.Color { return tokens.Get().Surface.Canvas }),
					).Children(func() {
						header = ui.Row().Style(s.Width(s.Fill), s.Height(56), s.Padding(10, 16), s.Gap(12), s.Align(s.Center))
						header.Children(func() {
							normalTile = overlaychrome.IconTile(tokens, icons.Info(), false, 36)
							dangerTile = overlaychrome.IconTile(tokens, icons.TriangleAlert(), true, 36)
						})
						overlaychrome.ScrolledHairline(header, scroll, tokens)

						ui.ScrollView().TrackScroll(scroll).Style(s.Grow(1), s.MinHeight(0)).Children(func() {
							ui.Box().Style(s.Width(280), s.Height(300))
						})

						footer = overlaychrome.ActionFooter(tokens, nil, func() {
							ui.Box().Style(s.Width(40), s.Height(24))
						})
					})
				}, 320, 200, ui.TesterOptions{
					Preferences: ui.Preferences{HighContrast: hc},
				})
				t.Cleanup(func() {
					internaltest.AssertClean(t, tt)
					tt.Close()
				})

				scroll.ScrollTo(0, 24)
				tt.Frame()
				tt.Frame()

				img := tt.Image()
				// ScrolledHairline paints tok.Border.Separator along header bottom edge.
				hb := header.Bounds()
				wantHairline := rgbaOf(theme.Composite(tok.Border.Separator, tok.Surface.Canvas))
				gotHairline := img.RGBAAt(int(hb.X+hb.W-10), int(hb.Y+hb.H-1))
				if gotHairline == rgbaOf(tok.Surface.Canvas) || !nearRGBA(gotHairline, wantHairline, 1) {
					t.Errorf("ScrolledHairline pixel = %v, want ~%v", gotHairline, wantHairline)
				}

				// ActionFooter paints tok.Border.Separator over its Surface.Subtle fill.
				fb := footer.Bounds()
				footerFill := theme.Composite(tok.Surface.Subtle, tok.Surface.Canvas)
				wantFooterEdge := rgbaOf(theme.Composite(tok.Border.Separator, footerFill))
				if got := img.RGBAAt(int(fb.X+fb.W/2), int(fb.Y)); got != wantFooterEdge {
					t.Errorf("ActionFooter top border pixel = %v, want %v", got, wantFooterEdge)
				}

				// Normal IconTile paints tok.Border.Quiet over its Surface.Base fill.
				nb := normalTile.Bounds()
				normalFill := theme.Composite(tok.Surface.Base, tok.Surface.Canvas)
				wantNormalEdge := rgbaOf(theme.Composite(tok.Border.Quiet, normalFill))
				if got := img.RGBAAt(int(nb.X+nb.W/2), int(nb.Y)); got != wantNormalEdge {
					t.Errorf("normal IconTile top border pixel = %v, want %v", got, wantNormalEdge)
				}

				// Danger IconTile paints Status.Danger.Border (or Status.Danger.Text in HC) over its danger fill.
				db := dangerTile.Bounds()
				expectedDanger := tok.Status.Danger.Border
				if hc {
					expectedDanger = tok.Status.Danger.Text
				}
				dangerFill := theme.Composite(tok.Status.Danger.Surface, tok.Surface.Canvas)
				wantDangerEdge := rgbaOf(theme.Composite(expectedDanger, dangerFill))
				if got := img.RGBAAt(int(db.X+db.W/2), int(db.Y)); got != wantDangerEdge {
					t.Errorf("danger IconTile top border pixel = %v, want %v", got, wantDangerEdge)
				}
			})
		}
	}
}

func TestScrolledHairlineRepaintsOnBorderSeparatorMutation(t *testing.T) {
	ui.TakeTurn(t)
	base := *theme.Resolve(theme.AppearanceDark, false)
	tokSig := ui.NewSignal(&base)
	scroll := ui.NewScrollState()
	var header ui.Element

	tt := ui.NewTester(func() {
		theme.AdoptTokens(tokSig)
		tokens := theme.TokensOf()
		ui.Column().Style(
			s.Width(s.Fill),
			s.Height(s.Fill),
			s.Background(func() s.Color { return tokens.Get().Surface.Canvas }),
		).Children(func() {
			header = ui.Row().Style(s.Width(s.Fill), s.Height(40))
			overlaychrome.ScrolledHairline(header, scroll, tokens)
			ui.ScrollView().TrackScroll(scroll).Style(s.Grow(1), s.MinHeight(0)).Children(func() {
				ui.Box().Style(s.Width(200), s.Height(240))
			})
		})
	}, 240, 140)
	t.Cleanup(func() {
		internaltest.AssertClean(t, tt)
		tt.Close()
	})

	scroll.ScrollTo(0, 24)
	tt.Frame()
	tt.Frame()

	hb := header.Bounds()
	sampleX, sampleY := int(hb.X+hb.W-10), int(hb.Y+hb.H-1)
	beforePx := tt.Image().RGBAAt(sampleX, sampleY)
	wantBefore := theme.Composite(base.Border.Separator, base.Surface.Canvas)
	diff := func(a, b uint8) int {
		if a > b {
			return int(a - b)
		}
		return int(b - a)
	}
	if diff(beforePx.R, wantBefore.R) > 1 || diff(beforePx.G, wantBefore.G) > 1 || diff(beforePx.B, wantBefore.B) > 1 {
		t.Fatalf("initial ScrolledHairline pixel = %v, want ~%v", beforePx, wantBefore)
	}

	// Changing only Border.Separator must repaint the visible hairline.
	mutated := base
	mutated.Border.Separator = s.RGB(210, 48, 96)
	tokSig.Set(&mutated)
	tt.Frame()

	afterPx := tt.Image().RGBAAt(sampleX, sampleY)
	wantAfter := color.RGBA{R: 210, G: 48, B: 96, A: 255}
	if afterPx != wantAfter {
		t.Fatalf("repainted ScrolledHairline pixel = %v, want %v (before=%v)", afterPx, wantAfter, beforePx)
	}
}

func TestOverlayChromeDynamicSystemHighContrastUnderAdoptAppearance(t *testing.T) {
	rgbaOf := func(c s.Color) color.RGBA {
		return color.RGBA{R: c.R, G: c.G, B: c.B, A: 255}
	}
	nearRGBA := func(a, b color.RGBA, tol int) bool {
		diff := func(x, y uint8) int {
			if x > y {
				return int(x - y)
			}
			return int(y - x)
		}
		return diff(a.R, b.R) <= tol && diff(a.G, b.G) <= tol && diff(a.B, b.B) <= tol
	}

	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			ui.TakeTurn(t)
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: mode})
			scroll := ui.NewScrollState()
			var header, normalTile, footer ui.Element
			var tokens ui.Reader[*theme.Tokens]

			tt := ui.NewTester(func() {
				tokens = theme.AdoptAppearance(app)
				ui.Column().Style(
					s.Width(s.Fill),
					s.Height(s.Fill),
					s.Background(func() s.Color { return tokens.Get().Surface.Canvas }),
				).Children(func() {
					header = ui.Row().Style(s.Width(s.Fill), s.Height(56), s.Padding(10, 16), s.Align(s.Center))
					header.Children(func() {
						normalTile = overlaychrome.IconTile(tokens, icons.Info(), false, 36)
					})
					overlaychrome.ScrolledHairline(header, scroll, tokens)
					ui.ScrollView().TrackScroll(scroll).Style(s.Grow(1), s.MinHeight(0)).Children(func() {
						ui.Box().Style(s.Width(240), s.Height(280))
					})
					footer = overlaychrome.ActionFooter(tokens, nil, func() {
						ui.Box().Style(s.Width(40), s.Height(24))
					})
				})
			}, 300, 180)
			t.Cleanup(func() {
				internaltest.AssertClean(t, tt)
				tt.Close()
			})

			scroll.ScrollTo(0, 24)
			tt.Frame()
			tt.Frame()

			normalTok := tokens.Peek()
			if normalTok.HighContrast {
				t.Fatal("expected initial HighContrast=false")
			}
			hb, nb, fb := header.Bounds(), normalTile.Bounds(), footer.Bounds()
			hairNormal := tt.Image().RGBAAt(int(hb.X+hb.W-10), int(hb.Y+hb.H-1))

			// Toggling system HighContrast updates AdoptAppearance tokens and repaints all chrome.
			tt.SetPreferences(ui.Preferences{HighContrast: true})
			tt.Frame()

			hcTok := tokens.Peek()
			if !hcTok.HighContrast {
				t.Fatal("AdoptAppearance did not reflect runtime system HighContrast=true")
			}
			img := tt.Image()
			wantHairHC := rgbaOf(theme.Composite(hcTok.Border.Separator, hcTok.Surface.Canvas))
			gotHairHC := img.RGBAAt(int(hb.X+hb.W-10), int(hb.Y+hb.H-1))
			if gotHairHC == hairNormal || !nearRGBA(gotHairHC, wantHairHC, 1) {
				t.Errorf("runtime HC ScrolledHairline = %v, want ~%v (normal=%v)", gotHairHC, wantHairHC, hairNormal)
			}
			wantFooterHC := rgbaOf(theme.Composite(hcTok.Border.Separator, theme.Composite(hcTok.Surface.Subtle, hcTok.Surface.Canvas)))
			if got := img.RGBAAt(int(fb.X+fb.W/2), int(fb.Y)); got != wantFooterHC {
				t.Errorf("runtime HC ActionFooter top border = %v, want %v", got, wantFooterHC)
			}
			wantTileHC := rgbaOf(theme.Composite(hcTok.Border.Quiet, theme.Composite(hcTok.Surface.Base, hcTok.Surface.Canvas)))
			if got := img.RGBAAt(int(nb.X+nb.W/2), int(nb.Y)); got != wantTileHC {
				t.Errorf("runtime HC IconTile top border = %v, want %v", got, wantTileHC)
			}
		})
	}
}

func TestHelpShortcutRowsReactiveTextAndNotes(t *testing.T) {
	ui.TakeTurn(t)
	heading := ui.NewSignal("Navigation")
	label := ui.NewSignal("Reveal dotfiles")
	note := ui.NewSignal("Type leading `.`")

	tt := ui.NewTester(func() {
		ui.Current().SetTheme(theme.Theme(false))
		tokens := theme.TokensOf()
		ui.Column().Style(s.Width(280), s.Padding(8), s.Gap(6)).Children(func() {
			overlaychrome.HelpSectionHeading(tokens, heading.Get)
			overlaychrome.HelpShortcutRows(tokens, []overlaychrome.HelpShortcut{
				{Label: label.Get, Keys: []string{"Tab"}, Note: note.Get},
			}, func(k string) {
				ui.Text(k)
			})
		})
	}, 320, 160)
	defer tt.Close()
	tt.Frame()

	if !tt.HasText("Navigation") || !tt.HasText("Reveal dotfiles") || !tt.HasText("Type leading ") || !tt.HasText(".") {
		t.Fatalf("missing initial shortcut row text: %v", tt.Texts())
	}
	madeBefore := tt.Stats().Made

	// Updating localized heading, label, and prose+code note makes zero new nodes.
	heading.Set("浏览导航")
	label.Set("临时显示隐藏项")
	note.Set("输入前导 `.`")
	tt.Frame()
	if got := tt.Stats().Made; got != madeBefore {
		t.Fatalf("in-place reactive shortcut update rebuilt nodes: made %d -> %d", madeBefore, got)
	}
	if !tt.HasText("浏览导航") || !tt.HasText("临时显示隐藏项") || !tt.HasText("输入前导 ") {
		t.Fatalf("shortcut row did not update text reactively: %v", tt.Texts())
	}

	// Switching note to a lone inline code span switches cleanly to the pill form.
	note.Set("`Ctrl+K`")
	tt.Frame()
	if !tt.HasText("Ctrl+K") {
		t.Fatalf("missing single-code note pill text: %v", tt.Texts())
	}
	madePill := tt.Stats().Made
	note.Set("`Cmd+K`")
	tt.Frame()
	if got := tt.Stats().Made; got != madePill {
		t.Fatalf("updating single-code pill text rebuilt nodes: made %d -> %d", madePill, got)
	}
	if !tt.HasText("Cmd+K") {
		t.Fatalf("single-code note pill did not update: %v", tt.Texts())
	}
}

func TestHairlineSymbolicAndInactive(t *testing.T) {
	ui.TakeTurn(t)
	base := *theme.Resolve(theme.AppearanceDark, false)
	native := *base.Native
	native.InactiveAccent = s.RGB(88, 99, 111)
	base.Native = &native
	base.Border.Separator = s.Palette.Accent
	tokens := ui.NewSignal(&base)
	scroll := ui.NewScrollState()
	tt := ui.NewTester(func() {
		theme.AdoptTokens(ui.NewSignal(&base))
		ui.Column().Style(s.Size(s.Fill)).Children(func() {
			header := ui.Row().Style(s.Width(s.Fill), s.Height(40))
			overlaychrome.ScrolledHairline(header, scroll, tokens)
			ui.ScrollView().TrackScroll(scroll).Style(s.Grow(1), s.MinHeight(0)).Children(func() { ui.Box().Style(s.Size(200, 240)) })
		})
	}, 240, 140)
	defer tt.Close()
	scroll.ScrollTo(0, 24)
	tt.Frame()
	tt.Frame()
	for _, active := range []bool{true, false} {
		tt.SetWindowActive(active)
		for _, col := range []s.Color{s.Palette.Accent, s.Palette.Text, s.RGB(210, 48, 96)} {
			next := base
			next.Border.Separator = col
			tokens.Set(&next)
			tt.Frame()
			want := base.Native.Resolve(col)
			if !active && col == s.Palette.Accent {
				want = native.InactiveAccent
			}
			if got := tt.Image().RGBAAt(100, 39); got != (color.RGBA{want.R, want.G, want.B, 255}) {
				t.Errorf("active=%t color=%v got=%v want=%v", active, col, got, want)
			}
		}
	}
}
