package compare_test

import (
	"fmt"
	"math"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/compare"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestCompareThreeThemeContrast(t *testing.T) {
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark, theme.AppearanceBlack} {
		for _, hc := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/hc=%t", mode, hc), func(t *testing.T) {
				pos := ui.NewSignal(0.5)
				h := testkit.NewCanvas(t, func() {
					ui.Box().Style(s.Padding(16)).Children(func() {
						compare.Compare(pos, compare.Options{
							Label:       prop.Str("Theme contrast"),
							BeforeLabel: prop.Str("Before"),
							AfterLabel:  prop.Str("After"),
						}, func() {
							ui.Box().Style(s.Size(s.Fill, s.Fill), s.Background(s.RGB(235, 235, 235)))
						}, func() {
							ui.Box().Style(s.Size(s.Fill, s.Fill), s.Background(s.RGB(24, 24, 28)))
						}).Style(s.Size(340, 160))
					})
				}, testkit.WithSize(400, 220), testkit.WithAppearanceOptions(theme.AppearanceOptions{
					Mode:         mode,
					HighContrast: hc,
				}), testkit.WithReduceMotion(true))
				h.Frame()

				tok := h.Tokens().Peek()
				// Corner badge text against composited Surface.Overlay over light/dark panes
				// must achieve >= 4.5:1 WCAG normal text contrast.
				beforeBg := testkit.ColorFromStyle(theme.Composite(tok.Surface.Overlay, s.RGB(235, 235, 235)))
				afterBg := testkit.ColorFromStyle(theme.Composite(tok.Surface.Overlay, s.RGB(24, 24, 28)))
				h.AssertTextContrast("Before", beforeBg, theme.ContrastNormalText)
				h.AssertTextContrast("After", afterBg, theme.ContrastNormalText)

				// Center handle icon ink against Surface.Overlay must meet >= 3.0:1 non-text contrast.
				overlayOnCanvas := theme.Composite(tok.Surface.Overlay, tok.Surface.Canvas)
				if cr := theme.ContrastRatio(tok.Text.Primary, overlayOnCanvas); cr < theme.ContrastNonText {
					t.Errorf("compare handle ink contrast = %.2f:1, want >= %.1f:1", cr, theme.ContrastNonText)
				}
			})
		}
	}
}

func TestCompareOutOfRangePositionAndInvalidStepFallback(t *testing.T) {
	t.Run("out-of-range-clamps-without-mutating-signal", func(t *testing.T) {
		pos := ui.NewSignal(-0.4)
		h := testkit.New(t, func() {
			compare.Compare(pos, compare.Options{
				Label: prop.Str("Clamped"),
			}, func() {
				ui.Box().Style(s.Size(s.Fill, s.Fill), s.Background(s.RGB(20, 90, 200)))
			}, func() {
				ui.Box().Style(s.Size(s.Fill, s.Fill), s.Background(s.RGB(200, 90, 20)))
			}).Style(s.Size(200, 120))
		}, testkit.WithSize(200, 120), testkit.WithReduceMotion(true))
		h.Frame()

		if pos.Peek() != -0.4 {
			t.Fatalf("rendering mutated negative signal to %v", pos.Peek())
		}
		if info := h.MustAccessByRole(ui.RoleSlider, "Clamped"); info.Now != 0 {
			t.Fatalf("negative position accessibility Now = %v, want 0", info.Now)
		}

		pos.Set(1.75)
		h.Frame()
		if pos.Peek() != 1.75 {
			t.Fatalf("rendering mutated >1 signal to %v", pos.Peek())
		}
		if info := h.MustAccessByRole(ui.RoleSlider, "Clamped"); info.Now != 100 {
			t.Fatalf(">1 position accessibility Now = %v, want 100", info.Now)
		}
	})

	for _, tc := range []struct {
		name string
		step float64
	}{
		{"zero", 0},
		{"negative", -0.25},
		{"over-one", 1.5},
		{"nan", math.NaN()},
	} {
		t.Run("invalid-step-"+tc.name, func(t *testing.T) {
			pos := ui.NewSignal(0.5)
			h := testkit.New(t, func() {
				compare.Compare(pos, compare.Options{
					Label: prop.Str("Step fallback"),
					Step:  tc.step,
				}, nil, nil).Style(s.Size(200, 120))
			}, testkit.WithSize(200, 120), testkit.WithReduceMotion(true))
			h.MustFocus("Step fallback")
			h.Key(0, ui.KeyRight)
			if math.Abs(pos.Peek()-0.55) > 1e-6 {
				t.Fatalf("Step=%v fine KeyRight = %.4f, want 0.55", tc.step, pos.Peek())
			}
			h.Key(ui.Shift, ui.KeyRight)
			if math.Abs(pos.Peek()-0.70) > 1e-6 {
				t.Fatalf("Step=%v coarse Shift+KeyRight = %.4f, want 0.70", tc.step, pos.Peek())
			}
		})
	}
}

func TestCompareDividerLineContrastAcrossAppearances(t *testing.T) {
	for _, ac := range testkit.ContrastAppearances() {
		t.Run(ac.Name, func(t *testing.T) {
			pos := ui.NewSignal(0.5)
			h := testkit.NewCanvas(t, func() {
				tok := theme.TokensOf()
				compare.Compare(pos, compare.Options{
					Label: prop.Str("Divider contrast"),
				}, func() {
					ui.Box().Style(s.Size(s.Fill, s.Fill), s.Background(func() s.Color { return tok.Get().Surface.Canvas }))
				}, func() {
					ui.Box().Style(s.Size(s.Fill, s.Fill), s.Background(func() s.Color { return tok.Get().Surface.Canvas }))
				}).Style(s.Size(320, 160))
			}, testkit.WithSize(360, 200), testkit.WithAppearanceOptions(ac.Opts), testkit.WithReduceMotion(true))
			h.Frame()

			rail := h.MustAccessByRole(ui.RoleSlider, "Divider contrast")
			tok := h.Tokens().Peek()
			bg := testkit.ColorFromStyle(tok.Surface.Canvas)
			seam := ui.Rect{
				X: rail.Bounds.X + rail.Bounds.W*0.5 - 4,
				Y: rail.Bounds.Y + 12,
				W: 8,
				H: 28,
			}
			peak := testkit.PeakContrast(h.Image(), h.PixelRect(seam), bg)
			if peak < theme.ContrastNonText {
				t.Fatalf("%s divider seam peak contrast = %.2f:1 against canvas %v, want >= %.1f:1",
					ac.Name, peak, bg, theme.ContrastNonText)
			}
		})
	}

	// Light mode divider must stay clearly visible against both bright white and deep dark panes.
	for _, pane := range []struct {
		name string
		fill s.Color
	}{
		{"bright-pane", s.RGB(255, 255, 255)},
		{"dark-pane", s.RGB(24, 24, 28)},
	} {
		t.Run("light/"+pane.name, func(t *testing.T) {
			pos := ui.NewSignal(0.5)
			h := testkit.NewCanvas(t, func() {
				compare.Compare(pos, compare.Options{
					Label: prop.Str("Divider dual contrast"),
				}, func() {
					ui.Box().Style(s.Size(s.Fill, s.Fill), s.Background(pane.fill))
				}, func() {
					ui.Box().Style(s.Size(s.Fill, s.Fill), s.Background(pane.fill))
				}).Style(s.Size(320, 160))
			}, testkit.WithSize(360, 200), testkit.WithMode(theme.AppearanceLight), testkit.WithReduceMotion(true))
			h.Frame()

			rail := h.MustAccessByRole(ui.RoleSlider, "Divider dual contrast")
			bg := testkit.ColorFromStyle(pane.fill)
			seam := ui.Rect{
				X: rail.Bounds.X + rail.Bounds.W*0.5 - 4,
				Y: rail.Bounds.Y + 12,
				W: 8,
				H: 28,
			}
			peak := testkit.PeakContrast(h.Image(), h.PixelRect(seam), bg)
			if peak < theme.ContrastNonText {
				t.Fatalf("light/%s divider seam peak contrast = %.2f:1 against %v, want >= %.1f:1",
					pane.name, peak, bg, theme.ContrastNonText)
			}
		})
	}
}
