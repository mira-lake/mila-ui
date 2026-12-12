package composer_test

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/composer"
	"github.com/mira-lake/mila-ui/ui/recorder"
)

func TestComposerReplacementIsolatesEditorAndRetainsHostSlots(t *testing.T) {
	for _, initial := range []string{"new draft", "old draft!"} {
		t.Run(initial, func(t *testing.T) {
			old, next := composer.NewState(), composer.NewState()
			t.Cleanup(old.Close)
			t.Cleanup(next.Close)
			owner := ui.NewSignal(old)
			var slots [4]*int
			outside := ui.NewSignal("")
			tt := newComposerTester(t, 720, 460, false, func() {
				slot := func(i int) func() {
					return func() {
						ui.Box()
						local := new(int)
						*local = i + 1
						if slots[i] != nil && slots[i] != local {
							t.Fatalf("host slot %d remounted", i)
						}
						slots[i] = local
					}
				}
				ui.TextInput(outside).Label("Outside")
				composer.Composer(nil, composer.Options{StateFunc: owner.Get,
					TopTray: slot(0), Header: slot(1), LeadingToolbar: slot(2), TrailingToolbar: slot(3),
				})
			})
			click(t, tt, "Message composer")
			tt.Type("old draft")
			tt.Key(0, ui.KeyHome)
			tt.Key(0, ui.KeyEnd)
			tt.Type("!")
			next.ReplaceDraft(initial)
			owner.Set(next)
			tt.Frame()
			if !tt.Focused("Message composer") {
				t.Fatal("focus did not follow the active editor")
			}
			tt.Key(ui.Cmd, ui.KeyZ)
			if next.Text != initial || old.Text != "old draft!" {
				t.Fatalf("undo after replacement: old %q, new %q", old.Text, next.Text)
			}
			for i, local := range slots {
				if local == nil || *local != i+1 {
					t.Fatalf("missing host slot %d", i)
				}
			}
			click(t, tt, "Outside")
			owner.Set(old)
			tt.Frame()
			tt.Type("still here")
			if !tt.Focused("Outside") || outside.Peek() != "still here" || old.Text != "old draft!" {
				t.Fatalf("external field lost focus on rebind: field %q, draft %q", outside.Peek(), old.Text)
			}
		})
	}
}

func TestHeldSendAndPermissionRetireWithOwner(t *testing.T) {
	a, b := composer.NewState(), composer.NewState()
	t.Cleanup(a.Close)
	t.Cleanup(b.Close)
	a.ReplaceDraft("first")
	b.ReplaceDraft("second")
	owner := ui.NewSignal(a)
	var sent []string
	tt := newComposerTester(t, 720, 480, false, func() {
		composer.Composer(nil, composer.Options{StateFunc: owner.Get, OnSubmit: func(ev composer.SubmitEvent) {
			sent = append(sent, ev.Text)
		}})
	})
	held := func(tt *testkit.Harness, role ui.AccessRole, label string, rebind func()) {
		t.Helper()
		n, ok := tt.AccessByRole(role, label)
		if !ok {
			t.Fatalf("missing %q", label)
		}
		x, y := n.Bounds.X+n.Bounds.W/2, n.Bounds.Y+n.Bounds.H/2
		tt.Press(ui.Point{X: x, Y: y}, 0)
		rebind()
		tt.Frame()
		tt.Release(ui.Point{X: x, Y: y})
	}
	held(tt, ui.RoleButton, "Send", func() { owner.Set(b) })
	if len(sent) != 0 {
		t.Fatalf("held Send delivered %q", sent)
	}
	click(t, tt, "Send")
	if !slices.Equal(sent, []string{"second"}) {
		t.Fatalf("fresh Send delivered %q", sent)
	}

	var first, second composer.ExecutionState
	t.Cleanup(first.Close)
	t.Cleanup(second.Close)
	panel := ui.NewSignal(&first)
	var permissions []string
	pp := newComposerTester(t, 800, 640, false, func() {
		composer.ExecutionPanel(nil, composer.ExecutionOptions{StateFunc: panel.Get,
			Permissions: sampleExecutionPermissions(), PermissionID: "readonly",
			OnPermissionChange: func(id string) { permissions = append(permissions, id) },
		}, 600)
	})
	held(pp, ui.RoleRadio, "Full", func() { panel.Set(&second) })
	if len(permissions) != 0 {
		t.Fatalf("old permission press delivered %q", permissions)
	}
	click(t, pp, "Full")
	if !slices.Equal(permissions, []string{"full"}) {
		t.Fatalf("fresh permission delivered %q", permissions)
	}
}

func TestHeldEscapeAfterDismissalDoesNotStopStream(t *testing.T) {
	for _, mode := range []composer.EscapeStopMode{composer.EscapeStopSingle, composer.EscapeStopDouble} {
		for _, first := range []string{"expand", "voice", "checkout"} {
			t.Run(first, func(t *testing.T) {
				state := composer.NewState()
				t.Cleanup(state.Close)
				rev := ui.NewSignal(0)
				opts := composer.Options{Status: composer.StatusStreaming, EscapeStop: mode, ReduceMotion: true}
				stops := 0
				opts.OnStop = func() { stops++ }
				switch first {
				case "expand":
					state.Expanded = true
				case "voice":
					opts.Voice.Enabled = true
					opts.Voice.Phase = recorder.Recording
					opts.Voice.OnCancel = func() { opts.Voice.Phase = recorder.Idle; rev.Set(1) }
				case "checkout":
					if !state.CheckoutBlock(state.EnqueueBlock("queued", nil, nil).ID) {
						t.Fatal("checkout failed")
					}
				}
				tt := newComposerTester(t, 720, 480, false, func() {
					composer.Composer(state, composer.Options{OptionsFunc: func() composer.Options { rev.Get(); return opts }})
				})
				click(t, tt, "Message composer")
				tt.KeyPress(0, ui.KeyEscape)
				tt.KeyRepeat(0, ui.KeyEscape)
				tt.KeyRepeat(0, ui.KeyEscape)
				tt.KeyRelease(0, ui.KeyEscape)
				if state.Expanded || state.HasActiveCheckout() || opts.Voice.Phase == recorder.Recording || stops != 0 || state.EscapeStopArmed(tt.Now()) {
					t.Fatalf("expanded=%v checkout=%v voice=%v armed=%v stops=%d", state.Expanded, state.HasActiveCheckout(), opts.Voice.Phase, state.EscapeStopArmed(tt.Now()), stops)
				}
				tt.KeyPress(0, ui.KeyEscape)
				tt.KeyRepeat(0, ui.KeyEscape)
				tt.KeyRelease(0, ui.KeyEscape)
				if mode == composer.EscapeStopDouble {
					if stops != 0 || !state.EscapeStopArmed(tt.Now()) {
						t.Fatal("one physical press did not arm exactly once")
					}
					tt.Key(0, ui.KeyEscape)
				}
				if stops != 1 {
					t.Fatalf("independent presses stopped stream %d times", stops)
				}
			})
		}
	}
}

func TestComposerRemountSameStateKeepsEditorAndDraftBinding(t *testing.T) {
	state := composer.NewState()
	t.Cleanup(state.Close)
	tick := ui.NewSignal(0)
	var editor *ui.TextAreaElement
	tt := newComposerTester(t, 720, 460, false, func() {
		ui.DynamicOn(tick.Get, func(int) {
			composer.Composer(state, composer.Options{OnEditor: func(e *ui.TextAreaElement) { editor = e }})
		})
	})
	click(t, tt, "Message composer")
	tt.Type("draft")
	native := func() string {
		t.Helper()
		field, ok := tt.AccessByRole(ui.RoleTextField, "Message composer")
		if !ok {
			t.Fatal("message editor missing")
		}
		return field.Value
	}
	for n := 1; n <= 3; n++ {
		old := editor
		tick.Set(n)
		tt.Frame()
		if old == nil || old.Valid() || editor == old || editor == nil || !editor.Valid() || native() != state.Text {
			t.Fatal("replacement failed to take ownership of the draft")
		}
		click(t, tt, "Message composer")
		tt.Key(0, ui.KeyEnd)
		tt.Type("!")
		if native() != state.Text || state.Text != "draft!" {
			t.Fatalf("after edit: native %q, draft %q", native(), state.Text)
		}
		state.ReplaceDraft("draft")
		tt.Frame()
		if native() != "draft" {
			t.Fatalf("host edit lost after replacement: %q", native())
		}
	}
}
