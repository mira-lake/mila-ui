package settingsexamples_test

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	settingsexamples "github.com/mira-lake/mila-ui/examples/settings"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestSettings03Smoke(t *testing.T) {
	ui.TakeTurn(t)
	model := settingsexamples.NewModel()
	tt := ui.NewTester(func() {
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Overflow(style.Scroll), style.Padding(theme.SpaceGroup)).Children(func() {
			settingsexamples.Settings03(model)
		})
	}, 960, 720)
	defer tt.Close()
	tt.SetLocale("en")
	tt.Frame()

	if err := tt.Click("Moon bright"); err != nil {
		t.Fatalf("click Moon bright: %v", err)
	}
	if got := model.Value.Peek().Theme.Mode; got != theme.AppearanceLight {
		t.Fatalf("theme mode = %v, want AppearanceLight", got)
	}
	tt.Key(ui.Cmd, ui.KeyEqual)
	if got := model.Value.Peek().Zoom; got <= 1 {
		t.Fatalf("Cmd+= zoom = %v, want > 1", got)
	}
	tt.Key(ui.Cmd, ui.Key0)
	if got := model.Value.Peek().Zoom; got != 1 {
		t.Fatalf("Cmd+0 zoom = %v, want 1", got)
	}
}
