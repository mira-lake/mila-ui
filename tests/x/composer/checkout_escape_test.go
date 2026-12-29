package composer_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/dropzone"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/composer"
)

func TestCheckoutEscapeAfterHostReplacement(t *testing.T) {
	files := dropzone.NewState()
	t.Cleanup(files.Close)
	st := composer.NewState()
	t.Cleanup(st.Close)
	mounted := ui.NewSignal(true)
	stops := 0
	h := testkit.NewToolbar(t, 800, 480, false, func() {
		ui.Show(mounted.Get, func() {
			composer.Composer(st, composer.Options{Attachments: composer.AttachmentOptions{Enabled: prop.True, Files: files}, Orchestration: composer.OrchestrationOptions{Enabled: true}, EscapeStop: composer.EscapeStopSingle, Status: statusVal(composer.StatusStreaming), OnStop: func() { stops++ }})
		})
	})
	if !st.CheckoutBlock(st.EnqueueBlock("one", nil, nil).ID) {
		t.Fatal("checkout failed")
	}
	st.ReplaceDraft("")
	h.Frame()
	mounted.Set(false)
	h.Frame()
	files.Replace(nil)
	mounted.Set(true)
	h.Frame()
	h.MustFocus("Message composer")
	h.Key(0, ui.KeyEscape)
	if stops != 0 || st.HasActiveCheckout() {
		t.Fatalf("stops %d checkout %t", stops, st.HasActiveCheckout())
	}
}

func TestReadOnlyCheckoutEscape(t *testing.T) {
	for _, mode := range []composer.EscapeStopMode{composer.EscapeStopSingle, composer.EscapeStopDouble} {
		st := composer.NewState()
		t.Cleanup(st.Close)
		stops := 0
		locked := ui.NewSignal(false)
		h := testkit.NewToolbar(t, 800, 480, false, func() {
			composer.Composer(st, composer.Options{ReadOnly: locked.Get, Orchestration: composer.OrchestrationOptions{Enabled: true}, EscapeStop: mode, Status: statusVal(composer.StatusStreaming), OnStop: func() { stops++ }})
		})
		if !st.CheckoutBlock(st.EnqueueBlock("one", nil, nil).ID) {
			t.Fatal("checkout failed")
		}
		st.ReplaceDraft("")
		locked.Set(true)
		h.Frame()
		h.MustFocus("Message composer")
		h.Key(0, ui.KeyEscape)
		h.Key(0, ui.KeyEscape)
		if stops != 0 || !st.HasActiveCheckout() {
			t.Errorf("mode %v stops %d checkout %t", mode, stops, st.HasActiveCheckout())
		}
	}
}
