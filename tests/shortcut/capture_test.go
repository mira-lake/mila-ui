package shortcut_test

import (
	"runtime"
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/shortcut"
)

func TestRecorderCompositionAtKeyDown(t *testing.T) {
	type event func(*testkit.Harness)
	compose := func(h *testkit.Harness) { h.Compose("ni", 2) }
	end := func(h *testkit.Harness) { h.Compose("", 0) }
	commit := func(h *testkit.Harness) { h.Type("你") }
	enter := func(h *testkit.Harness) { h.Key(0, ui.KeyEnter) }
	keyJ := func(h *testkit.Harness) { h.Key(0, ui.KeyJ) }
	ctrlK := func(h *testkit.Harness) { h.Key(ui.Ctrl, ui.KeyK) }
	repeatK := func(h *testkit.Harness) { h.KeyRepeat(ui.Ctrl, ui.KeyK) }
	escape := func(h *testkit.Harness) { h.Key(0, ui.KeyEscape) }
	raw := func(h *testkit.Harness) {
		h.CodeDown(ui.Ctrl, ui.CodeNumpadAdd)
		h.CodeUp(ui.Ctrl, ui.CodeNumpadAdd)
	}
	initial := shortcut.NewChord(ui.Ctrl, ui.KeyB)
	k := shortcut.NewChord(ui.Ctrl, ui.KeyK)
	plus := shortcut.NewChord(ui.Ctrl, ui.KeyEqual)
	for _, tc := range []struct {
		name      string
		batch     []event
		want      shortcut.Chord
		recording bool
	}{
		{"confirm then commit", []event{compose, enter, commit}, initial, true},
		{"commit then shortcut", []event{compose, commit, ctrlK}, k, false},
		{"shortcut then preedit", []event{ctrlK, compose}, k, false},
		{"confirm then shortcut", []event{compose, enter, commit, ctrlK}, k, false},
		{"same chord on both sides", []event{compose, ctrlK, end, ctrlK}, k, false},
		{"successive candidates", []event{compose, enter, commit, compose, ctrlK, end, enter}, shortcut.NewChord(0, ui.KeyEnter), false},
		{"repeat then different key", []event{repeatK, enter}, shortcut.NewChord(0, ui.KeyEnter), false},
		{"repeat then raw", []event{repeatK, repeatK, raw}, plus, false},
		{"cancel before raw", []event{compose, ctrlK, escape, raw, commit}, initial, false},
		{"repeat then press", []event{compose, repeatK, commit, ctrlK}, k, false},
		{"raw during preedit", []event{compose, raw, commit}, initial, true},
		{"raw after confirm", []event{compose, enter, commit, raw}, plus, false},
		{"named before raw", []event{ctrlK, raw}, k, false},
		{"raw before named", []event{raw, keyJ}, plus, false},
		{"cancel during preedit", []event{compose, enter, escape, commit}, initial, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			value := ui.NewSignal(initial)
			var state shortcut.RecorderState
			var changes []shortcut.ChangeDetail
			var hostKeys int
			h := testkit.New(t, func() {
				ui.Shortcut(ui.Ctrl, ui.KeyK, func() { hostKeys++ })
				ui.Shortcut(0, ui.KeyEscape, func() { hostKeys++ })
				shortcut.Recorder(value, &state, shortcut.RecorderOptions{
					AllowSingleKey: true,
					OnChange:       func(d shortcut.ChangeDetail) { changes = append(changes, d) },
				})
			}, testkit.WithSize(480, 160), testkit.WithReduceMotion(true))
			state.Start()
			h.Frame()
			for _, send := range tc.batch {
				send(h)
			}
			if value.Peek() != tc.want || state.Recording() != tc.recording || hostKeys != 0 {
				t.Fatalf("value=%v recording=%v host keys=%d, want %v/%v/0", value.Peek(), state.Recording(), hostKeys, tc.want, tc.recording)
			}
			if value.Peek() == initial && len(changes) != 0 || value.Peek() != initial && (len(changes) != 1 ||
				changes[0].Reason != shortcut.ChangeRecorded || changes[0].Current != value.Peek()) {
				t.Fatalf("changes = %+v", changes)
			}
		})
	}
}

func TestRecorderInteractionsBelongToBinding(t *testing.T) {
	initial := shortcut.NewChord(ui.Ctrl, ui.KeyP)
	reset := shortcut.NewChord(ui.Ctrl, ui.KeyB)
	for _, change := range []string{"value", "state", "id", "scope"} {
		for _, action := range []string{"Clear shortcut", "Reset shortcut", "Open: Control + P", "recording"} {
			t.Run(change+"/"+action, func(t *testing.T) {
				a := ui.NewSignal(initial)
				b := ui.NewSignal(initial)
				var first, second shortcut.RecorderState
				valSig := ui.NewSignal(a)
				stateSig := ui.NewSignal(&first)
				idSig := ui.NewSignal("open")
				scopeSig := ui.NewSignal("editor")
				var changes []shortcut.ChangeDetail
				h := testkit.New(t, func() {
					ui.DynamicOn(func() int {
						slot := 0
						if valSig.Get() == b {
							slot |= 1
						}
						if stateSig.Get() == &second {
							slot |= 2
						}
						return slot
					}, func(int) {
						shortcut.Recorder(valSig.Peek(), stateSig.Peek(), shortcut.RecorderOptions{
							BindingID:  idSig.Get,
							Scope:      scopeSig.Get,
							Label:      prop.Str("Open"),
							Platform:   shortcut.PlatformStandard,
							Clearable:  true,
							HasReset:   prop.True,
							ResetValue: func() shortcut.Chord { return reset },
							OnChange:   func(d shortcut.ChangeDetail) { changes = append(changes, d) },
						})
					})
				}, testkit.WithSize(480, 160), testkit.WithReduceMotion(true))
				h.SetLocale("en")
				var target ui.Point
				if action == "recording" {
					first.Start()
					h.Frame()
					if !first.Recording() {
						t.Fatal("capture did not start")
					}
				} else {
					bounds := h.MustFind(action)
					target = bounds.Center()
					h.Press(target, 0)
				}
				switch change {
				case "value":
					valSig.Set(b)
				case "state":
					stateSig.Set(&second)
				case "id":
					idSig.Set("save")
				case "scope":
					scopeSig.Set("terminal")
				}
				if action == "recording" {
					h.Key(ui.Ctrl, ui.KeyK)
				} else {
					h.Release(target)
				}
				if a.Peek() != initial || b.Peek() != initial || first.Recording() || second.Recording() || len(changes) != 0 {
					t.Fatalf("after rebind: values=%v/%v recording=%v/%v changes=%+v", a.Peek(), b.Peek(), first.Recording(), second.Recording(), changes)
				}
				if action == "recording" {
					return
				}
				h.MustClick(action)
				curVal := valSig.Peek()
				curState := stateSig.Peek()
				switch action {
				case "Clear shortcut":
					if !curVal.Peek().IsZero() || len(changes) != 1 || changes[0].Reason != shortcut.ChangeCleared {
						t.Fatalf("fresh clear: value=%v changes=%+v", curVal.Peek(), changes)
					}
				case "Reset shortcut":
					if curVal.Peek() != reset || len(changes) != 1 || changes[0].Reason != shortcut.ChangeReset {
						t.Fatalf("fresh reset: value=%v changes=%+v", curVal.Peek(), changes)
					}
				default:
					if !curState.Recording() || len(changes) != 0 {
						t.Fatalf("fresh capture: recording=%v changes=%+v", curState.Recording(), changes)
					}
				}
			})
		}
	}
}

func TestRecordingReplacementStartsWithFreshInput(t *testing.T) {
	var first, second shortcut.RecorderState
	a := ui.NewSignal(shortcut.Chord{})
	b := ui.NewSignal(shortcut.Chord{})
	valSig := ui.NewSignal(a)
	stateSig := ui.NewSignal(&first)
	h := testkit.New(t, func() {
		ui.DynamicOn(func() bool { return valSig.Get() == b && stateSig.Get() == &second }, func(bool) {
			shortcut.Recorder(valSig.Peek(), stateSig.Peek(), shortcut.RecorderOptions{
				AllowSingleKey: true,
			})
		})
	}, testkit.WithSize(480, 160), testkit.WithReduceMotion(true))
	first.Start()
	h.Frame()
	valSig.Set(b)
	stateSig.Set(&second)
	// Switching binding retires first cleanly so stale keys mutate neither binding.
	h.Key(ui.Ctrl, ui.KeyK)
	if first.Recording() || second.Recording() || !a.Peek().IsZero() || !b.Peek().IsZero() {
		t.Fatalf("replaced capture: recording=%v/%v values=%v/%v", first.Recording(), second.Recording(), a.Peek(), b.Peek())
	}
	second.Start()
	h.Frame()
	h.Key(ui.Ctrl, ui.KeyP)
	if second.Recording() || b.Peek() != shortcut.NewChord(ui.Ctrl, ui.KeyP) {
		t.Fatalf("new capture: recording=%v value=%v", second.Recording(), b.Peek())
	}
}

func TestRecorderEditMenuShortcut(t *testing.T) {
	var state shortcut.RecorderState
	value := ui.NewSignal(shortcut.Chord{})
	h := testkit.New(t, func() {
		shortcut.Recorder(value, &state, shortcut.RecorderOptions{})
	}, testkit.WithSize(480, 160), testkit.WithReduceMotion(true))
	state.Start()
	h.Frame()
	h.Command("copy")
	if runtime.GOOS == "darwin" {
		if state.Recording() || value.Peek() != shortcut.NewChord(ui.Cmd, ui.KeyC) {
			t.Fatalf("copy shortcut: recording=%v value=%v", state.Recording(), value.Peek())
		}
		return
	}
	if !state.Recording() || !value.Peek().IsZero() {
		t.Fatalf("edit command changed capture: recording=%v value=%v", state.Recording(), value.Peek())
	}
	h.Key(ui.Ctrl, ui.KeyK)
	if value.Peek() != shortcut.NewChord(ui.Ctrl, ui.KeyK) {
		t.Fatalf("key after edit command = %v", value.Peek())
	}
}

func TestRecorderAfterNativeDragEscape(t *testing.T) {
	for _, key := range []string{"named", "raw", "shift-raw", "shift-ime"} {
		t.Run(key, func(t *testing.T) {
			var state shortcut.RecorderState
			bound := ui.NewSignal(shortcut.Chord{})
			h := testkit.New(t, func() {
				ui.Column().Children(func() {
					shortcut.Recorder(bound, &state, shortcut.RecorderOptions{Compact: key == "raw"})
					ui.Box().Style(s.Size(100, 50)).Label("Drag").OnHover(func(bool) {}).KeepFocus().Drag("item")
				})
			}, testkit.WithSize(480, 160), testkit.WithReduceMotion(true))
			h.Frame()
			r := h.MustFind("Drag")
			h.Press(pt(r.X+10, r.Y+10), 0)
			h.MoveTo(pt(r.X+70, r.Y+10))
			state.Start()
			h.Frame()
			mods := ui.Modifiers(0)
			if key == "shift-raw" || key == "shift-ime" {
				mods = ui.Shift
			}
			h.Key(mods, ui.KeyEscape)
			h.Release(pt(r.X+70, r.Y+10))
			if !state.Recording() || h.Animating() || h.FrameRequested() {
				t.Fatalf("after canceling drag: recording=%v animating=%v frameReq=%v", state.Recording(), h.Animating(), h.FrameRequested())
			}
			if key == "shift-ime" {
				h.Compose("x", 1)
				h.Key(ui.Shift, ui.KeyEscape)
				if !state.Recording() {
					t.Error("reused preedit state")
				}
				return
			}
			if key == "named" {
				h.Key(ui.Ctrl, ui.KeyK)
			} else {
				h.CodeDown(ui.Ctrl, ui.CodeKeyK)
				h.CodeUp(ui.Ctrl, ui.CodeKeyK)
			}
			if state.Recording() || bound.Peek() != shortcut.NewChord(ui.Ctrl, ui.KeyK) {
				t.Fatalf("next key: recording=%v value=%v", state.Recording(), bound.Peek())
			}
		})
	}
}

func TestRecorderRetiredEscapeDoesNotRequestAnotherFrame(t *testing.T) {
	var state shortcut.RecorderState
	bound := ui.NewSignal(shortcut.Chord{})
	h := testkit.New(t, func() {
		ui.Column().Children(func() {
			shortcut.Recorder(bound, &state, shortcut.RecorderOptions{})
			ui.Box().Style(s.Size(100, 50)).Label("Drag").KeepFocus().Drag("item")
		})
	}, testkit.WithSize(480, 160), testkit.WithReduceMotion(true))
	state.Start()
	h.Frame()
	r := h.MustFind("Drag")
	h.Press(pt(r.X+10, r.Y+10), 0)
	h.MoveTo(pt(r.X+70, r.Y+10))
	h.KeyPress(0, ui.KeyEscape)
	state.Cancel()
	h.Frame()
	if state.Recording() || h.Animating() || h.FrameRequested() || h.Timers() != 0 {
		t.Fatalf("retired capture scheduled work: recording=%v animating=%v frameReq=%v timers=%d", state.Recording(), h.Animating(), h.FrameRequested(), h.Timers())
	}
}

func TestRecorderLiveModifierPreviewDuringCapture(t *testing.T) {
	bound := ui.NewSignal(shortcut.NewChord(ui.Ctrl, ui.KeyK))
	var state shortcut.RecorderState
	h := testkit.New(t, func() {
		shortcut.Recorder(bound, &state, shortcut.RecorderOptions{
			Label:    prop.Str("Palette"),
			Platform: shortcut.PlatformStandard,
		})
	}, testkit.WithSize(480, 160), testkit.WithReduceMotion(true))
	h.SetLocale("en")

	trig := h.MustAccessByRole(ui.RoleButton, "Palette: Control + K")
	h.ClickAt(pt(trig.Bounds.X+8, trig.Bounds.Y+8))
	if !state.Recording() || !h.HasText("Press keys…") {
		t.Fatalf("expected armed prompt, recording=%v texts=%q", state.Recording(), h.Texts())
	}

	// 1. Raw modifier key events delivered with Mods == 0 still display live caps immediately.
	hasExactText := func(want string) bool { return slices.Contains(h.Texts(), want) }
	h.CodeDown(0, ui.CodeControlLeft)
	if hasExactText("Press keys…") || !hasExactText("Ctrl") {
		t.Fatalf("expected live Ctrl cap on raw modifier press, texts=%q", h.Texts())
	}
	if rec, ok := h.AccessByRole(ui.RoleButton, "Palette: Press keys…"); !ok || rec.Description != "Control" {
		t.Fatalf("live Ctrl description = %q (ok=%v)", rec.Description, ok)
	}
	h.CodeDown(0, ui.CodeShiftLeft)
	if !hasExactText("Ctrl") || !hasExactText("Shift") {
		t.Fatalf("expected live Ctrl + Shift text caps on non-macOS, texts=%q", h.Texts())
	}
	if rec, _ := h.AccessByRole(ui.RoleButton, "Palette: Press keys…"); rec.Description != "Control + Shift" {
		t.Fatalf("live Ctrl+Shift description = %q", rec.Description)
	}
	// Holding right Shift while releasing left Shift keeps Shift visible until both lift.
	h.CodeDown(0, ui.CodeShiftRight)
	h.CodeUp(0, ui.CodeShiftLeft)
	if !hasExactText("Shift") {
		t.Fatalf("releasing left Shift while right Shift held hid Shift cap: texts=%q", h.Texts())
	}
	h.CodeUp(0, ui.CodeShiftRight)
	if hasExactText("Shift") || !hasExactText("Ctrl") {
		t.Fatalf("expected only Ctrl after both Shift keys lifted: texts=%q", h.Texts())
	}
	h.CodeUp(0, ui.CodeControlLeft)
	if !hasExactText("Press keys…") || hasExactText("Ctrl") {
		t.Fatalf("lifting all modifiers did not restore recording prompt: texts=%q", h.Texts())
	}

	// 2. Context ModifiersChanged (HoldModifiers) also drives live preview and clears on lift.
	h.HoldModifiers(ui.Ctrl | ui.Alt)
	if hasExactText("Press keys…") || !hasExactText("Ctrl") || !hasExactText("Alt") {
		t.Fatalf("HoldModifiers did not display live Ctrl + Alt caps: texts=%q", h.Texts())
	}
	h.HoldModifiers(0)
	if !hasExactText("Press keys…") {
		t.Fatalf("HoldModifiers(0) did not restore recording prompt: texts=%q", h.Texts())
	}

	// 3. Cancelling with Escape while raw modifiers are held clears them cleanly for the next capture.
	h.CodeDown(0, ui.CodeAltLeft)
	if !hasExactText("Alt") {
		t.Fatalf("expected Alt cap before Escape: texts=%q", h.Texts())
	}
	h.Key(0, ui.KeyEscape)
	if state.Recording() {
		t.Fatal("Escape did not cancel recording")
	}
	trig = h.MustAccessByRole(ui.RoleButton, "Palette: Control + K")
	h.ClickAt(pt(trig.Bounds.X+8, trig.Bounds.Y+8))
	if !state.Recording() || !hasExactText("Press keys…") || hasExactText("Alt") {
		t.Fatalf("stale modifier leaked into next recording session: texts=%q", h.Texts())
	}
}

func TestRecorderModifierPreviewReconcilesDroppedKeyup(t *testing.T) {
	bound := ui.NewSignal(shortcut.NewChord(ui.Ctrl, ui.KeyK))
	var state shortcut.RecorderState
	h := testkit.New(t, func() {
		shortcut.Recorder(bound, &state, shortcut.RecorderOptions{
			Label:    prop.Str("Palette"),
			Platform: shortcut.PlatformStandard,
		})
	}, testkit.WithSize(480, 160), testkit.WithReduceMotion(true))
	h.SetLocale("en")

	startRecording := func() {
		t.Helper()
		trig := h.MustAccessByRole(ui.RoleButton, "Palette: Control + K")
		h.ClickAt(pt(trig.Bounds.X+8, trig.Bounds.Y+8))
		if !state.Recording() {
			t.Fatal("failed to start recording")
		}
	}
	hasExactText := func(want string) bool { return slices.Contains(h.Texts(), want) }

	startRecording()

	// 1. Composition swallows Ctrl keyup: subsequent Shift with Mods=Shift must not show stale Ctrl.
	h.CodeDown(ui.Ctrl, ui.CodeControlLeft)
	if !hasExactText("Ctrl") {
		t.Fatalf("expected live Ctrl cap, texts=%q", h.Texts())
	}
	h.Compose("ni", 2)
	h.Compose("", 0)
	h.CodeDown(ui.Shift, ui.CodeShiftLeft)
	if hasExactText("Ctrl") || !hasExactText("Shift") {
		t.Fatalf("composition-dropped Ctrl leaked into Shift preview: texts=%q", h.Texts())
	}
	// Holding right Shift and lifting left Shift with Mods=Shift keeps Shift active.
	h.CodeDown(ui.Shift, ui.CodeShiftRight)
	h.CodeUp(ui.Shift, ui.CodeShiftLeft)
	if !hasExactText("Shift") || hasExactText("Ctrl") {
		t.Fatalf("same-group right Shift was lost on left Shift keyup: texts=%q", h.Texts())
	}
	h.CodeUp(0, ui.CodeShiftRight)
	if !hasExactText("Press keys…") {
		t.Fatalf("lifting both Shift keys did not restore prompt: texts=%q", h.Texts())
	}

	// 2. Dropped raw keyup without composition is reconciled when a later event reports non-zero Mods.
	h.CodeDown(0, ui.CodeControlLeft)
	if !hasExactText("Ctrl") {
		t.Fatalf("expected raw Ctrl cap, texts=%q", h.Texts())
	}
	h.CodeDown(ui.Shift, ui.CodeShiftLeft)
	if hasExactText("Ctrl") || !hasExactText("Shift") {
		t.Fatalf("non-zero Mods snapshot did not reconcile dropped Ctrl: texts=%q", h.Texts())
	}
	h.CodeUp(0, ui.CodeShiftLeft)

	// 3. Runtime HoldModifiers drop clears physical bits for the dropped group even without CodeUp.
	h.HoldModifiers(ui.Ctrl)
	h.CodeDown(ui.Ctrl, ui.CodeControlLeft)
	h.HoldModifiers(0)
	h.CodeDown(0, ui.CodeShiftLeft)
	if hasExactText("Ctrl") || !hasExactText("Shift") {
		t.Fatalf("runtime modifier drop did not clear stale Ctrl bit: texts=%q", h.Texts())
	}
}

func TestRecorderRequiresMatchingPrimaryPress(t *testing.T) {
	initial := shortcut.NewChord(ui.Ctrl, ui.KeyP)
	value := ui.NewSignal(initial)
	var state shortcut.RecorderState
	changes := 0
	h := testkit.New(t, func() {
		shortcut.Recorder(value, &state, shortcut.RecorderOptions{
			Label: prop.Str("Open"), Platform: shortcut.PlatformStandard, Clearable: true,
			OnChange: func(shortcut.ChangeDetail) { changes++ },
		})
	}, testkit.WithSize(480, 160), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	trigger, clear := h.MustFind("Open: Control + P").Center(), h.MustFind("Clear shortcut").Center()
	for _, button := range []int{1, 2} {
		for _, pair := range [][2]ui.Point{{trigger, clear}, {clear, trigger}, {clear, clear}} {
			a, b := pair[0], pair[1]
			h.PressButton(a, 0, 1)
			h.PressButton(b, button, 1)
			h.ReleaseButton(b, 0)
			h.ReleaseButton(b, button)
			if state.Recording() || changes != 0 || value.Peek() != initial {
				t.Fatalf("button %d at %v: recording=%v changes=%d value=%v", button, b, state.Recording(), changes, value.Peek())
			}
		}
	}
	h.ClickAt(clear)
	if changes != 1 || value.Peek() != (shortcut.Chord{}) {
		t.Fatalf("clear: changes=%d value=%v", changes, value.Peek())
	}
}

func TestRecorderKeepFocusChecksAncestorOnRelease(t *testing.T) {
	initial := shortcut.NewChord(ui.Ctrl, ui.KeyP)
	value := ui.NewSignal(initial)
	disabled := ui.NewSignal(false)
	var state shortcut.RecorderState
	h := testkit.New(t, func() {
		ui.Column().KeepFocus().Disabled(disabled).Children(func() {
			shortcut.Recorder(value, &state, shortcut.RecorderOptions{
				Label: prop.Str("Open"), Platform: shortcut.PlatformStandard, Clearable: true,
			})
		})
	}, testkit.WithSize(480, 160), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	clear := h.MustFind("Clear shortcut").Center()
	h.Press(clear, 0)
	disabled.Set(true)
	h.Release(clear)
	if value.Peek() != initial {
		t.Fatalf("disabled release changed shortcut to %v", value.Peek())
	}
	disabled.Set(false)
	h.Frame()
	h.ClickAt(clear)
	if value.Peek() != (shortcut.Chord{}) {
		t.Fatalf("clear failed after enabling: %v", value.Peek())
	}
}

func TestCaptureSettlesBeforePostedChanges(t *testing.T) {
	for _, action := range []string{"blur", "bindings", "index", "restart", "rebind", "cancel", "custom", "dismiss", "blur conflict"} {
		t.Run(action, func(t *testing.T) {
			initial := shortcut.NewChord(ui.Ctrl, ui.KeyB)
			candidate := shortcut.NewChord(ui.Ctrl, ui.KeyK)
			value := ui.NewSignal(initial)
			id := ui.NewSignal("edit")
			bindings := ui.NewSignalFunc([]shortcut.Binding(nil), slices.Equal)
			var state shortcut.RecorderState
			var c *ui.Context
			var other ui.Element
			h := testkit.New(t, func() {
				c = ui.Current()
				o := shortcut.RecorderOptions{BindingID: id.Get, Bindings: bindings.Get}
				if action == "custom" {
					o.ConflictFunc = func(shortcut.Chord, string, string) *shortcut.Conflict {
						if len(bindings.Peek()) > 0 {
							return &shortcut.Conflict{ID: "other"}
						}
						return nil
					}
				}
				if action == "index" {
					o.BindingIndex = func() *shortcut.BindingIndex { return shortcut.IndexBindings(bindings.Get(), nil) }
				}
				shortcut.Recorder(value, &state, o)
				other = ui.ButtonBase().Label("Other").Style(s.Size(80, 30))
			}, testkit.WithReduceMotion(true))
			state.Start()
			h.Frame()
			c.Post(func() {
				if !state.Recording() {
					t.Error("recording ended before validation")
				}
				switch action {
				case "blur":
					other.Focus()
				case "dismiss":
					state.DismissNotice()
				case "blur conflict":
					bindings.Set([]shortcut.Binding{{ID: "other", Chord: candidate}})
					other.Focus()
				case "bindings", "index", "custom":
					bindings.Set([]shortcut.Binding{{ID: "other", Chord: candidate}})
				case "restart":
					state.Start()
				case "rebind":
					id.Set("save")
				case "cancel":
					state.Cancel()
				}
			})
			h.Key(candidate.Modifiers, candidate.Key)
			want := initial
			if action == "dismiss" {
				want = candidate
			}
			pending := action == "bindings" || action == "index" || action == "custom"
			if value.Peek() != want || state.HasConflict() != pending || state.Recording() != (action == "restart") {
				t.Fatalf("value=%v conflict=%v recording=%v", value.Peek(), state.HasConflict(), state.Recording())
			}
		})
	}
}

func TestAsyncBindingID(t *testing.T) {
	var src *ui.AsyncSource[string]
	var state shortcut.RecorderState
	value := ui.NewSignal(shortcut.Chord{})
	h := testkit.New(t, func() {
		id, supply := ui.NewAsyncSource[string]()
		src = supply
		shortcut.Recorder(value, &state, shortcut.RecorderOptions{BindingID: id.Get})
	})
	src.Resolve("edit")
	h.Frame()
	state.Start()
	h.Frame()
	h.Key(ui.Ctrl, ui.KeyK)
	if value.Peek() != shortcut.NewChord(ui.Ctrl, ui.KeyK) {
		t.Fatal("first binding rejected capture")
	}
}

func TestAsyncGlobalScopePendingStart(t *testing.T) {
	var src *ui.AsyncSource[string]
	var state shortcut.RecorderState
	value := ui.NewSignal(shortcut.Chord{})
	h := testkit.New(t, func() {
		scope, supply := ui.NewAsyncSource[string]()
		src = supply
		shortcut.Recorder(value, &state, shortcut.RecorderOptions{BindingID: prop.Str("edit"), Scope: scope.Get})
	})
	state.Start()
	h.Frame()
	src.Resolve("")
	h.Frame()
	h.Key(ui.Ctrl, ui.KeyK)
	if value.Peek() != shortcut.NewChord(ui.Ctrl, ui.KeyK) {
		t.Fatal("global scope did not resume pending capture")
	}
}

func TestRecorderExitInput(t *testing.T) {
	for _, action := range []string{"tab", "repeat", "enter"} {
		t.Run(action, func(t *testing.T) {
			var state shortcut.RecorderState
			value := ui.NewSignal(shortcut.Chord{})
			calls := 0
			var after ui.Element
			h := testkit.New(t, func() {
				ui.Shortcut(ui.Ctrl, ui.KeyW, func() { calls++ })
				shortcut.Recorder(value, &state, shortcut.RecorderOptions{AllowSingleKey: true})
				after = ui.Button("Next")
			}, testkit.WithReduceMotion(true))
			state.Start()
			h.Frame()
			switch action {
			case "tab":
				h.Key(0, ui.KeyTab)
				if !after.Focused() {
					t.Error("Tab lost focus")
				}
			default:
				chord := shortcut.NewChord(ui.Ctrl, ui.KeyW)
				if action == "enter" {
					chord = shortcut.NewChord(0, ui.KeyEnter)
				}
				h.KeyPress(chord.Modifiers, chord.Key)
				h.KeyRepeat(chord.Modifiers, chord.Key)
				h.KeyRelease(chord.Modifiers, chord.Key)
				if value.Peek() != chord || calls != 0 {
					t.Errorf("value=%v host calls=%d", value.Peek(), calls)
				}
				if action == "repeat" {
					h.Key(chord.Modifiers, chord.Key)
					if calls != 1 {
						t.Fatal("fresh shortcut did not reach host")
					}
				}
			}
			if state.Recording() {
				t.Error("still recording")
			}
		})
	}
}

func TestRecorderOnlyTabStop(t *testing.T) {
	for _, mods := range []ui.Modifiers{0, ui.Shift} {
		var state shortcut.RecorderState
		h := testkit.New(t, func() { shortcut.Recorder(ui.NewSignal(shortcut.Chord{}), &state, shortcut.RecorderOptions{}) })
		state.Start()
		h.Frame()
		h.Key(mods, ui.KeyTab)
		if state.Recording() {
			t.Errorf("Tab with mods %v left capture active", mods)
		}
	}
}

func TestRecorderRepeatAfterInterruption(t *testing.T) {
	for _, mode := range []string{"inactive", "disabled", "release"} {
		t.Run(mode, func(t *testing.T) {
			var state shortcut.RecorderState
			calls := 0
			disabled := ui.NewSignal(false)
			h := testkit.New(t, func() {
				ui.Shortcut(ui.Ctrl, ui.KeyW, func() { calls++ })
				shortcut.Recorder(ui.NewSignal(shortcut.Chord{}), &state, shortcut.RecorderOptions{Label: prop.Str("Close"), Platform: shortcut.PlatformStandard}).Disabled(disabled)
			})
			h.SetLocale("en")
			state.Start()
			h.Frame()
			h.KeyPress(ui.Ctrl, ui.KeyW)
			if mode == "inactive" {
				h.SetWindowActive(false)
			} else if mode == "disabled" {
				disabled.Set(true)
				h.Frame()
			}
			if mode != "inactive" {
				h.KeyRelease(ui.Ctrl, ui.KeyW)
			}
			if mode == "inactive" {
				h.SetWindowActive(true)
			} else if mode == "disabled" {
				disabled.Set(false)
				h.Frame()
			}
			h.MustFocus("Close: Control + W")
			h.KeyPress(ui.Ctrl, ui.KeyW)
			h.KeyRepeat(ui.Ctrl, ui.KeyW)
			h.KeyRelease(ui.Ctrl, ui.KeyW)
			if calls != 2 {
				t.Fatalf("host calls=%d, want 2", calls)
			}
		})
	}
}

func TestCaptureDismissActiveNotice(t *testing.T) {
	var state shortcut.RecorderState
	var c *ui.Context
	value := ui.NewSignal(shortcut.Chord{})
	h := testkit.New(t, func() {
		c = ui.Current()
		shortcut.Recorder(value, &state, shortcut.RecorderOptions{Platform: shortcut.PlatformStandard, Bindings: func() []shortcut.Binding { return nil }})
	})
	state.Start()
	h.Frame()
	h.Key(0, ui.KeyF11)
	state.Start()
	h.Frame()
	c.Post(func() {
		if state.Notice() != shortcut.NoticeReservedBrowser {
			t.Errorf("missing reserved notice: %v", state.Notice())
		}
		state.DismissNotice()
	})
	h.Key(ui.Ctrl, ui.KeyK)
	if value.Peek() != shortcut.NewChord(ui.Ctrl, ui.KeyK) || state.Notice() != shortcut.NoticeNone {
		t.Fatalf("value=%v notice=%v", value.Peek(), state.Notice())
	}
}

func TestCaptureBeforeEditorDismissal(t *testing.T) {
	for _, mode := range []string{"refresh", "close", "prompt"} {
		t.Run(mode, func(t *testing.T) {
			var rec shortcut.RecorderState
			old := shortcut.NewChord(ui.Ctrl, ui.KeyA)
			k := shortcut.NewChord(ui.Ctrl, ui.KeyK)
			value := ui.NewSignal(old)
			other := ui.NewSignal(shortcut.Chord{})
			if mode == "prompt" {
				other.Set(k)
			}
			open := ui.NewSignal(true)
			calls := 0
			h := testkit.New(t, func() {
				c := ui.Current()
				ui.Show(open.Get, func() {
					ui.OnCleanup(rec.Reset)
					shortcut.Recorder(value, &rec, shortcut.RecorderOptions{
						Bindings: func() []shortcut.Binding {
							return []shortcut.Binding{
								{ID: "other", Chord: other.Get()},
							}
						},
						OnChange: func(d shortcut.ChangeDetail) {
							calls++
							if value.Peek() != d.Current {
								t.Error("stale signal")
							}
							if d.Reason == shortcut.ChangeRecorded &&
								d.Current == other.Peek() {
								t.Errorf("recorded without confirmation, other already owns %v", d.Current)
							}
						},
					})
				})
				ui.Watch(rec.Recording, func(now, was bool) {
					if was && !now {
						c.Post(func() {
							if mode == "refresh" {
								other.Set(k)
							} else if !rec.Recording() && !rec.HasConflict() {
								open.Set(false)
							}
						})
					}
				})
			})
			rec.Start()
			h.Frame()
			h.Key(ui.Ctrl, ui.KeyK)
			h.Frame()
			switch mode {
			case "refresh":
				if other.Peek() != k ||
					(value.Peek() != k && rec.Candidate() != k) {
					t.Fatal("lost update")
				}
			case "close":
				if open.Peek() || value.Peek() != k || calls != 1 {
					t.Fatalf("open=%v value=%v calls=%d", open.Peek(), value.Peek(), calls)
				}
			case "prompt":
				if !open.Peek() || rec.Candidate() != k ||
					value.Peek() != old || calls != 0 {
					t.Fatalf("open=%v candidate=%v calls=%d", open.Peek(), rec.Candidate(), calls)
				}
			}
		})
	}
}

func TestHeldNavigationAcrossCancel(t *testing.T) {
	var rec shortcut.RecorderState
	v := ui.NewSignal(shortcut.Chord{})
	n := 0
	h := testkit.New(t, func() {
		ui.Shortcut(0, ui.KeyDown, func() { n++ })
		shortcut.Recorder(v, &rec, shortcut.RecorderOptions{})
	})
	h.SetLocale("en")
	h.MustFocus("Record shortcut")
	h.KeyPress(0, ui.KeyDown)
	h.MustClick("Record shortcut")
	h.KeyRepeat(0, ui.KeyDown)
	if n != 1 || !rec.Recording() || !v.Peek().IsZero() {
		t.Fatal("unexpected capture")
	}
	h.MustClick("Cancel recording")
	h.KeyRepeat(0, ui.KeyDown)
	h.KeyRelease(0, ui.KeyDown)
	if rec.Recording() || !v.Peek().IsZero() || n != 2 {
		t.Fatalf("recording=%v value=%v host calls=%d", rec.Recording(), v.Peek(), n)
	}
}

func TestTabDuringLookupCannotActivateClear(t *testing.T) {
	var state shortcut.RecorderState
	initial := shortcut.NewChord(ui.Ctrl, ui.KeyP)
	candidate := shortcut.NewChord(ui.Ctrl, ui.KeyB)
	value := ui.NewSignal(initial)
	var h *testkit.Harness
	sent := false
	h = testkit.New(t, func() {
		shortcut.Recorder(value, &state, shortcut.RecorderOptions{
			Clearable: true,
			ConflictFunc: func(ch shortcut.Chord, _, _ string) *shortcut.Conflict {
				if ch != candidate {
					return nil
				}
				// Deliver Tab before the lookup returns and the prompt can mount.
				if !sent {
					sent = true
					h.Key(0, ui.KeyTab)
					h.Key(0, ui.KeyEnter)
				}
				return &shortcut.Conflict{ID: "sidebar", Label: "Sidebar"}
			},
		})
	}, testkit.WithSize(600, 200), testkit.WithReduceMotion(true))
	state.Start()
	h.Frame()
	h.Key(ui.Ctrl, ui.KeyB)
	h.SettleFrames(3)
	if !state.HasConflict() || value.Peek() != initial {
		t.Fatal("Tab bypassed the pending confirmation")
	}
}
