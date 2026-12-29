package composer_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/dropzone"
	"github.com/mira-lake/mila-ui/x/composer"
)

func TestCheckoutClosedFileAnchors(t *testing.T) {
	for _, id := range []string{"x", "y"} {
		for _, op := range []string{"cancel", "remove", "clear", "clear user"} {
			t.Run(op+"/"+id, func(t *testing.T) {
				f, a := draftWithSelectedFile(t)
				b := dropzone.NewStateWithItems([]dropzone.Item{{ID: id, Name: "new.txt", Data: []byte("new")}})
				defer b.Close()
				var sent []composer.SubmitEvent
				f.onSubmit = func(e composer.SubmitEvent) { sent = append(sent, e) }
				f.remount()
				st := &f.state
				st.InsertAttachmentAnchor("x", "file", "x.txt", "[X]", "", -1, -1)
				f.Frame()
				f.editor.SetTextSelection(1, 4)
				block := st.EnqueueBlock("queued", nil, nil)
				if !st.CheckoutBlock(block.ID) {
					t.Fatal("checkout")
				}
				f.opts.Attachments.Files = b
				f.remount()
				a.Close()
				switch op {
				case "cancel":
					st.CancelCheckout()
				case "remove":
					st.RemoveBlock(block.ID)
				case "clear":
					st.ClearOrchestration()
				case "clear user":
					st.ClearUserOrchestration()
				}
				if st.HasActiveCheckout() {
					t.Fatal("checkout still active")
				}
				f.Frame()
				f.MustFocus("Message composer")
				if a, z := st.TextSelection(); a != 1 || z != 4 {
					t.Errorf("selection %d..%d", a, z)
				}
				f.Key(ui.Cmd, ui.KeyEnter)
				if len(sent) != 1 || len(sent[0].References) != 0 || sent[0].Text != "hello" || len(sent[0].Attachments) != 1 || sent[0].Attachments[0].Name != "new.txt" {
					t.Fatalf("draft=%q sent=%+v", st.Text, sent)
				}
				if data, ok := sent[0].AttachmentData(id); !ok || string(data) != "new" {
					t.Fatalf("submitted data=%q", data)
				}
			})
		}
	}
}
