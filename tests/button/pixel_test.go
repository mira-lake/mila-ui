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
	for name, motion := range map[string]button.PixelMotion{"ripple": button.PixelRipple, "thread": button.PixelThread, "diamond": button.PixelDiamond, "stars": button.PixelStars} {
		for _, dark := range []bool{false, true} {
			t.Run(name+"/"+map[bool]string{false: "light", true: "dark"}[dark], func(t *testing.T) {
				busy, calls := false, 0
				builds := 0
				tt := ui.NewTester(func(c *ui.Context) {
					builds++
					c.SetTheme(theme.Theme(dark))
					ui.Column(c).Fill().Padding(14).Children(func() {
						c.Key("pixel")
						button.PixelButton(c, "Compact context", button.PixelButtonOptions{
							Motion: motion,
							Style:  button.Style{Size: button.Small, Busy: busy},
							Icon:   icons.Minimize2(),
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

}

func TestPixelButtonReducedMotionKeepsBusyStatic(t *testing.T) {
	builds := 0
	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		c.SetTheme(theme.Theme(true))
		ui.Column(c).Fill().Padding(14).Children(func() {
			c.Key("pixel")
			button.PixelButton(c, "Compact context", button.PixelButtonOptions{
				Style: button.Style{Size: button.Medium, Busy: true, ReduceMotion: true},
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
				Style: button.Style{Size: button.Small, Disabled: true},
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

func TestPixelButtonDisablingStopsActiveField(t *testing.T) {
	for _, inherited := range []bool{false, true} {
		name := "style"
		if inherited {
			name = "ancestor"
		}
		t.Run(name, func(t *testing.T) {
			disabled := false
			calls := 0
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).Fill().Padding(14).Disabled(inherited && disabled).Children(func() {
					button.PixelButton(c, "Work", button.PixelButtonOptions{
						Style: button.Style{Busy: true, Disabled: !inherited && disabled},
					}).MinWidth(156).OnClick(func() { calls++ })
				})
			}, 200, 100)
			tt.Advance(time.Second) // disable during a running fold
			disabled = true
			tt.Frame()
			info, ok := tt.AccessByRole(ui.RoleButton, "Work")
			if !ok || !info.Disabled || !info.Busy {
				t.Fatalf("disabled busy button = %+v found=%v", info, ok)
			}
			tt.ClickAt(info.Bounds.X+info.Bounds.W/2, info.Bounds.Y+info.Bounds.H/2)
			tt.Key(0, ui.KeyTab)
			tt.Key(0, ui.KeyEnter)
			if calls != 0 || tt.Focused("Work") {
				t.Fatalf("disabled action accepted input: calls=%d focused=%v", calls, tt.Focused("Work"))
			}
			frame := bytes.Clone(tt.Image().Pix)
			tt.Advance(500 * time.Millisecond)
			if !bytes.Equal(frame, tt.Image().Pix) || tt.FramePending() {
				t.Fatal("disabling a busy button left the field in motion")
			}
			disabled = false
			tt.Frame()
			frame = bytes.Clone(tt.Image().Pix)
			tt.Advance(500 * time.Millisecond)
			if bytes.Equal(frame, tt.Image().Pix) {
				t.Fatal("re-enabled busy field did not resume")
			}
		})
	}
}

func TestPixelButtonFocusActivationAndUnmount(t *testing.T) {
	mounted, busy := true, false
	calls, builds := 0, 0
	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		ui.Column(c).Fill().Padding(14).Children(func() {
			if mounted {
				c.Key("pixel")
				button.PixelButton(c, "Work", button.PixelButtonOptions{
					Style: button.Style{Busy: busy},
				}).MinWidth(156).OnClick(func() { calls++ })
			}
		})
	}, 200, 100)
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Work") {
		t.Fatal("Tab did not focus the pixel action")
	}
	for i, key := range []ui.Key{ui.KeyEnter, ui.KeySpace} {
		tt.Advance(3 * time.Second)
		tt.Key(0, key)
		frame := bytes.Clone(tt.Image().Pix)
		tt.Advance(150 * time.Millisecond)
		if calls != i+1 || !tt.Focused("Work") || bytes.Equal(frame, tt.Image().Pix) {
			t.Fatalf("key %v: calls=%d focused=%v, want one activation with a visible ripple", key, calls, tt.Focused("Work"))
		}
	}
	busy = true
	tt.Frame()
	tt.Advance(time.Second)
	mounted = false
	tt.Frame()
	before := builds
	frame := bytes.Clone(tt.Image().Pix)
	tt.Advance(6 * time.Second)
	if _, ok := tt.AccessByRole(ui.RoleButton, "Work"); ok || builds != before || tt.FramePending() || !bytes.Equal(frame, tt.Image().Pix) {
		t.Fatal("unmounted busy action retained input, build or paint work")
	}
	mounted = true
	tt.Frame()
	frame = bytes.Clone(tt.Image().Pix)
	tt.Advance(500 * time.Millisecond)
	if info, ok := tt.AccessByRole(ui.RoleButton, "Work"); !ok || !info.Busy || !info.Disabled || bytes.Equal(frame, tt.Image().Pix) {
		t.Fatalf("remounted busy action did not resume: %+v found=%v", info, ok)
	}
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	frame = bytes.Clone(tt.Image().Pix)
	tt.Advance(6 * time.Second)
	if !bytes.Equal(frame, tt.Image().Pix) || tt.FramePending() {
		t.Fatal("turning on system reduced motion left a pending field animation")
	}
}

func BenchmarkPixelButtonBusyPaint(b *testing.B) {
	for _, tc := range []struct {
		name  string
		width float32
	}{{"typical", 156}, {"clipped-wide", 32768}} {
		b.Run(tc.name, func(b *testing.B) {
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).Fill().Clip().Children(func() {
					button.PixelButton(c, "Work", button.PixelButtonOptions{
						Style: button.Style{Busy: true},
					}).Width(tc.width)
				})
			}, 240, 100)
			b.ReportAllocs()
			b.ResetTimer()
			for b.Loop() {
				tt.Advance(time.Second / 30)
			}
		})
	}
}

func TestPixelButtonSecondaryPressDoesNotSendRipple(t *testing.T) {
	calls := 0
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		ui.Column(c).Fill().Padding(14).Children(func() {
			button.PixelButton(c, "Work", button.PixelButtonOptions{}).Width(156).
				OnClick(func() { calls++ })
		})
	}, 200, 100)
	buttonInfo, ok := tt.AccessByRole(ui.RoleButton, "Work")
	if !ok {
		t.Fatal("pixel button is missing")
	}
	r := buttonInfo.Bounds
	x, y := r.X+12, r.Y+r.H/2
	tt.Move(x, y)
	tt.Advance(3 * time.Second) // let the initial entry ripple fade
	// The far side cannot be lit by the continuing local hover response.
	farEdge := func() []byte {
		img := tt.Image()
		from := img.PixOffset(int(r.X)+72, int(r.Y)+6)
		to := img.PixOffset(int(r.X+r.W)-8, int(r.Y)+6)
		return img.Pix[from:to]
	}
	still := bytes.Clone(farEdge())
	tt.PressButton(1, x, y)
	for range 6 {
		tt.Advance(60 * time.Millisecond)
		if !bytes.Equal(still, farEdge()) {
			t.Fatal("secondary press sent a ripple across the face")
		}
	}
	tt.ReleaseButton(1, x, y)
	if calls != 0 || tt.Focused("Work") {
		t.Fatalf("secondary press activated or focused the action: calls=%d focused=%v", calls, tt.Focused("Work"))
	}
}

func TestPixelFieldsRestAtZeroWidth(t *testing.T) {
	width := float32(100)
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Padding(12).AlignItems(ui.Start).Children(func() {
			target := ui.Box(c.Key("summary")).Size(width, 28)
			button.SummaryField(c, target, true)
			target = ui.Box(c.Key("retry")).Size(width, 28)
			button.RetryFieldWithMotion(c, target, false)
		})
	}, 200, 120)
	if !tt.FramePending() {
		t.Fatal("visible pixel fields did not animate")
	}
	width = 0
	tt.Frame()
	tt.Advance(150 * time.Millisecond)
	if tt.FramePending() {
		t.Fatal("zero-width pixel fields scheduled a frame")
	}
	width = 100
	tt.Frame()
	if !tt.FramePending() {
		t.Fatal("restored pixel fields did not animate")
	}
}
