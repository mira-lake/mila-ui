package shortcut_test

import (
	"errors"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/shortcut"
)

func TestRecordingRequiresReadyBindings(t *testing.T) {
	for _, tc := range []struct {
		name                   string
		confirm, ready, escape bool
	}{
		{name: "record"},
		{name: "confirm", confirm: true},
		{name: "escape", escape: true},
		{name: "ready record", ready: true},
		{name: "ready confirm", ready: true, confirm: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var state shortcut.RecorderState
			var src *ui.AsyncSource[[]shortcut.Binding]
			initial := shortcut.NewChord(ui.Ctrl, ui.KeyK)
			next := shortcut.NewChord(ui.Ctrl, ui.KeyJ)
			value := ui.NewSignal(initial)
			var changes []shortcut.ChangeDetail
			h := testkit.New(t, func() {
				bindings, supply := ui.NewAsyncSource[[]shortcut.Binding]()
				src = supply
				shortcut.Recorder(value, &state, shortcut.RecorderOptions{
					Bindings: bindings.Get,
					OnChange: func(d shortcut.ChangeDetail) { changes = append(changes, d) },
				})
			}, testkit.WithSize(480, 240))
			h.SetLocale("en")
			ready := func() {
				var bs []shortcut.Binding
				if tc.confirm || !tc.ready {
					bs = []shortcut.Binding{{ID: "other", Label: "Other", Chord: next}}
				}
				src.Resolve(bs)
				h.Frame()
			}
			if tc.ready || tc.confirm {
				ready()
			}
			state.Start()
			h.Frame()
			if !state.Recording() {
				t.Fatal("expected recording to start")
			}
			press := func() { h.Key(ui.Ctrl, ui.KeyJ) }
			if tc.confirm {
				press()
				h.MustFocus("Use anyway")
				press = func() { h.Key(0, ui.KeyEnter) }
			}
			if !tc.ready {
				src.SetPending()
				for _, failed := range []bool{false, true} {
					if failed {
						src.Reject(errors.New("unavailable"))
					}
					h.Frame()
					press()
					if len(changes) != 0 || value.Peek() != initial {
						t.Fatalf("unavailable bindings wrote %v, changes=%v", value.Peek(), changes)
					}
					if tc.confirm {
						if !state.HasConflict() || !h.Focused("Use anyway") {
							t.Fatalf("confirmation lost after failed=%t", failed)
						}
					} else if !state.Recording() {
						t.Fatalf("capture ended after failed=%t", failed)
					}
				}
				if tc.escape {
					h.Key(0, ui.KeyEscape)
					if state.Recording() || len(changes) != 0 {
						t.Fatal("Escape did not cancel capture")
					}
					return
				}
				ready()
				if !tc.confirm {
					press()
					if conflict, ok := state.Conflict(); !ok || conflict.ID != "other" || len(changes) != 0 {
						t.Fatalf("retry conflict=%v changes=%v", conflict, changes)
					}
					return
				}
			}
			press()
			if len(changes) != 1 || value.Peek() != next || state.Recording() || state.HasConflict() {
				t.Fatalf("value=%v changes=%v", value.Peek(), changes)
			}
			if tc.confirm && (changes[0].Conflict == nil || changes[0].Conflict.ID != "other" || changes[0].Reason != shortcut.ChangeUseAnyway) {
				t.Fatalf("confirmation=%+v", changes[0])
			}
		})
	}
}

func TestOutsideClickKeepsRecordedKeySuppressed(t *testing.T) {
	var state shortcut.RecorderState
	value := ui.NewSignal(shortcut.Chord{})
	calls := 0
	h := testkit.New(t, func() {
		ui.Column().Children(func() {
			ui.Shortcut(ui.Ctrl, ui.KeyW, func() { calls++ })
			shortcut.Recorder(value, &state, shortcut.RecorderOptions{})
			ui.Button("Help").KeepFocus()
		})
	})
	state.Start()
	h.Frame()
	h.KeyPress(ui.Ctrl, ui.KeyW)
	h.MustClick("Help")
	h.KeyRepeat(ui.Ctrl, ui.KeyW)
	h.KeyRelease(ui.Ctrl, ui.KeyW)
	if calls != 0 || value.Peek() != shortcut.NewChord(ui.Ctrl, ui.KeyW) {
		t.Fatalf("calls=%d value=%v", calls, value.Peek())
	}
	h.Key(ui.Ctrl, ui.KeyW)
	if calls != 1 {
		t.Fatalf("fresh shortcut calls=%d", calls)
	}
}

func TestOutsideClickEndsRecordingWithRetainedFocus(t *testing.T) {
	var state shortcut.RecorderState
	value := ui.NewSignal(shortcut.Chord{})
	var clicks, calls, changes int
	h := testkit.New(t, func() {
		ui.Column().Children(func() {
			ui.Shortcut(ui.Ctrl, ui.KeyJ, func() { calls++ })
			shortcut.Recorder(value, &state, shortcut.RecorderOptions{OnChange: func(shortcut.ChangeDetail) { changes++ }})
			ui.Button("Help").KeepFocus().OnClick(func() { clicks++ })
		})
	})
	state.Start()
	h.Frame()
	if !state.Recording() {
		t.Fatal("expected recording to start")
	}
	help := h.MustFind("Help").Center()
	h.Press(help, 0)
	if state.Recording() {
		t.Error("outside press left recorder active")
	}
	h.Release(help)
	h.Key(ui.Ctrl, ui.KeyJ)
	if changes != 0 || clicks != 1 || calls != 1 || state.Recording() || !value.Peek().IsZero() {
		t.Fatalf("changes=%d clicks=%d commands=%d recording=%t chord=%v", changes, clicks, calls, state.Recording(), value.Peek())
	}
}

func TestConfirmationRechecksPostedConflict(t *testing.T) {
	var state shortcut.RecorderState
	value := ui.NewSignal(shortcut.Chord{})
	owner := "print"
	var swap bool
	var delivered []string
	h := testkit.New(t, func() {
		c := ui.Current()
		shortcut.Recorder(value, &state, shortcut.RecorderOptions{
			ConflictFunc: func(shortcut.Chord, string, string) *shortcut.Conflict {
				if swap {
					swap = false
					c.Post(func() { owner = "preview" })
				}
				return &shortcut.Conflict{ID: owner, Label: owner}
			},
			OnChange: func(d shortcut.ChangeDetail) {
				if d.Conflict == nil || d.Conflict.ID != owner {
					t.Errorf("confirmed %+v while %q owned the chord", d.Conflict, owner)
				}
				delivered = append(delivered, owner)
			},
		})
	}, testkit.WithSize(480, 240))
	h.SetLocale("en")
	state.Start()
	h.Frame()
	h.Key(ui.Ctrl, ui.KeyP)
	swap = true
	h.MustClick("Use anyway")
	h.SettleFrames(3)
	if owner != "preview" || len(delivered) != 1 || delivered[0] != "print" {
		t.Fatalf("owner=%q deliveries=%v", owner, delivered)
	}
}

func TestRecorderPressInsideAttachedPanel(t *testing.T) {
	var state shortcut.RecorderState
	clicks := 0
	h := testkit.New(t, func() {
		group := shortcut.Recorder(ui.NewSignal(shortcut.Chord{}), &state, shortcut.RecorderOptions{})
		ui.AttachTo(group, ui.Placement{}, func(ui.Element) {
			ui.Button("Details").KeepFocus().OnClick(func() { clicks++ })
		})
	}, testkit.WithSize(480, 240))
	state.Start()
	h.Frame()
	h.MustClick("Details")
	if clicks != 1 || !state.Recording() {
		t.Fatalf("clicks=%d recording=%t", clicks, state.Recording())
	}
	h.SetLocale("en")
	cancel := h.MustFind("Cancel recording").Center()
	h.Press(cancel, 0)
	if !state.Recording() {
		t.Fatal("inside press canceled capture before release")
	}
	h.Release(cancel)
	if state.Recording() {
		t.Fatal("cancel button did not end capture")
	}
}

func TestRecorderStartsFromOutsideClick(t *testing.T) {
	var state shortcut.RecorderState
	value := ui.NewSignal(shortcut.Chord{})
	h := testkit.New(t, func() {
		ui.Column().Children(func() {
			shortcut.Recorder(value, &state, shortcut.RecorderOptions{})
			ui.Button("Start").KeepFocus().OnClick(state.Start)
		})
	})
	h.MustClick("Start")
	if !state.Recording() {
		t.Fatal("opening click canceled recording")
	}
	h.Key(ui.Ctrl, ui.KeyJ)
	if value.Peek() != shortcut.NewChord(ui.Ctrl, ui.KeyJ) {
		t.Fatalf("recorded %v", value.Peek())
	}
}
