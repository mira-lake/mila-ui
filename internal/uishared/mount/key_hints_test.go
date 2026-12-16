package mount

import (
	"fmt"
	"image/color"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/internaltest"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestMountKeyHintsRendersStaticAndReactiveHints(t *testing.T) {
	ui.TakeTurn(t)
	caption := ui.NewSignal("Navigate")
	tt := ui.NewTester(func() {
		theme.Adopt(ui.NewSignal(theme.AppearanceLight))
		MountKeyHints(ui.Current(), []KeyHint{
			{Keys: []string{"↑", "↓"}, CaptionText: caption.Get},
			{Keys: []string{"↵"}, Caption: "Select"},
		})
	}, 360, 60)
	defer tt.Close()

	tt.Frame()
	if !tt.HasText("↑") || !tt.HasText("↓") || !tt.HasText("Navigate") || !tt.HasText("Select") {
		t.Fatalf("unexpected hint texts: %q", tt.Texts())
	}
	if _, ok := tt.AccessByRole(ui.RoleGroup, "↑ ↓ Navigate"); !ok {
		t.Fatalf("expected accessible group label for reactive hint")
	}
	if _, ok := tt.AccessByRole(ui.RoleGroup, "↵ Select"); !ok {
		t.Fatalf("expected accessible group label for static hint")
	}

	caption.Set("Browse")
	tt.Frame()
	if !tt.HasText("Browse") {
		t.Fatalf("reactive caption did not update: %q", tt.Texts())
	}
	if _, ok := tt.AccessByRole(ui.RoleGroup, "↑ ↓ Browse"); !ok {
		t.Fatalf("expected updated accessible group label")
	}
}

func TestMountKeyHintsKeycapPixelsAcrossModes(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, hc := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/hc=%t", mode, hc), func(t *testing.T) {
				ui.TakeTurn(t)
				opts := ui.NewSignal(theme.AppearanceOptions{Mode: mode, HighContrast: hc})
				var tok *theme.Tokens
				tt := ui.NewTester(func() {
					toks := theme.AdoptOptions(opts)
					tok = toks.Peek()
					ui.Box().Style(
						s.Width(s.Fill),
						s.Height(s.Fill),
						s.Padding(12),
						s.Background(func() s.Color { return toks.Get().Surface.Canvas }),
					).Children(func() {
						MountKeyHints(ui.Current(), []KeyHint{
							{Keys: []string{"Esc"}, Caption: "Close"},
						})
					})
				}, 240, 60)
				t.Cleanup(func() {
					internaltest.AssertClean(t, tt)
					tt.Close()
				})

				capRect, ok := tt.Find("Esc")
				if !ok {
					t.Fatal("missing keycap Esc")
				}
				img := tt.Image()
				wantBorder := theme.Composite(tok.Border.Base, tok.Surface.Canvas)
				wantBorderRGBA := color.RGBA{R: wantBorder.R, G: wantBorder.G, B: wantBorder.B, A: 255}
				if got := img.RGBAAt(int(capRect.X+capRect.W/2), int(capRect.Y)); got != wantBorderRGBA {
					t.Errorf("keycap top border = %v, want %v", got, wantBorderRGBA)
				}
				wantBg := theme.Composite(tok.Surface.Subtle, tok.Surface.Canvas)
				wantBgRGBA := color.RGBA{R: wantBg.R, G: wantBg.G, B: wantBg.B, A: 255}
				if got := img.RGBAAt(int(capRect.X+2), int(capRect.Y+capRect.H/2)); got != wantBgRGBA {
					t.Errorf("keycap interior = %v, want %v", got, wantBgRGBA)
				}
			})
		}
	}
}
