package goal_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/goal"
)

func TestLiveThemeGoalMetrics(t *testing.T) {
	var state goal.State
	t.Cleanup(state.Dismiss)
	app := ui.NewSignal(theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight}))
	ratio := ui.NewSignal(.5)
	tt := testkit.NewDeferred(t, func() {
		theme.AdoptAppearance(app)
		goal.Popover(&state, goal.Options{
			Status:      testkit.Fixed(goal.Paused),
			Title:       prop.Str("Current goal"),
			Summary:     prop.Str("In progress"),
			Elapsed:     prop.Str("3m"),
			BudgetRatio: ratio.Get,
			OnResume:    func() {},
		})
	}, 640, 480, testkit.WithReduceMotion(true))
	tt.MustClick("Goal")
	tt.MustFocus("Resume")
	for _, mode := range []theme.AppearanceMode{theme.AppearanceDark, theme.AppearanceBlack, theme.AppearanceLight} {
		app.Set(theme.NewAppearance(theme.AppearanceOptions{Mode: mode}))
		tt.SettleFrames(2)
		if !tt.Focused("Resume") || !tt.HasText("3m") {
			t.Fatalf("%v: lost the goal panel focus or metric", mode)
		}
		tok := app.Peek().Tokens()
		for _, tc := range []struct {
			ratio float64
			label string
			ink   s.Color
		}{{.5, "50%", tok.Status.Info.Mark}, {.9, "90%", tok.Status.Danger.Mark}} {
			ratio.Set(tc.ratio)
			tt.SettleFrames(2)
			r, ok := tt.Find("Budget")
			if !ok || !tt.HasText(tc.label) {
				t.Fatalf("missing budget or %s", tc.label)
			}
			img := tt.Image()
			found := false
			for y := int(r.Y + r.H); y < int(r.Y+r.H)+12; y++ {
				if testkit.ColorNear(img.RGBAAt(int(r.X+r.W/2), y), tc.ink) {
					found = true
					break
				}
			}
			if !found {
				t.Errorf("%v: no %v budget fill under %s", mode, tc.ink, tc.label)
			}
		}
	}
}
