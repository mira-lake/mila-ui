package recorder_test

import (
	"fmt"
	"slices"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/recorder"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func pt(x, y float32) ui.Point { return ui.Point{X: x, Y: y} }

func frameActive(h *testkit.Harness) bool {
	return h.Animating() || h.FrameRequested() || h.Timers() > 0
}

func constPhase(p recorder.Phase) func() recorder.Phase {
	return func() recorder.Phase { return p }
}

func constDur(d time.Duration) func() time.Duration {
	return func() time.Duration { return d }
}

func constSamples(v []float32) func() []float32 {
	return func() []float32 { return v }
}

func constRect(r ui.Rect) func() ui.Rect {
	return func() ui.Rect { return r }
}

func TestRecorderAnchorActivationBlendsInverseAtItsOriginalHue(t *testing.T) {
	presets := slices.Concat(
		theme.PresetsFor(theme.AppearanceLight),
		theme.PresetsFor(theme.AppearanceDark),
		[]theme.PresetInfo{{Mode: theme.AppearanceBlack, Name: "OLED"}},
	)
	for _, preset := range presets {
		for _, highContrast := range []bool{false, true} {
			o := theme.AppearanceOptions{Mode: preset.Mode, LightPreset: preset.ID, DarkPreset: preset.ID, HighContrast: highContrast}
			a := theme.NewAppearance(o)
			t.Run(fmt.Sprintf("%s/hc=%t", preset.Name, highContrast), func(t *testing.T) {
				tok := a.Tokens()
				phase := ui.NewSignal(recorder.Idle)
				const label, confirm = "Recorder", "Finish"
				const idleWidth, fullWidth = 40, 240
				h := testkit.New(t, func() {
					ui.Box().Style(
						s.Size(s.Fill),
						s.Background(tok.Surface.Canvas),
						s.Align(s.Center),
						s.Justify(s.Center),
					).Children(func() {
						recorder.Recorder(recorder.Options{
							Phase:        phase.Get,
							Appearance:   recorder.Soft,
							Width:        fullWidth,
							ConfirmLabel: prop.Str(confirm),
							OnStart:      func() {},
							OnConfirm:    func() {},
						}).Label(label)
					})
				}, testkit.WithSize(310, 80), testkit.WithAppearanceOptions(o))
				phase.Set(recorder.Recording)
				h.Frame()
				var samples int
				for range 13 {
					h.Frame()
					group, ok := h.AccessByRole(ui.RoleGroup, label)
					if !ok {
						t.Fatal("missing recording strip")
					}
					amount := (group.Bounds.W - idleWidth) / (fullWidth - idleWidth)
					if amount < .06 || amount > .31 {
						continue
					}
					anchor, ok := h.AccessByRole(ui.RoleButton, confirm)
					if !ok {
						t.Fatal("missing active anchor")
					}
					base := tok.Surface.Subtle.Mix(tok.Surface.Raised, amount)
					want := theme.Composite(tok.Surface.Inverse.Alpha(amount/.35), base)
					r := anchor.Bounds
					p := h.Image().RGBAAt(int(r.X+r.W/2+11), int(r.Y+r.H/2-6))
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

func TestRecorderWaveformDynamicThemedPreservesSystemHighContrast(t *testing.T) {
	cases := []struct {
		name  string
		light *ui.Theme
		dark  *ui.Theme
	}{
		{"native", ui.LightTheme(), ui.DarkTheme()},
		{"preset", theme.Resolve(theme.AppearanceLight, false).Native, theme.Resolve(theme.AppearanceDark, false).Native},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			build := func(sub *ui.Signal[*ui.Theme], highContrast bool) *testkit.Harness {
				t.Helper()
				return testkit.New(t, func() {
					ui.Themed(sub).Style(
						s.Size(s.Fill),
						s.Background(s.Palette.Background),
						s.Align(s.Center),
						s.Justify(s.Center),
					).Children(func() {
						recorder.Recorder(recorder.Options{
							Phase:     constPhase(recorder.Recording),
							Samples:   constSamples(nil),
							Width:     280,
							OnConfirm: func() {},
							OnCancel:  func() {},
						}).Label("Recorder")
					})
				}, testkit.WithSize(360, 96), testkit.WithMode(theme.AppearanceLight), testkit.WithHighContrast(highContrast), testkit.WithReduceMotion(true))
			}

			waveCrop := func(h *testkit.Harness) ui.Rect {
				t.Helper()
				group := h.MustAccessByRole(ui.RoleGroup, "Recorder")
				return h.PixelRect(ui.Rect{
					X: group.Bounds.X + 46,
					Y: group.Bounds.Y + 6,
					W: 110,
					H: max(1, group.Bounds.H-12),
				})
			}

			sub := ui.NewSignal(tc.light)
			h := build(sub, true)
			h.SettleFrames(2)
			sub.Set(tc.dark)
			h.SettleFrames(3)
			got := testkit.CropRGBA(h.SnapshotRGBA(), waveCrop(h))

			hcRefH := build(ui.NewSignal(tc.dark), true)
			hcRefH.SettleFrames(3)
			hcRef := testkit.CropRGBA(hcRefH.SnapshotRGBA(), waveCrop(hcRefH))

			nonHCRefH := build(ui.NewSignal(tc.dark), false)
			nonHCRefH.SettleFrames(3)
			nonHCRef := testkit.CropRGBA(nonHCRefH.SnapshotRGBA(), waveCrop(nonHCRefH))

			if testkit.ImagesEqual(hcRef, nonHCRef) {
				t.Fatal("HC and non-HC dark waveform references are unexpectedly identical")
			}
			if !testkit.ImagesEqual(got, hcRef) {
				t.Fatalf("dynamic ui.Themed waveform lost system HighContrast (diff from HC ref = %d px)", testkit.DiffPixels(got, hcRef))
			}
			if testkit.ImagesEqual(got, nonHCRef) {
				t.Fatal("dynamic ui.Themed waveform fell back to non-HC dark rendering")
			}
		})
	}
}
