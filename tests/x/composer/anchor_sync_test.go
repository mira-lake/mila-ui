package composer_test

import (
	"testing"

	"github.com/mira-lake/mila-ui/ui/dropzone"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/composer"
)

func TestCloseDuringSourceChange(t *testing.T) {
	f := newCompletionInputTest(t)
	files := dropzone.NewStateWithItems([]dropzone.Item{{ID: "x", Name: "x.txt"}})
	defer files.Close()
	f.opts.Attachments = composer.AttachmentOptions{Enabled: prop.True, Files: files, InlineAnchors: prop.True}
	f.state.InsertAttachmentAnchor("x", "file", "", "[X]", "", 0, 0)
	f.remount()
	other := dropzone.NewState()
	defer other.Close()
	f.opts.Attachments.Files = other
	closed := false
	f.opts.OnTextChange = func(string) { closed = true; f.state.Close() }
	f.remount()
	if !closed {
		t.Fatal("missing change notification")
	}
}
