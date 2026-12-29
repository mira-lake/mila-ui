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

func TestDraftPreparationOwnership(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pending.png")
	if err := os.WriteFile(path, []byte("mila-cmp-cancel"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, op := range []string{"disabled", "readonly", "hidden", "away", "switch", "edit", "clear", "replace", "stash", "checkout", "clear ready", "close", "budget"} {
		t.Run(op, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				probe := blockLocalComposerCancelPreparation(t)
				defer probe.releaseWorker()
				files := dropzone.NewState()
				defer files.Close()
				a, b := composer.NewState(), composer.NewState()
				defer a.Close()
				defer b.Close()
				old, next, paused := ui.NewSignal(true), ui.NewSignal(false), ui.NewSignal(false)
				var uploads []*composer.State
				h := testkit.NewToolbar(t, 800, 600, false, func() {
					mount := func(st *composer.State) {
						composer.Composer(st, composer.Options{
							ReadOnly: func() bool { return op == "readonly" && paused.Get() },
							Attachments: composer.AttachmentOptions{
								Enabled: func() bool { return op != "hidden" || !paused.Get() }, Files: files, InlineAnchors: prop.True,
								Dropzone: dropzone.Options{OnUpload: func(item dropzone.Item, _ dropzone.UploadAttempt) func() {
									if item.Name == "pending.png" {
										uploads = append(uploads, st)
									}
									return nil
								}},
							},
						}).Disabled(func() bool { return op == "disabled" && paused.Get() })
					}
					ui.Show(old.Get, func() { mount(a) })
					ui.Show(next.Get, func() { mount(b) })
				})
				drop := func() {
					if !h.DropFiles(h.MustFind("Message composer").Center(), path) {
						t.Fatal("drop refused")
					}
				}
				drop()
				<-probe.started
				switch op {
				case "disabled", "readonly", "hidden":
					paused.Set(true)
					if op != "hidden" {
						h.Frame()
					}
				default:
					if op != "away" && op != "budget" {
						next.Set(true)
						h.Frame()
					}
					old.Set(false)
					h.Frame()
				}
				switch op {
				case "switch":
					if a.SelectDraftSlot(1) {
						t.Fatal("switched while preparing")
					}
				case "edit":
					if a.CheckoutBlock(a.EnqueueBlock("edit", nil, nil).ID) {
						t.Fatal("checked out while preparing")
					}
				case "clear":
					b.ClearAttachments(files)
				case "replace":
					files.Replace(nil)
				case "stash", "checkout":
					files.AddCandidates([]dropzone.Candidate{{Name: "other.txt", Size: 1}})
					h.Frame()
					if op == "stash" {
						if !b.SelectDraftSlot(1) {
							t.Fatal("other slot blocked")
						}
					} else if !b.CheckoutBlock(b.EnqueueBlock("edit", nil, nil).ID) {
						t.Fatal("other checkout blocked")
					}
				case "close":
					files.Close()
				}
				probe.releaseWorker()
				files.FlushAsync()
				h.Frame()
				if len(uploads) != 0 || files.Len() != 0 || len(a.References()) != 0 {
					t.Fatalf("premature delivery: uploads %d files %v", len(uploads), files.Summaries())
				}
				if op == "away" && files.PendingAsync() {
					t.Error("detached batch blocking standalone source")
				}
				if op == "clear ready" {
					b.ClearAttachments(files)
				}
				if op == "budget" {
					other := dropzone.NewState()
					defer other.Close()
					for range 8 {
						if !other.EnqueuePaths(nil, []string{path}, dropzone.BatchOptions{}) {
							t.Errorf("ready draft held capacity: %v", other.Error())
							break
						}
					}
					other.FlushAsync()
				}
				next.Set(false)
				h.Frame()
				paused.Set(false)
				old.Set(true)
				h.Frame()
				h.Frame()
				if op == "close" || op == "replace" || op == "clear" || op == "clear ready" {
					if len(uploads) != 0 || files.PendingAsync() || files.Len() != 0 || len(a.References()) != 0 {
						t.Error("superseded selection resumed")
					}
					return
				}
				if len(uploads) != 1 || uploads[0] != a || len(a.References()) != 1 || files.Len() != 1 {
					t.Fatalf("resumed uploads %d files %v draft %q", len(uploads), files.Summaries(), a.Text)
				}
			})
		})
	}
}

func TestFileConfigurationTakeover(t *testing.T) {
	files := dropzone.NewState()
	t.Cleanup(files.Close)
	st := composer.NewState()
	t.Cleanup(st.Close)
	show := ui.NewSignal(true)
	h := testkit.NewToolbar(t, 800, 480, false, func() {
		ui.Show(show.Get, func() {
			composer.Composer(st, composer.Options{Attachments: composer.AttachmentOptions{Files: files, Enabled: prop.True}})
		})
	})
	calls := 0
	files.Configure(dropzone.Rules{Accept: ".txt", OnUpload: func(dropzone.Item, dropzone.UploadAttempt) func() { calls++; return nil }})
	st.Refresh()
	h.Frame()
	show.Set(false)
	h.Frame()
	files.AddCandidates([]dropzone.Candidate{{Name: "yes.txt", Size: 1}, {Name: "no.png", Size: 1}})
	if files.Len() != 1 || calls != 1 {
		t.Fatalf("takeover lost: files %v calls %d", files.Summaries(), calls)
	}
}

func TestRetiredPreparationAllowsSubmit(t *testing.T) {
	for _, op := range []string{"configure", "redo", "replace draft", "configure preview"} {
		t.Run(op, func(t *testing.T) {
			p := blockLocalComposerCancelPreparation(t)
			files := dropzone.NewState()
			t.Cleanup(func() { p.releaseWorker(); files.Close(); files.FlushAsync() })
			st := composer.NewState()
			st.ReplaceDraft("hello")
			sent := 0
			h := attachHarness(t, st, composer.Options{Attachments: composer.AttachmentOptions{Files: files}, OnSubmit: func(composer.SubmitEvent) { sent++ }})
			wantFiles, wantText := 0, "hello"
			data := []byte("mila-cmp-cancel")
			if op == "configure" {
				path := filepath.Join(t.TempDir(), "old.png")
				if err := os.WriteFile(path, data, 0600); err != nil {
					t.Fatal(err)
				}
				if !h.DropFiles(h.MustFind("Message composer").Center(), path) || !files.PendingAsync() {
					t.Fatal("missing drop")
				}
				files.Configure(dropzone.Rules{Accept: ".png"})
				p.releaseWorker()
				files.FlushAsync()
			} else {
				files.Replace([]dropzone.Item{{ID: "pic", Name: "p.png", Data: data}})
				st.InsertAttachmentAnchor("pic", "image", "p.png", "[Pic]", "", -1, -1)
				h.Frame()
				h.MustClick("Remove p.png")
				h.MustFocus("Message composer")
				h.Key(ui.Cmd, ui.KeyZ)
				if files.Len() != 1 || !files.PendingAsync() {
					t.Fatal("missing preview")
				}
				switch op {
				case "redo":
					h.Key(ui.Cmd|ui.Shift, ui.KeyZ)
				case "replace draft":
					st.ReplaceDraft("hello")
					wantFiles = 1
				case "configure preview":
					wantText = "hello[Pic]"
					files.Configure(dropzone.Rules{Accept: ".png"})
					wantFiles = 1
				}
			}
			h.Frame()
			h.MustFocus("Message composer")
			h.Key(ui.Cmd, ui.KeyEnter)
			if sent != 1 || files.PendingAsync() || files.Len() != wantFiles || st.Text != wantText {
				t.Fatalf("sent=%d pending=%v files=%v text=%q", sent, files.PendingAsync(), files.Summaries(), st.Text)
			}
		})
	}
}
