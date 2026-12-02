package composer_test

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/composer"
	"github.com/mira-lake/mila-ui/ui/recorder"
)

func TestComposerReplacementIsolatesEditorAndRetainsHostSlots(t *testing.T) {
	for _, initial := range []string{"new draft", "old draft!"} {
		t.Run(initial, func(t *testing.T) {
			old, next := composer.NewState(), composer.NewState()
			t.Cleanup(old.Close)
			t.Cleanup(next.Close)
			owner := old
			var slots [4]*int
			slot := func(i int) func(*ui.Context) {
				return func(c *ui.Context) {
					el := ui.Box(c)
					local := ui.Local(el, "host", func() int { return i + 1 })
					if slots[i] != nil && slots[i] != local {
						t.Fatalf("host slot %d remounted", i)
					}
					slots[i] = local
				}
			}
			var outside string
			tt := newComposerTester(720, 460, false, func(c *ui.Context) {
				ui.TextInput(c, &outside).Label("Outside")
				composer.Composer(c.Key("prompt"), owner, composer.Options{
					TopTray: slot(0), Header: slot(1), LeadingToolbar: slot(2), TrailingToolbar: slot(3),
				})
			})
			click(t, tt, "Message composer")
			tt.Type("old draft")
			tt.Key(0, ui.KeyHome)
			tt.Key(0, ui.KeyEnd)
			tt.Type("!")
			next.ReplaceDraft(initial)
			owner = next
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
			owner = old
			tt.Frame()
			tt.Type("still here")
			if !tt.Focused("Outside") || outside != "still here" || old.Text != "old draft!" {
				t.Fatalf("external field lost focus on rebind: field %q, draft %q", outside, old.Text)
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
	owner := a
	var sent []string
	tt := newComposerTester(720, 480, false, func(c *ui.Context) {
		composer.Composer(c.Key("composer"), owner, composer.Options{OnSubmit: func(ev composer.SubmitEvent) {
			sent = append(sent, ev.Text)
		}})
	})
	held := func(tt *ui.Tester, role ui.Role, label string, rebind func()) {
		t.Helper()
		n, ok := tt.AccessByRole(role, label)
		if !ok {
			t.Fatalf("missing %q", label)
		}
		x, y := n.Bounds.X+n.Bounds.W/2, n.Bounds.Y+n.Bounds.H/2
		tt.Press(x, y)
		rebind()
		tt.Frame()
		tt.Release(x, y)
	}
	held(tt, ui.RoleButton, "Send", func() { owner = b })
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
	panel := &first
	var permissions []string
	pp := newComposerTester(800, 640, false, func(c *ui.Context) {
		composer.ExecutionPanel(c.Key("panel"), panel, composer.ExecutionOptions{
			Permissions: sampleExecutionPermissions(), PermissionID: "readonly",
			OnPermissionChange: func(id string) { permissions = append(permissions, id) },
		}, 600)
	})
	held(pp, ui.RoleRadio, "Full", func() { panel = &second })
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
				opts := composer.Options{Status: composer.StatusStreaming, EscapeStop: mode, ReduceMotion: true}
				stops := 0
				opts.OnStop = func() { stops++ }
				switch first {
				case "expand":
					state.Expanded = true
				case "voice":
					opts.Voice.Enabled = true
					opts.Voice.Phase = recorder.Recording
					opts.Voice.OnCancel = func() { opts.Voice.Phase = recorder.Idle }
				case "checkout":
					if !state.CheckoutBlock(state.EnqueueBlock("queued", nil, nil).ID) {
						t.Fatal("checkout failed")
					}
				}
				tt := newComposerTester(720, 480, false, func(c *ui.Context) { composer.Composer(c, state, opts) })
				click(t, tt, "Message composer")
				tt.KeyDown(ui.KeyEscape)
				tt.KeyRepeat(0, ui.KeyEscape)
				tt.KeyRepeat(0, ui.KeyEscape)
				tt.KeyUp(ui.KeyEscape)
				if state.Expanded || state.HasActiveCheckout() || opts.Voice.Phase == recorder.Recording || stops != 0 || state.EscapeStopArmed(tt.Now()) {
					t.Fatalf("expanded=%v checkout=%v voice=%v armed=%v stops=%d", state.Expanded, state.HasActiveCheckout(), opts.Voice.Phase, state.EscapeStopArmed(tt.Now()), stops)
				}
				tt.KeyDown(ui.KeyEscape)
				tt.KeyRepeat(0, ui.KeyEscape)
				tt.KeyUp(ui.KeyEscape)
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
