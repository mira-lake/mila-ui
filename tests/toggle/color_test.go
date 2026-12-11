package toggle_test

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/toggle"
)

func TestAutoSaveSwitchKeepsTransientStatesLegible(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark} {
		field := status.PreferenceField[bool]{Known: true}
		rev := ui.NewSignal(0)
		bump := func() { rev.Set(rev.Peek() + 1) }
		disabled := ui.NewSignal(false)

		h := testkit.New(t, func() {
			toggle.AutoSaveSwitch(&field, toggle.AutoSaveSwitchOptions{
				FieldFunc: func() *status.PreferenceField[bool] {
					rev.Get()
					return &field
				},
				Title:        "Notifications",
				Card:         true,
				DisabledFunc: disabled.Get,
				ReduceMotion: true,
				OnSave:       func(status.PreferenceChange) {},
				OnCheck:      func(status.PreferenceRequest) {},
			})
		}, testkit.WithSize(240, 180), testkit.WithMode(mode))
		h.SetLocale("en")
		tok := h.Tokens().Peek()
		row := switchAccess(t, h, "Notifications").Bounds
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
		for _, tc := range []struct {
			state  status.SaveState
			label  string
			action string
			locked bool
		}{
			{status.Saving, "Saving", "", true},
			{status.SaveUnknown, "Result unknown", "Check save result", true},
			{status.SaveFailed, "Save failed", "Retry save", false},
		} {
			field.State = tc.state
			bump()
			h.Frame()
			info := switchAccess(t, h, "Notifications")
			if info.Disabled != tc.locked || info.Busy != (tc.state == status.Saving) ||
				!strings.Contains(info.Description, tc.label) || !bytes.Equal(titlePixels(), idleTitle) {
				t.Fatalf("mode=%v state=%v: switch info=%+v", mode, tc.state, info)
			}
			if tc.state == status.SaveUnknown {
				got := h.Image().RGBAAt(int(row.X+row.W/2), int(row.Y))
				if want := switchPixel(tok.Status.Warning.Mark); got != want {
					t.Fatalf("mode=%v: unknown card edge got %v, want %v", mode, got, want)
				}
			}
			if tc.action != "" {
				action := h.MustAccessByRole(ui.RoleButton, tc.action)
				if action.Disabled {
					t.Fatalf("mode=%v state=%v: recovery action is unavailable: %+v", mode, tc.state, action)
				}
				box := action.Bounds
				got := h.Image().RGBAAt(int(box.X+box.W/2), int(box.Y))
				if want := switchPixel(tok.Border.Control); got != want {
					t.Fatalf("mode=%v state=%v: recovery button edge got %v, want %v", mode, tc.state, got, want)
				}
			}
		}
		field.State = status.Unchanged
		disabled.Set(true)
		bump()
		h.Frame()
		if !switchAccess(t, h, "Notifications").Disabled || bytes.Equal(titlePixels(), idleTitle) {
			t.Fatalf("mode=%v: actual disabled state still looks active", mode)
		}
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
						Label:        "Setting",
						DisabledFunc: disabled.Get,
						ReduceMotion: true,
					}
					wantOff, wantOn := tok.Surface.Inset, tok.Action.Primary
					wantOffThumb, wantOnThumb := tok.Border.Control, tok.Action.OnPrimary
					if mode == theme.AppearanceBlack {
						wantOff, wantOn = tok.Surface.Canvas, tok.Text.Primary
						wantOffThumb, wantOnThumb = tok.Text.Muted, tok.Surface.Canvas
					}
					if custom {
						opts.OffColor = s.RGBA(26, 92, 190, .35)
						opts.OnColor = s.RGBA(196, 88, 43, .6)
						wantOff, wantOn = opts.OffColor, opts.OnColor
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
							toggle.Switch(on, opts)
						})
					}, testkit.WithSize(100, 64), testkit.WithAppearanceOptions(theme.AppearanceOptions{Mode: mode, HighContrast: highContrast}), testkit.WithHighContrast(highContrast))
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
				h := testkit.New(t, func() {
					ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16)).Children(func() {
						toggle.SwitchRow(on, toggle.SwitchRowOptions{
							Title:       "Notifications",
							Description: "Receive task updates",
							Card:        true,
							Switch:      toggle.SwitchOptions{Invalid: invalid, ReduceMotion: true},
						}).OnChange(func() { changes++ })
						ui.Button("Next")
					})
				}, testkit.WithSize(300, 140), testkit.WithMode(theme.AppearanceBlack))
				if rtl {
					h.SetDirection(ui.RightToLeft)
				}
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
