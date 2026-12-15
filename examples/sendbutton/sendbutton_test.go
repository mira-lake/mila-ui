package sendbuttonexamples_test

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	sendbuttonexamples "github.com/mira-lake/mila-ui/examples/sendbutton"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestSendButton01Smoke(t *testing.T) {
	ui.TakeTurn(t)
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	model := &sendbuttonexamples.Model{
		Draft:        ui.NewSignal("Summarize the diff"),
		Status:       ui.NewSignal(button.SendIdle),
		ReduceMotion: ui.NewSignal(false),
	}
	started, canceled, sent := 0, 0, 0
	tt := ui.NewTester(func() {
		theme.AdoptAppearance(app)
		ui.Row().Style(style.Gap(theme.SpaceGroup), style.Padding(theme.SpaceGroup)).Children(func() {
			sendbuttonexamples.SendButton01(
				model,
				func() { started++ },
				func() { canceled++ },
				func() { sent++ },
				func() {},
			)
		})
	}, 960, 640)
	defer tt.Close()
	tt.SetLocale("en")

	if err := tt.Click("Send"); err != nil {
		t.Fatalf("click Send: %v", err)
	}
	if started != 1 || model.Status.Peek() != button.SendSubmitting {
		t.Fatalf("after send: started=%d status=%v", started, model.Status.Peek())
	}

	model.Status.Set(button.SendStreaming)
	tt.Frame()
	if err := tt.Click("Stop"); err != nil {
		t.Fatalf("click Stop: %v", err)
	}
	if canceled != 1 || model.Status.Peek() != button.SendIdle {
		t.Fatalf("after stop: canceled=%d status=%v", canceled, model.Status.Peek())
	}
	if sent != 0 {
		t.Fatalf("unexpected secondary send count %d", sent)
	}
}
