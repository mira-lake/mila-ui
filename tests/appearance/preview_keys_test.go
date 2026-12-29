package appearance_test

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	a "github.com/mira-lake/mila-ui/ui/appearance"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func settingsKeyboardWin(t *testing.T, f func()) *testkit.Harness {
	t.Helper()
	u := testkit.New(t, func() {
		ui.Column().Style(s.Size(s.Fill)).Children(func() {
			ui.Button("before")
			f()
			ui.Button("after")
		})
	}, testkit.WithSize(820, 840))
	u.SetLocale("en")
	u.Advance(time.Second)
	return u
}

func settingsKeyboardTo(t *testing.T, u *testkit.Harness, name string) {
	t.Helper()
	for range 65 {
		for _, x := range u.AccessAll() {
			if x.Focused && x.Name == name && !x.Disabled && !x.Offscreen {
				return
			}
		}
		u.Key(0, ui.KeyTab)
	}
	t.Fatalf("unreachable: %s", name)
}

func settingsKeyboardPanel(v *ui.Signal[a.SettingsValue]) {
	o := a.SettingsOptions{ViewportHeight: 470}
	o.OnThemeChange = func(z theme.AppearanceOptions) {
		x := v.Peek()
		x.Theme = z
		v.Set(x)
	}
	a.SettingsPanel(a.NewSettingsState(), v, o)
}

func TestOpeningFontPickerDoesNotConfirmDefault(t *testing.T) {
	x := a.SettingsValue{Zoom: 1}
	x.Theme.Typography.UIFont = "Atkinson Hyperlegible"
	v := ui.NewSignal(x)

	u := settingsKeyboardWin(t, func() {
		settingsKeyboardPanel(v)
	})
	settingsKeyboardTo(t, u, "Interface font")
	u.KeyPress(0, ui.KeyEnter)
	u.Advance(550 * time.Millisecond)

	if v.Peek() != x {
		t.Fatal("changed on open")
	}
	u.KeyRepeat(0, ui.KeyEnter)
	u.KeyRelease(0, ui.KeyEnter)

	if got := v.Peek().Theme.Typography.UIFont; got != x.Theme.Typography.UIFont {
		t.Fatalf("saved font=%q", got)
	}
}

func TestPreviewButtonsConsumeEnter(t *testing.T) {
	saved := 0

	u := settingsKeyboardWin(t, func() {
		ui.Shortcut(0, ui.KeyEnter, func() { saved++ })
		settingsKeyboardPanel(ui.NewSignal(a.SettingsValue{}))
	})

	settingsKeyboardTo(t, u, "Show")
	u.Key(0, ui.KeyEnter)
	u.Advance(time.Second)

	for _, name := range []string{"Primary", "Secondary"} {
		settingsKeyboardTo(t, u, name)
		saved = 0
		u.Key(0, ui.KeyEnter)
		if saved != 0 {
			t.Errorf("%s saves=%d", name, saved)
		}
	}
}
