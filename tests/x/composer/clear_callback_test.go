package composer_test

import (
	"testing"

	"github.com/mira-lake/mila-ui/ui/dropzone"
	"github.com/mira-lake/mila-ui/x/composer"
)

func TestClearAttachmentsFromChange(t *testing.T) {
	files := dropzone.NewState()
	t.Cleanup(files.Close)
	st := composer.NewState()
	calls := 0
	attachHarness(t, st, composer.Options{Attachments: composer.AttachmentOptions{Files: files, OnAttachmentsChange: func() {
		calls++
		if calls > 2 {
			t.Fatal("repeated empty change")
		}
		st.ClearAttachments(files)
	}}})
	files.AddCandidates([]dropzone.Candidate{{Name: "a.txt", Size: 1}})
	if files.Len() != 0 || calls != 2 {
		t.Fatalf("files %v calls %d", files.Summaries(), calls)
	}
}
