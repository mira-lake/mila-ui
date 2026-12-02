package recorder_test

import (
	"fmt"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/recorder"
	"github.com/mira-lake/mila-ui/ui/theme"
	"time"
)

func TestRecorderAnchorActivationBlendsInverseAtItsOriginalHue(t *testing.T) {
	presets := slices.Concat(theme.PresetsFor(theme.AppearanceLight), theme.PresetsFor(theme.AppearanceDark), []theme.PresetInfo{{Mode: theme.AppearanceBlack, Name: "OLED"}})
	for _, preset := range presets {
		for _, highContrast := range []bool{false, true} {
			o := theme.AppearanceOptions{Mode: preset.Mode, LightPreset: preset.ID, DarkPreset: preset.ID, HighContrast: highContrast}
			a := theme.NewAppearance(o)
			t.Run(fmt.Sprintf("%s/hc=%t", preset.Name, highContrast), func(t *testing.T) {
				tok := a.Tokens()
				phase := recorder.Idle
				const label, confirm = "Recorder", "Finish"
				const idleWidth, fullWidth = 40, 240
				tt := ui.NewTester(func(c *ui.Context) {
					theme.Adopt(c, a)
					ui.Box(c).Fill().Background(tok.Surface.Canvas).Center().Children(func() {
						recorder.Recorder(c, recorder.Options{
							Phase: phase, Appearance: recorder.Soft, Width: fullWidth,
							Label: label, ConfirmLabel: confirm, OnStart: func() {}, OnConfirm: func() {},
						})
					})
				}, 310, 80)
				phase = recorder.Recording
				tt.Frame()
				var samples int
				for range 13 {
					tt.Advance(5 * time.Millisecond)
					tt.Frame()
					group, ok := tt.AccessByRole(ui.RoleGroup, label)
					if !ok {
						t.Fatal("missing recording strip")
					}
					amount := (group.Bounds.W - idleWidth) / (fullWidth - idleWidth)
					if amount < .06 || amount > .31 {
						continue
					}
					anchor, ok := tt.AccessByRole(ui.RoleButton, confirm)
					if !ok {
						t.Fatal("missing active anchor")
					}
					base := tok.Surface.Subtle.Mix(tok.Surface.Raised, amount)
					want := theme.Composite(tok.Surface.Inverse.Alpha(amount/.35), base)
					r := anchor.Bounds
					p := tt.Image().RGBAAt(int(r.X+r.W/2+11), int(r.Y+r.H/2-6))
					if abs := func(a, b uint8) int { return max(int(a)-int(b), int(b)-int(a)) }; abs(p.R, want.R)+abs(p.G, want.G)+abs(p.B, want.B) > 9 {
						t.Errorf("activation %.2f: disc fill = %v, want %v", amount/.35, p, want)
					}
					samples++
				}
				if samples < 2 {
					t.Fatalf("sampled only %d partially active frames", samples)
				}
			})
		}
	}
}
