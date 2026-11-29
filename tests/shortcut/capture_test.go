package shortcut_test

import (
	"runtime"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/shortcut"
)

func TestRecorderCompositionAtKeyDown(t *testing.T) {
	type event func(*ui.Tester)
	compose := func(tt *ui.Tester) { tt.Compose("ni", 2) }
	end := func(tt *ui.Tester) { tt.Compose("", 0) }
	commit := func(tt *ui.Tester) { tt.Type("你") }
	enter := func(tt *ui.Tester) { tt.Key(0, ui.KeyEnter) }
	ctrlK := func(tt *ui.Tester) { tt.Key(ui.Ctrl, ui.KeyK) }
	repeatK := func(tt *ui.Tester) { tt.KeyRepeat(ui.Ctrl, ui.KeyK) }
	escape := func(tt *ui.Tester) { tt.Key(0, ui.KeyEscape) }
	raw := func(tt *ui.Tester) {
		tt.CodeDown(ui.Ctrl, ui.CodeNumpadAdd)
		tt.CodeUp(ui.Ctrl, ui.CodeNumpadAdd)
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
		{"raw before named", []event{raw, enter}, plus, false},
		{"cancel during preedit", []event{compose, enter, escape, commit}, initial, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			value := initial
			var state shortcut.RecorderState
			var changes []shortcut.ChangeDetail
			var batch []event
			var tt *ui.Tester
			var hostKeys int
			tt = ui.NewTester(func(c *ui.Context) {
				c.OnWindowShortcut(ui.Ctrl, ui.KeyK, func() { hostKeys++ })
				c.OnWindowShortcut(0, ui.KeyEscape, func() { hostKeys++ })
				shortcut.Recorder(c, &value, &state, shortcut.RecorderOptions{
					AllowSingleKey: true, ReduceMotion: true,
					OnChange: func(d shortcut.ChangeDetail) { changes = append(changes, d) },
				})
				// Queue all completions before the next build can consume a shortcut.
				for _, send := range batch {
					c.WriteClipboardThen("", func(error) { send(tt) })
				}
				batch = nil
			}, 480, 160)
			state.Start()
			tt.Frame()
			batch = tc.batch
			tt.Frame()
			if value != tc.want || state.Recording() != tc.recording || hostKeys != 0 {
				t.Fatalf("value=%v recording=%v host keys=%d, want %v/%v/0", value, state.Recording(), hostKeys, tc.want, tc.recording)
			}
			if value == initial && len(changes) != 0 || value != initial && (len(changes) != 1 ||
				changes[0].Reason != shortcut.ChangeRecorded || changes[0].Current != value) {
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
				a, b := initial, initial
				var first, second shortcut.RecorderState
				value, state := &a, &first
				var changes []shortcut.ChangeDetail
				o := shortcut.RecorderOptions{
					BindingID: "open", Scope: "editor", Label: "Open", Platform: shortcut.PlatformStandard,
					Clearable: true, HasReset: true, ResetValue: reset, ReduceMotion: true,
					OnChange: func(d shortcut.ChangeDetail) { changes = append(changes, d) },
				}
				tt := ui.NewTester(func(c *ui.Context) {
					shortcut.Recorder(c, value, state, o)
				}, 480, 160)
				tt.SetLocale("en")
				var x, y float32
				if action == "recording" {
					state.Start()
					tt.Frame()
					if !state.Recording() {
						t.Fatal("capture did not start")
					}
				} else {
					bounds, ok := tt.Find(action)
					if !ok {
						t.Fatalf("missing %q", action)
					}
					x, y = bounds.X+bounds.W/2, bounds.Y+bounds.H/2
					tt.Press(x, y)
				}
				switch change {
				case "value":
					value = &b
				case "state":
					state = &second
				case "id":
					o.BindingID = "save"
				case "scope":
					o.Scope = "terminal"
				}
				if action == "recording" {
					tt.Key(ui.Ctrl, ui.KeyK)
				} else {
					tt.Release(x, y)
				}
				if a != initial || b != initial || first.Recording() || second.Recording() || len(changes) != 0 {
					t.Fatalf("after rebind: values=%v/%v recording=%v/%v changes=%+v", a, b, first.Recording(), second.Recording(), changes)
				}
				if action == "recording" {
					return
				}
				if err := tt.Click(action); err != nil {
					t.Fatal(err)
				}
				switch action {
				case "Clear shortcut":
					if !value.IsZero() || len(changes) != 1 || changes[0].Reason != shortcut.ChangeCleared {
						t.Fatalf("fresh clear: value=%v changes=%+v", *value, changes)
					}
				case "Reset shortcut":
					if *value != reset || len(changes) != 1 || changes[0].Reason != shortcut.ChangeReset {
						t.Fatalf("fresh reset: value=%v changes=%+v", *value, changes)
					}
				default:
					if !state.Recording() || len(changes) != 0 {
						t.Fatalf("fresh capture: recording=%v changes=%+v", state.Recording(), changes)
					}
				}
			})
		}
	}
}

func TestRecordingReplacementStartsWithFreshInput(t *testing.T) {
	var first, second shortcut.RecorderState
	var a, b shortcut.Chord
	value, state := &a, &first
	tt := ui.NewTester(func(c *ui.Context) {
		shortcut.Recorder(c, value, state, shortcut.RecorderOptions{AllowSingleKey: true})
	}, 480, 160)
	first.Start()
	tt.Frame()
	value, state = &b, &second
	second.Start()
	// The old trigger still owns the incoming key, then this key's build mounts the new trigger.
	tt.Key(ui.Ctrl, ui.KeyK)
	if first.Recording() || !second.Recording() || !a.IsZero() || !b.IsZero() {
		t.Fatalf("replaced capture: recording=%v/%v values=%v/%v", first.Recording(), second.Recording(), a, b)
	}
	tt.Key(ui.Ctrl, ui.KeyP)
	if second.Recording() || b != shortcut.NewChord(ui.Ctrl, ui.KeyP) {
		t.Fatalf("new capture: recording=%v value=%v", second.Recording(), b)
	}
}

func TestRecorderEditMenuShortcut(t *testing.T) {
	var state shortcut.RecorderState
	var value shortcut.Chord
	tt := ui.NewTester(func(c *ui.Context) {
		shortcut.Recorder(c, &value, &state, shortcut.RecorderOptions{})
	}, 480, 160)
	state.Start()
	tt.Frame()
	tt.Command("copy")
	if runtime.GOOS == "darwin" {
		if state.Recording() || value != shortcut.NewChord(ui.Cmd, ui.KeyC) {
			t.Fatalf("copy shortcut: recording=%v value=%v", state.Recording(), value)
		}
		return
	}
	if !state.Recording() || !value.IsZero() {
		t.Fatalf("edit command changed capture: recording=%v value=%v", state.Recording(), value)
	}
	tt.Key(ui.Ctrl, ui.KeyK)
	if value != shortcut.NewChord(ui.Ctrl, ui.KeyK) {
		t.Fatalf("key after edit command = %v", value)
	}
}

func TestRecorderAfterNativeDragEscape(t *testing.T) {
	for _, key := range []string{"named", "raw"} {
		t.Run(key, func(t *testing.T) {
			var state shortcut.RecorderState
			var bound shortcut.Chord
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).Children(func() {
					shortcut.Recorder(c, &bound, &state, shortcut.RecorderOptions{ReduceMotion: true, Compact: key == "raw"})
					ui.Box(c).Size(100, 50).Label("Drag").KeepFocus().Drag("item")
				})
			}, 480, 160)
			state.Start()
			tt.Frame()
			r, ok := tt.Find("Drag")
			if !ok {
				t.Fatal("missing drag source")
			}
			tt.Press(r.X+10, r.Y+10)
			tt.Move(r.X+70, r.Y+10)
			tt.Key(0, ui.KeyEscape)
			tt.Release(r.X+70, r.Y+10)
			if !state.Recording() || tt.FramePending() {
				t.Fatalf("after canceling drag: recording=%v pending frame=%v", state.Recording(), tt.FramePending())
			}
			if key == "named" {
				tt.Key(ui.Ctrl, ui.KeyK)
			} else {
				tt.CodeDown(ui.Ctrl, ui.CodeKeyK)
				tt.CodeUp(ui.Ctrl, ui.CodeKeyK)
			}
			if state.Recording() || bound != shortcut.NewChord(ui.Ctrl, ui.KeyK) {
				t.Fatalf("next key: recording=%v value=%v", state.Recording(), bound)
			}
		})
	}
}

func TestRecorderRetiredEscapeDoesNotRequestAnotherFrame(t *testing.T) {
	var state shortcut.RecorderState
	var bound shortcut.Chord
	var afterBuild func()
	builds := 0
	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		ui.Column(c).Children(func() {
			shortcut.Recorder(c, &bound, &state, shortcut.RecorderOptions{ReduceMotion: true})
			ui.Box(c).Size(100, 50).Label("Drag").KeepFocus().Drag("item")
		})
		if afterBuild != nil {
			afterBuild()
			afterBuild = nil
		}
	}, 480, 160)
	state.Start()
	tt.Frame()
	r, ok := tt.Find("Drag")
	if !ok {
		t.Fatal("missing drag source")
	}
	tt.Press(r.X+10, r.Y+10)
	tt.Move(r.X+70, r.Y+10)
	var retiredAt int
	afterBuild = func() {
		state.Cancel()
		retiredAt = builds
	}
	tt.KeyDown(ui.KeyEscape)
	if retiredAt == 0 || state.Recording() || builds != retiredAt {
		t.Fatalf("retired capture scheduled another build: retired=%d builds=%d recording=%v", retiredAt, builds, state.Recording())
	}
}

func TestRecorderLiveModifierPreviewDuringCapture(t *testing.T) {
	bound := shortcut.NewChord(ui.Ctrl, ui.KeyK)
	var state shortcut.RecorderState
	tt := ui.NewTester(func(c *ui.Context) {
		shortcut.Recorder(c, &bound, &state, shortcut.RecorderOptions{
			Label:        "Palette",
			Platform:     shortcut.PlatformStandard,
			ReduceMotion: true,
		})
	}, 480, 160)
	tt.SetLocale("en")

	trig, ok := tt.AccessByRole(ui.RoleButton, "Palette: Control + K")
	if !ok {
		t.Fatal("missing Palette trigger")
	}
	tt.ClickAt(trig.Bounds.X+8, trig.Bounds.Y+8)
	if !state.Recording() || !tt.HasText("Press keys…") {
		t.Fatalf("expected armed prompt, recording=%v texts=%q", state.Recording(), tt.Texts())
	}

	// 1. Raw modifier key events delivered with Mods == 0 still display live caps immediately.
	hasExactText := func(want string) bool { return slices.Contains(tt.Texts(), want) }
	tt.CodeDown(0, ui.CodeControlLeft)
	if hasExactText("Press keys…") || !hasExactText("Ctrl") {
		t.Fatalf("expected live Ctrl cap on raw modifier press, texts=%q", tt.Texts())
	}
	if rec, ok := tt.AccessByRole(ui.RoleButton, "Palette: Press keys…"); !ok || rec.Description != "Control" {
		t.Fatalf("live Ctrl description = %q (ok=%v)", rec.Description, ok)
	}
	tt.CodeDown(0, ui.CodeShiftLeft)
	if !hasExactText("Ctrl") || !hasExactText("Shift") {
		t.Fatalf("expected live Ctrl + Shift text caps on non-macOS, texts=%q", tt.Texts())
	}
	if rec, _ := tt.AccessByRole(ui.RoleButton, "Palette: Press keys…"); rec.Description != "Control + Shift" {
		t.Fatalf("live Ctrl+Shift description = %q", rec.Description)
	}
	// Holding right Shift while releasing left Shift keeps Shift visible until both lift.
	tt.CodeDown(0, ui.CodeShiftRight)
	tt.CodeUp(0, ui.CodeShiftLeft)
	if !hasExactText("Shift") {
		t.Fatalf("releasing left Shift while right Shift held hid Shift cap: texts=%q", tt.Texts())
	}
	tt.CodeUp(0, ui.CodeShiftRight)
	if hasExactText("Shift") || !hasExactText("Ctrl") {
		t.Fatalf("expected only Ctrl after both Shift keys lifted: texts=%q", tt.Texts())
	}
	tt.CodeUp(0, ui.CodeControlLeft)
	if !hasExactText("Press keys…") || hasExactText("Ctrl") {
		t.Fatalf("lifting all modifiers did not restore recording prompt: texts=%q", tt.Texts())
	}

	// 2. Context ModifiersChanged (HoldModifiers) also drives live preview and clears on lift.
	tt.HoldModifiers(ui.Ctrl | ui.Alt)
	if hasExactText("Press keys…") || !hasExactText("Ctrl") || !hasExactText("Alt") {
		t.Fatalf("HoldModifiers did not display live Ctrl + Alt caps: texts=%q", tt.Texts())
	}
	tt.HoldModifiers(0)
	if !hasExactText("Press keys…") {
		t.Fatalf("HoldModifiers(0) did not restore recording prompt: texts=%q", tt.Texts())
	}

	// 3. Cancelling with Escape while raw modifiers are held clears them cleanly for the next capture.
	tt.CodeDown(0, ui.CodeAltLeft)
	if !hasExactText("Alt") {
		t.Fatalf("expected Alt cap before Escape: texts=%q", tt.Texts())
	}
	tt.Key(0, ui.KeyEscape)
	if state.Recording() {
		t.Fatal("Escape did not cancel recording")
	}
	trig, _ = tt.AccessByRole(ui.RoleButton, "Palette: Control + K")
	tt.ClickAt(trig.Bounds.X+8, trig.Bounds.Y+8)
	if !state.Recording() || !hasExactText("Press keys…") || hasExactText("Alt") {
		t.Fatalf("stale modifier leaked into next recording session: texts=%q", tt.Texts())
	}
}

func TestRecorderModifierPreviewReconcilesDroppedKeyup(t *testing.T) {
	bound := shortcut.NewChord(ui.Ctrl, ui.KeyK)
	var state shortcut.RecorderState
	tt := ui.NewTester(func(c *ui.Context) {
		shortcut.Recorder(c, &bound, &state, shortcut.RecorderOptions{
			Label:        "Palette",
			Platform:     shortcut.PlatformStandard,
			ReduceMotion: true,
		})
	}, 480, 160)
	tt.SetLocale("en")

	startRecording := func() {
		t.Helper()
		trig, ok := tt.AccessByRole(ui.RoleButton, "Palette: Control + K")
		if !ok {
			t.Fatal("missing Palette trigger")
		}
		tt.ClickAt(trig.Bounds.X+8, trig.Bounds.Y+8)
		if !state.Recording() {
			t.Fatal("failed to start recording")
		}
	}
	hasExactText := func(want string) bool { return slices.Contains(tt.Texts(), want) }

	startRecording()

	// 1. Composition swallows Ctrl keyup: subsequent Shift with Mods=Shift must not show stale Ctrl.
	tt.CodeDown(ui.Ctrl, ui.CodeControlLeft)
	if !hasExactText("Ctrl") {
		t.Fatalf("expected live Ctrl cap, texts=%q", tt.Texts())
	}
	tt.Compose("ni", 2)
	tt.Compose("", 0)
	tt.CodeDown(ui.Shift, ui.CodeShiftLeft)
	if hasExactText("Ctrl") || !hasExactText("Shift") {
		t.Fatalf("composition-dropped Ctrl leaked into Shift preview: texts=%q", tt.Texts())
	}
	// Holding right Shift and lifting left Shift with Mods=Shift keeps Shift active.
	tt.CodeDown(ui.Shift, ui.CodeShiftRight)
	tt.CodeUp(ui.Shift, ui.CodeShiftLeft)
	if !hasExactText("Shift") || hasExactText("Ctrl") {
		t.Fatalf("same-group right Shift was lost on left Shift keyup: texts=%q", tt.Texts())
	}
	tt.CodeUp(0, ui.CodeShiftRight)
	if !hasExactText("Press keys…") {
		t.Fatalf("lifting both Shift keys did not restore prompt: texts=%q", tt.Texts())
	}

	// 2. Dropped raw keyup without composition is reconciled when a later event reports non-zero Mods.
	tt.CodeDown(0, ui.CodeControlLeft)
	if !hasExactText("Ctrl") {
		t.Fatalf("expected raw Ctrl cap, texts=%q", tt.Texts())
	}
	tt.CodeDown(ui.Shift, ui.CodeShiftLeft)
	if hasExactText("Ctrl") || !hasExactText("Shift") {
		t.Fatalf("non-zero Mods snapshot did not reconcile dropped Ctrl: texts=%q", tt.Texts())
	}
	tt.CodeUp(0, ui.CodeShiftLeft)

	// 3. Runtime HoldModifiers drop clears physical bits for the dropped group even without CodeUp.
	tt.HoldModifiers(ui.Ctrl)
	tt.CodeDown(ui.Ctrl, ui.CodeControlLeft)
	tt.HoldModifiers(0)
	tt.CodeDown(0, ui.CodeShiftLeft)
	if hasExactText("Ctrl") || !hasExactText("Shift") {
		t.Fatalf("runtime modifier drop did not clear stale Ctrl bit: texts=%q", tt.Texts())
	}
}
