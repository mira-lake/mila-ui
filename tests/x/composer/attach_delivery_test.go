package composer_test

import (
	"os"
	"path/filepath"
	"testing"
	"testing/synctest"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/dropzone"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/composer"
)

func attachDuringInput(t *testing.T, st *composer.State, o composer.Options, kind ui.InputKind, change func()) *testkit.Harness {
	t.Helper()
	t.Cleanup(st.Close)
	o.Attachments.Enabled, o.Attachments.InlineAnchors = prop.True, prop.True
	return testkit.NewToolbar(t, 860, 480, false, func() {
		composer.Composer(st, o)
		ui.Current().Root().ObserveInput(func(ev ui.InputEvent) {
			if ev.Kind == kind && change != nil {
				f := change
				change = nil
				f()
			}
		})
	})
}

func TestAttachPressReplacement(t *testing.T) {
	for _, label := range []string{"doc.txt", "Remove doc.txt"} {
		t.Run(label, func(t *testing.T) {
			st := composer.NewState()
			card := st.AddDraftAttachment(composer.QueuedAttachment{ID: "doc", Name: "doc.txt"})
			replaced := false
			tt := attachDuringInput(t, st, composer.Options{}, ui.InputPointerUp, func() {
				replaced = st.RemoveDraftAttachment(card.ID)
				st.AddDraftAttachment(card)
			})
			r, ok := tt.Find(label)
			if !ok {
				t.Fatal("missing chip action")
			}
			tt.Press(r.Center(), 0)
			tt.Release(r.Center())
			if !replaced || !st.IsDraftAttachmentIncluded(card.ID) {
				t.Fatalf("replacement changed: %v", st.DraftAttachments())
			}
		})
	}
	t.Run("files", func(t *testing.T) {
		files := dropzone.NewStateWithItems([]dropzone.Item{{ID: "x", Name: "x.txt"}})
		t.Cleanup(files.Close)
		st := composer.NewState()
		tt := attachDuringInput(t, st, composer.Options{Attachments: composer.AttachmentOptions{Files: files}}, ui.InputPointerUp, func() {
			files.AddCandidates([]dropzone.Candidate{{Name: "y.txt", Size: 1}})
		})
		r, ok := tt.Find("Remove x.txt")
		if !ok {
			t.Fatal("missing file action")
		}
		tt.Press(r.Center(), 0)
		tt.Release(r.Center())
		if !files.HasItem("x") || files.Len() != 2 {
			t.Fatalf("changed selection %v", files.Summaries())
		}
	})
}

func TestAttachPressInclusionChange(t *testing.T) {
	st := composer.NewState()
	card := st.AddDraftAttachment(composer.QueuedAttachment{ID: "doc", Name: "doc.txt"})
	changed := false
	tt := attachDuringInput(t, st, composer.Options{}, ui.InputPointerUp, func() {
		// Returning to the original selection keeps the same chip mounted.
		st.ToggleDraftAttachmentIncluded(card.ID)
		changed = st.ToggleDraftAttachmentIncluded(card.ID)
	})
	pt := tt.MustFind("doc.txt").Center()
	tt.Press(pt, 0)
	tt.Release(pt)
	if !changed || !st.IsDraftAttachmentIncluded(card.ID) {
		t.Fatal("release toggled a card after its selection changed")
	}
}

func TestAttachFileRemovalNotification(t *testing.T) {
	for _, mode := range []string{"dock", "already removed"} {
		t.Run(mode, func(t *testing.T) {
			files := dropzone.NewStateWithItems([]dropzone.Item{{ID: "x", Name: "x.txt"}})
			t.Cleanup(files.Close)
			st := composer.NewState()
			st.InsertAttachmentAnchor("x", "file", "", "[x]", "", 0, 0)
			var edits []string
			removed := false
			tt := attachDuringInput(t, st, composer.Options{
				Attachments:  composer.AttachmentOptions{Files: files},
				OnTextChange: func(v string) { edits = append(edits, v) },
			}, ui.InputKeyDown, func() {
				if mode == "already removed" {
					removed = files.Remove("x")
				}
			})
			tt.MustFocus("Remove x.txt")
			tt.Key(0, ui.KeyEnter)
			tt.Frame()
			if removed != (mode == "already removed") || files.Len() != 0 || st.Text != "" || len(edits) != 1 || edits[0] != "" {
				t.Fatalf("removed %t files %v text %q edits %#v", removed, files.Summaries(), st.Text, edits)
			}
		})
	}
}

func TestAttachFileDelivery(t *testing.T) {
	for _, mode := range []string{"first", "restored", "replace", "remove-add", "multi"} {
		t.Run(mode, func(t *testing.T) {
			files := dropzone.NewState()
			t.Cleanup(files.Close)
			if mode == "restored" {
				files.Replace([]dropzone.Item{{ID: "old", Name: "old.txt"}})
				if !files.RestoreSelection(files.StashSelection()) {
					t.Fatal("restore failed")
				}
			}
			st := composer.NewState()
			st.ReplaceDraft("draft")
			takeover := mode != "first" && mode != "restored"
			var replaced bool
			onChange := func(items []dropzone.ItemSummary) {
				if !takeover || replaced || len(items) != 1 || items[0].Name != "a.txt" {
					return
				}
				replaced = true
				if mode == "replace" {
					files.Replace([]dropzone.Item{{ID: items[0].ID, Name: "b.txt"}})
					return
				}
				if mode == "remove-add" {
					files.Configure(dropzone.Rules{})
				}
				files.Remove(items[0].ID)
				files.AddCandidates([]dropzone.Candidate{{Name: "b.txt", Size: 1}})
			}
			tt := attachHarness(t, st, composer.Options{Attachments: composer.AttachmentOptions{Files: files, Dropzone: dropzone.Options{SingleFile: prop.Flag(mode != "multi"), OnChange: onChange}}})
			path := filepath.Join(t.TempDir(), "a.txt")
			if err := os.WriteFile(path, []byte("a"), 0600); err != nil {
				t.Fatal(err)
			}
			r, ok := tt.Find("Message composer")
			if !ok || !tt.DropFiles(r.Center(), path) {
				t.Fatal("drop refused")
			}
			files.FlushAsync()
			tt.Frame()
			tt.Frame()
			refs := st.References()
			if takeover {
				if !replaced || files.Len() != 1 || files.Summaries()[0].Name != "b.txt" || st.Text != "draft" || len(refs) != 0 {
					t.Fatalf("replaced %t files %v text %q refs %v", replaced, files.Summaries(), st.Text, refs)
				}
			} else if len(refs) != 1 || refs[0].Label != "a.txt" {
				t.Fatalf("missing original drop %v files %v", refs, files.Summaries())
			}
		})
	}
}

func TestAttachFileDeliveryOrder(t *testing.T) {
	path := filepath.Join(t.TempDir(), "image.png")
	if err := os.WriteFile(path, []byte("mila-cmp-cancel"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, mode := range []string{"refresh", "flush"} {
		t.Run(mode, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				probe := blockLocalComposerCancelPreparation(t)
				files := dropzone.NewState()
				t.Cleanup(files.Close)
				st := composer.NewState()
				st.ReplaceDraft("draft")
				tt := attachHarness(t, st, composer.Options{Attachments: composer.AttachmentOptions{
					Files: files, Dropzone: dropzone.Options{SingleFile: prop.True},
				}})
				epoch := files.Epoch()
				if !tt.DropFiles(tt.MustFind("Message composer").Center(), path) || !files.PendingAsync() {
					t.Fatal("expected a pending drop")
				}
				// Finish decoding after the input frame but before running posted work.
				probe.releaseWorker()
				synctest.Wait()
				if mode == "refresh" {
					st.Refresh()
					ui.Flush()
				} else if !files.FlushAsync() {
					t.Fatal("flush did not deliver the file")
				}
				if files.PendingAsync() || files.Epoch() == epoch || files.Len() != 1 {
					t.Fatalf("delivery epoch %d -> %d, files %v", epoch, files.Epoch(), files.Summaries())
				}
				tt.Frame()
				tt.Frame()
				item := files.Summaries()[0]
				if refs := st.References(); len(refs) != 1 || refs[0].ID != item.ID || refs[0].Label != item.Name {
					t.Fatalf("epoch %d -> %d, file %s, text %q, refs %v", epoch, files.Epoch(), item.ID, st.Text, refs)
				}
			})
		})
	}
}

func TestAttachReadOnlyQueue(t *testing.T) {
	st := composer.NewState()
	ro := ui.NewSignal(true)
	tt := attachHarness(t, st, composer.Options{ReadOnly: ro.Get})
	sn := st.AddPastedSnippet("payload")
	st.QueueAttachmentAnchor(sn.ID, "paste", "payload")
	ro.Set(false)
	tt.Frame()
	tt.Frame()
	if st.Text != "" || len(st.References()) != 0 {
		t.Fatalf("queued read-only anchor %q", st.Text)
	}
	st.QueueAttachmentAnchor(sn.ID, "paste", "payload")
	tt.Frame()
	tt.Frame()
	if refs := st.References(); len(refs) != 1 || refs[0].ID != sn.ID {
		t.Fatalf("editable queue %v", refs)
	}
}
