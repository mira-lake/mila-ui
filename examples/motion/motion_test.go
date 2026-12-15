package motionexamples_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	motionexamples "github.com/mira-lake/mila-ui/examples/motion"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestMorphIcon01Smoke(t *testing.T) {
	ui.TakeTurn(t)
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	open := ui.NewSignal(false)
	playing := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		theme.AdoptAppearance(app)
		ui.Row().Style(style.Gap(theme.SpaceControl), style.Padding(theme.SpaceGroup)).Children(func() {
			motionexamples.MorphIcon01(open, playing)
		})
	}, 420, 160)
	defer tt.Close()

	if err := tt.Click("Toggle playback"); err != nil {
		t.Fatalf("click Toggle playback: %v", err)
	}
	if !playing.Peek() || !tt.HasText("Stop") {
		t.Fatalf("playing=%v hasStop=%v", playing.Peek(), tt.HasText("Stop"))
	}
}

func TestPageTransition01Smoke(t *testing.T) {
	ui.TakeTurn(t)
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	model := &motionexamples.PageTransitionModel{Page: ui.NewSignal("conversation")}
	tt := ui.NewTester(func() {
		theme.AdoptAppearance(app)
		ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
			motionexamples.PageTransition01(
				model,
				func() { ui.Text("Conversation view") },
				func() { ui.Text("Changes view") },
			)
		})
	}, 480, 240)
	defer tt.Close()

	if !tt.HasText("Conversation view") {
		t.Fatal("missing initial conversation page")
	}
	model.Page.Set("changes")
	tt.Frame()
	tt.Advance(500 * time.Millisecond)
	if !tt.HasText("Changes view") {
		t.Fatal("missing transitioned changes page")
	}
}

func TestPanelReveal01Smoke(t *testing.T) {
	ui.TakeTurn(t)
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	model := &motionexamples.PanelRevealModel{Open: ui.NewSignal(true)}
	tt := ui.NewTester(func() {
		theme.AdoptAppearance(app)
		motionexamples.PanelReveal01(
			model,
			func() { ui.Text("Main workspace") },
			func() { ui.Text("Inspector panel") },
		)
	}, 640, 280)
	defer tt.Close()

	if !tt.HasText("Main workspace") || !tt.HasText("Inspector panel") {
		t.Fatalf("missing workspace or inspector text: %v", tt.Texts())
	}
	model.Open.Set(false)
	tt.Frame()
	tt.Advance(400 * time.Millisecond)
	if tt.HasText("Inspector panel") {
		t.Fatal("closed inspector still visible")
	}
}

func TestReversibleAction01Smoke(t *testing.T) {
	ui.TakeTurn(t)
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	var undo button.UndoButtonState
	defer undo.Close()
	committed := uint64(0)
	tt := ui.NewTester(func() {
		theme.AdoptAppearance(app)
		ui.Column().Style(style.Width(style.Fill), style.Padding(theme.SpaceGroup)).Children(func() {
			motionexamples.ReversibleAction01(&undo, func(ticket uint64) {
				committed = ticket
				undo.Complete(ticket, nil)
			})
		})
	}, 540, 140)
	defer tt.Close()

	if err := tt.Click("Archive"); err != nil {
		t.Fatalf("click Archive: %v", err)
	}
	if undo.Phase() != button.UndoPending {
		t.Fatalf("phase = %v, want UndoPending", undo.Phase())
	}
	tt.Advance(2600 * time.Millisecond)
	if committed == 0 {
		t.Fatal("OnCommit did not fire")
	}
	tt.Advance(time.Second)
	if !undo.Settled() {
		t.Fatal("undo did not settle")
	}
}

func TestTextMotion01Smoke(t *testing.T) {
	ui.TakeTurn(t)
	app := theme.NewAppearance(theme.AppearanceOptions{Mode: theme.AppearanceLight})
	model := &motionexamples.TextMotionModel{
		ReplayCount: ui.NewSignal(0),
		Busy:        ui.NewSignal(false),
		StatusLabel: ui.NewSignal("Ready"),
		Count:       ui.NewSignal(1284),
	}
	tt := ui.NewTester(func() {
		theme.AdoptAppearance(app)
		ui.Column().Style(style.Gap(theme.SpaceControl), style.Padding(theme.SpaceGroup)).Children(func() {
			motionexamples.TextMotion01(model)
		})
	}, 600, 260)
	defer tt.Close()

	tt.Advance(time.Second)
	if !tt.HasText("1284") || !tt.HasText("Ready") {
		t.Fatalf("missing text motion readouts: %v", tt.Texts())
	}
	model.Count.Set(1294)
	tt.Frame()
	tt.Advance(2 * time.Second)
	if !tt.HasText("1294") {
		t.Fatalf("numeric text did not settle at 1294: %v", tt.Texts())
	}
}
