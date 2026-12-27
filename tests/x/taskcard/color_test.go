package taskcard_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/taskcard"
)

func TestSentIconColorPreservesSelection(t *testing.T) {
	const body = "Keep the complete instruction"
	state := taskcard.NewState()
	state.SetExpanded(true)
	color := ui.NewSignal(s.RGB(20, 40, 60))
	h := testkit.New(t, func() {
		taskcard.Card(state, taskcard.Options{ToolName: prop.Str("Dispatch"), IconColor: color.Get,
			Attempt: taskcard.Attempt{Title: "Task", Instruction: body}})
	}, testkit.WithSize(440, 300), testkit.WithReduceMotion(true))
	r := h.MustFind(body)
	h.ClickCount(ui.Point{X: r.X + 10, Y: r.Y + 10}, 3)
	h.Key(ui.Cmd, ui.KeyA)
	h.Key(ui.Cmd, ui.KeyC)
	if h.Clipboard() != body {
		t.Fatal("could not select the original instruction")
	}
	h.SetClipboard("")
	made := h.Stats().Made
	color.Set(s.RGB(40, 60, 80))
	h.Frame()
	h.Frame()
	h.Key(ui.Cmd, ui.KeyC)
	if h.Clipboard() != body {
		t.Fatalf("icon color change lost selection, made %d nodes", h.Stats().Made-made)
	}
}

func TestSentIconColorKeepsContentMounted(t *testing.T) {
	state := taskcard.NewState()
	state.SetExpanded(true)
	color := ui.NewSignal(s.RGB(20, 40, 60))
	mounts := 0
	h := testkit.New(t, func() {
		taskcard.Card(state, taskcard.Options{ToolName: prop.Str("Dispatch"), IconColor: color.Get,
			Attempt: taskcard.Attempt{Title: "Task", Instruction: "Body"}, Content: func() { mounts++; ui.Text("Content") }})
	}, testkit.WithSize(440, 300), testkit.WithReduceMotion(true))
	h.MustFind("Content")
	color.Set(s.RGB(40, 60, 80))
	h.Frame()
	h.Frame()
	if mounts != 1 {
		t.Errorf("Content mounted %d times, want 1", mounts)
	}
}
