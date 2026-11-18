package toggle_test

import (
	"bytes"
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
				if want := (color.RGBA{R: th.Warning.R, G: th.Warning.G, B: th.Warning.B, A: 255}); got != want {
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
				if want := (color.RGBA{R: th.Border.R, G: th.Border.G, B: th.Border.B, A: 255}); got != want {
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
	for _, dark := range []bool{false, true} {
		for _, custom := range []bool{false, true} {
			on := false
			th := theme.Theme(dark)
			opts := toggle.SwitchOptions{Label: "Setting", ReduceMotion: true}
			wantOff, wantOn := th.Border.Mix(th.Text, .2), th.Accent
			if custom {
				opts.OffColor = ui.RGBA(26, 92, 190, .35)
				opts.OnColor = ui.RGBA(196, 88, 43, .6)
				wantOff, wantOn = opts.OffColor, opts.OnColor
			}
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(th)
				ui.Column(c).Fill().Padding(12).Background(th.Background).Children(func() {
					toggle.Switch(c, &on, opts)
				})
			}, 100, 64)
			for _, want := range []ui.Color{wantOff, wantOn} {
				r := switchAccess(t, tt, "Setting").Bounds
				// Sample the uncovered, solid half of the track well inside the pill.
				x := 32
				if on {
					x = 12
				}
				got := tt.Image().RGBAAt(int(r.X)+x, int(r.Y+r.H/2))
				if expected := (color.RGBA{R: want.R, G: want.G, B: want.B, A: 255}); got != expected {
					t.Errorf("dark=%v custom=%v on=%v: track pixel %v, want %v", dark, custom, on, got, expected)
				}
				on = true
				tt.Frame()
			}
		}
	}
}
