package composer_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/synctest"

	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/dropzone"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/composer"
)

func TestAnchorBatchesAcrossFrames(t *testing.T) {
	path := filepath.Join(t.TempDir(), "second.png")
	if err := os.WriteFile(path, []byte("mila-cmp-cancel"), 0600); err != nil {
		t.Fatal(err)
	}
	clip, err := transfer.FileData(path)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, text, want string
		a, b, c, d       int
	}{
		{"end", "see: ", "see: [Image 1] [Image 2]", 5, 5, 5, 5},
		{"middle", "AB", "A[Image 1] [Image 2]B", 1, 1, 1, 1},
		{"ranges", "hello world", "[Image 1] [Image 2]", 0, 5, 6, 11},
		{"reverse", "hello world", "[Image 2] [Image 1]", 6, 11, 0, 5},
	} {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				probe := blockLocalComposerCancelPreparation(t)
				defer probe.releaseWorker()
				files := dropzone.NewState()
				t.Cleanup(files.Close)
				f := newCompletionInputTest(t)
				f.opts.Attachments = composer.AttachmentOptions{Enabled: prop.True, InlineAnchors: prop.True, Files: files}
				f.state.ReplaceDraft(tc.text)
				f.remount()
				click(t, f.Harness, "Message composer")
				f.editor.SetTextSelection(tc.a, tc.b)
				f.SetClipboardData(transfer.New(transfer.NewItem(transfer.Bytes(transfer.PNG, tinyTestPNG(t)))))
				f.batch(func() { f.Key(ui.Cmd, ui.KeyV) }, func() {
					f.editor.SetTextSelection(tc.c, tc.d)
					f.SetClipboardData(clip)
					f.Key(ui.Cmd, ui.KeyV)
					files.DrainAsync()
				})
				synctest.Wait()
				files.DrainAsync()
				f.Frame()
				f.Frame()
				if len(f.state.References()) != 1 || !files.PendingAsync() {
					t.Fatalf("first frame %q files %v", f.state.Text, files.Summaries())
				}
				probe.releaseWorker()
				files.FlushAsync()
				f.Frame()
				f.Frame()
				refs := f.state.References()
				if f.state.Text != tc.want || len(refs) != 2 || files.Len() != 2 {
					t.Fatalf("draft %q refs %v", f.state.Text, refs)
				}
				for i, row := range files.Summaries() {
					want := "[Image 1]"
					if i == 1 {
						want = "[Image 2]"
					}
					if f.state.AnchorToken(row.ID) != want {
						t.Fatalf("image %d linked to %q", i, f.state.AnchorToken(row.ID))
					}
				}
			})
		})
	}
}

func TestImageDeliveryDuringComposition(t *testing.T) {
	f := newCompletionInputTest(t)
	f.opts.Attachments = composer.AttachmentOptions{Enabled: prop.True, InlineAnchors: prop.True}
	f.remount()
	click(t, f.Harness, "Message composer")
	f.SetClipboardData(transfer.New(transfer.NewItem(transfer.Bytes(transfer.PNG, tinyTestPNG(t)))))
	f.batch(func() { f.Key(ui.Cmd, ui.KeyV) }, func() {
		f.Compose("ni", 2)
		if !f.editor.Composing() {
			t.Error("missing preedit")
		}
		f.state.FlushAttachments()
	})
	f.Frame()
	f.Frame()
	if !f.editor.Composing() {
		t.Errorf("lost preedit on delivery: %q", f.state.Text)
	}
	f.Type("你")
	f.Frame()
	f.Frame()
	if !strings.Contains(f.state.Text, "你") || !strings.Contains(f.state.Text, "[Image 1]") || len(f.state.References()) != 1 {
		t.Fatalf("commit %q", f.state.Text)
	}
}
