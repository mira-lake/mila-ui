package shortcut_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/shortcut"
)

type conflictEditor struct {
	state     shortcut.RecorderState
	initial   shortcut.Chord
	value     *shortcut.Chord
	candidate shortcut.Chord
	opts      shortcut.RecorderOptions
	changes   []shortcut.ChangeDetail
	afterView func()
	ui        *ui.Tester
}

func newConflictEditor(t *testing.T, footer bool) *conflictEditor {
	t.Helper()
	initial := shortcut.NewChord(ui.Ctrl, ui.KeyK)
	e := &conflictEditor{initial: initial, value: &initial, candidate: shortcut.NewChord(ui.Ctrl, ui.KeyP)}
	e.opts = shortcut.RecorderOptions{
		BindingID: "open", Scope: "editor", Label: "Open", Platform: shortcut.PlatformStandard,
		HideConflictBanner: footer, ReduceMotion: true,
		Bindings: []shortcut.Binding{{ID: "print", Label: "Print", Chord: e.candidate}},
		OnChange: func(d shortcut.ChangeDetail) { e.changes = append(e.changes, d) },
	}
	e.ui = ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Width(600).Children(func() {
			shortcut.Recorder(c.Key("recorder"), e.value, &e.state, e.opts)
			if e.opts.HideConflictBanner {
				shortcut.ConflictBanner(c.Key("footer"), e.value, &e.state, e.opts)
			}
		})
		if f := e.afterView; f != nil {
			e.afterView = nil
			f()
		}
	}, 640, 280)
	e.ui.SetLocale("en")
	t.Cleanup(e.state.Close)
	return e
}

func (e *conflictEditor) record(t *testing.T) {
	t.Helper()
	if err := e.ui.Click("Open: " + e.value.Spoken(e.opts.Platform)); err != nil {
		t.Fatal(err)
	}
	e.ui.Key(e.candidate.Modifiers, e.candidate.Key)
	if !e.state.Candidate().Equal(e.candidate) || !e.ui.HasText("Already used by Print") || *e.value != e.initial {
		t.Fatalf("after recording: candidate=%v value=%v texts=%q", e.state.Candidate(), *e.value, e.ui.Texts())
	}
}

func (e *conflictEditor) pressUse(t *testing.T) (float32, float32) {
	t.Helper()
	button, ok := e.ui.AccessByRole(ui.RoleButton, "Use anyway")
	if !ok {
		t.Fatal("missing confirmation button")
	}
	x, y := button.Bounds.X+8, button.Bounds.Y+8
	e.ui.Press(x, y)
	return x, y
}

func testConflictLayouts(t *testing.T, run func(*testing.T, bool)) {
	t.Helper()
	t.Run("inline", func(t *testing.T) { run(t, false) })
	t.Run("footer", func(t *testing.T) { run(t, true) })
}

func TestPendingConflictRetiresWithEditedBinding(t *testing.T) {
	testConflictLayouts(t, func(t *testing.T, footer bool) {
		for _, change := range []string{"storage", "id", "scope", "value"} {
			t.Run(change, func(t *testing.T) {
				e := newConflictEditor(t, footer)
				e.record(t)
				original := e.value
				want := e.initial
				x, y := e.pressUse(t)
				switch change {
				case "storage":
					other := e.initial
					e.value = &other
				case "id":
					e.opts.BindingID = "save"
				case "scope":
					e.opts.Scope = "terminal"
				case "value":
					want = shortcut.NewChord(ui.Ctrl, ui.KeyS)
					*e.value = want
				}
				// The release builds the controls with the new binding before dispatching the click.
				e.ui.Release(x, y)
				if e.ui.HasText("Use anyway") || e.state.HasConflict() || len(e.changes) != 0 ||
					*original != want || *e.value != want {
					t.Fatalf("old confirmation survived: pending=%t original=%v current=%v changes=%+v",
						e.state.HasConflict(), *original, *e.value, e.changes)
				}
			})
		}
	})
}

func TestPendingConflictRequiresConfirmationOfDisplayedBinding(t *testing.T) {
	testConflictLayouts(t, func(t *testing.T, footer bool) {
		for _, detector := range []string{"bindings", "function"} {
			t.Run(detector, func(t *testing.T) {
				e := newConflictEditor(t, footer)
				printCommand := shortcut.Conflict{ID: "print", Label: "Print"}
				if detector == "function" {
					e.opts.ConflictFunc = func(ch shortcut.Chord, id, scope string) *shortcut.Conflict {
						if ch != e.candidate || id != "open" || scope != "editor" {
							t.Fatalf("conflict lookup for %v, %q, %q", ch, id, scope)
						}
						return &printCommand
					}
				}
				e.record(t)
				x, y := e.pressUse(t)
				other := shortcut.Conflict{ID: "preview", Label: "Preview", Scope: "editor"}
				if detector == "function" {
					e.opts.ConflictFunc = func(shortcut.Chord, string, string) *shortcut.Conflict { return &other }
				} else {
					e.opts.Bindings[0] = shortcut.Binding{ID: other.ID, Label: other.Label, Scope: other.Scope, Chord: e.candidate}
				}
				// Release over the same button position before another explicit frame.
				e.ui.Release(x, y)
				got, ok := e.state.Conflict()
				if !ok || got != other || e.ui.HasText("Already used by Print") || !e.ui.HasText("Already used by Preview (editor)") ||
					*e.value != e.initial || len(e.changes) != 0 {
					t.Fatalf("replacement before confirmation: conflict=%+v value=%v changes=%+v texts=%q",
						got, *e.value, e.changes, e.ui.Texts())
				}
				original := e.value
				nextValue := shortcut.Chord{Modifiers: ui.Alt} // Unassigned host value.
				alternate := nextValue
				var latest []shortcut.ChangeDetail
				e.opts.OnChange = func(d shortcut.ChangeDetail) {
					latest = append(latest, d)
					e.state.Close()
					e.opts.BindingID = "save"
					e.value = &alternate
				}
				if err := e.ui.Click("Use anyway"); err != nil {
					t.Fatal(err)
				}
				if len(latest) != 1 || len(e.changes) != 0 || e.state.HasConflict() || *original != e.candidate ||
					alternate != nextValue {
					t.Fatalf("confirmed replacement: latest=%+v old=%+v recorded=%v alternate=%#v", latest, e.changes, *original, alternate)
				}
				d := latest[0]
				if d.Reason != shortcut.ChangeUseAnyway || d.Conflict == nil || *d.Conflict != other ||
					d.ID != "open" || d.Scope != "editor" || d.Previous != e.initial || d.Current != e.candidate {
					t.Fatalf("change detail = %+v, conflict = %+v", d, d.Conflict)
				}
			})
		}
	})
}

func TestPendingConflictDisappears(t *testing.T) {
	testConflictLayouts(t, func(t *testing.T, footer bool) {
		for _, action := range []string{"redraw", "use", "keep", "escape"} {
			t.Run(action, func(t *testing.T) {
				e := newConflictEditor(t, footer)
				e.record(t)
				remove := func() { e.opts.Bindings[0].Chord = shortcut.Chord{} }
				switch action {
				case "redraw":
					remove()
					e.ui.Frame()
				case "use":
					x, y := e.pressUse(t)
					// The host removes the binding after building the UI for the release.
					e.afterView = remove
					e.ui.Release(x, y)
				case "keep":
					button, ok := e.ui.AccessByRole(ui.RoleButton, "Keep current")
					if !ok {
						t.Fatal("missing cancellation button")
					}
					x, y := button.Bounds.X+8, button.Bounds.Y+8
					e.ui.Press(x, y)
					e.afterView = remove
					e.ui.Release(x, y)
				case "escape":
					e.afterView = remove
					e.ui.Key(0, ui.KeyEscape)
				}
				if e.state.HasConflict() || e.ui.HasText("Already used by Print") {
					t.Fatalf("removed binding is still shown: %q", e.ui.Texts())
				}
				if action == "use" {
					if *e.value != e.candidate || len(e.changes) != 1 ||
						e.changes[0].Reason != shortcut.ChangeRecorded || e.changes[0].Conflict != nil {
						t.Fatalf("record without a conflict: value=%v changes=%+v", *e.value, e.changes)
					}
				} else if *e.value != e.initial || len(e.changes) != 0 {
					t.Fatalf("discard changed the binding: value=%v changes=%+v", *e.value, e.changes)
				}
			})
		}
	})
}

func TestConflictReplacementWhileConfirmButtonFocused(t *testing.T) {
	testConflictLayouts(t, func(t *testing.T, footer bool) {
		e := newConflictEditor(t, footer)
		e.record(t)
		e.ui.Key(0, ui.KeyTab)
		if !e.ui.Focused("Use anyway") {
			t.Fatal("Tab did not focus confirmation")
		}
		e.opts.Bindings[0].Label = "Print document"
		e.ui.Key(0, ui.KeyEnter)
		if !e.state.HasConflict() || *e.value != e.initial || len(e.changes) != 0 || !e.ui.HasText("Already used by Print document") {
			t.Fatalf("keyboard accepted a changed label: value=%v texts=%q", *e.value, e.ui.Texts())
		}
		e.ui.Key(0, ui.KeyEscape)
		if e.state.HasConflict() || len(e.changes) != 0 || !e.ui.Focused("Open: Control + K") {
			t.Fatal("Escape did not cancel the replacement and return focus to the recorder")
		}
	})
}

func TestConflictConfirmationRechecksHostAfterBuilding(t *testing.T) {
	testConflictLayouts(t, func(t *testing.T, footer bool) {
		for _, change := range []string{"conflict", "value", "cancel", "restart during lookup"} {
			t.Run(change, func(t *testing.T) {
				e := newConflictEditor(t, footer)
				other := shortcut.Conflict{ID: "print", Label: "Print"}
				restart := false
				e.opts.ConflictFunc = func(shortcut.Chord, string, string) *shortcut.Conflict {
					if restart {
						e.state.Start()
					}
					return &other
				}
				e.record(t)
				want := e.initial
				x, y := e.pressUse(t)
				e.afterView = func() {
					switch change {
					case "conflict":
						other.ID = "print.selection"
					case "value":
						want = shortcut.NewChord(ui.Alt, ui.KeyS)
						*e.value = want
					case "cancel":
						e.state.Cancel()
					case "restart during lookup":
						restart = true
					}
				}
				e.ui.Release(x, y)
				if len(e.changes) != 0 || *e.value != want {
					t.Fatalf("retired activation wrote %v, changes=%+v", *e.value, e.changes)
				}
				if e.state.Recording() != restart {
					t.Fatalf("recording after lookup = %t, want %t", e.state.Recording(), restart)
				}
				got, pending := e.state.Conflict()
				if pending != (change == "conflict") || pending && got != other {
					t.Fatalf("after release: pending=%v conflict=%+v", pending, got)
				}
				if pending {
					if err := e.ui.Click("Keep current"); err != nil {
						t.Fatal(err)
					}
					if e.state.HasConflict() || *e.value != e.initial || len(e.changes) != 0 || !e.ui.Focused("Open: Control + K") {
						t.Fatal("Keep current did not discard the replacement and restore focus")
					}
				}
			})
		}
	})
}

func TestNewRecordingRetiresPressedConfirmation(t *testing.T) {
	testConflictLayouts(t, func(t *testing.T, footer bool) {
		for _, key := range []ui.Key{ui.KeyP, ui.KeyR} {
			next := shortcut.NewChord(ui.Ctrl, key)
			t.Run(next.String(), func(t *testing.T) {
				e := newConflictEditor(t, footer)
				e.record(t)
				x, y := e.pressUse(t)
				e.state.Start()
				e.ui.Frame()
				e.opts.Bindings[0].Chord = next
				e.ui.Key(next.Modifiers, next.Key)
				e.ui.Release(x, y)
				if e.state.Candidate() != next || len(e.changes) != 0 || *e.value != e.initial {
					t.Fatalf("stale release on a new recording: candidate=%v changes=%+v value=%v", e.state.Candidate(), e.changes, *e.value)
				}
				e.ui.Key(0, ui.KeyTab)
				if !e.ui.Focused("Use anyway") {
					t.Fatal("new confirmation is unreachable by Tab")
				}
				e.ui.Key(0, ui.KeySpace)
				if e.state.HasConflict() || *e.value != next || len(e.changes) != 1 || e.changes[0].Current != next {
					t.Fatalf("Space did not confirm the new recording: changes=%+v value=%v", e.changes, *e.value)
				}
			})
		}
	})
}

func TestConflictConfirmationUsesLastSuppliedBinding(t *testing.T) {
	testConflictLayouts(t, func(t *testing.T, footer bool) {
		e := newConflictEditor(t, footer)
		e.record(t)
		recorded := e.value
		other := shortcut.NewChord(ui.Ctrl, ui.KeyB)
		x, y := e.pressUse(t)
		e.afterView = func() {
			// The next view will pass this selection to the controls.
			e.value = &other
			e.opts.BindingID, e.opts.Scope = "save", "terminal"
		}
		e.ui.Release(x, y)
		if *recorded != e.candidate || other != shortcut.NewChord(ui.Ctrl, ui.KeyB) || len(e.changes) != 1 {
			t.Fatalf("last supplied binding: recorded=%v other=%v changes=%+v", *recorded, other, e.changes)
		}
		d := e.changes[0]
		if d.ID != "open" || d.Scope != "editor" || d.Reason != shortcut.ChangeUseAnyway || d.Conflict == nil || d.Conflict.ID != "print" {
			t.Fatalf("change detail = %+v, conflict = %+v", d, d.Conflict)
		}
	})
}

func TestPendingConflictFollowsBannerPlacement(t *testing.T) {
	testConflictLayouts(t, func(t *testing.T, footer bool) {
		e := newConflictEditor(t, footer)
		e.record(t)
		e.opts.HideConflictBanner = !footer
		e.ui.Frame()
		if err := e.ui.Click("Use anyway"); err != nil {
			t.Fatal(err)
		}
		if *e.value != e.candidate || len(e.changes) != 1 || e.changes[0].Conflict == nil || e.changes[0].Conflict.ID != "print" {
			t.Fatalf("changed banner placement: value=%v changes=%+v", *e.value, e.changes)
		}
	})
}
