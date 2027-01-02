package shortcut

import (
	"image/color"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/shortcutcore"
)

func TestKeysLivePressedRespectsHostEnv(t *testing.T) {
	ui.TakeTurn(t)
	cases := []struct {
		name           string
		env            shortcutcore.HostEnv
		platform       Platform
		chord          Chord
		modGlyph       string
		matchRuntime   ui.Modifiers
		mismatchRunMod ui.Modifiers
	}{
		{
			name:           "macos-web-command",
			env:            shortcutcore.HostEnv{IsMac: true, SwapCtrlSuper: true},
			platform:       PlatformAuto,
			chord:          NewChord(ui.Ctrl, ui.KeyK), // Physical Command on macOS Web
			modGlyph:       "⌘",
			matchRuntime:   ui.Ctrl,
			mismatchRunMod: ui.Super,
		},
		{
			name:           "macos-web-control",
			env:            shortcutcore.HostEnv{IsMac: true, SwapCtrlSuper: true},
			platform:       PlatformAuto,
			chord:          NewChord(ui.Super, ui.KeyK), // Physical Control on macOS Web
			modGlyph:       "⌃",
			matchRuntime:   ui.Super,
			mismatchRunMod: ui.Ctrl,
		},
		{
			name:           "macos-native-command",
			env:            shortcutcore.HostEnv{IsMac: true},
			platform:       PlatformAuto,
			chord:          NewChord(ui.Super, ui.KeyK),
			modGlyph:       "⌘",
			matchRuntime:   ui.Super,
			mismatchRunMod: ui.Ctrl,
		},
		{
			name:           "standard-control",
			env:            shortcutcore.HostEnv{},
			platform:       PlatformStandard,
			chord:          NewChord(ui.Ctrl, ui.KeyK),
			modGlyph:       "Ctrl",
			matchRuntime:   ui.Ctrl,
			mismatchRunMod: ui.Super,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tt := ui.NewTester(func() {
				ui.Box().Style(s.Padding(12)).Children(func() {
					mountKeyCapsForEnv(func() Chord { return tc.chord }, KeysOptions{
						Platform:    tc.platform,
						LivePressed: true,
					}, false, nil, tc.env)
				})
			}, 260, 100)
			t.Cleanup(tt.Close)
			tt.Frame()

			r, ok := tt.Find(tc.modGlyph)
			if !ok {
				t.Fatalf("missing modifier cap %q in %v", tc.modGlyph, tt.Texts())
			}
			sampleBg := func() color.RGBA {
				// Sample top-left interior of the keycap background (away from glyph stroke).
				return tt.Image().RGBAAt(int(r.X)+2, int(r.Y)+2)
			}

			idle := sampleBg()

			tt.HoldModifiers(tc.matchRuntime)
			tt.Frame()
			matched := sampleBg()

			tt.HoldModifiers(tc.mismatchRunMod)
			tt.Frame()
			mismatched := sampleBg()

			tt.HoldModifiers(0)
			tt.Frame()

			if matched == idle {
				t.Fatalf("%s (%s): matching runtime modifier %v did not highlight cap (idle=%v matched=%v mismatched=%v)",
					tc.name, tc.modGlyph, tc.matchRuntime, idle, matched, mismatched)
			}
			if mismatched != idle {
				t.Fatalf("%s (%s): non-matching runtime modifier %v unexpectedly highlighted cap (idle=%v matched=%v mismatched=%v)",
					tc.name, tc.modGlyph, tc.mismatchRunMod, idle, matched, mismatched)
			}
		})
	}
}
