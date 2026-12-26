package backdrop_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/backdrop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestHexagonStationaryPointerReilluminatesAfterReducedMotionAndDisabled(t *testing.T) {
	t.Run("reduced-motion-recovery", func(t *testing.T) {
		reduced := ui.NewSignal(false)
		h := testkit.New(t, func() {
			tok := theme.TokensOf()
			ui.Box().Style(
				s.Width(s.Fill), s.Height(s.Fill),
				s.Padding(20),
				s.Background(func() s.Color { return tok.Get().Surface.Canvas }),
			).Children(func() {
				theme.WithReducedMotion(reduced, func() {
					backdrop.Hexagon(backdrop.HexagonOptions{NoEdgeFade: true}, nil)
				}).Style(s.Width(s.Fill), s.Height(s.Fill))
			})
		}, testkit.WithSize(640, 420), testkit.WithMode(theme.AppearanceDark))
		rest := h.SnapshotRGBA()

		// Hover center of cell (Col:4, Row:3) -> local (338, 195) -> screen (358, 215).
		h.MoveTo(ui.Point{X: 358, Y: 215})
		lit := h.SnapshotRGBA()
		if pixelDiffCount(rest, lit) == 0 {
			t.Fatal("initial hover did not illuminate cell")
		}

		reduced.Set(true)
		h.Frame()
		suppressed := h.SnapshotRGBA()
		if pixelDiffCount(rest, suppressed) != 0 {
			t.Fatal("enabling reduced motion did not clear active hover trail")
		}

		// Disabling reduced motion without moving the pointer must re-illuminate the hovered cell.
		reduced.Set(false)
		h.SettleFrames(2)
		recovered := h.SnapshotRGBA()
		if pixelDiffCount(rest, recovered) == 0 {
			t.Fatal("stationary pointer did not re-illuminate after reduced motion turned off")
		}
		if d := pixelDiffCount(lit, recovered); d != 0 {
			t.Fatalf("recovered hover differed from initial lit frame by %d pixels", d)
		}
	})

	t.Run("disabled-recovery", func(t *testing.T) {
		disabled := ui.NewSignal(false)
		h := testkit.New(t, func() {
			tok := theme.TokensOf()
			ui.Box().Style(
				s.Width(s.Fill), s.Height(s.Fill),
				s.Padding(20),
				s.Background(func() s.Color { return tok.Get().Surface.Canvas }),
			).Disabled(disabled).Children(func() {
				backdrop.Hexagon(backdrop.HexagonOptions{NoEdgeFade: true}, nil)
			})
		}, testkit.WithSize(640, 420), testkit.WithMode(theme.AppearanceDark))
		rest := h.SnapshotRGBA()

		h.MoveTo(ui.Point{X: 358, Y: 215})
		lit := h.SnapshotRGBA()
		if pixelDiffCount(rest, lit) == 0 {
			t.Fatal("initial hover did not illuminate cell")
		}

		disabled.Set(true)
		h.SettleFrames(2)

		disabled.Set(false)
		h.SettleFrames(2)
		recovered := h.SnapshotRGBA()
		if pixelDiffCount(rest, recovered) == 0 {
			t.Fatal("stationary pointer did not re-illuminate after disabled recovered")
		}
		if d := pixelDiffCount(lit, recovered); d != 0 {
			t.Fatalf("recovered hover after re-enable differed from initial lit frame by %d pixels", d)
		}
	})
}

func TestBackdropPaletteRecipeAcrossModes(t *testing.T) {
	cases := []struct {
		name string
		opts theme.AppearanceOptions
		want func(theme.Tokens) theme.BackdropPalette
	}{
		{
			name: "light",
			opts: theme.AppearanceOptions{Mode: theme.AppearanceLight},
			want: func(tok theme.Tokens) theme.BackdropPalette {
				return theme.BackdropPalette{
					RestSeam:   tok.Surface.Canvas.Mix(tok.Text.Primary, 0.042),
					ActiveCore: tok.Surface.Canvas.Mix(tok.Text.Primary, 0.040),
					ActiveRim:  tok.Surface.Canvas.Mix(tok.Text.Primary, 0.115),
				}
			},
		},
		{
			name: "light-high-contrast",
			opts: theme.AppearanceOptions{Mode: theme.AppearanceLight, HighContrast: true},
			want: func(tok theme.Tokens) theme.BackdropPalette {
				return theme.BackdropPalette{
					RestSeam:   tok.Surface.Canvas.Mix(tok.Text.Primary, 0.085),
					ActiveCore: tok.Surface.Canvas.Mix(tok.Text.Primary, 0.070),
					ActiveRim:  tok.Surface.Canvas.Mix(tok.Text.Primary, 0.20),
				}
			},
		},
		{
			name: "dark",
			opts: theme.AppearanceOptions{Mode: theme.AppearanceDark},
			want: func(tok theme.Tokens) theme.BackdropPalette {
				return theme.BackdropPalette{
					RestSeam:   tok.Surface.Canvas.Mix(tok.Text.Primary, 0.022),
					ActiveCore: tok.Surface.Canvas.Mix(tok.Text.Primary, 0.034),
					ActiveRim:  tok.Surface.Canvas.Mix(tok.Text.Primary, 0.090),
				}
			},
		},
		{
			name: "dark-high-contrast",
			opts: theme.AppearanceOptions{Mode: theme.AppearanceDark, HighContrast: true},
			want: func(tok theme.Tokens) theme.BackdropPalette {
				return theme.BackdropPalette{
					RestSeam:   tok.Surface.Canvas.Mix(tok.Text.Primary, 0.070),
					ActiveCore: tok.Surface.Canvas.Mix(tok.Text.Primary, 0.070),
					ActiveRim:  tok.Surface.Canvas.Mix(tok.Text.Primary, 0.19),
				}
			},
		},
		{
			name: "black",
			opts: theme.AppearanceOptions{Mode: theme.AppearanceBlack},
			want: func(tok theme.Tokens) theme.BackdropPalette {
				return theme.BackdropPalette{
					RestSeam:   tok.Surface.Canvas.Mix(tok.Border.Hairline, 0.32),
					ActiveCore: tok.Surface.Canvas.Mix(tok.Selection.Surface, 0.48),
					ActiveRim:  tok.Surface.Canvas.Mix(tok.Border.Subtle, 0.42),
				}
			},
		},
		{
			name: "black-high-contrast",
			opts: theme.AppearanceOptions{Mode: theme.AppearanceBlack, HighContrast: true},
			want: func(tok theme.Tokens) theme.BackdropPalette {
				return theme.BackdropPalette{
					RestSeam:   tok.Surface.Canvas.Mix(tok.Border.Hairline, 0.52),
					ActiveCore: tok.Surface.Canvas.Mix(tok.Selection.Surface, 0.72),
					ActiveRim:  tok.Surface.Canvas.Mix(tok.Border.Subtle, 0.62),
				}
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tok := theme.NewAppearance(tc.opts).Tokens()
			got := tok.BackdropPalette()
			want := tc.want(tok)
			if got != want {
				t.Fatalf("BackdropPalette() = %+v, want %+v", got, want)
			}
		})
	}
}
