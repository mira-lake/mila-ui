package composer_test

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/composer"
)

func TestDraftInputBeforePublication(t *testing.T) {
	for _, mode := range []string{"submit", "replace", "pair", "switch", "paste", "compose", "select"} {
		t.Run(mode, func(t *testing.T) {
			f := newCompletionInputTest(t)
			f.opts.VerbatimWrap = prop.True
			var sent []string
			f.onSubmit = func(e composer.SubmitEvent) { sent = append(sent, e.Text); f.state.ClearDraft() }
			if mode == "switch" || mode == "paste" || mode == "compose" || mode == "select" {
				f.state.SelectDraftSlot(1)
				f.state.ReplaceDraft("next")
				f.state.SelectDraftSlot(0)
			}
			f.remount()
			click(t, f.Harness, "Message composer")
			f.Type("old")
			f.Frame()
			f.SetClipboard("fresh")
			want := []string{"nextfresh"}
			switch mode {
			case "submit":
				want = []string{"old", "fresh"}
			case "replace":
				want = []string{"newfresh"}
			case "pair":
				want = []string{"old[[x]]"}
			}
			f.batch(func() {
				switch mode {
				case "submit":
					f.Key(ui.Cmd, ui.KeyEnter)
				case "replace":
					f.state.ReplaceDraft("new")
				case "pair":
					f.Type("[[")
				case "select":
					f.state.SelectDraftSlot(1)
				default:
					f.Key(ui.Alt, ui.KeyDown)
				}
			}, func() {
				switch mode {
				case "paste":
					f.Key(ui.Cmd, ui.KeyV)
				case "compose":
					f.Compose("fr", 2)
					f.Type("fresh")
				case "pair":
					f.Type("x")
				default:
					f.Type("fresh")
				}
			}, func() { f.Key(ui.Cmd, ui.KeyEnter) })
			if !slices.Equal(sent, want) {
				t.Fatalf("sent %q, want %q (draft %q)", sent, want, f.state.Text)
			}
		})
	}
}

func TestDraftInputAfterHostEdit(t *testing.T) {
	for _, tc := range []struct{ mode, want string }{{"direct", "newX"}, {"clear", "X"}, {"switch", "hi[[X]]"}} {
		t.Run(tc.mode, func(t *testing.T) {
			f := newCompletionInputTest(t)
			f.opts.VerbatimWrap = prop.True
			f.state.SelectDraftSlot(1)
			f.state.ReplaceDraft("hi")
			f.state.SelectDraftSlot(0)
			f.state.ReplaceDraft("0123456789")
			var changes []string
			f.opts.OnTextChange = func(v string) {
				changes = append(changes, v)
				if len(changes) != 1 {
					return
				}
				switch tc.mode {
				case "clear":
					f.state.Text = ""
					f.state.Refresh()
				case "switch":
					f.state.SelectDraftSlot(1)
					f.state.WrapSelectionVerbatim()
				}
			}
			f.remount()
			click(t, f.Harness, "Message composer")
			f.Key(ui.Cmd, ui.KeyEnd)
			f.batch(func() {
				if tc.mode == "direct" {
					f.state.Text = "new"
					f.state.Refresh()
				} else {
					f.Type("a")
				}
			}, func() { f.Type("X") })
			if f.state.Text != tc.want || len(changes) == 0 || changes[len(changes)-1] != tc.want {
				t.Fatalf("draft %q changes %q, want %q", f.state.Text, changes, tc.want)
			}
		})
	}
}

func TestHeldSubmitKey(t *testing.T) {
	for _, mod := range []ui.Modifiers{0, ui.Cmd} {
		f := newCompletionInputTest(t)
		if mod == 0 {
			f.opts.SubmitShortcut = composer.SubmitEnter
		}
		sent := 0
		f.onSubmit = func(composer.SubmitEvent) { sent++ }
		f.remount()
		click(t, f.Harness, "Message composer")
		f.Type("once")
		f.KeyPress(mod, ui.KeyEnter)
		f.KeyRepeat(mod, ui.KeyEnter)
		f.KeyRelease(mod, ui.KeyEnter)
		if sent != 1 {
			t.Errorf("sent %d messages for one press", sent)
		}
	}
}

func TestSelectionAfterShorteningDraft(t *testing.T) {
	st := composer.NewState()
	defer st.Close()
	st.ReplaceDraft("long")
	st.Text = "短"
	if a, b := st.TextSelection(); a != 1 || b != 1 {
		t.Fatalf("selection %d:%d outside edited draft", a, b)
	}
}

func TestSelectionAfterReconciliation(t *testing.T) {
	for _, mounted := range []bool{false, true} {
		var f *completionInputTest
		st := composer.NewState()
		if mounted {
			f = newCompletionInputTest(t)
			st = &f.state
		} else {
			t.Cleanup(st.Close)
		}
		st.ReplaceDraft("long")
		sn := st.AddPastedSnippet("payload")
		checked := false
		check := func() {
			checked = true
			if a, b := st.TextSelection(); a != 1 || b != 1 {
				t.Errorf("mounted=%v: selection %d:%d outside %q", mounted, a, b, st.Text)
			}
		}
		if mounted {
			f.opts.Attachments.Enabled = prop.True
			f.opts.Attachments.OnAttachmentsChange = check
			st.InsertAttachmentAnchor(sn.ID, "paste", "", "[P]", "", -1, -1)
			f.remount()
			st.Text = "短"
			f.publish()
		} else {
			st.Text = "短"
			st.RemovePastedSnippet(sn.ID)
			check()
		}
		if !checked {
			t.Fatal("selection not checked")
		}
	}
}

func TestHeldSubmitDuringDraftHandoff(t *testing.T) {
	for _, mode := range []string{"checkout", "slot"} {
		t.Run(mode, func(t *testing.T) {
			f := newCompletionInputTest(t)
			st := &f.state
			st.ReplaceDraft("home")
			if mode == "checkout" {
				if !st.CheckoutBlock(st.EnqueueBlock("queued", nil, nil).ID) {
					t.Fatal("checkout failed")
				}
			} else {
				st.SelectDraftSlot(1)
				st.ReplaceDraft("send")
			}
			f.onSubmit = func(ev composer.SubmitEvent) {
				if ev.Text != "send" {
					t.Errorf("sent restored draft %q", ev.Text)
				}
				st.SelectDraftSlot(0)
			}
			f.remount()
			click(t, f.Harness, "Message composer")
			f.batch(func() { f.KeyPress(ui.Cmd, ui.KeyEnter) }, func() { f.KeyRepeat(ui.Cmd, ui.KeyEnter) })
			f.KeyRelease(ui.Cmd, ui.KeyEnter)
			if st.Text != "home" || st.HasActiveCheckout() {
				t.Fatalf("handoff failed: %q", st.Text)
			}
		})
	}
}
