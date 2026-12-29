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

func TestSessionFilePreparation(t *testing.T) {
	path := filepath.Join(t.TempDir(), "shot.png")
	if err := os.WriteFile(path, []byte("mila-cmp-cancel"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, mode := range []string{"remount", "away", "shared", "internal", "replace", "clear", "cancel"} {
		t.Run(mode, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				probe := blockLocalComposerCancelPreparation(t)
				defer probe.releaseWorker()
				files := dropzone.NewState()
				defer files.Close()
				a, b := composer.NewState(), composer.NewState()
				defer a.Close()
				defer b.Close()
				a.ReplaceDraft("draft")
				page := ui.NewSignal(0)
				var uploaded []int
				h := testkit.NewToolbar(t, 800, 480, false, func() {
					ui.DynamicOn(page.Get, func(i int) {
						st, source := a, files
						if mode == "internal" {
							source = nil
						}
						if i == 1 {
							st = b
							if mode != "shared" {
								source = nil
							}
						}
						composer.Composer(st, composer.Options{
							OnSubmit: func(composer.SubmitEvent) {},
							Attachments: composer.AttachmentOptions{
								Enabled: prop.True, InlineAnchors: prop.True, Files: source,
								Dropzone: dropzone.Options{OnUpload: func(dropzone.Item, dropzone.UploadAttempt) func() {
									uploaded = append(uploaded, i)
									return nil
								}},
							},
						})
					})
				})
				if !h.DropFiles(h.MustFind("Message composer").Center(), path) {
					t.Fatal("drop failed")
				}
				<-probe.started
				if mode == "cancel" {
					a.ClearAttachments(files)
					h.Frame()
					probe.releaseWorker()
					synctest.Wait()
					h.Frame()
					if send, ok := h.AccessByRole(ui.RoleButton, "Send"); files.PendingAsync() || !ok || send.Disabled {
						t.Fatal("send disabled after cancellation")
					}
					return
				}
				if mode == "remount" {
					page.Set(2)
				} else {
					page.Set(1)
				}
				h.Frame()
				if mode == "replace" {
					a.ReplaceDraft("new")
				}
				probe.releaseWorker()
				if mode == "internal" {
					a.FlushAttachments()
				} else {
					files.FlushAsync()
				}
				if mode == "clear" {
					a.ClearDraft()
				}
				h.Frame()
				if mode != "remount" {
					if files.Len() != 0 || len(uploaded) != 0 || b.Text != "" {
						t.Fatalf("premature delivery: %v %v %q", files.Summaries(), uploaded, b.Text)
					}
					page.Set(2)
					h.Frame()
				}
				h.Frame()
				if mode == "replace" {
					if files.Len() != 0 || a.Text != "new" || len(uploaded) != 0 {
						t.Fatal("delivery into replacement")
					}
					return
				}
				if mode == "clear" {
					if files.Len() != 0 || files.PendingAsync() || a.Text != "" || len(uploaded) != 0 {
						t.Fatal("cleared draft received a parked file")
					}
					return
				}
				if mode == "internal" {
					if len(uploaded) != 1 || uploaded[0] != 2 || len(a.References()) != 1 {
						t.Fatalf("uploads %v text %q", uploaded, a.Text)
					}
					return
				}
				if files.Len() != 1 || len(uploaded) != 1 || uploaded[0] != 2 || len(a.References()) != 1 || a.References()[0].ID != files.Summaries()[0].ID {
					t.Fatalf("files %v uploads %v text %q", files.Summaries(), uploaded, a.Text)
				}
			})
		})
	}
}

func TestSessionFileRules(t *testing.T) {
	files := dropzone.NewState()
	t.Cleanup(files.Close)
	a, b := composer.NewState(), composer.NewState()
	t.Cleanup(a.Close)
	t.Cleanup(b.Close)
	old, next := ui.NewSignal(true), ui.NewSignal(false)
	var uploaded *composer.State
	h := testkit.NewToolbar(t, 800, 480, false, func() {
		mount := func(st *composer.State) {
			accept := ".png"
			if st == b {
				accept = ".txt"
			}
			composer.Composer(st, composer.Options{Attachments: composer.AttachmentOptions{
				Enabled: prop.True, Files: files,
				Dropzone: dropzone.Options{
					Accept:   prop.Str(accept),
					OnUpload: func(dropzone.Item, dropzone.UploadAttempt) func() { uploaded = st; return nil },
				},
			}})
		}
		ui.Show(old.Get, func() { mount(a) })
		ui.Show(next.Get, func() { mount(b) })
	})
	next.Set(true)
	h.Frame()
	a.Refresh()
	h.Frame()
	old.Set(false)
	h.Frame()
	files.AddCandidates([]dropzone.Candidate{{Name: "a.txt", Size: 1}, {Name: "b.pdf", Size: 1}})
	if uploaded != b || files.Len() != 1 {
		t.Fatalf("new upload %t files %v", uploaded == b, files.Summaries())
	}
}
