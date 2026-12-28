package pixelbutton_test

import (
	"bytes"
	"fmt"
	"image"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/pixelbutton"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// pixelTextureRange samples a strip of face above the content. The field is
// paint-only, so this also proves the texture exists without extra layout children.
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
	for name, motion := range map[string]pixelbutton.Motion{
		"ripple":  pixelbutton.Ripple,
		"thread":  pixelbutton.Thread,
		"diamond": pixelbutton.Diamond,
		"stars":   pixelbutton.Stars,
	} {
		for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark} {
			t.Run(fmt.Sprintf("%s/%v", name, mode), func(t *testing.T) {
				busy := ui.NewSignal(false)
				calls := 0
				tt := testkit.New(t, func() {
					ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(14)).Children(func() {
						pixelbutton.Button("Compact context", pixelbutton.Options{
							Motion: motion,
							Style:  button.Style{Size: button.Small, Busy: busy.Get},
							Icon:   icons.Minimize2,
						}).Style(s.MinWidth(112)).OnClick(func() { calls++ })
					})
				}, testkit.WithSize(200, 100), testkit.WithMode(mode))

				info := tt.MustAccessByRole(ui.RoleButton, "Compact context")
				if info.Busy || info.Disabled {
					t.Fatalf("idle button = %+v", info)
				}
				bounds := info.Bounds
				if spread := pixelTextureRange(tt.Image(), bounds); spread < 3 || spread > 26 {
					t.Fatalf("rest texture spread = %d, want a quiet 3..26", spread)
				}
				tt.MustClick("Compact context")
				if calls != 1 {
					t.Fatalf("click calls = %d", calls)
				}

				r := bounds
				tt.MoveTo(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
				tt.Advance(50 * time.Millisecond)
				hovered := bytes.Clone(tt.Image().Pix)
				tt.AssertBudget("pixel hover paint-only", testkit.Budget{Made: testkit.Zero, Measured: testkit.Zero}, func() {
					tt.Advance(250 * time.Millisecond)
				})
				if bytes.Equal(hovered, tt.Image().Pix) {
					t.Fatal("hover did not paint the field")
				}

				pt := ui.Point{X: r.X + r.W*.3, Y: r.Y + r.H/2}
				tt.Press(pt, 0)
				tt.Advance(50 * time.Millisecond)
				pressed := bytes.Clone(tt.Image().Pix)
				tt.Advance(120 * time.Millisecond)
				if bytes.Equal(pressed, tt.Image().Pix) {
					t.Fatal("press did not paint a ripple")
				}
				tt.Release(pt)
				tt.Advance(700 * time.Millisecond) // settle the shared press spring
				if calls != 2 {
					t.Fatalf("press release calls = %d", calls)
				}

				busy.Set(true)
				tt.Frame()
				tt.Advance(50 * time.Millisecond)
				info = tt.MustAccessByRole(ui.RoleButton, "Compact context")
				if !info.Busy || !info.Disabled || info.Bounds != bounds {
					t.Fatalf("busy button = %+v", info)
				}
				busyFrame := bytes.Clone(tt.Image().Pix)
				tt.AssertBudget("pixel busy paint-only", testkit.Budget{Made: testkit.Zero, Measured: testkit.Zero}, func() {
					for range 3 {
						tt.Advance(100 * time.Millisecond)
					}
				})
				if bytes.Equal(busyFrame, tt.Image().Pix) {
					t.Fatal("busy did not paint a fold")
				}
				tt.ClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
				if calls != 2 {
					t.Fatalf("busy accepted activation: calls=%d", calls)
				}

				// A long busy window stays paint-only, and passes keep returning
				// after the field has slept between them.
				var woke bool
				tt.AssertBudget("pixel long busy paint-only", testkit.Budget{Made: testkit.Zero, Measured: testkit.Zero}, func() {
					for i := range 80 {
						frame := bytes.Clone(tt.Image().Pix)
						tt.Advance(100 * time.Millisecond)
						if i >= 45 && !bytes.Equal(frame, tt.Image().Pix) {
							woke = true
						}
					}
				})
				if !woke {
					t.Fatal("folds stopped returning after sleeping between passes")
				}
			})
		}
	}
}

func TestPixelButtonReducedMotionKeepsBusyStatic(t *testing.T) {
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(14)).Children(func() {
			pixelbutton.Button("Compact context", pixelbutton.Options{
				Style: button.Style{Size: button.Medium, Busy: prop.True},
				Icon:  icons.Minimize2,
			}).OnClick(func() {})
		})
	}, testkit.WithSize(240, 120), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
	info := tt.MustAccessByRole(ui.RoleButton, "Compact context")
	if !info.Busy || !info.Disabled {
		t.Fatalf("reduced busy button = %+v", info)
	}
	if spread := pixelTextureRange(tt.Image(), info.Bounds); spread < 3 || spread > 26 {
		t.Fatalf("reduced texture spread = %d, want a quiet 3..26", spread)
	}
	frame := bytes.Clone(tt.Image().Pix)
	tt.AssertBudget("pixel reduced static", testkit.Budget{Made: testkit.Zero, Measured: testkit.Zero}, func() {
		for range 5 {
			tt.Advance(150 * time.Millisecond)
		}
	})
	if !bytes.Equal(frame, tt.Image().Pix) || testkit.MotionPending(tt) {
		t.Fatal("reduced motion painted field movement or kept frames pending")
	}
}

func TestPixelButtonDisabledStaysStill(t *testing.T) {
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(14)).Children(func() {
			pixelbutton.Button("Compact context", pixelbutton.Options{
				Style: button.Style{Size: button.Small},
				Icon:  icons.Minimize2,
			}).Disabled(true).OnClick(func() {})
		})
	}, testkit.WithSize(200, 100), testkit.WithMode(theme.AppearanceLight))
	info := tt.MustAccessByRole(ui.RoleButton, "Compact context")
	if !info.Disabled || info.Busy {
		t.Fatalf("disabled button = %+v", info)
	}
	frame := bytes.Clone(tt.Image().Pix)
	tt.MoveTo(ui.Point{X: info.Bounds.X + info.Bounds.W/2, Y: info.Bounds.Y + info.Bounds.H/2})
	for range 3 {
		tt.Advance(100 * time.Millisecond)
	}
	if !bytes.Equal(frame, tt.Image().Pix) || testkit.MotionPending(tt) {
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
			disabled := ui.NewSignal(false)
			calls := 0
			tt := testkit.New(t, func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(14)).Disabled(func() bool { return inherited && disabled.Get() }).Children(func() {
					pixelbutton.Button("Work", pixelbutton.Options{
						Style: button.Style{
							Busy: prop.True,
						},
					}).Disabled(func() bool { return !inherited && disabled.Get() }).Style(s.MinWidth(156)).OnClick(func() { calls++ })
				})
			}, testkit.WithSize(200, 100))
			tt.Advance(time.Second) // disable during a running fold
			disabled.Set(true)
			tt.Frame()
			info := tt.MustAccessByRole(ui.RoleButton, "Work")
			if !info.Disabled || !info.Busy {
				t.Fatalf("disabled busy button = %+v", info)
			}
			tt.ClickAt(ui.Point{X: info.Bounds.X + info.Bounds.W/2, Y: info.Bounds.Y + info.Bounds.H/2})
			tt.Key(0, ui.KeyTab)
			tt.Key(0, ui.KeyEnter)
			if calls != 0 || tt.Focused("Work") {
				t.Fatalf("disabled action accepted input: calls=%d focused=%v", calls, tt.Focused("Work"))
			}
			frame := bytes.Clone(tt.Image().Pix)
			tt.Advance(500 * time.Millisecond)
			if !bytes.Equal(frame, tt.Image().Pix) || testkit.MotionPending(tt) {
				t.Fatalf("disabling a busy button left the field in motion: frame=%t anim=%t timers=%d", tt.FrameRequested(), tt.Animating(), tt.Timers())
			}
			disabled.Set(false)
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
	mounted := ui.NewSignal(true)
	busy := ui.NewSignal(false)
	calls := 0
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(14)).Children(func() {
			ui.Show(mounted, func() {
				pixelbutton.Button("Work", pixelbutton.Options{
					Style: button.Style{Busy: busy.Get},
				}).Style(s.MinWidth(156)).OnClick(func() { calls++ })
			})
		})
	}, testkit.WithSize(200, 100))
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
	busy.Set(true)
	tt.Frame()
	tt.Advance(time.Second)
	mounted.Set(false)
	tt.Frame()
	frame := bytes.Clone(tt.Image().Pix)
	tt.AssertBudget("unmounted pixel idle", testkit.Budget{Made: testkit.Zero, Measured: testkit.Zero}, func() {
		tt.Advance(6 * time.Second)
	})
	if _, ok := tt.AccessByRole(ui.RoleButton, "Work"); ok || testkit.MotionPending(tt) || !bytes.Equal(frame, tt.Image().Pix) {
		t.Fatal("unmounted busy action retained input, build or paint work")
	}
	mounted.Set(true)
	tt.Frame()
	frame = bytes.Clone(tt.Image().Pix)
	tt.Advance(500 * time.Millisecond)
	if info, ok := tt.AccessByRole(ui.RoleButton, "Work"); !ok || !info.Busy || !info.Disabled || bytes.Equal(frame, tt.Image().Pix) {
		t.Fatalf("remounted busy action did not resume: %+v found=%v", info, ok)
	}
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	tt.Frame()
	frame = bytes.Clone(tt.Image().Pix)
	tt.Advance(6 * time.Second)
	if !bytes.Equal(frame, tt.Image().Pix) || testkit.MotionPending(tt) {
		t.Fatal("turning on system reduced motion left a pending field animation")
	}
}

func BenchmarkPixelButtonBusyPaint(b *testing.B) {
	for _, tc := range []struct {
		name  string
		width float32
	}{{"typical", 156}, {"clipped-wide", 32768}} {
		b.Run(tc.name, func(b *testing.B) {
			tt := testkit.New(b, func() {
				ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Overflow(s.Clip)).Children(func() {
					pixelbutton.Button("Work", pixelbutton.Options{
						Style: button.Style{Busy: prop.True},
					}).Style(s.Width(tc.width))
				})
			}, testkit.WithSize(240, 100))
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
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(14)).Children(func() {
			pixelbutton.Button("Work", pixelbutton.Options{}).Style(s.Width(156)).
				OnClick(func() { calls++ })
		})
	}, testkit.WithSize(200, 100), testkit.WithMode(theme.AppearanceDark))
	buttonInfo := tt.MustAccessByRole(ui.RoleButton, "Work")
	r := buttonInfo.Bounds
	pt := ui.Point{X: r.X + 12, Y: r.Y + r.H/2}
	tt.MoveTo(pt)
	tt.Advance(3 * time.Second) // let the initial entry ripple fade
	// The far side cannot be lit by the continuing local hover response.
	farEdge := func() []byte {
		img := tt.Image()
		from := img.PixOffset(int(r.X)+72, int(r.Y)+6)
		to := img.PixOffset(int(r.X+r.W)-8, int(r.Y)+6)
		return img.Pix[from:to]
	}
	still := bytes.Clone(farEdge())
	tt.PressButton(pt, 1, 1)
	for range 6 {
		tt.Advance(60 * time.Millisecond)
		if !bytes.Equal(still, farEdge()) {
			t.Fatal("secondary press sent a ripple across the face")
		}
	}
	tt.ReleaseButton(pt, 1)
	if calls != 0 || tt.Focused("Work") {
		t.Fatalf("secondary press activated or focused the action: calls=%d focused=%v", calls, tt.Focused("Work"))
	}
}

func TestPixelFieldsRestAtZeroWidth(t *testing.T) {
	width := ui.NewSignal[float32](100)
	tt := testkit.New(t, func() {
		ui.Column().Style(s.Padding(12), s.Align(s.Start)).Children(func() {
			target := ui.Box().Style(s.Height(28), s.Dynamic(func() s.Attr { return s.Width(width.Get()) }))
			pixelbutton.SummaryField(target, true)
			target = ui.Box().Style(s.Height(28), s.Dynamic(func() s.Attr { return s.Width(width.Get()) }))
			pixelbutton.RetryField(target)
		})
	}, testkit.WithSize(200, 120))
	if !testkit.MotionPending(tt) {
		t.Fatal("visible pixel fields did not animate")
	}
	width.Set(0)
	tt.Frame()
	tt.Advance(150 * time.Millisecond)
	if testkit.MotionPending(tt) {
		t.Fatalf("zero-width pixel fields scheduled a frame: frame=%t anim=%t timers=%d", tt.FrameRequested(), tt.Animating(), tt.Timers())
	}
	width.Set(100)
	tt.Frame()
	if !testkit.MotionPending(tt) {
		t.Fatal("restored pixel fields did not animate")
	}
}

func TestAsyncSummaryField(t *testing.T) {
	for _, reduced := range []bool{false, true} {
		t.Run(fmt.Sprintf("reduced=%t", reduced), func(t *testing.T) {
			var src *ui.AsyncSource[bool]
			h := testkit.New(t, func() {
				input, supply := ui.NewAsyncSource[bool]()
				src = supply
				pixelbutton.SummaryField(ui.Box().Style(s.Width(140), s.Height(32)), input)
			}, testkit.WithSize(180, 60), testkit.WithReduceMotion(reduced))
			h.Frame()
			idle := bytes.Clone(h.Image().Pix)
			painted := h.Stats().Painted
			src.Resolve(true)
			h.Frame()
			h.Advance(150 * time.Millisecond)
			if reduced {
				if h.Stats().Painted == painted || h.MotionPending() || !bytes.Equal(idle, h.Image().Pix) {
					t.Fatal("reduced field should repaint its still texture without scheduling motion")
				}
			} else if bytes.Equal(idle, h.Image().Pix) {
				t.Fatal("standalone field did not paint running state")
			}
		})
	}
}
