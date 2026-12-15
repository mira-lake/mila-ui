package backdropexamples_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	backdropexamples "github.com/mira-lake/mila-ui/examples/backdrop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestBackdrop01Smoke(t *testing.T) {
	ui.TakeTurn(t)
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	model := &backdropexamples.Model{Dismissed: ui.NewSignal(false)}
	tt := ui.NewTester(func() {
		theme.AdoptAppearance(app)
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
			backdropexamples.Backdrop01(model, func() { ui.Text("Welcome") })
		})
	}, 480, 320)
	defer tt.Close()

	if !tt.HasText("Welcome") {
		t.Fatal("missing foreground welcome content")
	}
	model.Dismissed.Set(true)
	tt.Frame()
	tt.Advance(2 * time.Second)
	model.Dismissed.Set(false)
	tt.Frame()
	tt.Advance(2 * time.Second)
	if !tt.HasText("Welcome") {
		t.Fatal("foreground content missing after restore")
	}
}
