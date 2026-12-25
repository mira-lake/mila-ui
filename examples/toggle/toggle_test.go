package toggleexamples_test

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	toggleexamples "github.com/mira-lake/mila-ui/examples/toggle"
	"github.com/mira-lake/mila-ui/ui/settings"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func newToggleModel() *toggleexamples.Model {
	return &toggleexamples.Model{
		WrapLines: ui.NewSignal(true),
		Colors: [5]*ui.Signal[bool]{
			ui.NewSignal(true),
			ui.NewSignal(true),
			ui.NewSignal(true),
			ui.NewSignal(true),
			ui.NewSignal(true),
		},
		DarkMode:      ui.NewSignal(false),
		PushAlerts:    ui.NewSignal(false),
		Numeric:       ui.NewSignal(false),
		Mood:          ui.NewSignal(true),
		Notifications: ui.NewSignal(true),
		SyncDevices:   ui.NewSignal(false),
		AcceptedTerms: ui.NewSignal(false),
		Preference: settings.PreferenceField[bool]{
			Ref:         settings.PreferenceRef{Target: "settings", Window: "main", Scope: "memory", Source: "example"},
			ID:          "notifications",
			Known:       true,
			StoredKnown: true,
		},
	}
}

func TestSwitchExamplesSmoke(t *testing.T) {
	ui.TakeTurn(t)
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})

	t.Run("Switch01", func(t *testing.T) {
		m := newToggleModel()
		defer m.Preference.Close()
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(420), style.Padding(theme.SpaceGroup)).Children(func() {
				toggleexamples.Switch01(m)
			})
		}, 480, 160)
		defer tt.Close()

		if err := tt.Click("Wrap lines"); err != nil {
			t.Fatalf("click Wrap lines: %v", err)
		}
		if m.WrapLines.Peek() {
			t.Fatal("Switch01 did not toggle off")
		}
	})

	t.Run("Switch02", func(t *testing.T) {
		m := newToggleModel()
		defer m.Preference.Close()
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(480), style.Padding(theme.SpaceGroup)).Children(func() {
				toggleexamples.Switch02(m)
			})
		}, 520, 180)
		defer tt.Close()

		if err := tt.Click("Green"); err != nil {
			t.Fatalf("click Green: %v", err)
		}
		if m.Colors[2].Peek() {
			t.Fatal("Switch02 Green did not toggle off")
		}
	})

	t.Run("Switch03", func(t *testing.T) {
		m := newToggleModel()
		defer m.Preference.Close()
		m.WrapLines.Set(false)
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Padding(theme.SpaceGroup)).Children(func() {
				toggleexamples.Switch03(m)
			})
		}, 320, 140)
		defer tt.Close()

		if err := tt.Click("Wrap lines"); err != nil {
			t.Fatalf("click Switch03: %v", err)
		}
		if !m.WrapLines.Peek() {
			t.Fatal("Switch03 did not toggle on")
		}
	})

	t.Run("Switch04", func(t *testing.T) {
		m := newToggleModel()
		defer m.Preference.Close()
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(440), style.Gap(theme.SpaceControl), style.Padding(theme.SpaceGroup)).Children(func() {
				toggleexamples.Switch04(m)
			})
		}, 480, 240)
		defer tt.Close()

		if err := tt.Click("Dark mode"); err != nil {
			t.Fatalf("click Dark mode: %v", err)
		}
		if !m.DarkMode.Peek() {
			t.Fatal("DarkMode did not toggle on")
		}
		if err := tt.Click("Push notifications"); err != nil {
			t.Fatalf("click Push notifications: %v", err)
		}
		if !m.PushAlerts.Peek() {
			t.Fatal("PushAlerts did not toggle on")
		}
	})

	t.Run("Switch05", func(t *testing.T) {
		m := newToggleModel()
		defer m.Preference.Close()
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Padding(theme.SpaceGroup)).Children(func() {
				toggleexamples.Switch05(m)
			})
		}, 360, 180)
		defer tt.Close()

		if err := tt.Click("Numeric state"); err != nil {
			t.Fatalf("click Numeric state: %v", err)
		}
		if !m.Numeric.Peek() {
			t.Fatal("Numeric switch did not toggle on")
		}
	})

	t.Run("Switch06", func(t *testing.T) {
		m := newToggleModel()
		defer m.Preference.Close()
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Padding(theme.SpaceGroup)).Children(func() {
				toggleexamples.Switch06(m)
			})
		}, 360, 140)
		defer tt.Close()

		if a, ok := tt.AccessByRole(ui.RoleSwitch, "Happy mood"); !ok || !a.Checked {
			t.Fatalf("initial mood switch = %+v, found %t", a, ok)
		}
		if err := tt.Click("Happy mood"); err != nil {
			t.Fatalf("click Switch06: %v", err)
		}
		if m.Mood.Peek() {
			t.Fatal("Switch06 did not toggle off")
		}
		if a, ok := tt.AccessByRole(ui.RoleSwitch, "Happy mood"); !ok || a.Checked {
			t.Fatalf("mood switch after click = %+v, found %t", a, ok)
		}
	})

	t.Run("Switch07", func(t *testing.T) {
		m := newToggleModel()
		defer m.Preference.Close()
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(440), style.Padding(theme.SpaceGroup)).Children(func() {
				toggleexamples.Switch07(m)
			})
		}, 480, 180)
		defer tt.Close()

		if err := tt.Click("Enable notifications"); err != nil {
			t.Fatalf("click Switch07: %v", err)
		}
		if m.Notifications.Peek() {
			t.Fatal("Switch07 did not toggle off")
		}
	})
}

func TestSettingSwitchExamplesSmoke(t *testing.T) {
	ui.TakeTurn(t)
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})

	t.Run("SettingSwitch01", func(t *testing.T) {
		m := newToggleModel()
		defer m.Preference.Close()
		var saved settings.PreferenceChange
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(440), style.Padding(theme.SpaceGroup)).Children(func() {
				toggleexamples.SettingSwitch01(m,
					func(change settings.PreferenceChange) { saved = change },
					func(settings.PreferenceRequest) {},
				)
			})
		}, 480, 200)
		defer tt.Close()

		if err := tt.Click("Enable notifications"); err != nil {
			t.Fatalf("click AutoSaveSwitch: %v", err)
		}
		if saved.Request == 0 || m.Preference.State != status.Saving {
			t.Fatalf("autosave did not start pending request: req=%+v state=%v", saved, m.Preference.State)
		}
		if !m.Preference.Receive(saved.PreferenceRequest, status.Confirmed, "Saved", "") {
			t.Fatal("Preference.Receive rejected active request")
		}
		tt.Frame()
		if m.Preference.State != status.Confirmed || !m.Preference.Stored {
			t.Fatalf("reconciled preference unexpected: state=%v stored=%v", m.Preference.State, m.Preference.Stored)
		}
	})

	t.Run("SettingSwitch02", func(t *testing.T) {
		m := newToggleModel()
		defer m.Preference.Close()
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(440), style.Padding(theme.SpaceGroup)).Children(func() {
				toggleexamples.SettingSwitch02(m)
			})
		}, 480, 180)
		defer tt.Close()

		if err := tt.Click("Share across devices"); err != nil {
			t.Fatalf("click SettingSwitch02: %v", err)
		}
		if !m.SyncDevices.Peek() {
			t.Fatal("SettingSwitch02 did not toggle on")
		}
	})

	t.Run("SettingSwitch03", func(t *testing.T) {
		m := newToggleModel()
		defer m.Preference.Close()
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(440), style.Padding(theme.SpaceGroup)).Children(func() {
				toggleexamples.SettingSwitch03(m)
			})
		}, 480, 180)
		defer tt.Close()

		acc, ok := tt.AccessByRole(ui.RoleSwitch, "Accept the terms of use")
		if !ok || !acc.Invalid {
			t.Fatalf("initial validation state: ok=%v acc=%+v", ok, acc)
		}
		if err := tt.Click("Accept the terms of use"); err != nil {
			t.Fatalf("click SettingSwitch03: %v", err)
		}
		acc, ok = tt.AccessByRole(ui.RoleSwitch, "Accept the terms of use")
		if !ok || acc.Invalid || !m.AcceptedTerms.Peek() {
			t.Fatalf("accepted validation state: ok=%v acc=%+v val=%v", ok, acc, m.AcceptedTerms.Peek())
		}
	})
}
