package spoiler_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/spoiler"
)

func TestSpoilerZeroIdleRepaintsAndCleanUnmount(t *testing.T) {
	t.Run("RevealedAndReducedMotionZeroIdle", func(t *testing.T) {
		mounted := ui.NewSignal(true)
		state := spoiler.NewState()

		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(320), s.Padding(16)).Children(func() {
				ui.Show(mounted, func() {
					spoiler.Text(state, "secret-token-value", spoiler.Options{
						Label:   prop.Str("Secret key"),
						Variant: spoiler.Grain,
					}).Key("spoiler-reveal-idle")
				})
			})
		}, testkit.WithSize(360, 140))
		h.SetLocale("en")

		// Concealed cover ticks under normal motion; click to reveal and verify return to zero idle repaints.
		h.SettleFrames(8)
		h.MustClick("Show Secret key")
		testkit.Settle(t, h, 120)
		if !h.HasText("secret-token-value") {
			t.Fatal("Spoiler did not reveal secret on click")
		}
		testkit.AssertZeroIdleRepaints(t, h, 100)
		testkit.AssertCleanUnmount(t, h, mounted)

		// Concealed spoiler under reduced motion must settle with zero idle repaints.
		rmMounted := ui.NewSignal(true)
		rmState := spoiler.NewState()
		hRM := testkit.New(t, func() {
			ui.Column().Style(s.Width(320), s.Padding(16)).Children(func() {
				ui.Show(rmMounted, func() {
					spoiler.Text(rmState, "reduced-secret", spoiler.Options{
						Label:   prop.Str("Access key"),
						Variant: spoiler.Veil,
					}).Key("spoiler-reduced-idle")
				})
			})
		}, testkit.WithSize(360, 140), testkit.WithReduceMotion(true))
		hRM.SetLocale("en")

		testkit.Settle(t, hRM, 120)
		testkit.AssertZeroIdleRepaints(t, hRM, 100)
		testkit.AssertCleanUnmount(t, hRM, rmMounted)
	})

	t.Run("ConcealedActiveVariantsCleanUnmount", func(t *testing.T) {
		for _, tc := range []struct {
			name    string
			variant spoiler.Variant
		}{
			{"Grain", spoiler.Grain},
			{"Veil", spoiler.Veil},
			{"Pixel", spoiler.Pixel},
		} {
			t.Run(tc.name, func(t *testing.T) {
				mounted := ui.NewSignal(true)
				state := spoiler.NewState()

				h := testkit.New(t, func() {
					ui.Column().Style(s.Width(320), s.Padding(16)).Children(func() {
						ui.Show(mounted, func() {
							spoiler.Text(state, "concealed-value", spoiler.Options{
								Label:   prop.Str("Token"),
								Variant: tc.variant,
							}).Key("spoiler-active-" + tc.name)
						})
					})
				}, testkit.WithSize(360, 140))
				h.SetLocale("en")

				h.SettleFrames(10)
				testkit.AssertCleanUnmount(t, h, mounted)
			})
		}
	})
}
