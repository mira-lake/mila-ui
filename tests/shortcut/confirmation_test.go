package shortcut_test

import (
	"slices"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/shortcut"
)

type conflictEditor struct {
	state       shortcut.RecorderState
	initial     shortcut.Chord
	value       *ui.Signal[*ui.Signal[shortcut.Chord]]
	candidate   shortcut.Chord
	bindingID   *ui.Signal[string]
	scope       *ui.Signal[string]
	hideBanner  *ui.Signal[bool]
	bindings    *ui.Signal[[]shortcut.Binding]
	conflictFn  func(shortcut.Chord, string, string) *shortcut.Conflict
	useConflict bool
	onChangeFn  func(shortcut.ChangeDetail)
	changes     []shortcut.ChangeDetail
	h           *testkit.Harness
}

func newConflictEditor(t *testing.T, footer bool) *conflictEditor {
	t.Helper()
	initial := shortcut.NewChord(ui.Ctrl, ui.KeyK)
	cand := shortcut.NewChord(ui.Ctrl, ui.KeyP)
	e := &conflictEditor{
		initial:    initial,
		value:      ui.NewSignal(ui.NewSignal(initial)),
		candidate:  cand,
		bindingID:  ui.NewSignal("open"),
		scope:      ui.NewSignal("editor"),
		hideBanner: ui.NewSignal(footer),
		bindings: ui.NewSignalFunc([]shortcut.Binding{
			{ID: "print", Label: "Print", Chord: cand},
		}, slices.Equal),
	}
	e.onChangeFn = func(d shortcut.ChangeDetail) { e.changes = append(e.changes, d) }

	opts := shortcut.RecorderOptions{
		BindingID:          e.bindingID.Get,
		Scope:              e.scope.Get,
		Label:              prop.Str("Open"),
		Platform:           shortcut.PlatformStandard,
		HideConflictBanner: footer,
		Bindings:           e.bindings.Get,
		OnChange: func(d shortcut.ChangeDetail) {
			if e.onChangeFn != nil {
				e.onChangeFn(d)
			}
		},
	}
	e.h = testkit.New(t, func() {
		if e.useConflict {
			opts.ConflictFunc = func(ch shortcut.Chord, id, scope string) *shortcut.Conflict {
				if e.conflictFn != nil {
					return e.conflictFn(ch, id, scope)
				}
				return nil
			}
		}
		ui.Column().Style(s.Width(600)).Children(func() {
			ui.DynamicOn(func() *ui.Signal[shortcut.Chord] { return e.value.Get() }, func(v *ui.Signal[shortcut.Chord]) {
				shortcut.Recorder(v, &e.state, opts).Key("recorder")
				if footer {
					shortcut.ConflictBanner(v, &e.state, opts).Key("footer")
				}
			})
		})
	}, testkit.WithSize(640, 280), testkit.WithReduceMotion(true))
	e.h.SetLocale("en")
	t.Cleanup(e.state.Reset)
	return e
}

func (e *conflictEditor) curChord() shortcut.Chord {
	return e.value.Peek().Peek()
}

func (e *conflictEditor) record(t *testing.T) {
	t.Helper()
	e.h.MustClick("Open: " + e.curChord().Spoken(shortcut.PlatformStandard))
	e.h.Key(e.candidate.Modifiers, e.candidate.Key)
	if !e.state.Candidate().Equal(e.candidate) || !e.h.HasText("Already used by Print") || e.curChord() != e.initial {
		t.Fatalf("after recording: candidate=%v value=%v texts=%q", e.state.Candidate(), e.curChord(), e.h.Texts())
	}
}

func (e *conflictEditor) pressUse(t *testing.T) ui.Point {
	t.Helper()
	btn := e.h.MustAccessByRole(ui.RoleButton, "Use anyway")
	p := pt(btn.Bounds.X+8, btn.Bounds.Y+8)
	e.h.Press(p, 0)
	return p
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
				original := e.value.Peek()
				want := e.initial
				p := e.pressUse(t)
				switch change {
				case "storage":
					e.value.Set(ui.NewSignal(e.initial))
				case "id":
					e.bindingID.Set("save")
				case "scope":
					e.scope.Set("terminal")
				case "value":
					want = shortcut.NewChord(ui.Ctrl, ui.KeyS)
					original.Set(want)
				}
				e.h.Release(p)
				if e.h.HasText("Use anyway") || e.state.HasConflict() || len(e.changes) != 0 ||
					original.Peek() != want || e.curChord() != want {
					t.Fatalf("old confirmation survived: pending=%t original=%v current=%v changes=%+v",
						e.state.HasConflict(), original.Peek(), e.curChord(), e.changes)
				}
			})
		}
	})
}

func TestPendingConflictRequiresConfirmationOfDisplayedBinding(t *testing.T) {
	testConflictLayouts(t, func(t *testing.T, footer bool) {
		for _, detector := range []string{"bindings", "function"} {
			t.Run(detector, func(t *testing.T) {
				printCommand := shortcut.Conflict{ID: "print", Label: "Print"}
				other := shortcut.Conflict{ID: "preview", Label: "Preview", Scope: "editor"}
				curConfSig := ui.NewSignal(&printCommand)

				initial := shortcut.NewChord(ui.Ctrl, ui.KeyK)
				cand := shortcut.NewChord(ui.Ctrl, ui.KeyP)
				var state shortcut.RecorderState
				valSig := ui.NewSignal(ui.NewSignal(initial))
				idSig := ui.NewSignal("open")
				bindingsSig := ui.NewSignalFunc([]shortcut.Binding{{ID: "print", Label: "Print", Chord: cand}}, slices.Equal)
				var changes []shortcut.ChangeDetail
				onChangeFn := func(d shortcut.ChangeDetail) { changes = append(changes, d) }

				opts := shortcut.RecorderOptions{
					BindingID:          idSig.Get,
					Scope:              prop.Str("editor"),
					Label:              prop.Str("Open"),
					Platform:           shortcut.PlatformStandard,
					HideConflictBanner: footer,
					Bindings:           bindingsSig.Get,
					OnChange:           func(d shortcut.ChangeDetail) { onChangeFn(d) },
				}
				if detector == "function" {
					opts.ConflictFunc = func(ch shortcut.Chord, id, scope string) *shortcut.Conflict {
						if ch != cand || id != "open" || scope != "editor" {
							t.Fatalf("conflict lookup for %v, %q, %q", ch, id, scope)
						}
						return curConfSig.Get()
					}
				}
				h := testkit.New(t, func() {
					ui.Column().Style(s.Width(600)).Children(func() {
						ui.DynamicOn(func() *ui.Signal[shortcut.Chord] { return valSig.Get() }, func(v *ui.Signal[shortcut.Chord]) {
							shortcut.Recorder(v, &state, opts).Key("recorder")
							if footer {
								shortcut.ConflictBanner(v, &state, opts).Key("footer")
							}
						})
					})
				}, testkit.WithSize(640, 280), testkit.WithReduceMotion(true))
				h.SetLocale("en")
				t.Cleanup(state.Reset)

				h.MustClick("Open: Control + K")
				h.Key(cand.Modifiers, cand.Key)
				btn := h.MustAccessByRole(ui.RoleButton, "Use anyway")
				p := pt(btn.Bounds.X+8, btn.Bounds.Y+8)
				h.Press(p, 0)
				if detector == "function" {
					curConfSig.Set(&other)
				} else {
					bindingsSig.Set([]shortcut.Binding{{ID: other.ID, Label: other.Label, Scope: other.Scope, Chord: cand}})
				}
				// Release over the same button position before another explicit frame.
				h.Release(p)
				got, ok := state.Conflict()
				if !ok || got != other || h.HasText("Already used by Print") || !h.HasText("Already used by Preview (editor)") ||
					valSig.Peek().Peek() != initial || len(changes) != 0 {
					t.Fatalf("replacement before confirmation: conflict=%+v value=%v changes=%+v texts=%q",
						got, valSig.Peek().Peek(), changes, h.Texts())
				}
				original := valSig.Peek()
				nextValue := shortcut.Chord{Modifiers: ui.Alt}
				alternate := ui.NewSignal(nextValue)
				var latest []shortcut.ChangeDetail
				onChangeFn = func(d shortcut.ChangeDetail) {
					latest = append(latest, d)
					state.Reset()
					idSig.Set("save")
					valSig.Set(alternate)
				}
				h.MustClick("Use anyway")
				if len(latest) != 1 || len(changes) != 0 || state.HasConflict() || original.Peek() != cand ||
					alternate.Peek() != nextValue {
					t.Fatalf("confirmed replacement: latest=%+v old=%+v recorded=%v alternate=%#v", latest, changes, original.Peek(), alternate.Peek())
				}
				d := latest[0]
				if d.Reason != shortcut.ChangeUseAnyway || d.Conflict == nil || *d.Conflict != other ||
					d.ID != "open" || d.Scope != "editor" || d.Previous != initial || d.Current != cand {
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
				remove := func() {
					e.bindings.Set([]shortcut.Binding{{ID: "print", Label: "Print"}})
				}
				switch action {
				case "redraw":
					remove()
					e.h.Frame()
				case "use":
					p := e.pressUse(t)
					// Mutate the backing slice in place without triggering a frame refresh
					// so ConfirmPending detects the vanished conflict at click time.
					e.bindings.Peek()[0].Chord = shortcut.Chord{}
					e.h.Release(p)
				case "keep":
					btn := e.h.MustAccessByRole(ui.RoleButton, "Keep current")
					p := pt(btn.Bounds.X+8, btn.Bounds.Y+8)
					e.h.Press(p, 0)
					e.bindings.Peek()[0].Chord = shortcut.Chord{}
					e.h.Release(p)
				case "escape":
					e.bindings.Peek()[0].Chord = shortcut.Chord{}
					e.h.Key(0, ui.KeyEscape)
				}
				if e.state.HasConflict() || e.h.HasText("Already used by Print") {
					t.Fatalf("removed binding is still shown: %q", e.h.Texts())
				}
				if action == "use" {
					if e.curChord() != e.candidate || len(e.changes) != 1 ||
						e.changes[0].Reason != shortcut.ChangeRecorded || e.changes[0].Conflict != nil {
						t.Fatalf("record without a conflict: value=%v changes=%+v", e.curChord(), e.changes)
					}
				} else if e.curChord() != e.initial || len(e.changes) != 0 {
					t.Fatalf("discard changed the binding: value=%v changes=%+v", e.curChord(), e.changes)
				}
			})
		}
	})
}

func TestConflictReplacementWhileConfirmButtonFocused(t *testing.T) {
	testConflictLayouts(t, func(t *testing.T, footer bool) {
		e := newConflictEditor(t, footer)
		e.record(t)
		e.h.Key(0, ui.KeyTab)
		if !e.h.Focused("Use anyway") {
			t.Fatal("Tab did not focus confirmation")
		}
		e.bindings.Set([]shortcut.Binding{{ID: "print", Label: "Print document", Chord: e.candidate}})
		e.h.Key(0, ui.KeyEnter)
		if !e.state.HasConflict() || e.curChord() != e.initial || len(e.changes) != 0 || !e.h.HasText("Already used by Print document") {
			t.Fatalf("keyboard accepted a changed label: value=%v texts=%q", e.curChord(), e.h.Texts())
		}
		e.h.Key(0, ui.KeyEscape)
		if e.state.HasConflict() || len(e.changes) != 0 || !e.h.Focused("Open: Control + K") {
			t.Fatal("Escape did not cancel the replacement and return focus to the recorder")
		}
	})
}

func TestConflictConfirmationRechecksHostAfterBuilding(t *testing.T) {
	testConflictLayouts(t, func(t *testing.T, footer bool) {
		for _, change := range []string{"conflict", "value", "cancel", "restart during lookup"} {
			t.Run(change, func(t *testing.T) {
				initial := shortcut.NewChord(ui.Ctrl, ui.KeyK)
				cand := shortcut.NewChord(ui.Ctrl, ui.KeyP)
				var state shortcut.RecorderState
				val := ui.NewSignal(initial)
				other := shortcut.Conflict{ID: "print", Label: "Print"}
				restart := false
				var changes []shortcut.ChangeDetail
				opts := shortcut.RecorderOptions{
					BindingID:          prop.Str("open"),
					Scope:              prop.Str("editor"),
					Label:              prop.Str("Open"),
					Platform:           shortcut.PlatformStandard,
					HideConflictBanner: footer,
					ConflictFunc: func(shortcut.Chord, string, string) *shortcut.Conflict {
						if restart {
							state.Start()
						}
						cp := other
						return &cp
					},
					OnChange: func(d shortcut.ChangeDetail) { changes = append(changes, d) },
				}
				h := testkit.New(t, func() {
					ui.Column().Style(s.Width(600)).Children(func() {
						shortcut.Recorder(val, &state, opts).Key("recorder")
						if footer {
							shortcut.ConflictBanner(val, &state, opts).Key("footer")
						}
					})
				}, testkit.WithSize(640, 280), testkit.WithReduceMotion(true))
				h.SetLocale("en")
				t.Cleanup(state.Reset)

				h.MustClick("Open: Control + K")
				h.Key(cand.Modifiers, cand.Key)
				want := initial
				btn := h.MustAccessByRole(ui.RoleButton, "Use anyway")
				p := pt(btn.Bounds.X+8, btn.Bounds.Y+8)
				h.Press(p, 0)
				switch change {
				case "conflict":
					other.ID = "print.selection"
				case "value":
					want = shortcut.NewChord(ui.Alt, ui.KeyS)
					val.Set(want)
				case "cancel":
					state.Cancel()
				case "restart during lookup":
					restart = true
				}
				h.Release(p)
				if len(changes) != 0 || val.Peek() != want {
					t.Fatalf("retired activation wrote %v, changes=%+v", val.Peek(), changes)
				}
				if state.Recording() != restart {
					t.Fatalf("recording after lookup = %t, want %t", state.Recording(), restart)
				}
				got, pending := state.Conflict()
				if pending != (change == "conflict") || pending && got != other {
					t.Fatalf("after release: pending=%v conflict=%+v", pending, got)
				}
				if pending {
					h.MustClick("Keep current")
					if state.HasConflict() || val.Peek() != initial || len(changes) != 0 || !h.Focused("Open: Control + K") {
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
				p := e.pressUse(t)
				e.state.Start()
				e.h.Frame()
				e.bindings.Set([]shortcut.Binding{{ID: "print", Label: "Print", Chord: next}})
				e.h.Key(next.Modifiers, next.Key)
				e.h.Release(p)
				if e.state.Candidate() != next || len(e.changes) != 0 || e.curChord() != e.initial {
					t.Fatalf("stale release on a new recording: candidate=%v changes=%+v value=%v", e.state.Candidate(), e.changes, e.curChord())
				}
				e.h.Key(0, ui.KeyTab)
				if !e.h.Focused("Use anyway") {
					t.Fatal("new confirmation is unreachable by Tab")
				}
				e.h.Key(0, ui.KeySpace)
				if e.state.HasConflict() || e.curChord() != next || len(e.changes) != 1 || e.changes[0].Current != next {
					t.Fatalf("Space did not confirm the new recording: changes=%+v value=%v", e.changes, e.curChord())
				}
			})
		}
	})
}

func TestPendingConflictFollowsBannerPlacement(t *testing.T) {
	testConflictLayouts(t, func(t *testing.T, footer bool) {
		initial := shortcut.NewChord(ui.Ctrl, ui.KeyK)
		cand := shortcut.NewChord(ui.Ctrl, ui.KeyP)
		val := ui.NewSignal(initial)
		var state shortcut.RecorderState
		inFooter := ui.NewSignal(footer)
		var changes []shortcut.ChangeDetail
		opts := shortcut.RecorderOptions{
			BindingID:          prop.Str("open"),
			Scope:              prop.Str("editor"),
			Label:              prop.Str("Open"),
			Platform:           shortcut.PlatformStandard,
			HideConflictBanner: true,
			Bindings:           func() []shortcut.Binding { return []shortcut.Binding{{ID: "print", Label: "Print", Chord: cand}} },
			OnChange:           func(d shortcut.ChangeDetail) { changes = append(changes, d) },
		}
		h := testkit.New(t, func() {
			ui.Column().Style(s.Width(600)).Children(func() {
				shortcut.Recorder(val, &state, opts).Key("recorder")
				ui.Show(func() bool { return !inFooter.Get() }, func() {
					shortcut.ConflictBanner(val, &state, opts).Key("inline-slot")
				})
				ui.Show(inFooter.Get, func() {
					shortcut.ConflictBanner(val, &state, opts).Key("footer-slot")
				})
			})
		}, testkit.WithSize(640, 280), testkit.WithReduceMotion(true))
		h.SetLocale("en")
		t.Cleanup(state.Reset)

		h.MustClick("Open: Control + K")
		h.Key(cand.Modifiers, cand.Key)
		if !state.HasConflict() || !h.HasText("Already used by Print") {
			t.Fatalf("expected pending conflict before placement move: texts=%q", h.Texts())
		}
		inFooter.Set(!footer)
		h.Frame()
		h.MustClick("Use anyway")
		if val.Peek() != cand || len(changes) != 1 || changes[0].Conflict == nil || changes[0].Conflict.ID != "print" {
			t.Fatalf("changed banner placement: value=%v changes=%+v", val.Peek(), changes)
		}
	})
}

func TestStandaloneConflictBannerSwappingBetweenTwoPendingStates(t *testing.T) {
	initialA := shortcut.NewChord(ui.Ctrl, ui.KeyK)
	initialB := shortcut.NewChord(ui.Ctrl, ui.KeyL)
	candA := shortcut.NewChord(ui.Ctrl, ui.KeyP)
	candB := shortcut.NewChord(ui.Ctrl, ui.KeyF)

	valA := ui.NewSignal(initialA)
	valB := ui.NewSignal(initialB)
	var stateA, stateB shortcut.RecorderState
	t.Cleanup(stateA.Reset)
	t.Cleanup(stateB.Reset)

	var changesA, changesB []shortcut.ChangeDetail
	selectB := ui.NewSignal(false)

	winA := testkit.New(t, func() {
		shortcut.Recorder(valA, &stateA, shortcut.RecorderOptions{
			BindingID:          prop.Str("act.a"),
			Label:              prop.Str("Action A"),
			Platform:           shortcut.PlatformStandard,
			HideConflictBanner: true,
			Bindings:           func() []shortcut.Binding { return []shortcut.Binding{{ID: "print", Label: "Print", Chord: candA}} },
			OnChange:           func(d shortcut.ChangeDetail) { changesA = append(changesA, d) },
		}).Key("rec-a")
	}, testkit.WithSize(420, 140), testkit.WithReduceMotion(true))
	winA.SetLocale("en")

	winB := testkit.New(t, func() {
		shortcut.Recorder(valB, &stateB, shortcut.RecorderOptions{
			BindingID:          prop.Str("act.b"),
			Label:              prop.Str("Action B"),
			Platform:           shortcut.PlatformStandard,
			HideConflictBanner: true,
			Bindings:           func() []shortcut.Binding { return []shortcut.Binding{{ID: "find", Label: "Find", Chord: candB}} },
			OnChange:           func(d shortcut.ChangeDetail) { changesB = append(changesB, d) },
		}).Key("rec-b")
	}, testkit.WithSize(420, 140), testkit.WithReduceMotion(true))
	winB.SetLocale("en")

	footer := testkit.New(t, func() {
		ui.DynamicOn(selectB.Get, func(useB bool) {
			if useB {
				shortcut.ConflictBanner(valB, &stateB, shortcut.RecorderOptions{
					BindingID: prop.Str("act.b"),
					Platform:  shortcut.PlatformStandard,
				}).Key("shared-footer")
				return
			}
			shortcut.ConflictBanner(valA, &stateA, shortcut.RecorderOptions{
				BindingID: prop.Str("act.a"),
				Platform:  shortcut.PlatformStandard,
			}).Key("shared-footer")
		})
	}, testkit.WithSize(560, 160), testkit.WithReduceMotion(true))
	footer.SetLocale("en")

	recordBoth := func() {
		stateA.Start()
		winA.Frame()
		winA.Key(candA.Modifiers, candA.Key)
		stateB.Start()
		winB.Frame()
		winB.Key(candB.Modifiers, candB.Key)
		footer.Frame()
		if !stateA.HasConflict() || !stateB.HasConflict() {
			t.Fatalf("expected both recorders pending: A=%t B=%t", stateA.HasConflict(), stateB.HasConflict())
		}
	}

	// 1. Swap footer from A to B between press and release on Use anyway:
	// stale press must write neither A nor B; subsequent click confirms strictly B.
	recordBoth()
	if !footer.HasText("Already used by Print") {
		t.Fatalf("expected footer to show A conflict, texts=%q", footer.Texts())
	}
	useBtn := footer.MustAccessByRole(ui.RoleButton, "Use anyway")
	p := pt(useBtn.Bounds.X+8, useBtn.Bounds.Y+8)
	footer.Press(p, 0)
	selectB.Set(true)
	footer.Release(p)
	footer.Frame()
	if !valA.Peek().Equal(initialA) || len(changesA) != 0 {
		t.Fatalf("stale release mutated A: valA=%v changesA=%+v", valA.Peek(), changesA)
	}
	if !valB.Peek().Equal(initialB) || len(changesB) != 0 {
		t.Fatalf("stale release prematurely confirmed B: valB=%v changesB=%+v", valB.Peek(), changesB)
	}
	if !footer.HasText("Already used by Find") || footer.HasText("Already used by Print") {
		t.Fatalf("footer did not switch to B conflict: texts=%q", footer.Texts())
	}
	footer.MustClick("Use anyway")
	footer.Frame()
	if !valA.Peek().Equal(initialA) || len(changesA) != 0 {
		t.Fatalf("confirming B mutated A: valA=%v changesA=%+v", valA.Peek(), changesA)
	}
	if !valB.Peek().Equal(candB) || len(changesB) != 1 || changesB[0].ID != "act.b" {
		t.Fatalf("confirming B failed: valB=%v changesB=%+v", valB.Peek(), changesB)
	}

	// 2. Clean swap from A to B while both are pending remounts banner cleanly to B.
	valB.Set(initialB)
	selectB.Set(false)
	footer.Frame()
	recordBoth()
	if !footer.HasText("Already used by Print") {
		t.Fatalf("expected A conflict before swap, texts=%q", footer.Texts())
	}
	selectB.Set(true)
	footer.Frame()
	if !footer.HasText("Already used by Find") || footer.HasText("Already used by Print") {
		t.Fatalf("footer did not remount to B conflict: texts=%q", footer.Texts())
	}
	footer.MustClick("Use anyway")
	footer.Frame()
	if !valA.Peek().Equal(initialA) || len(changesA) != 0 {
		t.Fatalf("second confirm mutated A: valA=%v changesA=%+v", valA.Peek(), changesA)
	}
	if !valB.Peek().Equal(candB) || len(changesB) != 2 {
		t.Fatalf("second confirm did not update B: valB=%v changesB=%+v", valB.Peek(), changesB)
	}
}

func TestConflictBannerUnmountAfterReplacementDiscardsPending(t *testing.T) {
	var state shortcut.RecorderState
	initial := shortcut.NewChord(ui.Ctrl, ui.KeyK)
	cand := shortcut.NewChord(ui.Ctrl, ui.KeyP)
	val := ui.NewSignal(initial)
	showBanner := ui.NewSignal(true)
	bindings := ui.NewSignalFunc([]shortcut.Binding{
		{ID: "print", Label: "Print", Chord: cand},
	}, slices.Equal)

	opts := shortcut.RecorderOptions{
		BindingID:          prop.Str("open"),
		Scope:              prop.Str("editor"),
		Label:              prop.Str("Open"),
		Platform:           shortcut.PlatformStandard,
		HideConflictBanner: true,
		Bindings:           bindings.Get,
	}
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(600)).Children(func() {
			shortcut.Recorder(val, &state, opts)
			ui.Show(showBanner, func() {
				shortcut.ConflictBanner(val, &state, opts)
			})
		})
	}, testkit.WithSize(640, 280), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	t.Cleanup(state.Reset)

	h.MustClick("Open: " + initial.Spoken(shortcut.PlatformStandard))
	h.Key(cand.Modifiers, cand.Key)
	h.Frame()
	if !state.HasConflict() {
		t.Fatal("expected initial pending conflict")
	}

	bindings.Set([]shortcut.Binding{
		{ID: "palette", Label: "Command Palette", Chord: cand},
	})
	h.Frame()
	if !state.HasConflict() {
		t.Fatal("expected replaced pending conflict")
	}

	showBanner.Set(false)
	h.Frame()
	h.Frame()
	if state.HasConflict() {
		t.Fatal("pending conflict remained active after replaced ConflictBanner unmounted")
	}
}

func TestClearSpaceHoldAcrossBindingIdentitySwapRejectsRelease(t *testing.T) {
	var state shortcut.RecorderState
	bindingID := ui.NewSignal("open")
	val := ui.NewSignal(shortcut.NewChord(ui.Ctrl, ui.KeyK))
	var changes []shortcut.ChangeDetail

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(480)).Children(func() {
			shortcut.Recorder(val, &state, shortcut.RecorderOptions{
				BindingID: bindingID.Get,
				Scope:     prop.Str("editor"),
				Label:     prop.Str("Action"),
				Clearable: true,
				Platform:  shortcut.PlatformStandard,
				OnChange:  func(d shortcut.ChangeDetail) { changes = append(changes, d) },
			})
		})
	}, testkit.WithSize(520, 200), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	t.Cleanup(state.Reset)

	h.Key(0, ui.KeyTab)
	h.Key(0, ui.KeyTab)
	h.KeyPress(0, ui.KeySpace)
	bindingID.Set("save")
	h.Frame()
	h.KeyUp(0, ui.KeySpace)

	if len(changes) != 0 || val.Peek().IsZero() {
		t.Fatalf("Space release across BindingID swap cleared replacement binding: val=%v changes=%+v", val.Peek(), changes)
	}
}
