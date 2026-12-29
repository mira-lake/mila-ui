package shortcut

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/shortcutcore"
)

func TestDuplicateRecorderPreservesPanelOwner(t *testing.T) {
	ui.TakeTurn(t)
	var state RecorderState
	panel := shortcutcore.PanelFor(&state)
	panel.Enabled = true
	value := ui.NewSignal(Chord{})
	duplicate := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		Recorder(value, &state, RecorderOptions{})
		ui.Show(duplicate, func() { Recorder(value, &state, RecorderOptions{}) })
	}, 640, 360)
	defer tt.Close()
	owner := state.mount.owner.trigger
	if !owner.Valid() || panel.Trigger != owner {
		t.Fatal("missing owner trigger")
	}
	duplicate.Set(true)
	tt.Frame()
	if panel.Trigger != owner {
		t.Error("duplicate replaced owner trigger")
	}
	duplicate.Set(false)
	tt.Frame()
	if panel.Trigger != owner {
		t.Fatal("duplicate cleanup cleared owner trigger")
	}
}
