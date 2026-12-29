package composer_test

import (
	"testing"

	"github.com/mira-lake/mila-ui/ui/dropzone"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/composer"
)

func TestExternalEditAroundPaste(t *testing.T) {
	for _, next := range []string{"A [P] B", "longer [P] 終"} {
		f := newCompletionInputTest(t)
		f.opts.Attachments.Enabled = prop.True
		st := &f.state
		st.ReplaceDraft("a  b")
		sn := st.AddPastedSnippet("important")
		st.InsertAttachmentAnchor(sn.ID, "paste", "", "[P]", "", 2, 2)
		f.remount()
		st.Text = next
		st.Refresh()
		f.Frame()
		if len(st.PastedSnippets()) != 1 || len(st.References()) != 1 {
			t.Errorf("lost paste in %q", st.Text)
		}
	}
}

func TestInsertOverPaste(t *testing.T) {
	st := composer.NewState()
	defer st.Close()
	old := st.AddPastedSnippet("old")
	st.InsertAttachmentAnchor(old.ID, "paste", "", "[P]", "", 0, 0)
	next := st.AddPastedSnippet("new")
	st.InsertAttachmentAnchor(next.ID, "paste", "", "[N]", "", 0, 3)
	if got := st.PastedSnippets(); len(got) != 1 || got[0].ID != next.ID {
		t.Fatalf("remaining snippets %v", got)
	}
}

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
