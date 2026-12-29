package composer_test

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/dropzone"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/composer"
)

func TestClearAttachmentsAcrossSlots(t *testing.T) {
	st := composer.NewState()
	files := dropzone.NewStateWithItems([]dropzone.Item{
		{ID: "a", Name: "a.txt"},
	})
	t.Cleanup(files.Close)
	t.Cleanup(st.Close)

	var seen []int
	var sent composer.SubmitEvent
	more := false

	h := testkit.NewToolbar(t, 720, 480, false, func() {
		o := composer.Options{
			OnSubmit: func(e composer.SubmitEvent) { sent = e },
		}
		o.Attachments = composer.AttachmentOptions{
			Enabled: prop.True,
			Files:   files,
			OnAttachmentsChange: func() {
				seen = append(seen, files.Len())
				if more && files.Len() == 0 {
					more = false
					if !st.SelectDraftSlot(0) {
						t.Fatal("switch to 0")
					}
					st.ClearAttachments(files)
				}
			},
		}
		composer.Composer(st, o)
	})

	st.ReplaceDraft("hello")
	st.AddPastedSnippet("secret")
	if !st.SelectDraftSlot(1) {
		t.Fatal("switch to 1")
	}

	files.Replace([]dropzone.Item{{ID: "b", Name: "b.txt"}})
	h.Frame()

	seen = nil
	more = true
	st.ClearAttachments(files)
	h.Frame()

	h.MustFocus("Message composer")
	h.Key(ui.Cmd, ui.KeyEnter)

	if st.DraftSlotIndex() != 0 ||
		sent.Text != "hello" ||
		len(sent.Attachments) != 0 ||
		len(sent.PastedSnippets) != 0 ||
		!slices.Equal(seen, []int{0, 1, 0}) {
		t.Fatalf("seen=%v text=%q files=%d snippets=%d",
			seen, sent.Text,
			len(sent.Attachments), len(sent.PastedSnippets))
	}
}
