package quotapoolexamples_test

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	quotapoolexamples "github.com/mira-lake/mila-ui/examples/quotapool"
	"github.com/mira-lake/mila-ui/ui/icons/brands"
	"github.com/mira-lake/mila-ui/ui/quotapool"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func samplePools() []quotapool.Pool {
	return []quotapool.Pool{
		{
			ID:           "codex",
			Label:        "Codex",
			Icon:         brands.OpenAI(),
			Primary:      72,
			HasSecondary: true,
			Secondary:    58,
			Groups: []quotapool.Group{{
				ID:    "limits",
				Title: "Usage limits",
				Windows: []quotapool.Window{
					{ID: "5h", Label: "5h window", Remaining: 72, Meta: "2h 14m"},
					{ID: "week", Label: "Weekly", Remaining: 58, Meta: "3d"},
				},
			}},
		},
		{
			ID:      "gemini",
			Label:   "Gemini",
			Icon:    brands.Gemini(),
			Primary: 84,
			Groups: []quotapool.Group{{
				ID:    "limits",
				Title: "Usage limits",
				Windows: []quotapool.Window{
					{ID: "day", Label: "Daily", Remaining: 84, Meta: "9h"},
				},
			}},
		},
	}
}

func TestQuotaPoolExamplesSmoke(t *testing.T) {
	t.Run("Indicators", func(t *testing.T) {
		ui.TakeTurn(t)
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Row().Style(style.Gap(theme.SpaceGroup), style.Padding(theme.SpaceGroup)).Children(func() {
				quotapoolexamples.QuotaPool01()
				quotapoolexamples.QuotaPool02()
			})
		}, 960, 640)
		defer tt.Close()
		tt.SetLocale("en")
		tt.Frame()

		if _, ok := tt.AccessNamed("Subscription quota"); !ok {
			t.Fatal("missing Subscription quota indicator")
		}
	})

	t.Run("QuotaPool-03", func(t *testing.T) {
		ui.TakeTurn(t)
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		model := &quotapoolexamples.RailModel{Mode: ui.NewSignal(quotapool.DisplayUsed)}
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Row().Style(style.Height(480), style.Padding(theme.SpaceGroup)).Children(func() {
				quotapoolexamples.QuotaPool03(model, samplePools)
			})
		}, 960, 640)
		defer tt.Close()
		tt.SetLocale("en")
		tt.Frame()

		if err := tt.Click("Codex"); err != nil {
			t.Fatalf("open Codex detail card: %v", err)
		}
		if _, ok := tt.AccessByRole(ui.RoleDialog, "Codex"); !ok {
			t.Fatal("Codex detail popover did not open")
		}
	})

	t.Run("QuotaPool-04", func(t *testing.T) {
		ui.TakeTurn(t)
		app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
		model := &quotapoolexamples.RailModel{Mode: ui.NewSignal(quotapool.DisplayUsed)}
		refreshed := ""
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Row().Style(style.Height(480), style.Padding(theme.SpaceGroup)).Children(func() {
				quotapoolexamples.QuotaPool04(model, samplePools, func(p quotapool.Pool) { refreshed = p.ID })
			})
		}, 960, 640)
		defer tt.Close()
		tt.SetLocale("en")
		tt.Frame()

		if err := tt.Click("Codex"); err != nil {
			t.Fatalf("open Codex card: %v", err)
		}
		if _, ok := tt.AccessByRole(ui.RoleDialog, "Codex"); !ok {
			t.Fatal("QuotaPool-04 detail popover did not open")
		}
		_ = refreshed
	})
}
