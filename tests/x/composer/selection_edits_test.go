package composer_test

import (
	"testing"

	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/composer"
)

func TestPendingImageAfterOverwrite(t *testing.T) {
	f := newCompletionInputTest(t)
	f.opts.Attachments = composer.AttachmentOptions{Enabled: prop.True, InlineAnchors: prop.True}
	f.state.ReplaceDraft("A cat B cat C")
	f.remount()
	click(t, f.Harness, "Message composer")
	f.editor.SetTextSelection(2, 5)
	f.SetClipboardData(transfer.New(transfer.NewItem(transfer.Bytes(transfer.PNG, tinyTestPNG(t)))))
	f.batch(func() { f.Key(ui.Cmd, ui.KeyV) }, func() { f.Type("cats") })
	f.state.FlushAttachments()
	f.Frame()
	f.Frame()
	if f.state.Text != "A cats[Image 1] B cat C" {
		t.Fatalf("after delivery %q", f.state.Text)
	}
}
