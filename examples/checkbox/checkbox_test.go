package checkboxexamples_test

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	checkboxexamples "github.com/mira-lake/mila-ui/examples/checkbox"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func newCheckboxModel() *checkboxexamples.Model {
	return &checkboxexamples.Model{
		ShowLineNumbers: ui.NewSignal(true),
		LockedOn:        ui.NewSignal(true),
		LockedOff:       ui.NewSignal(false),
		DesktopAlerts:   ui.NewSignal(true),
		Colors: [5]*ui.Signal[bool]{
			ui.NewSignal(true),
			ui.NewSignal(true),
			ui.NewSignal(true),
			ui.NewSignal(true),
			ui.NewSignal(true),
		},
		Favorite:     ui.NewSignal(true),
		Bookmark:     ui.NewSignal(false),
		Mail:         ui.NewSignal(true),
		Desktop:      ui.NewSignal(false),
		Mention:      ui.NewSignal(false),
		SystemLocked: ui.NewSignal(true),
	}
}

func newCardModel() *checkboxexamples.CardModel {
	return &checkboxexamples.CardModel{
		Desktop: ui.NewSignal(true),
		Email:   ui.NewSignal(true),
		Mobile:  ui.NewSignal(false),
	}
}

func TestCheckboxExamplesSmoke(t *testing.T) {
	ui.TakeTurn(t)
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})

	t.Run("Checkbox01", func(t *testing.T) {
		m := newCheckboxModel()
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Gap(theme.SpaceControl), style.Padding(theme.SpaceGroup)).Children(func() {
				checkboxexamples.Checkbox01(m)
			})
		}, 480, 240)
		defer tt.Close()

		if err := tt.Click("Show line numbers"); err != nil {
			t.Fatalf("click Show line numbers: %v", err)
		}
		if m.ShowLineNumbers.Peek() {
			t.Fatal("ShowLineNumbers did not toggle off")
		}
		if acc, ok := tt.AccessByRole(ui.RoleCheckBox, "Checked and locked"); !ok || !acc.Checked || !acc.Disabled {
			t.Fatalf("locked-on checkbox state: ok=%v acc=%+v", ok, acc)
		}
		if acc, ok := tt.AccessByRole(ui.RoleCheckBox, "Unchecked and locked"); !ok || acc.Checked || !acc.Disabled {
			t.Fatalf("locked-off checkbox state: ok=%v acc=%+v", ok, acc)
		}
	})

	t.Run("Checkbox02", func(t *testing.T) {
		m := newCheckboxModel()
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(420), style.Padding(theme.SpaceGroup)).Children(func() {
				checkboxexamples.Checkbox02(m)
			})
		}, 480, 200)
		defer tt.Close()

		if err := tt.Click("Enable desktop notifications"); err != nil {
			t.Fatalf("click descriptive checkbox: %v", err)
		}
		if m.DesktopAlerts.Peek() {
			t.Fatal("DesktopAlerts did not toggle off")
		}
	})

	t.Run("Checkbox03", func(t *testing.T) {
		m := newCheckboxModel()
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(480), style.Padding(theme.SpaceGroup)).Children(func() {
				checkboxexamples.Checkbox03(m)
			})
		}, 520, 200)
		defer tt.Close()

		if err := tt.Click("Green"); err != nil {
			t.Fatalf("click Green: %v", err)
		}
		if m.Colors[2].Peek() {
			t.Fatal("Green color checkbox did not toggle off")
		}
	})

	t.Run("Checkbox04", func(t *testing.T) {
		m := newCheckboxModel()
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Padding(theme.SpaceGroup)).Children(func() {
				checkboxexamples.Checkbox04(m)
			})
		}, 400, 160)
		defer tt.Close()

		if err := tt.Click("Bookmark"); err != nil {
			t.Fatalf("click Bookmark: %v", err)
		}
		if !m.Bookmark.Peek() {
			t.Fatal("Bookmark icon checkbox did not toggle on")
		}
	})

	t.Run("CheckboxGroup01", func(t *testing.T) {
		m := newCheckboxModel()
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(520), style.Padding(theme.SpaceGroup)).Children(func() {
				checkboxexamples.CheckboxGroup01(m)
			})
		}, 560, 240)
		defer tt.Close()

		if err := tt.Click("Select all editable notification channels"); err != nil {
			t.Fatalf("click select-all: %v", err)
		}
		if !m.Mail.Peek() || !m.Desktop.Peek() || !m.SystemLocked.Peek() {
			t.Fatalf("select-all did not check editable items: mail=%v desktop=%v locked=%v",
				m.Mail.Peek(), m.Desktop.Peek(), m.SystemLocked.Peek())
		}
	})

	t.Run("CheckboxGroup02", func(t *testing.T) {
		m := newCheckboxModel()
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Column().Style(style.Width(520), style.Padding(theme.SpaceGroup)).Children(func() {
				checkboxexamples.CheckboxGroup02(m)
			})
		}, 560, 320)
		defer tt.Close()

		if err := tt.Click("Select all editable notification preferences"); err != nil {
			t.Fatalf("click nested parent: %v", err)
		}
		if !m.Mail.Peek() || !m.Desktop.Peek() || !m.Mention.Peek() || !m.SystemLocked.Peek() {
			t.Fatalf("nested parent did not check descendants: mail=%v desktop=%v mention=%v locked=%v",
				m.Mail.Peek(), m.Desktop.Peek(), m.Mention.Peek(), m.SystemLocked.Peek())
		}
	})
}

func TestCheckboxCardsExamplesSmoke(t *testing.T) {
	ui.TakeTurn(t)
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})

	for _, tc := range []struct {
		name string
		view func(*checkboxexamples.CardModel)
		lock bool
	}{
		{"CheckboxCards01", checkboxexamples.CheckboxCards01, false},
		{"CheckboxCards02", checkboxexamples.CheckboxCards02, false},
		{"CheckboxCards03", checkboxexamples.CheckboxCards03, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := newCardModel()
			tt := ui.NewTester(func() {
				theme.AdoptAppearance(app)
				ui.Column().Style(style.Width(680), style.Padding(theme.SpaceGroup)).Children(func() {
					tc.view(m)
				})
			}, 720, 420)
			defer tt.Close()

			if err := tt.Click("Desktop notifications"); err != nil {
				t.Fatalf("click Desktop notifications: %v", err)
			}
			if m.Desktop.Peek() {
				t.Fatal("Desktop card did not toggle off")
			}
			if tc.lock {
				if acc, ok := tt.AccessByRole(ui.RoleCheckBox, "Mobile push"); !ok || !acc.Disabled {
					t.Fatalf("unavailable Mobile push card: ok=%v acc=%+v", ok, acc)
				}
			}
		})
	}
}
