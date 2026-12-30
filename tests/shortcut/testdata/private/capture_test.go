package shortcut

import (
	"errors"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/shortcutcore"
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

func TestPendingRowResetKeepsFocus(t *testing.T) {
	ui.TakeTurn(t)
	var state RecorderState
	panel := shortcutcore.PanelFor(&state)
	panel.Enabled = true
	value := ui.NewSignal(NewChord(ui.Ctrl, ui.KeyJ))
	calls := 0
	var source *ui.AsyncSource[*BindingIndex]
	tt := ui.NewTester(func() {
		bindings, supply := ui.NewAsyncSource[*BindingIndex]()
		source = supply
		ui.Column().Children(func() {
			Recorder(value, &state, RecorderOptions{BindingIndex: bindings.Get, ResetValue: func() Chord { return NewChord(ui.Ctrl, ui.KeyK) }})
			ui.Button("Reset row").OnClick(func() {
				panel.RequestReset(shortcutcore.RowReset{Valid: func() bool { return true }, Confirm: func(shortcutcore.Conflict, bool) { calls++ }})
			})
		})
	}, 480, 240)
	t.Cleanup(tt.Close)
	if err := tt.Focus("Reset row"); err != nil {
		t.Fatal(err)
	}
	for _, failed := range []bool{false, true} {
		if failed {
			source.Reject(errors.New("unavailable"))
			tt.Frame()
		}
		tt.Key(0, ui.KeyEnter)
		if !tt.Focused("Reset row") || calls != 0 || state.HasConflict() || value.Peek() != NewChord(ui.Ctrl, ui.KeyJ) {
			t.Fatalf("reset focused=%v calls=%d chord=%v", tt.Focused("Reset row"), calls, value.Peek())
		}
	}
	source.Resolve(IndexBindings(nil, nil))
	tt.Frame()
	tt.Key(0, ui.KeyEnter)
	if calls != 1 {
		t.Fatalf("reset calls=%d", calls)
	}
}

func TestBindingReadPropagatesHostPanic(t *testing.T) {
	failure := errors.New("binding callback")
	defer func() {
		if got := recover(); got != failure {
			t.Fatalf("host panic = %v", got)
		}
	}()
	appendActiveConflicts(nil, NewChord(ui.Ctrl, ui.KeyJ), "", "", RecorderOptions{
		Bindings: func() []Binding { panic(failure) },
	})
}
