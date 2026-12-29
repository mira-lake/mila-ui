package composer_test

import (
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/dropzone"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/composer"
)

func TestAttachmentEditObserver(t *testing.T) {
	for _, action := range []string{"disable", "remove", "restore"} {
		t.Run(action, func(t *testing.T) {
			files := dropzone.NewState()
			t.Cleanup(files.Close)
			f := newCompletionInputTest(t)
			st := &f.state
			st.ReplaceDraft("hello")
			if action == "disable" {
				files.Replace([]dropzone.Item{{ID: "x", Name: "x.txt"}})
				st.InsertAttachmentAnchor("x", "file", "", "[x]", "", 5, 5)
			} else {
				sn := st.AddPastedSnippet("payload")
				st.InsertAttachmentAnchor(sn.ID, "paste", "", "[x]", "", 5, 5)
			}
			enabled := ui.NewSignal(true)
			var changes []string
			f.opts.OnTextChange = func(v string) { changes = append(changes, "old:"+v) }
			f.opts.Attachments = composer.AttachmentOptions{Enabled: enabled.Get, InlineAnchors: prop.True, Files: files, OnAttachmentsChange: func() {
				if action == "disable" {
					enabled.Set(false)
				} else {
					f.opts.OnTextChange = func(v string) { changes = append(changes, "new:"+v) }
					f.structID.Set(f.structID.Peek() + 1)
				}
				ui.Flush()
			}}
			f.remount()
			changes = nil
			want := "new:hello"
			switch action {
			case "disable":
				click(t, f.Harness, "Remove x.txt")
				want = "old:hello"
			case "remove":
				click(t, f.Harness, "Remove pasted text (1 lines)")
			case "restore":
				click(t, f.Harness, "Preview pasted text (1 lines)")
				click(t, f.Harness, "Restore to editor")
				want = "new:" + st.Text
			}
			if st.Text == "hello[x]" || !slices.Equal(changes, []string{want}) {
				t.Fatalf("draft %q changes %v, want %q", st.Text, changes, want)
			}
		})
	}
}

func TestSlotFileNotificationBoundaries(t *testing.T) {
	files := dropzone.NewState()
	t.Cleanup(files.Close)
	f := newCompletionInputTest(t)
	st := &f.state
	var seen []string
	f.opts.Attachments = composer.AttachmentOptions{Enabled: prop.True, Files: files, OnAttachmentsChange: func() {
		id := "empty"
		if files.Len() > 0 {
			id = files.Items()[0].ID
		}
		seen = append(seen, id)
	}}
	f.remount()
	if !st.SelectDraftSlot(1) || len(seen) != 0 {
		t.Fatalf("empty switch: %v", seen)
	}
	files.Replace([]dropzone.Item{{ID: "one", Name: "one.txt"}})
	if !st.SelectDraftSlot(0) {
		t.Fatal("stash")
	}
	files.Replace([]dropzone.Item{{ID: "zero", Name: "zero.txt"}})
	seen = nil
	if !st.SelectDraftSlot(1) || !st.SelectDraftSlot(0) || !slices.Equal(seen, []string{"one", "zero"}) {
		t.Fatalf("switch: %v", seen)
	}
}

func TestSlotReentryPreservesTransfer(t *testing.T) {
	files := dropzone.NewStateWithItems([]dropzone.Item{{ID: "one", Name: "one.txt"}})
	t.Cleanup(files.Close)
	f := newCompletionInputTest(t)
	st := &f.state
	var slots []int
	f.opts.DraftBox.Slots = 3
	armed := true
	f.opts.Attachments = composer.AttachmentOptions{Enabled: prop.True, Files: files, OnAttachmentsChange: func() { slots = append(slots, st.DraftSlotIndex()) }, Dropzone: dropzone.Options{OnChange: func(rows []dropzone.ItemSummary) {
		if armed && len(rows) == 0 {
			armed = false
			st.SelectDraftSlot(2)
		}
	}}}
	f.remount()
	st.SelectDraftSlot(1)
	if len(slots) != 0 || st.DraftSlotIndex() != 2 {
		t.Fatalf("nested switch notified %v slot %d", slots, st.DraftSlotIndex())
	}
}
