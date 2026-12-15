package readoutsexamples_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	readoutsexamples "github.com/mira-lake/mila-ui/examples/readouts"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestDiffStatsExamplesSmoke(t *testing.T) {
	t.Run("DiffStats-01", func(t *testing.T) {
		ui.TakeTurn(t)
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Padding(theme.SpaceGroup)).Children(readoutsexamples.DiffStats01)
		}, 960, 640)
		defer tt.Close()
		tt.SetLocale("en")
		if !tt.HasText("+1280") {
			t.Fatalf("DiffStats-01 missing exact added count: %v", tt.Texts())
		}
	})

	for _, tc := range []struct {
		name  string
		mount func()
	}{
		{"DiffStats-02", readoutsexamples.DiffStats02},
		{"DiffStats-03", readoutsexamples.DiffStats03},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ui.TakeTurn(t)
			app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
			tt := ui.NewTester(func() {
				theme.AdoptAppearance(app)
				ui.Column().Style(style.Padding(theme.SpaceGroup)).Children(tc.mount)
			}, 960, 640)
			defer tt.Close()
			tt.SetLocale("en")
			if err := tt.Click("Change statistics"); err != nil {
				t.Fatalf("click Change statistics: %v", err)
			}
			if !tt.HasText("Complete counts: 1,280 additions, 340 deletions") {
				t.Fatalf("%s popover missing exact counts: %v", tc.name, tt.Texts())
			}
		})
	}
}

func TestRelativeTimeExamplesSmoke(t *testing.T) {
	epoch := time.Date(2032, 6, 18, 12, 0, 0, 0, time.UTC)

	t.Run("RelativeTime-01", func(t *testing.T) {
		ui.TakeTurn(t)
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		event := time.Date(2032, 6, 18, 11, 59, 10, 0, time.UTC)
		now := ui.NewSignal(epoch)
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Padding(theme.SpaceGroup)).Children(func() {
				readoutsexamples.RelativeTime01(event, now)
			})
		}, 960, 640)
		defer tt.Close()
		tt.SetLocale("en")
		info, ok := tt.AccessByRole(ui.RoleButton, "Event time")
		if !ok || info.Value != "now" {
			t.Fatalf("RelativeTime-01 = %+v, want value \"now\"", info)
		}
		now.Set(epoch.Add(time.Minute))
		tt.Frame()
		info, ok = tt.AccessByRole(ui.RoleButton, "Event time")
		if !ok || info.Value != "1m" {
			t.Fatalf("RelativeTime-01 after +1m = %+v, want value \"1m\"", info)
		}
	})

	t.Run("RelativeTime-02", func(t *testing.T) {
		ui.TakeTurn(t)
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		event := time.Date(2032, 6, 18, 11, 59, 0, 0, time.UTC)
		now := ui.NewSignal(epoch)
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Padding(theme.SpaceGroup)).Children(func() {
				readoutsexamples.RelativeTime02(event, now)
			})
		}, 960, 640)
		defer tt.Close()
		tt.SetLocale("en")
		if !tt.HasText("now") || !tt.HasText("1m") {
			t.Fatalf("RelativeTime-02 missing boundary transition readouts: %v", tt.Texts())
		}
	})
}
