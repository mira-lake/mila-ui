package composer_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/dropzone"
	"github.com/mira-lake/mila-ui/x/composer"
)

func TestExistingFileLabel(t *testing.T) {
	for _, mode := range []string{"insert", "queue"} {
		t.Run(mode, func(t *testing.T) {
			f, files := draftWithSelectedFile(t)
			removed, changed := 0, 0
			f.opts.Attachments.Dropzone.OnRemove = func(dropzone.Item) { removed++ }
			f.opts.Attachments.OnAttachmentsChange = func() { changed++ }
			f.remount()
			f.MustFocus("Message composer")
			if mode == "insert" {
				f.state.InsertAttachmentAnchor("x", "file", "", "[X]", "", -1, -1)
			} else {
				f.state.QueueAttachmentAnchor("x", "file", "x.txt")
				f.Frame()
			}
			f.Frame()
			labeled := f.state.Text
			if len(f.state.References()) != 1 {
				t.Fatalf("missing label in %q", labeled)
			}
			for _, redo := range []bool{false, true} {
				want := "hello"
				if redo {
					want = labeled
					f.Key(ui.Cmd|ui.Shift, ui.KeyZ)
				} else {
					f.Key(ui.Cmd, ui.KeyZ)
				}
				f.Frame()
				data, ok := files.ItemData("x")
				if !ok || string(data) != "data" || removed != 0 || changed != 0 || f.state.Text != want || (len(f.state.References()) == 1) != redo {
					t.Fatalf("redo=%v text=%q refs=%v file=%q removed=%d changed=%d", redo, f.state.Text, f.state.References(), data, removed, changed)
				}
			}
		})
	}
}

func TestExistingFileLabelReplacement(t *testing.T) {
	f, files := draftWithSelectedFile(t)
	files.Replace([]dropzone.Item{{ID: "a", Name: "a.txt"}, {ID: "b", Name: "b.txt"}})
	removed := 0
	f.opts.Attachments.Dropzone.OnRemove = func(dropzone.Item) { removed++ }
	f.state.ReplaceDraft("")
	f.remount()
	f.state.InsertAttachmentAnchor("a", "file", "a.txt", "[A]", "", 0, 0)
	f.Frame()
	f.state.InsertAttachmentAnchor("b", "file", "b.txt", "[B]", "", 0, 3)
	f.Frame()
	f.MustFocus("Message composer")
	f.Key(ui.Cmd, ui.KeyZ)
	f.Frame()
	if f.state.Text != "[A]" || len(f.state.References()) != 1 || f.state.References()[0].ID != "a" || removed != 0 || files.Len() != 2 {
		t.Errorf("undo=%q files=%v removed=%d", f.state.Text, files.Summaries(), removed)
	}
	f.Key(ui.Cmd|ui.Shift, ui.KeyZ)
	f.Frame()
	if f.state.Text != "[B]" || len(f.state.References()) != 1 || f.state.References()[0].ID != "b" || removed != 0 || files.Len() != 2 {
		t.Errorf("redo=%q files=%v removed=%d", f.state.Text, files.Summaries(), removed)
	}
	var submitted []composer.SubmitEvent
	f.onSubmit = func(ev composer.SubmitEvent) { submitted = append(submitted, ev) }
	f.Key(ui.Cmd, ui.KeyEnter)
	if len(submitted) != 1 || len(submitted[0].Attachments) != 2 || len(submitted[0].References) != 1 || submitted[0].References[0].ID != "b" {
		t.Fatalf("submitted=%+v", submitted)
	}
}
