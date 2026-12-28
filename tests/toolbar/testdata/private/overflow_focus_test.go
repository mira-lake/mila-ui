package toolbar

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestOverflowTriggerNoFocusOrDisabledSubscriptionInDefaultThemes(t *testing.T) {
	ui.TakeTurn(t)
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark} {
		t.Run(string(mode), func(t *testing.T) {
			tokens := ui.NewSignal(theme.Resolve(mode, false))
			moreOpen := ui.NewSignal(false)
			disabled := ui.NewSignal(false)
			snap := &layoutSnapshot{hasMore: true, moreW: 32}
			var disReads int
			readVisualDisabled := func() bool {
				disReads++
				return disabled.Get()
			}
			tt := ui.NewTester(func() {
				ui.Row().Style(s.Padding(12), s.Gap(8)).Children(func() {
					ui.Button("Before")
					renderMoreTrigger(
						ui.Current(),
						moreOpen,
						func() *layoutSnapshot { return snap },
						Options{MoreLabel: prop.Str("More")},
						disabled.Get,
						readVisualDisabled,
						tokens,
						func() bool { return true },
						func() {},
					)
					ui.Button("After")
				})
			}, 320, 120)
			defer tt.Close()

			tt.Frame()
			tt.Click("Before")
			tt.Frame()

			disReads = 0
			tt.Key(0, ui.KeyTab)
			more, ok := tt.AccessByRole(ui.RoleMenuButton, "More")
			if !ok || !more.Focused {
				t.Fatalf("More trigger not focused after Tab: ok=%v focused=%v", ok, more.Focused)
			}
			tt.Key(0, ui.KeyTab)
			more, ok = tt.AccessByRole(ui.RoleMenuButton, "More")
			if !ok || more.Focused {
				t.Fatalf("More trigger still focused after second Tab: ok=%v focused=%v", ok, more.Focused)
			}
			if disReads != 0 {
				t.Fatalf("mode %s read visual-disabled %d times during focus/blur, want 0", mode, disReads)
			}
		})
	}
}

func TestOverflowTriggerOLEDFocusRingRepaintsOnFocusBlurAndDisable(t *testing.T) {
	ui.TakeTurn(t)
	tok := theme.Resolve(theme.AppearanceBlack, false)
	tokens := ui.NewSignal(tok)
	moreOpen := ui.NewSignal(false)
	disabled := ui.NewSignal(false)
	snap := &layoutSnapshot{hasMore: true, moreW: 32}

	tt := ui.NewTester(func() {
		theme.WithTokens(tokens, func() {
			ui.Row().Style(s.Size(s.Fill), s.Padding(16), s.Gap(8), s.Background(tok.Surface.Canvas)).Children(func() {
				ui.Button("Before")
				renderMoreTrigger(
					ui.Current(),
					moreOpen,
					func() *layoutSnapshot { return snap },
					Options{MoreLabel: prop.Str("More")},
					disabled.Get,
					disabled.Get,
					tokens,
					func() bool { return true },
					func() {},
				)
				ui.Button("After")
			})
		})
	}, 320, 120)
	defer tt.Close()

	tt.Frame()
	tt.Click("Before")
	tt.Frame()

	ringPixel := func() (r, g, b uint8) {
		more, ok := tt.AccessByRole(ui.RoleMenuButton, "More")
		if !ok {
			t.Fatal("missing More button")
		}
		px := tt.Image().RGBAAt(int(more.Bounds.X+more.Bounds.W/2), int(more.Bounds.Y-tok.Focus.Offset-1))
		return px.R, px.G, px.B
	}

	tt.Key(0, ui.KeyTab)
	r, g, b := ringPixel()
	if r == 0 && g == 0 && b == 0 {
		t.Fatal("OLED focus ring did not paint on keyboard focus")
	}

	tt.Key(0, ui.KeyTab)
	r, g, b = ringPixel()
	if r != 0 || g != 0 || b != 0 {
		t.Fatalf("OLED focus ring remained after blur: rgb(%d,%d,%d)", r, g, b)
	}

	tt.Key(ui.Shift, ui.KeyTab)
	r, g, b = ringPixel()
	if r == 0 && g == 0 && b == 0 {
		t.Fatal("OLED focus ring did not repaint on Shift+Tab")
	}

	disabled.Set(true)
	tt.Frame()
	r, g, b = ringPixel()
	if r != 0 || g != 0 || b != 0 {
		t.Fatalf("OLED focus ring remained after disabling trigger: rgb(%d,%d,%d)", r, g, b)
	}
}
