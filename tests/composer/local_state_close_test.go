package composer_test

import (
	"fmt"
	"image/color"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/composer"
	"github.com/mira-lake/mila-ui/ui/dropzone"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestNilStateLocalComposerCloseDisposesInternalResources(t *testing.T) {
	t.Run("unmount_cancels_upload_closes_viewer_and_remounts_clean", func(t *testing.T) {
		dir := t.TempDir()
		imgPath := filepath.Join(dir, "shot.png")
		if err := os.WriteFile(imgPath, makeTestPNG(t, 64, 48, color.RGBA{R: 48, G: 148, B: 210, A: 255}), 0o600); err != nil {
			t.Fatalf("write test png: %v", err)
		}

		mounted := ui.NewSignal(true)
		var uploads atomic.Int32
		var cancels atomic.Int32
		var onChangeCount atomic.Int32

		tt := newTester(t, func() {
			c := ui.Current()
			c.SetTheme(theme.Theme(true))
			ui.Show(mounted.Get, func() {
				composer.Composer(nil, composer.Options{
					Attachments: composer.AttachmentOptions{
						Enabled: prop.True,
						Dropzone: dropzone.Options{
							OnChange: func([]dropzone.ItemSummary) {
								onChangeCount.Add(1)
							},
							OnUpload: func(_ dropzone.Item, _ dropzone.UploadAttempt) func() {
								uploads.Add(1)
								var once atomic.Bool
								return func() {
									if once.CompareAndSwap(false, true) {
										cancels.Add(1)
									}
								}
							},
						},
					},
				})
			})
		}, 760, 520, testkit.WithReduceMotion(true))
		tt.SetLocale("en")
		tt.Frame()

		dropAndOpenViewer := func(wantUploads int32) {
			t.Helper()
			editor, ok := tt.Find("Message composer")
			if !ok {
				t.Fatal("missing mounted nil-state composer editor")
			}
			if !tt.DropFiles(ui.Point{X: editor.X + editor.W/2, Y: editor.Y + editor.H/2}, imgPath) {
				t.Fatal("nil-state composer did not accept dropped PNG")
			}
			deadline := time.Now().Add(2 * time.Second)
			for time.Now().Before(deadline) {
				tt.Frame()
				if _, ok := tt.Find("Inspect image shot.png"); ok && uploads.Load() == wantUploads {
					break
				}
				time.Sleep(time.Millisecond)
			}
			if _, ok := tt.Find("Inspect image shot.png"); !ok {
				t.Fatal("dropped PNG chip did not appear on nil-state composer")
			}
			if got := uploads.Load(); got != wantUploads {
				t.Fatalf("uploads = %d, want %d", got, wantUploads)
			}
			if err := tt.Click("Inspect image shot.png"); err != nil {
				t.Fatalf("click image chip to open internal viewer: %v", err)
			}
			tt.Frame()
			if _, ok := tt.AccessByRole(ui.RoleDialog, "shot.png"); !ok {
				if _, zoomOK := tt.Find("Zoom in"); !zoomOK {
					t.Fatal("internal ImageViewer did not open")
				}
			}
		}

		// Cycle 1: mount, prepare + upload PNG, open internal ImageViewer, then unmount.
		dropAndOpenViewer(1)

		mounted.Set(false)
		tt.Frame()
		if got := cancels.Load(); got != 1 {
			t.Fatalf("unmounting nil-state composer did not cancel internal upload: cancels=%d, want 1", got)
		}
		if _, ok := tt.Find("Zoom in"); ok {
			t.Fatal("internal ImageViewer remained rendered after nil-state composer unmounted")
		}

		// Repeated idle frames while unmounted must be safe and idempotent.
		tt.Frame()
		tt.Frame()
		if got := cancels.Load(); got != 1 {
			t.Fatalf("repeated unmounted frames triggered extra cancels: cancels=%d, want 1", got)
		}

		// Cycle 2: remounting starts clean (no previous chip or open viewer),
		// accepts a fresh attachment, and disposes cleanly on a second unmount.
		mounted.Set(true)
		tt.Frame()
		if _, ok := tt.Find("Inspect image shot.png"); ok {
			t.Fatal("remounted nil-state composer retained previous attachment chip")
		}
		if _, ok := tt.Find("Zoom in"); ok {
			t.Fatal("remounted nil-state composer retained previous open viewer")
		}

		dropAndOpenViewer(2)

		mounted.Set(false)
		tt.Frame()
		if got := cancels.Load(); got != 2 {
			t.Fatalf("second unmount did not cancel remounted internal upload: cancels=%d, want 2", got)
		}
		if onChangeCount.Load() == 0 {
			t.Fatal("expected attachment OnChange callbacks during mounted cycles")
		}
	})

	t.Run("unmount_cancels_pending_background_preparation", func(t *testing.T) {
		dir := t.TempDir()
		paths := make([]string, 0, 24)
		pngData := makeTestPNG(t, 128, 128, color.RGBA{R: 90, G: 120, B: 190, A: 255})
		for i := range 24 {
			p := filepath.Join(dir, fmt.Sprintf("batch-%02d.png", i))
			if err := os.WriteFile(p, pngData, 0o600); err != nil {
				t.Fatalf("write batch png %d: %v", i, err)
			}
			paths = append(paths, p)
		}

		mounted := ui.NewSignal(true)
		var postUnmountChanges atomic.Int32
		var unmounted atomic.Bool

		tt := newTester(t, func() {
			c := ui.Current()
			c.SetTheme(theme.Theme(false))
			ui.Show(mounted.Get, func() {
				composer.Composer(nil, composer.Options{
					Attachments: composer.AttachmentOptions{
						Enabled: prop.True,
						Dropzone: dropzone.Options{
							OnChange: func([]dropzone.ItemSummary) {
								if unmounted.Load() {
									postUnmountChanges.Add(1)
								}
							},
						},
					},
				})
			})
		}, 760, 520, testkit.WithReduceMotion(true))
		tt.SetLocale("en")
		tt.Frame()

		editor, ok := tt.Find("Message composer")
		if !ok {
			t.Fatal("missing editor")
		}
		if !tt.DropFiles(ui.Point{X: editor.X + editor.W/2, Y: editor.Y + editor.H/2}, paths...) {
			t.Fatal("nil-state composer did not accept dropped batch")
		}

		// Immediately unmount while background preparation is in flight.
		unmounted.Store(true)
		mounted.Set(false)
		tt.Frame()

		// Allow any already-running OS read to settle; cancelled batch must never
		// publish changes or leak into a subsequent remount.
		time.Sleep(40 * time.Millisecond)
		tt.Frame()
		if got := postUnmountChanges.Load(); got != 0 {
			t.Fatalf("cancelled background preparation published %d OnChange calls after unmount", got)
		}

		mounted.Set(true)
		unmounted.Store(false)
		tt.Frame()
		if tt.HasText("batch-00.png") {
			t.Fatal("remounted nil-state composer surfaced cancelled preparation items")
		}
	})
}
