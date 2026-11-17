package button_test

import (
	"bytes"
	"image"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// pixelTextureRange samples a strip of face above the content. The field is
// paint-only, so this also proves the texture exists without a layout child.
func pixelTextureRange(img *image.RGBA, r ui.Rect) int {
	low, high := 255, 0
	for y := int(r.Y) + 3; y < int(r.Y)+7; y++ {
		for x := int(r.X) + 8; x < int(r.X+r.W)-8; x++ {
			p := img.RGBAAt(x, y)
			lum := (int(p.R)*299 + int(p.G)*587 + int(p.B)*114) / 1000
			low = min(low, lum)
			high = max(high, lum)
		}
	}
	return high - low
}

func TestPixelButtonPaintsMotionWithoutRebuildingContent(t *testing.T) {
	for _, dark := range []bool{false, true} {
		t.Run(map[bool]string{false: "light", true: "dark"}[dark], func(t *testing.T) {
			busy, calls := false, 0
			builds := 0
			tt := ui.NewTester(func(c *ui.Context) {
				builds++
				c.SetTheme(theme.Theme(dark))
				ui.Column(c).Fill().Padding(14).Children(func() {
					c.Key("pixel")
					button.PixelButton(c, "Compact context", button.PixelButtonOptions{
						Style: button.ButtonStyle{Size: button.Small, Busy: busy},
						Icon:  icons.Minimize2(),
					}).MinWidth(112).OnClick(func() { calls++ })
				})
			}, 200, 100)

			info, ok := tt.AccessByRole(ui.RoleButton, "Compact context")
			if !ok || info.Busy || info.Disabled {
				t.Fatalf("idle button = %+v found=%v", info, ok)
			}
			bounds := info.Bounds
			if spread := pixelTextureRange(tt.Image(), bounds); spread < 3 || spread > 26 {
				t.Fatalf("rest texture spread = %d, want a quiet 3..26", spread)
			}
			if err := tt.Click("Compact context"); err != nil || calls != 1 {
				t.Fatalf("click: err=%v calls=%d", err, calls)
			}

			r := bounds
			tt.Move(r.X+r.W/2, r.Y+r.H/2)
			tt.Advance(50 * time.Millisecond)
			hoverBuilds := builds
			hovered := bytes.Clone(tt.Image().Pix)
			tt.Advance(250 * time.Millisecond)
			if builds != hoverBuilds {
				t.Fatal("hover rebuilt the view; the field must paint only")
			}
			if bytes.Equal(hovered, tt.Image().Pix) {
				t.Fatal("hover did not paint the field")
			}

			tt.Press(r.X+r.W*.3, r.Y+r.H/2)
			tt.Advance(50 * time.Millisecond)
			pressed := bytes.Clone(tt.Image().Pix)
			tt.Advance(120 * time.Millisecond)
			if bytes.Equal(pressed, tt.Image().Pix) {
				t.Fatal("press did not paint a ripple")
			}
			tt.Release(r.X+r.W*.3, r.Y+r.H/2)
			tt.Advance(700 * time.Millisecond) // settle the shared press spring
			if calls != 2 {
				t.Fatalf("press release calls = %d", calls)
			}

			busy = true
			tt.Frame()
			tt.Advance(50 * time.Millisecond)
			info, ok = tt.AccessByRole(ui.RoleButton, "Compact context")
			if !ok || !info.Busy || !info.Disabled || info.Bounds != bounds {
				t.Fatalf("busy button = %+v found=%v", info, ok)
			}
			busyBuilds := builds
			busyFrame := bytes.Clone(tt.Image().Pix)
			for range 3 {
				tt.Advance(100 * time.Millisecond)
			}
			if builds != busyBuilds {
				t.Fatal("busy rebuilt the view; the field must paint only")
			}
			if bytes.Equal(busyFrame, tt.Image().Pix) {
				t.Fatal("busy did not paint a fold")
			}
			tt.ClickAt(r.X+r.W/2, r.Y+r.H/2)
			if calls != 2 {
				t.Fatalf("busy accepted activation: calls=%d", calls)
			}

			// A long busy window stays paint-only, and passes keep returning
			// after the field has slept between them: no still gap reaches
			// the longest random pause.
			longBuilds := builds
			var woke bool
			for i := range 80 {
				frame := bytes.Clone(tt.Image().Pix)
				tt.Advance(100 * time.Millisecond)
				if i >= 45 && !bytes.Equal(frame, tt.Image().Pix) {
					woke = true
				}
			}
			if builds != longBuilds {
				t.Fatal("long busy window rebuilt the view")
			}
			if !woke {
				t.Fatal("folds stopped returning after sleeping between passes")
			}
		})
	}
}

func TestPixelButtonReducedMotionKeepsBusyStatic(t *testing.T) {
	builds := 0
	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		c.SetTheme(theme.Theme(true))
		ui.Column(c).Fill().Padding(14).Children(func() {
			c.Key("pixel")
			button.PixelButton(c, "Compact context", button.PixelButtonOptions{
				Style: button.ButtonStyle{Size: button.Medium, Busy: true, ReduceMotion: true},
				Icon:  icons.Minimize2(),
			}).OnClick(func() {})
		})
	}, 240, 120)
	info, ok := tt.AccessByRole(ui.RoleButton, "Compact context")
	if !ok || !info.Busy || !info.Disabled {
		t.Fatalf("reduced busy button = %+v found=%v", info, ok)
	}
	if spread := pixelTextureRange(tt.Image(), info.Bounds); spread < 3 || spread > 26 {
		t.Fatalf("reduced texture spread = %d, want a quiet 3..26", spread)
	}
	settled := builds
	frame := bytes.Clone(tt.Image().Pix)
	for range 5 {
		tt.Advance(150 * time.Millisecond)
	}
	if builds != settled {
		t.Fatal("reduced motion rebuilt the view")
	}
	if !bytes.Equal(frame, tt.Image().Pix) {
		t.Fatal("reduced motion painted field movement")
	}
}

func TestPixelButtonDisabledStaysStill(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Fill().Padding(14).Children(func() {
			c.Key("pixel")
			button.PixelButton(c, "Compact context", button.PixelButtonOptions{
				Style: button.ButtonStyle{Size: button.Small, Disabled: true},
				Icon:  icons.Minimize2(),
			}).OnClick(func() {})
		})
	}, 200, 100)
	info, ok := tt.AccessByRole(ui.RoleButton, "Compact context")
	if !ok || !info.Disabled || info.Busy {
		t.Fatalf("disabled button = %+v found=%v", info, ok)
	}
	frame := bytes.Clone(tt.Image().Pix)
	tt.Move(info.Bounds.X+info.Bounds.W/2, info.Bounds.Y+info.Bounds.H/2)
	for range 3 {
		tt.Advance(100 * time.Millisecond)
	}
	if !bytes.Equal(frame, tt.Image().Pix) {
		t.Fatal("disabled button painted pointer movement")
	}
}
