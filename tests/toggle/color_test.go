package toggle_test

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/toggle"
)

func TestAutoSaveSwitchKeepsTransientStatesLegible(t *testing.T) {
	for _, dark := range []bool{false, true} {
		th := theme.Theme(dark)
		tok := theme.TokensFor(th)
		field := status.PreferenceField[bool]{Known: true}
		disabled := false
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(th)
			toggle.AutoSaveSwitch(c, &field, toggle.AutoSaveSwitchOptions{
				Title: "Notifications", Card: true, Disabled: disabled, ReduceMotion: true,
				OnSave: func(status.PreferenceChange) {}, OnCheck: func(status.PreferenceRequest) {},
			})
		}, 240, 180)
		tt.SetLocale("en")
		row := switchAccess(t, tt, "Notifications").Bounds
		titleBox := image.Rect(int(row.X)+12, int(row.Y)+15, int(row.X)+135, int(row.Y)+45)
		titlePixels := func() []byte {
			var pixels []byte
			img := tt.Image()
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
			tt.Frame()
			info := switchAccess(t, tt, "Notifications")
			if info.Disabled != tc.locked || info.Busy != (tc.state == status.Saving) ||
				!strings.Contains(info.Description, tc.label) || !bytes.Equal(titlePixels(), idleTitle) {
				t.Fatalf("dark=%v state=%v: switch info=%+v", dark, tc.state, info)
			}
			if tc.state == status.SaveUnknown {
				got := tt.Image().RGBAAt(int(row.X+row.W/2), int(row.Y))
				if want := switchPixel(tok.Status.Warning.Mark); got != want {
					t.Fatalf("dark=%v: unknown card edge got %v, want %v", dark, got, want)
				}
			}
			if tc.action != "" {
				action, ok := tt.AccessByRole(ui.RoleButton, tc.action)
				if !ok || action.Disabled {
					t.Fatalf("dark=%v state=%v: recovery action is unavailable: %+v", dark, tc.state, action)
				}
				box := action.Bounds
				got := tt.Image().RGBAAt(int(box.X+box.W/2), int(box.Y))
				if want := switchPixel(tok.Border.Control); got != want {
					t.Fatalf("dark=%v state=%v: recovery button edge got %v, want %v", dark, tc.state, got, want)
				}
			}
		}
		field.State = status.Unchanged
		disabled = true
		tt.Frame()
		if !switchAccess(t, tt, "Notifications").Disabled || bytes.Equal(titlePixels(), idleTitle) {
			t.Fatalf("dark=%v: actual disabled state still looks active", dark)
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
					on, disabled := false, false
					opts := toggle.SwitchOptions{Label: "Setting", ReduceMotion: true}
					wantOff, wantOn := tok.Surface.Inset, tok.Action.Primary
					wantOffThumb, wantOnThumb := tok.Border.Control, tok.Action.OnPrimary
					if mode == theme.AppearanceBlack {
						wantOff, wantOn = tok.Surface.Canvas, tok.Text.Primary
						wantOffThumb, wantOnThumb = tok.Text.Muted, tok.Surface.Canvas
					}
					if custom {
						opts.OffColor = ui.RGBA(26, 92, 190, .35)
						opts.OnColor = ui.RGBA(196, 88, 43, .6)
						wantOff, wantOn = opts.OffColor, opts.OnColor
						wantOff.A, wantOn.A = 255, 255
					}
					tt := ui.NewTester(func(c *ui.Context) {
						c.SetTheme(a.Theme)
						ui.Column(c).Fill().Padding(12).Background(tok.Surface.Canvas).Children(func() {
							opts.Disabled = disabled
							toggle.Switch(c, &on, opts)
						})
					}, 100, 64)
					r := switchAccess(t, tt, "Setting").Bounds
					check := func(x, y float32, want ui.Color) {
						t.Helper()
						if got := tt.Image().RGBAAt(int(r.X+x), int(r.Y+y)); got != switchPixel(want) {
							t.Fatalf("switch pixel at (%g,%g) = %v, want %v", x, y, got, want)
						}
					}
					check(32, r.H/2, wantOff)
					if !custom {
						check(28, (r.H-24)/2, tok.Border.Control)
						check(12, r.H/2, wantOffThumb)
					}
					tt.Key(0, ui.KeyTab)
					if !tt.Focused("Setting") {
						t.Fatal("switch did not take native focus")
					}
					check(32, r.H/2, wantOff)
					tt.Key(0, ui.KeySpace)
					if !on {
						t.Fatal("native keyboard toggle did not check the switch")
					}
					check(12, r.H/2, wantOn)
					if !custom {
						check(32, r.H/2, wantOnThumb)
					}
					disabled = true
					tt.Frame()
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
				a := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceBlack})
				tok := a.Tokens()
				on, changes := false, 0
				tt := ui.NewTester(func(c *ui.Context) {
					c.SetTheme(a.Theme)
					ui.Column(c).Fill().Padding(16).Children(func() {
						toggle.SwitchRow(c, &on, toggle.SwitchRowOptions{
							Title: "Notifications", Description: "Receive task updates", Card: true,
							Switch: toggle.SwitchOptions{Invalid: invalid, ReduceMotion: true},
						}).OnChange(func() { changes++ })
						ui.Button(c, "Next")
					})
				}, 300, 140)
				if rtl {
					tt.SetDirection(ui.RightToLeft)
				}
				info := switchAccess(t, tt, "Notifications")
				if info.Invalid != invalid || info.Description != "Receive task updates" {
					t.Fatalf("switch accessibility metadata = %+v", info)
				}
				r := info.Bounds
				before := tt.Image()
				tt.Key(0, ui.KeyTab)
				if !tt.Focused("Notifications") {
					t.Fatal("row did not take keyboard focus")
				}
				after := tt.Image()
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
				tt.Key(0, ui.KeySpace)
				if !on || changes != 1 {
					t.Fatal("Space did not toggle exactly once")
				}
				tt.Key(0, ui.KeyTab)
				if !tt.Focused("Next") {
					t.Fatal("track took a second Tab stop")
				}
				tt.ClickAt(r.X+r.W/2, r.Y+r.H/2)
				if on || changes != 2 {
					t.Fatal("click away from the track did not toggle exactly once")
				}
				if tt.Image().RGBAAt(x, ringBounds.Min.Y) != before.RGBAAt(x, ringBounds.Min.Y) {
					t.Fatal("pointer activation showed the keyboard ring")
				}
			})
		}
	}
}

func switchPixel(c ui.Color) color.RGBA {
	return color.RGBA{R: c.R, G: c.G, B: c.B, A: c.A}
}
