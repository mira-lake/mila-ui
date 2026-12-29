package datereelexamples_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	datereelexamples "github.com/mira-lake/mila-ui/examples/datereel"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func sampleToday() time.Time {
	return time.Date(2026, time.November, 12, 9, 0, 0, 0, time.FixedZone("UTC+08", 8*3600))
}

func TestDateReelExamplesSmoke(t *testing.T) {
	ui.TakeTurn(t)
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	today := sampleToday()

	t.Run("DateReel01", func(t *testing.T) {
		model := &datereelexamples.InlineModel{
			Value: ui.NewSignal(today.AddDate(0, 0, 1)),
			Today: today,
		}
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Padding(theme.SpaceGroup)).Children(func() {
				datereelexamples.DateReel01(model)
			})
		}, 480, 520)
		defer tt.Close()
		tt.SetLocale("en")

		if err := tt.Click("Monday"); err != nil {
			t.Fatalf("click Monday: %v", err)
		}
		if !tt.HasExactText("Event time") {
			t.Fatal("missing event time title")
		}
		if err := tt.Click("Apply"); err != nil {
			t.Fatalf("click Apply: %v", err)
		}
		if got := model.Value.Peek(); got.Day() != 16 || got.Minute() != 30 {
			t.Fatalf("unexpected event time: %v", got)
		}
	})

	t.Run("DateReel02", func(t *testing.T) {
		model := &datereelexamples.InlineModel{
			Value: ui.NewSignal(time.Date(2026, time.January, 31, 14, 30, 0, 0, today.Location())),
			Today: today,
		}
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Padding(theme.SpaceGroup)).Children(func() {
				datereelexamples.DateReel02(model)
			})
		}, 560, 520)
		defer tt.Close()
		tt.SetLocale("en")

		if err := tt.Click("Month"); err != nil {
			t.Fatalf("click Month: %v", err)
		}
		tt.Key(0, ui.KeyDown)
		if err := tt.Click("Apply time"); err != nil {
			t.Fatalf("click Apply time: %v", err)
		}
		if got := model.Value.Peek(); got.Month() != time.February || got.Day() != 28 {
			t.Fatalf("unexpected clamped deadline: %v", got)
		}
	})

	t.Run("DateReel03", func(t *testing.T) {
		model := &datereelexamples.PickerModel{
			Value: ui.NewSignal(today.AddDate(0, 0, 1)),
			Today: today,
		}
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Padding(theme.SpaceGroup)).Children(func() {
				datereelexamples.DateReel03(model)
			})
		}, 520, 620)
		defer tt.Close()
		tt.SetLocale("en")

		trigger, ok := tt.AccessByRole(ui.RolePopUpButton, "Date reel picker")
		if !ok {
			t.Fatal("missing Date reel picker trigger")
		}
		tt.ClickAt(trigger.Bounds.Center())
		if !model.Field.Open() {
			t.Fatal("DateReel03 did not open")
		}
		if err := tt.Click("This evening"); err != nil {
			t.Fatalf("click This evening: %v", err)
		}
		if !tt.HasExactText("Event time") {
			t.Fatal("missing event time title")
		}
		if err := tt.Click("Apply"); err != nil {
			t.Fatalf("click Apply: %v", err)
		}
		if model.Field.Open() || model.Value.Peek().Hour() != 18 {
			t.Fatalf("unexpected DateReel03 commit: open=%v val=%v", model.Field.Open(), model.Value.Peek())
		}
	})

	t.Run("DateReel04", func(t *testing.T) {
		model := &datereelexamples.PickerModel{
			Value: ui.NewSignal(today.AddDate(0, 0, 1)),
			Today: today,
		}
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Padding(theme.SpaceGroup)).Children(func() {
				datereelexamples.DateReel04(model)
			})
		}, 480, 560)
		defer tt.Close()
		tt.SetLocale("en")

		trigger, ok := tt.AccessByRole(ui.RolePopUpButton, "Reminder time")
		if !ok {
			t.Fatal("missing Reminder time trigger")
		}
		tt.ClickAt(trigger.Bounds.Center())
		if !model.Field.Open() {
			t.Fatal("DateReel04 did not open")
		}
		if err := tt.Click("Evening"); err != nil {
			t.Fatalf("click Evening: %v", err)
		}
		if err := tt.Click("Set time"); err != nil {
			t.Fatalf("click Set time: %v", err)
		}
		if model.Field.Open() || model.Value.Peek().Hour() != 18 {
			t.Fatalf("unexpected DateReel04 commit: open=%v val=%v", model.Field.Open(), model.Value.Peek())
		}
	})

	t.Run("RelativePresetsFollowCustomTodayAndTimeOfDay", func(t *testing.T) {
		customToday := time.Date(2026, time.November, 20, 14, 0, 0, 0, today.Location())

		inline := &datereelexamples.InlineModel{
			Value: ui.NewSignal(customToday),
			Today: customToday,
		}
		tt1 := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Padding(theme.SpaceGroup)).Children(func() {
				datereelexamples.DateReel01(inline)
			})
		}, 480, 520)
		defer tt1.Close()
		tt1.SetLocale("en")
		if err := tt1.Click("Tomorrow"); err != nil {
			t.Fatalf("click Tomorrow: %v", err)
		}
		if err := tt1.Click("Apply"); err != nil {
			t.Fatalf("click Apply: %v", err)
		}
		got := inline.Value.Peek()
		if got.Year() != 2026 || got.Month() != time.November || got.Day() != 21 || got.Hour() != 9 || got.Minute() != 0 {
			t.Fatalf("Tomorrow committed %v, want 2026-11-21 09:00", got)
		}

		timePicker := &datereelexamples.PickerModel{
			Value: ui.NewSignal(customToday),
			Today: customToday,
		}
		tt2 := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Padding(theme.SpaceGroup)).Children(func() {
				datereelexamples.DateReel04(timePicker)
			})
		}, 480, 560)
		defer tt2.Close()
		tt2.SetLocale("en")
		trigger, ok := tt2.AccessByRole(ui.RolePopUpButton, "Reminder time")
		if !ok {
			t.Fatal("missing Reminder time trigger")
		}
		tt2.ClickAt(trigger.Bounds.Center())
		if err := tt2.Click("Noon"); err != nil {
			t.Fatalf("click Noon: %v", err)
		}
		if err := tt2.Click("Set time"); err != nil {
			t.Fatalf("click Set time: %v", err)
		}
		gotTime := timePicker.Value.Peek()
		if gotTime.Hour() != 12 || gotTime.Minute() != 0 {
			t.Fatalf("Noon committed %v, want 12:00", gotTime)
		}
	})
}
