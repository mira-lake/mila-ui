package toggle_test

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/toggle"
)

func TestSwitchLockedAndRowWarning(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark} {
		t.Run(string(mode), func(t *testing.T) {
			on := ui.NewSignal(false)
			locked := ui.NewSignal(false)
			warning := ui.NewSignal(false)
			disabled := ui.NewSignal(false)
			changes := 0

			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
					toggle.SwitchRow(on, toggle.SwitchRowOptions{
						Title:       prop.Str("Sync policy"),
						Description: prop.Str("Apply workspace sync immediately."),
						Warning:     warning.Get,
						Card:        true,
						Switch: toggle.SwitchOptions{
							Locked: locked.Get,
						},
					}).Disabled(disabled).OnChange(func() { changes++ })
					ui.Button("Next")
				})
			}, testkit.WithSize(260, 160), testkit.WithMode(mode), testkit.WithReduceMotion(true))
			tok := h.Tokens().Peek()

			row := switchAccess(t, h, "Sync policy").Bounds
			titleBox := image.Rect(int(row.X)+12, int(row.Y)+15, int(row.X)+135, int(row.Y)+45)
			titlePixels := func() []byte {
				var pixels []byte
				img := h.Image()
				for y := titleBox.Min.Y; y < titleBox.Max.Y; y++ {
					i := img.PixOffset(titleBox.Min.X, y)
					pixels = append(pixels, img.Pix[i:i+titleBox.Dx()*4]...)
				}
				return pixels
			}
			idleTitle := titlePixels()

			// Track center coordinates inside Card SwitchRow.
			const trackW, trackH = 44, 24
			inset := theme.SpaceControl + theme.BorderWidthBase
			trackX := row.X + row.W - inset - trackW
			trackY := row.Y + inset + (36-trackH)/2

			// Lock the switch and raise warning border without disabling the root.
			locked.Set(true)
			warning.Set(true)
			h.Frame()

			info := switchAccess(t, h, "Sync policy")
			if !info.Disabled || info.Busy {
				t.Fatalf("locked switch access = %+v, want Disabled=true Busy=false", info)
			}
			if !bytes.Equal(titlePixels(), idleTitle) {
				t.Fatalf("locked row dimmed title pixels")
			}
			if got := h.Image().RGBAAt(int(row.X+row.W/2), int(row.Y)); got != switchPixel(tok.Status.Warning.Mark) {
				t.Fatalf("warning card edge = %v, want %v", got, tok.Status.Warning.Mark)
			}
			if got := h.Image().RGBAAt(int(trackX+32), int(trackY+trackH/2)); got != switchPixel(tok.Disabled.Surface) {
				t.Fatalf("locked track surface = %v, want %v", got, tok.Disabled.Surface)
			}
			if got := h.Image().RGBAAt(int(trackX+12), int(trackY+trackH/2)); got != switchPixel(tok.Disabled.Icon) {
				t.Fatalf("locked thumb = %v, want %v", got, tok.Disabled.Icon)
			}

			// Tab skips the locked switch; click and drag are blocked.
			h.Key(0, ui.KeyTab)
			if !h.Focused("Next") {
				t.Fatal("locked switch remained in Tab order")
			}
			switchClick(t, h, "Sync policy")
			h.Press(ui.Point{X: trackX + 8, Y: trackY + trackH/2}, 0)
			h.MoveTo(ui.Point{X: trackX + trackW - 8, Y: trackY + trackH/2})
			h.Release(ui.Point{X: trackX + trackW - 8, Y: trackY + trackH/2})
			if on.Peek() || changes != 0 {
				t.Fatalf("locked switch accepted input: on=%v changes=%d", on.Peek(), changes)
			}

			// Native Disabled still dims copy and overrides warning card border.
			disabled.Set(true)
			h.Frame()
			if bytes.Equal(titlePixels(), idleTitle) {
				t.Fatal("native disabled did not dim row copy")
			}
			disabledBg := theme.Composite(tok.Disabled.Surface, tok.Surface.Canvas)
			wantDisabledBorder := switchPixel(theme.Composite(tok.Disabled.Border, disabledBg))
			if got := h.Image().RGBAAt(int(row.X+row.W/2), int(row.Y)); got == switchPixel(tok.Status.Warning.Mark) || got != wantDisabledBorder {
				t.Fatalf("disabled warning card edge = %v, want %v", got, wantDisabledBorder)
			}

			// Clearing Disabled and Locked restores full interactivity.
			disabled.Set(false)
			locked.Set(false)
			warning.Set(false)
			h.Frame()
			switchClick(t, h, "Sync policy")
			if !on.Peek() || changes != 1 {
				t.Fatalf("unlocked switch did not toggle: on=%v changes=%d", on.Peek(), changes)
			}
		})
	}
}

func TestSwitchTrackColorsAreOpaque(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, highContrast := range []bool{false, true} {
			for _, custom := range []bool{false, true} {
				t.Run(fmt.Sprintf("%s/highContrast=%t/custom=%t", mode, highContrast, custom), func(t *testing.T) {
					a := theme.NewAppearance(theme.AppearanceOptions{Mode: mode, HighContrast: highContrast})
					tok := a.Tokens()
					on := ui.NewSignal(false)
					disabled := ui.NewSignal(false)
					opts := toggle.SwitchOptions{
						Label: prop.Str("Setting"),
					}
					wantOff, wantOn := tok.Surface.Inset, tok.Action.Primary
					wantOffThumb, wantOnThumb := tok.Border.Control, tok.Action.OnPrimary
					if mode == theme.AppearanceBlack {
						wantOff, wantOn = tok.Surface.Hover, tok.Text.Primary
						wantOffThumb, wantOnThumb = tok.Text.Muted, tok.Border.Hairline
					}
					if custom {
						offCol := s.RGBA(26, 92, 190, .35)
						onCol := s.RGBA(196, 88, 43, .6)
						opts.OffColor = func() s.Color { return offCol }
						opts.OnColor = func() s.Color { return onCol }
						wantOff, wantOn = offCol, onCol
						wantOff.A, wantOn.A = 255, 255
					}
					h := testkit.New(t, func() {
						tokens := theme.TokensOf()
						ui.Column().Style(
							s.Width(s.Fill),
							s.Height(s.Fill),
							s.Padding(12),
							s.Dynamic(func() s.Attr { return s.Background(tokens.Get().Surface.Canvas) }),
						).Children(func() {
							toggle.Switch(on, opts).Disabled(disabled)
						})
					}, testkit.WithSize(100, 64), testkit.WithAppearanceOptions(theme.AppearanceOptions{Mode: mode, HighContrast: highContrast}), testkit.WithHighContrast(highContrast), testkit.WithReduceMotion(true))
					r := switchAccess(t, h, "Setting").Bounds
					check := func(x, y float32, want s.Color) {
						t.Helper()
						if got := h.Image().RGBAAt(int(r.X+x), int(r.Y+y)); got != switchPixel(want) {
							t.Fatalf("switch pixel at (%g,%g) = %v, want %v", x, y, got, want)
						}
					}
					check(32, r.H/2, wantOff)
					if !custom {
						check(28, (r.H-24)/2, tok.Border.Control)
						check(12, r.H/2, wantOffThumb)
					}
					h.Key(0, ui.KeyTab)
					if !h.Focused("Setting") {
						t.Fatal("switch did not take native focus")
					}
					check(32, r.H/2, wantOff)
					h.Key(0, ui.KeySpace)
					if !on.Peek() {
						t.Fatal("native keyboard toggle did not check the switch")
					}
					check(12, r.H/2, wantOn)
					if !custom {
						check(32, r.H/2, wantOnThumb)
					}
					disabled.Set(true)
					h.Frame()
					check(12, r.H/2, tok.Disabled.Surface)
					check(32, r.H/2, tok.Disabled.Icon)
				})
			}
		}
	}
}

func TestOLEDSettingSwitchKeyboardRingStaysOnTrack(t *testing.T) {
	for _, rtl := range []bool{false, true} {
		for _, invalid := range []bool{false, true} {
			t.Run(fmt.Sprintf("rtl=%t/invalid=%t", rtl, invalid), func(t *testing.T) {
				on := ui.NewSignal(false)
				changes := 0
				validation := ui.NewSignal(!invalid)
				h := testkit.New(t, func() {
					ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
						toggle.SwitchRow(on, toggle.SwitchRowOptions{
							Title:       prop.Str("Notifications"),
							Description: prop.Str("Receive task updates"),
							Card:        true,
							Switch:      toggle.SwitchOptions{Invalid: validation.Get},
						}).OnChange(func() { changes++ })
						ui.Button("Next")
					})
				}, testkit.WithSize(300, 140), testkit.WithMode(theme.AppearanceBlack), testkit.WithReduceMotion(true))
				if rtl {
					h.SetDirection(ui.RightToLeft)
				}
				validation.Set(invalid)
				h.Frame()
				tok := h.Tokens().Peek()
				info := switchAccess(t, h, "Notifications")
				if info.Invalid != invalid || info.Description != "Receive task updates" {
					t.Fatalf("switch accessibility metadata = %+v", info)
				}
				r := info.Bounds
				before := h.Image()
				h.Key(0, ui.KeyTab)
				if !h.Focused("Notifications") {
					t.Fatal("row did not take keyboard focus")
				}
				after := h.Image()
				const trackW, trackH = 44, 24
				inset := theme.SpaceControl + theme.BorderWidthBase
				trackX := r.X + r.W - inset - trackW
				if rtl {
					trackX = r.X + inset
				}
				trackY := r.Y + inset + (36-trackH)/2
				outset := tok.Focus.Offset + tok.Focus.Width
				ringBounds := image.Rect(int(trackX-outset), int(trackY-outset), int(trackX+trackW+outset), int(trackY+trackH+outset))
				for p := (image.Point{}); p.Y < after.Bounds().Dy(); p.Y++ {
					for p.X = 0; p.X < after.Bounds().Dx(); p.X++ {
						if !p.In(ringBounds) && before.RGBAAt(p.X, p.Y) != after.RGBAAt(p.X, p.Y) {
							t.Fatalf("focus changed a pixel outside the switch track ring at %v", p)
						}
					}
				}
				ink := tok.Focus.Ring
				if invalid {
					ink = tok.Focus.InvalidRing
				}
				x := int(trackX + trackW/2)
				for y := ringBounds.Min.Y; y < ringBounds.Min.Y+int(tok.Focus.Width); y++ {
					if got := after.RGBAAt(x, y); got != switchPixel(ink) {
						t.Errorf("track ring at (%d,%d) = %v, want %v", x, y, got, ink)
					}
				}
				h.Key(0, ui.KeySpace)
				if !on.Peek() || changes != 1 {
					t.Fatal("Space did not toggle exactly once")
				}
				h.Key(0, ui.KeyTab)
				if !h.Focused("Next") {
					t.Fatal("track took a second Tab stop")
				}
				h.ClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
				if on.Peek() || changes != 2 {
					t.Fatal("click away from the track did not toggle exactly once")
				}
				if h.Image().RGBAAt(x, ringBounds.Min.Y) != before.RGBAAt(x, ringBounds.Min.Y) {
					t.Fatal("pointer activation showed the keyboard ring")
				}
			})
		}
	}
}

func switchPixel(c s.Color) color.RGBA {
	return color.RGBA{R: c.R, G: c.G, B: c.B, A: c.A}
}
