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

func TestPhysicalFallbackRepeatSwallowedAfterCapture(t *testing.T) {
	ui.TakeTurn(t)
	cases := []struct {
		name     string
		physical ui.Key
		code     ui.KeyCode
		wantKey  ui.Key
	}{
		{name: "physical-key", physical: ui.KeyK, wantKey: ui.KeyK},
		{name: "hid-code", code: ui.CodeNumpadAdd, wantKey: ui.KeyEqual},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var state RecorderState
			value := ui.NewSignal(Chord{})
			tt := ui.NewTester(func() {
				Recorder(value, &state, RecorderOptions{})
			}, 480, 200)
			t.Cleanup(tt.Close)

			state.Start()
			tt.Frame()
			ctrl := state.mount.owner

			press := ui.InputEvent{Kind: ui.InputKeyDown, Key: ui.KeyUnknown, Physical: tc.physical, Code: tc.code, Mods: ui.Ctrl}
			ctrl.observeInput(press)
			if !ctrl.handleTriggerKey(ui.KeyEvent{Key: ui.KeyUnknown, Physical: tc.physical, Code: tc.code, Mods: ui.Ctrl}) {
				t.Fatal("initial raw fallback key was not consumed")
			}
			tt.Frame()
			if state.Recording() || value.Peek() != NewChord(ui.Ctrl, tc.wantKey) {
				t.Fatalf("capture failed: recording=%t value=%v want=%v", state.Recording(), value.Peek(), NewChord(ui.Ctrl, tc.wantKey))
			}

			// Held repeat after recording finishes must be swallowed.
			repeatIn := press
			repeatIn.Repeat = true
			ctrl.observeInput(repeatIn)
			if !ctrl.handleTriggerKey(ui.KeyEvent{Key: ui.KeyUnknown, Physical: tc.physical, Code: tc.code, Mods: ui.Ctrl, Repeat: true}) {
				t.Fatal("post-capture repeat for physical/HID fallback key leaked")
			}

			// Key release clears handledKey so a later repeat or fresh press passes through normally.
			ctrl.observeInput(ui.InputEvent{Kind: ui.InputKeyUp, Key: ui.KeyUnknown, Physical: tc.physical, Code: tc.code, Mods: ui.Ctrl})
			ctrl.observeInput(press)
			if ctrl.handleTriggerKey(ui.KeyEvent{Key: ui.KeyUnknown, Physical: tc.physical, Code: tc.code, Mods: ui.Ctrl}) {
				t.Fatal("fresh press after key-up was unexpectedly swallowed")
			}
			ctrl.observeInput(repeatIn)
			if ctrl.handleTriggerKey(ui.KeyEvent{Key: ui.KeyUnknown, Physical: tc.physical, Code: tc.code, Mods: ui.Ctrl, Repeat: true}) {
				t.Fatal("repeat after key-up and fresh press was unexpectedly swallowed")
			}

			// Capture again and verify fresh non-repeat keydown recovers even if key-up happened outside window.
			state.Start()
			tt.Frame()
			ctrl.observeInput(press)
			if !ctrl.handleTriggerKey(ui.KeyEvent{Key: ui.KeyUnknown, Physical: tc.physical, Code: tc.code, Mods: ui.Ctrl}) {
				t.Fatal("second raw fallback capture failed")
			}
			tt.Frame()
			ctrl.observeInput(press)
			if ctrl.handleTriggerKey(ui.KeyEvent{Key: ui.KeyUnknown, Physical: tc.physical, Code: tc.code, Mods: ui.Ctrl, Repeat: true}) {
				t.Fatal("repeat after fresh press without prior key-up remained swallowed")
			}
		})
	}

	// Held repeat during in-flight conflict lookup or after ModifierRequired must not leak either.
	t.Run("repeat-while-still-recording", func(t *testing.T) {
		var state RecorderState
		value := ui.NewSignal(Chord{})
		tt := ui.NewTester(func() {
			Recorder(value, &state, RecorderOptions{
				AllowSingleKey: false,
				Bindings:       func() []Binding { return nil },
			})
		}, 480, 200)
		t.Cleanup(tt.Close)

		state.Start()
		tt.Frame()
		ctrl := state.mount.owner

		// Bare physical fallback key triggers NoticeModifierRequired while staying in recording mode.
		bare := ui.InputEvent{Kind: ui.InputKeyDown, Key: ui.KeyUnknown, Physical: ui.KeyK}
		ctrl.observeInput(bare)
		if !ctrl.handleTriggerKey(ui.KeyEvent{Key: ui.KeyUnknown, Physical: ui.KeyK}) {
			t.Fatal("bare physical key not consumed")
		}
		if !state.Recording() || state.Notice() != NoticeModifierRequired {
			t.Fatalf("expected NoticeModifierRequired while recording, rec=%t notice=%v", state.Recording(), state.Notice())
		}
		bareRep := bare
		bareRep.Repeat = true
		ctrl.observeInput(bareRep)
		if !ctrl.handleTriggerKey(ui.KeyEvent{Key: ui.KeyUnknown, Physical: ui.KeyK, Repeat: true}) {
			t.Fatal("repeat after bare physical fallback key leaked while still recording")
		}

		// Modified physical fallback key starts async conflict check; repeat before flush must be swallowed.
		ctrl.observeInput(ui.InputEvent{Kind: ui.InputKeyUp, Key: ui.KeyUnknown, Physical: ui.KeyK})
		mod := ui.InputEvent{Kind: ui.InputKeyDown, Key: ui.KeyUnknown, Physical: ui.KeyK, Mods: ui.Ctrl}
		ctrl.observeInput(mod)
		if !ctrl.handleTriggerKey(ui.KeyEvent{Key: ui.KeyUnknown, Physical: ui.KeyK, Mods: ui.Ctrl}) {
			t.Fatal("modified physical key not consumed")
		}
		modRep := mod
		modRep.Repeat = true
		ctrl.observeInput(modRep)
		if !ctrl.handleTriggerKey(ui.KeyEvent{Key: ui.KeyUnknown, Physical: ui.KeyK, Mods: ui.Ctrl, Repeat: true}) {
			t.Fatal("repeat during pending conflict lookup leaked")
		}
	})
}

func TestRequestResetRevalidatesAfterConflictFunc(t *testing.T) {
	ui.TakeTurn(t)
	for _, mode := range []string{"reset-with-conflict", "reset-no-conflict", "invalid-reset", "rebind-id", "disable", "disable-no-conflict", "unmount", "unmount-no-conflict"} {
		t.Run(mode, func(t *testing.T) {
			var state RecorderState
			panel := shortcutcore.PanelFor(&state)
			panel.Enabled = true

			value := ui.NewSignal(NewChord(ui.Ctrl, ui.KeyJ))
			bindingID := ui.NewSignal("open")
			disabled := ui.NewSignal(false)
			mounted := ui.NewSignal(true)
			valid := true
			confirmCalls := 0
			var ctrl *recorderController
			var recEl ui.Element

			tt := ui.NewTester(func() {
				ui.Column().Children(func() {
					ui.Show(mounted.Get, func() {
						recEl = Recorder(value, &state, RecorderOptions{
							BindingID:  bindingID.Get,
							ResetValue: func() Chord { return NewChord(ui.Ctrl, ui.KeyK) },
							ConflictFunc: func(Chord, string, string) *Conflict {
								switch mode {
								case "reset-with-conflict":
									state.Reset()
									return &Conflict{ID: "other", Label: "Other"}
								case "reset-no-conflict":
									state.Reset()
									return nil
								case "invalid-reset":
									valid = false
									return &Conflict{ID: "other", Label: "Other"}
								case "rebind-id":
									bindingID.Set("different")
									return &Conflict{ID: "other", Label: "Other"}
								case "disable":
									disabled.Set(true)
									return &Conflict{ID: "other", Label: "Other"}
								case "disable-no-conflict":
									recEl.Disabled(true)
									return nil
								case "unmount":
									mounted.Set(false)
									return &Conflict{ID: "other", Label: "Other"}
								case "unmount-no-conflict":
									recEl.Remove()
									return nil
								}
								return nil
							},
						}).Disabled(disabled)
					})
					ui.Button("Reset row").OnClick(func() {
						panel.RequestReset(shortcutcore.RowReset{
							Valid: func() bool { return valid },
							Confirm: func(shortcutcore.Conflict, bool) {
								confirmCalls++
							},
						})
					})
					ui.Button("Other").OnClick(func() {})
				})
			}, 480, 240)
			t.Cleanup(tt.Close)
			tt.Frame()
			ctrl = state.mount.owner
			if err := tt.Focus("Reset row"); err != nil {
				t.Fatal(err)
			}

			tt.Key(0, ui.KeyEnter)
			tt.Frame()

			if confirmCalls != 0 {
				t.Fatalf("%s: Confirm ran despite re-entrant invalidation: calls=%d", mode, confirmCalls)
			}
			if state.HasConflict() || ctrl.defaultState.HasConflict() || ctrl.defaultState.pendingUI != nil {
				t.Fatalf("%s: polluted conflict state: stateHas=%t defaultHas=%t defaultPending=%v",
					mode, state.HasConflict(), ctrl.defaultState.HasConflict(), ctrl.defaultState.pendingUI)
			}
			if ctrl.trigger.Valid() && ui.Untrack(ctrl.trigger.Focused) {
				t.Fatalf("%s: trigger unexpectedly stole focus after re-entrant invalidation", mode)
			}
		})
	}
}

func TestRequestResetRevalidatesBatchedSignalsAndSessionGeneration(t *testing.T) {
	ui.TakeTurn(t)
	type resetCase struct {
		name   string
		source string // "reset-value", "conflict", "blur"
		action string // "disable-signal", "unmount-signal", "cancel", "start", "focus-other"
	}
	cases := []resetCase{
		{name: "reset-value/disable-signal", source: "reset-value", action: "disable-signal"},
		{name: "reset-value/unmount-signal", source: "reset-value", action: "unmount-signal"},
		{name: "reset-value/cancel", source: "reset-value", action: "cancel"},
		{name: "reset-value/start", source: "reset-value", action: "start"},
		{name: "reset-value/focus-other", source: "reset-value", action: "focus-other"},
		{name: "reset-value/focus-other-with-conflict", source: "reset-value", action: "focus-other-with-conflict"},
		{name: "conflict/disable-signal", source: "conflict", action: "disable-signal"},
		{name: "conflict/unmount-signal", source: "conflict", action: "unmount-signal"},
		{name: "conflict/cancel", source: "conflict", action: "cancel"},
		{name: "conflict/start", source: "conflict", action: "start"},
		{name: "conflict/focus-other", source: "conflict", action: "focus-other"},
		{name: "blur/disable-signal", source: "blur", action: "disable-signal"},
		{name: "blur/unmount-signal", source: "blur", action: "unmount-signal"},
		{name: "blur/cancel", source: "blur", action: "cancel"},
		{name: "blur/start", source: "blur", action: "start"},
		{name: "blur/focus-other", source: "blur", action: "focus-other"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var state RecorderState
			panel := shortcutcore.PanelFor(&state)
			panel.Enabled = true

			value := ui.NewSignal(NewChord(ui.Ctrl, ui.KeyJ))
			disabled := ui.NewSignal(false)
			mounted := ui.NewSignal(true)
			confirmCalls := 0
			armed := false
			var otherBtn ui.Element

			mutate := func() {
				switch tc.action {
				case "disable-signal":
					disabled.Set(true)
				case "unmount-signal":
					mounted.Set(false)
				case "cancel":
					state.Cancel()
				case "start":
					state.Start()
				case "focus-other", "focus-other-with-conflict":
					otherBtn.Focus()
				}
			}

			tt := ui.NewTester(func() {
				ui.Column().Children(func() {
					ui.Show(mounted.Get, func() {
						Recorder(value, &state, RecorderOptions{
							BindingID: func() string { return "open" },
							ResetValue: func() Chord {
								if armed && tc.source == "reset-value" {
									mutate()
								}
								return NewChord(ui.Ctrl, ui.KeyK)
							},
							ConflictFunc: func(Chord, string, string) *Conflict {
								if armed && tc.source == "conflict" {
									mutate()
								}
								if armed && tc.action == "focus-other-with-conflict" {
									return &Conflict{ID: "other", Label: "Other"}
								}
								return nil
							},
						}).Disabled(disabled)
					})
					resetBtn := ui.Button("Reset row")
					resetBtn.OnFocus(func(in bool) {
						if !in && armed && tc.source == "blur" {
							mutate()
						}
					})
					resetBtn.OnClick(func() {
						var focusKept func() bool
						if resetBtn.Valid() && ui.Untrack(resetBtn.Focused) {
							focusKept = func() bool { return resetBtn.Valid() && ui.Untrack(resetBtn.Focused) }
						}
						panel.RequestReset(shortcutcore.RowReset{
							Valid:     func() bool { return true },
							FocusKept: focusKept,
							Confirm: func(shortcutcore.Conflict, bool) {
								confirmCalls++
							},
						})
					})
					otherBtn = ui.Button("Other")
				})
			}, 480, 240)
			t.Cleanup(tt.Close)
			tt.Frame()
			ctrl := state.mount.owner
			if err := tt.Focus("Reset row"); err != nil {
				t.Fatal(err)
			}

			armed = true
			tt.Key(0, ui.KeyEnter)
			tt.Frame()

			if confirmCalls != 0 {
				t.Fatalf("%s: Confirm ran %d times despite invalidation", tc.name, confirmCalls)
			}
			if state.HasConflict() || ctrl.defaultState.HasConflict() {
				t.Fatalf("%s: unexpected conflict state after invalidation", tc.name)
			}
			if (tc.action == "focus-other" || tc.action == "focus-other-with-conflict") && !tt.Focused("Other") {
				t.Fatalf("%s: focus did not remain on Other", tc.name)
			}
			if tc.source != "blur" && tc.action != "start" && ctrl.trigger.Valid() && ui.Untrack(ctrl.trigger.Focused) {
				t.Fatalf("%s: trigger unexpectedly took focus after invalidation", tc.name)
			}
		})
	}
}
