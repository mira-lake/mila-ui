package surface_test

import (
	"image/color"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func constTone(t surface.BannerTone) func() surface.BannerTone {
	return func() surface.BannerTone { return t }
}

func constIcon(ic *ui.SVG) func() *ui.SVG {
	return func() *ui.SVG { return ic }
}

func TestBannerTonesBorderlessAndActions(t *testing.T) {
	clicked := 0
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			tt := testkit.New(t, func() {
				ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(16), s.Gap(10)).Children(func() {
					surface.Banner(surface.BannerOptions{
						Tone:    constTone(surface.BannerWarning),
						Message: prop.Str("Branch differs across nodes"),
						Actions: func() {
							button.Button("Switch node", button.Options{
								Style: button.Style{Variant: button.Quiet, Size: button.Compact},
							}).OnClick(func() { clicked++ })
						},
					})
					surface.Banner(surface.BannerOptions{
						Tone:    constTone(surface.BannerDanger),
						Title:   prop.Str("Validation error"),
						Message: prop.Str("Path cannot be empty"),
					}).Label("Validation error")
					surface.Banner(surface.BannerOptions{
						Tone:       constTone(surface.BannerNeutral),
						Icon:       constIcon(icons.Globe()),
						Message:    prop.Str("First launch auto-clones repository"),
						Borderless: true,
					})
				})
			}, testkit.WithSize(640, 320), testkit.WithMode(mode))

			if !tt.HasText("Branch differs across nodes") || !tt.HasText("Path cannot be empty") || !tt.HasText("First launch auto-clones repository") {
				t.Fatalf("missing banner texts: %v", tt.Texts())
			}
			if _, ok := tt.AccessByRole(ui.RoleAlert, "Validation error"); !ok {
				t.Fatal("danger banner must expose RoleAlert in accessibility tree")
			}
			before := clicked
			tt.MustClick("Switch node")
			if clicked != before+1 {
				t.Fatalf("banner action did not fire: clicked=%d", clicked)
			}
		})
	}
}

func TestBannerHideIconWrapAndFlush(t *testing.T) {
	const longMsg = "A deliberately long borderless hint message that wraps across multiple lines when Wrap is enabled"
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			actions := 0
			var tok theme.Tokens
			tt := testkit.New(t, func() {
				tokens := theme.TokensOf()
				tok = *tokens.Peek()
				ui.Column().Style(
					s.Size(s.Fill, s.Fill),
					s.Dynamic(func() s.Attr { return s.Background(tokens.Get().Surface.Canvas) }),
					s.Padding(12),
					s.Gap(10),
				).Children(func() {
					surface.Banner(surface.BannerOptions{
						Tone:    constTone(surface.BannerDanger),
						Icon:    constIcon(icons.Globe()),
						Message: prop.Str("With icon"),
					}).Label("Alert with icon")
					surface.Banner(surface.BannerOptions{
						Tone:     constTone(surface.BannerDanger),
						Icon:     constIcon(icons.Globe()),
						HideIcon: true,
						Message:  prop.Str("No icon"),
					}).Label("Alert without icon")
					surface.Banner(surface.BannerOptions{
						Tone:     constTone(surface.BannerInfo),
						HideIcon: true,
						Message:  prop.Str("Status no icon"),
					}).Label("Status without icon")
					ui.Column().Style(s.Width(180), s.Gap(6)).Children(func() {
						surface.Banner(surface.BannerOptions{
							Tone:       constTone(surface.BannerNeutral),
							HideIcon:   true,
							Borderless: true,
							Message:    prop.Str(longMsg),
						}).Label("Borderless single")
						surface.Banner(surface.BannerOptions{
							Tone:       constTone(surface.BannerNeutral),
							HideIcon:   true,
							Borderless: true,
							Wrap:       true,
							Message:    prop.Str(longMsg),
						}).Label("Borderless wrap")
					})
					surface.Banner(surface.BannerOptions{
						Tone:    constTone(surface.BannerInfo),
						Flush:   true,
						Message: prop.Str("Flush strip"),
						Actions: func() {
							button.Button("Retry", button.Options{
								Style: button.Style{Variant: button.Quiet, Size: button.Compact},
							}).OnClick(func() { actions++ })
						},
					}).Label("Flush banner")
				})
			}, testkit.WithSize(420, 380), testkit.WithMode(mode))

			// HideIcon suppresses both default and custom icons without leaving a leading gap,
			// while preserving RoleAlert (Danger) and RoleStatus (Info).
			if _, ok := tt.AccessByRole(ui.RoleAlert, "Alert without icon"); !ok {
				t.Fatal("HideIcon danger banner lost RoleAlert")
			}
			if _, ok := tt.AccessByRole(ui.RoleStatus, "Status without icon"); !ok {
				t.Fatal("HideIcon info banner lost RoleStatus")
			}
			withText := tt.MustFind("With icon")
			noIconText := tt.MustFind("No icon")
			if noIconText.X >= withText.X-8 {
				t.Fatalf("HideIcon left icon placeholder gap: withText.X=%.1f noIconText.X=%.1f", withText.X, noIconText.X)
			}

			// Borderless+Wrap allows multi-line wrapping unlike single-line borderless.
			singleBox := tt.MustAccessByRole(ui.RoleStatus, "Borderless single")
			wrapBox := tt.MustAccessByRole(ui.RoleStatus, "Borderless wrap")
			if wrapBox.Bounds.H <= singleBox.Bounds.H*1.5 {
				t.Fatalf("Borderless+Wrap did not wrap: singleH=%.1f wrapH=%.1f", singleBox.Bounds.H, wrapBox.Bounds.H)
			}

			// Flush removes rounded outer corners/top border and keeps semantic fill,
			// bottom 1px Border.Subtle hairline, and interactive Actions.
			flushBox := tt.MustAccessByRole(ui.RoleStatus, "Flush banner")
			img := tt.Image()
			wantBg := theme.Composite(tok.Status.Info.Surface, tok.Surface.Canvas)
			wantBgRGBA := color.RGBA{R: wantBg.R, G: wantBg.G, B: wantBg.B, A: 255}
			wantBottom := theme.Composite(tok.Border.Subtle, wantBg)
			wantBottomRGBA := color.RGBA{R: wantBottom.R, G: wantBottom.G, B: wantBottom.B, A: 255}
			within1 := func(a, b color.RGBA) bool {
				return a.A == b.A &&
					int(max(a.R, b.R))-int(min(a.R, b.R)) <= 1 &&
					int(max(a.G, b.G))-int(min(a.G, b.G)) <= 1 &&
					int(max(a.B, b.B))-int(min(a.B, b.B)) <= 1
			}
			topLeft := img.RGBAAt(int(flushBox.Bounds.X), int(flushBox.Bounds.Y))
			if !within1(topLeft, wantBgRGBA) {
				t.Fatalf("flush top-left corner = %v, want semantic bg %v (zero radius, no top/left border)", topLeft, wantBgRGBA)
			}
			bottomMid := img.RGBAAt(int(flushBox.Bounds.X+flushBox.Bounds.W/2), int(flushBox.Bounds.Y+flushBox.Bounds.H)-1)
			if !within1(bottomMid, wantBottomRGBA) {
				t.Fatalf("flush bottom edge = %v, want Border.Subtle %v", bottomMid, wantBottomRGBA)
			}
			tt.MustClick("Retry")
			if actions != 1 {
				t.Fatalf("flush banner action count = %d, want 1", actions)
			}
		})
	}
}

func TestBannerReactiveToneAndLiveThemeSwitch(t *testing.T) {
	tone := ui.NewSignal(surface.BannerInfo)
	msg := ui.NewSignal("Initial status")
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill, s.Fill), s.Padding(12)).Children(func() {
			surface.Banner(surface.BannerOptions{
				Tone:    tone.Get,
				Message: msg.Get,
			}).Label("Live banner")
		})
	}, testkit.WithSize(420, 140), testkit.WithMode(theme.AppearanceLight))

	if _, ok := tt.AccessByRole(ui.RoleStatus, "Live banner"); !ok {
		t.Fatal("expected RoleStatus for info banner")
	}
	tone.Set(surface.BannerDanger)
	msg.Set("Escalated alert")
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleAlert, "Live banner"); !ok {
		t.Fatal("expected RoleAlert after switching tone to BannerDanger")
	}
	if !tt.HasText("Escalated alert") {
		t.Fatal("reactive message did not update")
	}

	lightPx := tt.Image().RGBAAt(24, 24)
	tt.SetMode(theme.AppearanceDark)
	darkPx := tt.Image().RGBAAt(24, 24)
	tt.SetMode(theme.AppearanceBlack)
	blackPx := tt.Image().RGBAAt(24, 24)
	if lightPx == darkPx {
		t.Fatalf("live Light->Dark switch did not repaint banner: both %v", lightPx)
	}
	if blackPx == lightPx {
		t.Fatalf("live Dark->Black switch did not repaint banner: both %v", blackPx)
	}
}

func TestBannerGlyphReads(t *testing.T) {
	rev := ui.NewSignal(false)
	reads := 0
	h := testkit.New(t, func() {
		surface.Banner(surface.BannerOptions{Icon: func() *ui.SVG {
			reads++
			if rev.Get() {
				return icons.Info()
			}
			return nil
		}})
	})
	h.SettleFrames(2)
	reads = 0
	rev.Set(true)
	h.Frame()
	t.Logf("glyph reads per update: %d", reads)
	if reads != 1 {
		t.Fatal("repeated glyph lookup")
	}
}
