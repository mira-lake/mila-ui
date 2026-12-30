package sendbuttonexamples_test

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	sendbuttonexamples "github.com/mira-lake/mila-ui/examples/sendbutton"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/sendbutton"
)

func TestSendButton01Smoke(t *testing.T) {
	ui.TakeTurn(t)
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	model := &sendbuttonexamples.Model{
		Draft:        ui.NewSignal("Summarize the diff"),
		Status:       ui.NewSignal(sendbutton.Idle),
		ReduceMotion: ui.NewSignal(false),
	}
	started, canceled, sent, stopped := 0, 0, 0, 0
	tt := ui.NewTester(func() {
		theme.AdoptAppearance(app)
		ui.Row().Style(style.Gap(theme.SpaceGroup), style.Padding(theme.SpaceGroup)).Children(func() {
			sendbuttonexamples.SendButton01(
				model,
				func() { started++ },
				func() { canceled++ },
				func() { sent++ },
				func() { stopped++ },
			)
		})
	}, 960, 640)
	defer tt.Close()
	tt.SetLocale("en")

	if err := tt.Click("Send"); err != nil {
		t.Fatalf("click Send: %v", err)
	}
	if started != 1 || model.Status.Peek() != sendbutton.Submitting {
		t.Fatalf("after send: started=%d status=%v", started, model.Status.Peek())
	}

	var buttons []ui.AccessInfo
	for _, node := range tt.AccessAll() {
		if node.Role == ui.RoleButton {
			buttons = append(buttons, node)
		}
	}
	if len(buttons) != 2 {
		t.Fatalf("expected 2 send buttons, got %d: %+v", len(buttons), buttons)
	}
	secondary := buttons[1].Bounds.Center()
	tt.ClickAt(secondary)
	if sent != 0 {
		t.Fatalf("secondary button dispatched send while submitting: sent=%d", sent)
	}

	model.Status.Set(sendbutton.Streaming)
	tt.Frame()
	tt.ClickAt(secondary)
	if stopped != 1 || sent != 0 {
		t.Fatalf("secondary button during streaming: stopped=%d sent=%d, want 1/0", stopped, sent)
	}

	if err := tt.Click("Stop"); err != nil {
		t.Fatalf("click Stop: %v", err)
	}
	if canceled != 1 || model.Status.Peek() == sendbutton.Idle {
		t.Fatalf("after stop: canceled=%d status=%v", canceled, model.Status.Peek())
	}
	model.Status.Set(sendbutton.Idle)
	tt.Frame()
	if err := tt.Click("Send"); err != nil || started != 2 {
		t.Fatalf("send after receipt: started=%d err=%v", started, err)
	}
	if sent != 0 {
		t.Fatalf("unexpected secondary send count %d", sent)
	}
}
