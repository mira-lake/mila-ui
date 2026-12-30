package themerecipe_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/themerecipe"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestChipFace(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, hc := range []bool{false, true} {
			tok := theme.Resolve(mode, hc)
			got := s.Resolve(themerecipe.Chip(tok))
			if got.Background() != tok.Surface.Raised || got.BorderColor() != tok.Border.Subtle || got.BorderWidth() != 1 || got.Radius() != tok.Radius.Small {
				t.Errorf("%s high contrast=%t: unexpected chip face %v, edge %v", mode, hc, got.Background(), got.BorderColor())
			}
			if theme.ContrastRatio(tok.Text.Primary, got.Background()) < theme.ContrastNormalText || theme.ContrastRatio(tok.Text.Muted, got.Background()) < theme.ContrastNonText {
				t.Errorf("%s high contrast=%t: insufficient label or remove icon contrast", mode, hc)
			}
		}
	}
}

// Style resolution does not expose shadows. Compare the pixels below a
// chip and a reference on the same light backdrop, even in black mode.
func TestChipElevation(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		t.Run(string(mode), func(t *testing.T) {
			ui.TakeTurn(t)
			tok := theme.Resolve(mode, false)
			tt := ui.NewTester(func() {
				ui.Row().Style(s.Size(s.Fill, s.Fill), s.Background(theme.Resolve(theme.AppearanceLight, false).Surface.Canvas), s.Padding(8), s.Gap(16)).Children(func() {
					ui.Box().Style(s.Size(32, 24), themerecipe.Chip(tok))
					ref := ui.Box().Style(s.Size(32, 24), s.Background(tok.Surface.Raised), s.Radius(tok.Radius.Small))
					if mode != theme.AppearanceBlack {
						ref.Style(tok.Shadow.Subtle.Attr())
					}
				})
			}, 96, 40)
			defer tt.Close()
			tt.Frame()
			img := tt.Image()
			for y := 32; y < 40; y++ {
				if got, want := img.RGBAAt(24, y), img.RGBAAt(72, y); got != want {
					t.Fatalf("shadow at y=%d: %v, want %v", y, got, want)
				}
			}
		})
	}
}

func TestChipWithoutTokens(t *testing.T) {
	if got := s.Resolve(themerecipe.Chip(nil)); got.BorderWidth() != 0 {
		t.Error("missing tokens unexpectedly produced a border")
	}
}
