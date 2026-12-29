package speechbubble_test

import (
	"fmt"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/speechbubble"
)

func TestCompleteMessagePreviewFadesIntoItsOpaqueSurface(t *testing.T) {
	for _, dark := range []bool{false, true} {
		for _, unframed := range []bool{false, true} {
			t.Run(fmt.Sprintf("dark=%v/unframed=%v", dark, unframed), func(t *testing.T) {
				palette := theme.Theme(dark)
				red := s.RGB(245, 30, 20)
				var content ui.Element

				tt := testkit.New(t, func() {
					ui.Current().SetTheme(palette)
					ui.Column().Style(s.Size(s.Fill), s.Background(palette.Background)).Children(func() {
						speechbubble.Bubble(speechbubble.Options{MaxWidth: 240, Unframed: unframed, Content: func() {
							ui.Box().Style(s.Size(200, 350), s.Background(red)).Ref(&content)
						}})
					})
				}, testkit.WithSize(320, 500))
				tt.SetLocale("en")
				tt.Advance(time.Second)
				toggle, ok := tt.Find("Read more")
				if !ok || content.Bounds().W <= 0 {
					t.Fatal("missing folded message")
				}
				x, y := int(content.Bounds().X+content.Bounds().W/2), int(toggle.Y-6)
				pixel := tt.Image().RGBAAt(x, y)
				surface := palette.Surface
				if unframed {
					// With no owned surface, preserve the native clip rather than
					// painting an invented background over the host canvas.
					surface = red
				}
				near := func(a, b uint8) bool { return int(a)-int(b) < 30 && int(b)-int(a) < 30 }
				if !near(pixel.R, surface.R) || !near(pixel.G, surface.G) || !near(pixel.B, surface.B) {
					t.Fatalf("preview edge is not faded into the message surface: got %+v, surface %+v", pixel, surface)
				}
				if err := tt.Click("Read more"); err != nil {
					t.Fatal(err)
				}
				tt.Advance(time.Second)
				pixel = tt.Image().RGBAAt(x, y)
				if pixel.R != red.R || pixel.G != red.G || pixel.B != red.B {
					t.Fatalf("expanded content retained the preview fade: %+v", pixel)
				}
			})
		}
	}
}

func TestFadeOverlayFollowsScopedTokensAndThemeSwitch(t *testing.T) {
	lightTok := theme.Resolve(theme.AppearanceLight, false)
	customTok := *lightTok
	customTok.Surface.Raised = s.RGB(20, 40, 220)
	tokSig := ui.NewSignal(lightTok)
	red := s.RGB(245, 30, 20)
	var content ui.Element

	tt := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill)).Children(func() {
			theme.WithTokens(tokSig, func() {
				speechbubble.Bubble(speechbubble.Options{MaxWidth: 240, Content: func() {
					ui.Box().Style(s.Size(200, 350), s.Background(red)).Ref(&content)
				}})
			})
		})
	}, testkit.WithSize(320, 500), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.Advance(time.Second)

	toggle, ok := tt.Find("Read more")
	if !ok || content.Bounds().W <= 0 {
		t.Fatal("missing folded message")
	}
	x, y := int(content.Bounds().X+content.Bounds().W/2), int(toggle.Y-6)

	// Switch scoped tokens' Surface.Raised while keeping the same native ui.Theme.
	tokSig.Set(&customTok)
	tt.Frame()
	tt.Frame()

	pixel := tt.Image().RGBAAt(x, y)
	want := customTok.Surface.Raised
	near := func(a, b uint8) bool { return int(a)-int(b) < 35 && int(b)-int(a) < 35 }
	if !near(pixel.R, want.R) || !near(pixel.G, want.G) || !near(pixel.B, want.B) {
		t.Fatalf("fade overlay ignored scoped Surface.Raised tokens: got %+v, want near %+v", pixel, want)
	}
}

func TestContentReleaseAfterCollapse(t *testing.T) {
	expanded := ui.NewSignal(true)
	calls := 0
	h := testkit.New(t, func() {
		speechbubble.Bubble(speechbubble.Options{PreviewLines: 2, Expanded: expanded, Content: func() {
			ui.Button("Run").OnClick(func() { calls++ })
			ui.Box().Style(s.Size(100, 150))
		}})
	}, testkit.WithSize(400, 420), testkit.WithReduceMotion(true))
	h.SettleFrames(4)
	p := h.MustAccessByRole(ui.RoleButton, "Run").Bounds.Center()
	h.Press(p, 0)
	expanded.Set(false)
	h.SettleFrames(4)
	h.Release(p)
	if calls != 0 {
		t.Fatal("collapsed content received stale click")
	}
}

func TestPreviewRetainsButtonColor(t *testing.T) {
	expanded := ui.NewSignal(true)
	var run ui.Element
	h := testkit.New(t, func() {
		speechbubble.Bubble(speechbubble.Options{PreviewLines: 3, Expanded: expanded, Content: func() {
			run = button.Button("Run", button.Options{Style: button.Style{Variant: button.Primary}}).Style(s.Size(120, 32))
			ui.Box().Style(s.Size(100, 150))
		}})
	}, testkit.WithMode(theme.AppearanceLight), testkit.WithSize(400, 420), testkit.WithReduceMotion(false))
	h.Advance(time.Second)
	x, y := int(run.Bounds().X)+10, int(run.Bounds().Y)+12
	want := h.Image().RGBAAt(x, y)
	expanded.Set(false)
	h.Advance(time.Second)
	if got := h.Image().RGBAAt(x, y); got != want {
		t.Errorf("preview button color %v, want %v", got, want)
	}
	expanded.Set(true)
	h.SettleFrames(2)
	if got := h.Image().RGBAAt(x, y); got != want {
		t.Errorf("expanding button color %v, want %v", got, want)
	}
}
