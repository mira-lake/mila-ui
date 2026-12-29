package messagenavexamples_test

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	messagenavexamples "github.com/mira-lake/mila-ui/examples/messagenav"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/messagenav"
)

func TestMessageNavExamplesSmoke(t *testing.T) {
	ui.TakeTurn(t)
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})

	t.Run("MessageNav-01", func(t *testing.T) {
		model := &messagenavexamples.Model{
			ReadingAnchor: ui.NewSignal("turn-1"),
			Prefs:         ui.NewSignal(messagenav.NavigatorPrefs{}),
		}
		navigated, latest := "", 0
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Row().Style(style.Padding(theme.SpaceGroup)).Children(func() {
				messagenavexamples.MessageNavigation01(
					model,
					func(id string) {
						navigated = id
						model.ReadingAnchor.Set(id)
					},
					func() {},
					func() { latest++ },
				)
			})
		}, 960, 640)
		defer tt.Close()
		tt.SetLocale("en")

		if err := tt.Click("Tighten spacing on narrow screens"); err != nil {
			t.Fatalf("click turn 2: %v", err)
		}
		if navigated != "turn-2" {
			t.Fatalf("navigated = %q, want turn-2", navigated)
		}
		if err := tt.Click("Open turn directory"); err != nil {
			t.Fatalf("open directory: %v", err)
		}
		if err := tt.Click("Pin directory"); err != nil {
			t.Fatalf("pin directory: %v", err)
		}
		if err := tt.Click("Include reverted history"); err != nil {
			t.Fatalf("toggle reverted history: %v", err)
		}
		if err := tt.Click("Return to latest"); err != nil {
			t.Fatalf("return to latest: %v", err)
		}
		if latest != 1 {
			t.Fatalf("latest = %d, want 1", latest)
		}
		if prefs := model.Prefs.Peek(); !prefs.Pinned || !prefs.IncludeReverted {
			t.Fatalf("MessageNav-01 did not update host Prefs: %+v", prefs)
		}
	})

	t.Run("MessageNav-02", func(t *testing.T) {
		model := &messagenavexamples.Model{
			ReadingAnchor: ui.NewSignal("turn-1"),
			Prefs:         ui.NewSignal(messagenav.NavigatorPrefs{}),
		}
		navigated := ""
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Row().Style(style.Padding(theme.SpaceGroup)).Children(func() {
				messagenavexamples.MessageNavigation02(
					model,
					func(id string) {
						navigated = id
						model.ReadingAnchor.Set(id)
					},
					func() {},
					func() {},
				)
			})
		}, 960, 640)
		defer tt.Close()
		tt.SetLocale("en")

		if err := tt.Click("Architecture decisions"); err != nil {
			t.Fatalf("click chapter: %v", err)
		}
		if navigated != "chapter-1" {
			t.Fatalf("navigated = %q, want chapter-1", navigated)
		}
	})
}
