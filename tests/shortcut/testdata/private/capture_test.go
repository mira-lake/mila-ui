package shortcut

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestCaptureDrainsTrailingPress(t *testing.T) {
	ui.TakeTurn(t)
	for _, key := range []ui.Key{ui.KeyEscape, ui.KeyBackspace, ui.KeyJ} {
		var state RecorderState
		value := ui.NewSignal(NewChord(ui.Ctrl, ui.KeyB))
		tt := ui.NewTester(func() {
			Recorder(value, &state, RecorderOptions{
				Clearable: true,
				Bindings:  func() []Binding { return nil },
			})
		}, 480, 200)
		state.Start()
		tt.Frame()
		ctrl := state.mount.owner
		if !state.core.HandleRawKey(toCoreInputEvent(ui.InputEvent{Kind: ui.InputKeyDown, Code: ui.CodeKeyA, Mods: ui.Ctrl})) {
			t.Fatal("raw key rejected")
		}
		ctrl.observeInput(ui.InputEvent{Kind: ui.InputKeyDown, Key: key})
		ctrl.handleTriggerKey(ui.KeyEvent{Key: key})
		ctrl.handleTriggerKey(ui.KeyEvent{Key: ui.KeyDelete})
		tt.Frame()
		if value.Peek() != NewChord(ui.Ctrl, ui.KeyA) || state.Recording() {
			t.Errorf("after %v and Delete: value=%v recording=%v", key, value.Peek(), state.Recording())
		}
		tt.Close()
	}
}

func TestConfirmOncePerGeneration(t *testing.T) {
	ui.TakeTurn(t)
	var state RecorderState
	value := ui.NewSignal(Chord{})
	calls := 0
	tt := ui.NewTester(func() {
		Recorder(value, &state, RecorderOptions{ConflictFunc: func(Chord, string, string) *Conflict {
			calls++
			return &Conflict{ID: "open"}
		}})
	}, 480, 240)
	t.Cleanup(tt.Close)
	state.Start()
	tt.Frame()
	tt.Key(ui.Ctrl, ui.KeyK)
	if !state.HasConflict() {
		t.Fatal("missing conflict")
	}
	p := state.pendingUI
	before := calls
	for range 2 {
		state.confirmPending(p.ownerCtx, p.gen, RecorderOptions{}, func(uint64) bool { return true })
	}
	tt.Frame()
	if calls != before+1 {
		t.Errorf("confirmation lookups = %d, want 1", calls-before)
	}
	if value.Peek() != NewChord(ui.Ctrl, ui.KeyK) {
		t.Fatal("confirmation did not commit")
	}
}

func TestCancelButtonDuringLookup(t *testing.T) {
	ui.TakeTurn(t)
	var state RecorderState
	value := ui.NewSignal(Chord{})
	tt := ui.NewTester(func() {
		Recorder(value, &state, RecorderOptions{Bindings: func() []Binding { return nil }})
	}, 480, 200)
	t.Cleanup(tt.Close)
	tt.SetLocale("en")
	state.Start()
	tt.Frame()
	btn, ok := tt.AccessByRole(ui.RoleButton, "Cancel recording")
	if !ok {
		t.Fatal("missing cancel button")
	}
	ctrl := state.mount.owner
	ctrl.observeInput(ui.InputEvent{Kind: ui.InputKeyDown, Key: ui.KeyK, Mods: ui.Ctrl})
	ctrl.handleTriggerKey(ui.KeyEvent{Key: ui.KeyK, Mods: ui.Ctrl})
	if !state.Recording() || state.core.CanCompleteCapture() {
		t.Error("expected a busy recorder")
	}
	tt.ClickAt(btn.Bounds.Center())
	tt.Frame()
	if state.Recording() || state.HasConflict() || !value.Peek().IsZero() {
		t.Fatalf("cancel during lookup wrote %v", value.Peek())
	}
}
