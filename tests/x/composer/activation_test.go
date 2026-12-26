package composer_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/dropzone"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/composer"
)

func TestComposerActionAvailability(t *testing.T) {
	for name, mode := range map[string]composer.SubmitShortcut{"enter": composer.SubmitEnter, "modified-enter": composer.SubmitModEnter} {
		t.Run(name, func(t *testing.T) {
			state := composer.NewState()
			t.Cleanup(state.Close)
			submit, stop := ui.NewSignal(true), ui.NewSignal(true)
			status := ui.NewSignal(composer.StatusIdle)
			sends, stops := 0, 0
			h := testkit.NewDeferred(t, func() {
				composer.Composer(state, composer.Options{
					Label: prop.Str("Prompt"), Status: status.Get, SubmitShortcut: mode,
					SubmitDisabled: submit.Get, StopDisabled: stop.Get, AllowEmptySubmit: prop.True,
					EscapeStop: composer.EscapeStopSingle, OnStop: func() { stops++ },
					OnSubmit: func(composer.SubmitEvent) { sends++ },
				})
			}, 640, 260, testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.Frame()
			mods := ui.Modifiers(0)
			if mode == composer.SubmitModEnter {
				mods = ui.Ctrl
			}
			send := func(blocked bool) {
				t.Helper()
				submit.Set(blocked)
				h.Frame()
				b := h.MustAccessByRole(ui.RoleButton, "Send")
				if b.Disabled != blocked {
					t.Fatal("send availability", mode, blocked)
				}
				h.ClickAt(b.Bounds.Center())
				h.MustFocus("Prompt")
				h.Key(mods, ui.KeyEnter)
			}
			send(true)
			h.Type("follow up")
			send(true)
			if sends != 0 || state.Text != "follow up" {
				t.Fatal("blocked submission or lost draft", mode, sends, state.Text)
			}
			send(false)
			if sends != 2 {
				t.Fatal("fresh send did not resume", mode, sends)
			}
			state.ClearDraft()
			status.Set(composer.StatusStreaming)
			submit.Set(true)
			for _, disabled := range []bool{true, false} {
				stop.Set(disabled)
				h.Frame()
				b := h.MustAccessByRole(ui.RoleButton, "Stop")
				if b.Disabled != disabled {
					t.Fatal("stop availability", mode, disabled)
				}
				h.ClickAt(b.Bounds.Center())
				h.MustFocus("Prompt")
				h.Key(0, ui.KeyEscape)
				if disabled && stops != 0 {
					t.Fatal("disabled stop activated", stops)
				}
			}
			if stops != 2 {
				t.Fatal("stop suppressed by submit guard", stops)
			}
		})
	}
}

func TestPressKeepsPlanAndAttachments(t *testing.T) {
	state := composer.NewState()
	defer state.Close()
	files := dropzone.NewState()
	defer files.Close()
	state.ReplaceDraft("draft")
	has := ui.NewSignal(false)
	var sent []composer.SubmitEvent
	h := testkit.NewDeferred(t, func() {
		composer.Composer(state, composer.Options{
			Label: prop.Str("Prompt"), HasAttachments: has.Get,
			Attachments: composer.AttachmentOptions{Enabled: prop.True, Files: files},
			OnSubmit:    func(e composer.SubmitEvent) { sent = append(sent, e) },
		})
	}, 810, 460, testkit.WithReduceMotion(true))
	h.SetLocale("en")
	hold := func(change func()) {
		t.Helper()
		h.Frame()
		pt := h.MustAccessByRole(ui.RoleButton, "Send").Bounds.Center()
		h.Press(pt, 0)
		change()
		h.Release(pt)
		if len(sent) != 0 {
			t.Fatal("a different draft was submitted")
		}
	}
	hold(func() { state.SetPlanMode(true) })
	hold(func() { has.Set(true) })
	hold(func() { state.AddDraftAttachment(composer.QueuedAttachment{Name: "Reference"}) })
	hold(func() { state.AddPastedSnippet("fragment") })
	hold(func() {
		added := files.AddCandidates([]dropzone.Candidate{{Name: "notes.txt", MIMEType: "text/plain", Data: []byte("one")}})
		if len(added) != 1 {
			t.Fatal("attachment was not added")
		}
	})
	h.Frame()
	h.MustClickRole(ui.RoleButton, "Send")
	if len(sent) != 1 || !sent[0].PlanMode || len(sent[0].Attachments) != 1 || len(sent[0].PastedSnippets) != 1 || len(sent[0].DraftAttachments) != 1 {
		t.Fatal("fresh submit", sent)
	}
}
