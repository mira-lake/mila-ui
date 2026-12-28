package actionclusterexamples_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	actionclusterexamples "github.com/mira-lake/mila-ui/examples/actioncluster"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestActionClusterExamplesSmoke(t *testing.T) {
	ui.TakeTurn(t)
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})

	t.Run("ActionCluster-01", func(t *testing.T) {
		model := &actionclusterexamples.FanModel{Open: ui.NewSignal(false)}
		got := ""
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Box().Style(style.Width(style.Fill), style.Height(style.Fill), style.Align(style.Center), style.Justify(style.Center)).Children(func() {
				actionclusterexamples.ActionCluster01(model, func(id string) { got = id })
			})
		}, 480, 320)
		defer tt.Close()

		if err := tt.Click("Quick actions"); err != nil {
			t.Fatalf("click Quick actions: %v", err)
		}
		if !model.Open.Peek() {
			t.Fatal("fan cluster did not open")
		}
		// Items accept presses only once revealed; let the fan finish expanding.
		tt.Advance(time.Second)
		if err := tt.Click("New file"); err != nil {
			t.Fatalf("click New file: %v", err)
		}
		if got != "new-file" {
			t.Fatalf("selected = %q, want new-file", got)
		}
	})

	t.Run("ActionCluster-02", func(t *testing.T) {
		model := &actionclusterexamples.CornerModel{
			Open:        ui.NewSignal(false),
			NoteVisible: ui.NewSignal(false),
			TermVisible: ui.NewSignal(false),
		}
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Box().Style(style.Width(style.Fill), style.Height(style.Fill), style.Align(style.Center), style.Justify(style.Center)).Children(func() {
				actionclusterexamples.ActionCluster02(model, func(id string) {
					if id == "note" {
						model.NoteVisible.Set(!model.NoteVisible.Peek())
					}
				})
			})
		}, 480, 320)
		defer tt.Close()

		if err := tt.Click("Quick tools"); err != nil {
			t.Fatalf("click Quick tools: %v", err)
		}
		tt.Key(0, ui.Key1)
		if !model.NoteVisible.Peek() {
			t.Fatal("shortcut 1 did not toggle note visibility")
		}
	})

	t.Run("ActionCluster-03", func(t *testing.T) {
		model := &actionclusterexamples.RailModel{
			HeaderOpen: ui.NewSignal(false),
			Compact:    ui.NewSignal(true),
			Refresh:    ui.NewSignal(false),
			KeepAlive:  ui.NewSignal(false),
			BotOpen:    ui.NewSignal(false),
			BotBuildOn: ui.NewSignal(true),
			BotTestOn:  ui.NewSignal(false),
			BotAlertOn: ui.NewSignal(false),
		}
		tt := ui.NewTester(func() {
			theme.AdoptAppearance(app)
			ui.Row().Style(style.Width(style.Fill), style.Height(style.Fill), style.Align(style.Center), style.Justify(style.SpaceAround)).Children(func() {
				actionclusterexamples.ActionCluster03(model, func(string) {}, func(string) {})
			})
		}, 640, 360)
		defer tt.Close()

		if _, ok := tt.AccessNamed("Session tools"); !ok {
			t.Fatal("missing Session tools trigger")
		}
		if _, ok := tt.AccessNamed("Guard bots"); !ok {
			t.Fatal("missing Guard bots trigger")
		}
	})
}
