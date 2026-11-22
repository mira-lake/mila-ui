package gallery

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/dropzone"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func writePortableTestPNG(t *testing.T, dir, name string) string {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 24, 24))
	for y := range 24 {
		for x := range 24 {
			img.SetRGBA(x, y, color.RGBA{R: uint8(40 + x*6), G: uint8(90 + y*5), B: 170, A: 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, buf.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestDropzoneRoutesAndIndependentGalleryOwners(t *testing.T) {
	e1, ok1 := LookupCatalogCode("FileDropzone-01")
	e2, ok2 := LookupCatalogCode("FileDropzone-02")
	if !ok1 || e1.ID != "file-dropzone-upload" || e1.Index != 454 || e1.NavigationModule != "文件投放区" {
		t.Fatalf("unexpected FileDropzone-01 registration: %+v (ok=%t)", e1, ok1)
	}
	if !ok2 || e2.ID != "file-dropzone-folding" || e2.Index != 455 || e2.NavigationModule != "文件投放区" {
		t.Fatalf("unexpected FileDropzone-02 registration: %+v (ok=%t)", e2, ok2)
	}

	for _, route := range []string{"#components/FileDropzone-01", "#components/module/file-dropzone"} {
		for _, width := range []int{390, 1280} {
			s := New()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation(route)
			tt := ui.NewTester(s.View, width, 900)
			tt.SetLocale("en")
			tt.Frame()

			isModule := strings.Contains(route, "module")
			ownerSlot := &s.Dropzones.Forms
			otherSlot := &s.Dropzones.Modules
			if isModule {
				ownerSlot, otherSlot = otherSlot, ownerSlot
			}
			if ownerSlot[0] == nil || ownerSlot[0].State == nil {
				t.Fatalf("route %s width %d did not materialize active dropzone owner", route, width)
			}
			ownerSlot[0].clearSelection("en")
			tt.Frame()
			if ownerSlot[0].State.Len() != 0 {
				t.Fatal("clearSelection did not empty active owner")
			}
			if otherSlot[0] != nil && otherSlot[0].State != nil && otherSlot[0].State.Len() == 0 {
				t.Fatal("Forms and Modules unexpectedly shared dropzone state")
			}
			if s.Dropzones.Previews[0] != nil && s.Dropzones.Previews[0].State != nil && s.Dropzones.Previews[0].State.Len() == 0 {
				t.Fatal("Catalog preview unexpectedly shared dropzone state")
			}
			s.Close()
			if s.Dropzones.Forms[0] != nil || s.Dropzones.Modules[0] != nil || s.Dropzones.Previews[0] != nil {
				t.Fatal("State.Close did not release dropzone owners")
			}
		}
	}
}

func TestDropzoneSimulatedUploadRetryReplaceClearAndPicker(t *testing.T) {
	tmp := t.TempDir()
	pickedPNG := writePortableTestPNG(t, tmp, "picked-swatch.png")

	s := New()
	defer s.Close()
	s.ConfigureHost(func(fn func()) { fn() })
	s.ConfigureFilePicker(func(_ dropzone.PickerRequest, deliver func(HostFileSelection)) {
		deliver(HostFileSelection{Paths: []string{pickedPNG}})
	})
	s.ComponentsOnly = true
	s.RestoreBrowserLocation("#components/FileDropzone-01")

	tt := ui.NewTester(s.View, 1180, 1320)
	tt.SetLocale("en")
	tt.Frame()
	shot(t, tt, "dropzone-01-en-initial")

	d := s.Dropzones.Forms[0]
	if d == nil || d.State == nil || d.State.Len() != 3 {
		t.Fatalf("expected 3 seeded items in FileDropzone-01, got %v", d)
	}
	// M5: Seeded in default zh-Hans then switched to en -> failed item error must translate to English without wiping items.
	if gotErr := d.State.Items()[2].Error; gotErr != "Connection lost" {
		t.Fatalf("expected failed demo error to localize to 'Connection lost', got %q", gotErr)
	}
	tt.SetLocale("zh-Hans")
	tt.Frame()
	if gotErr := d.State.Items()[2].Error; gotErr != "连接中断" {
		t.Fatalf("expected failed demo error to localize back to '连接中断', got %q", gotErr)
	}
	tt.SetLocale("en")
	tt.Frame()
	if gotErr := d.State.Items()[2].Error; gotErr != "Connection lost" {
		t.Fatalf("expected failed demo error to return to 'Connection lost', got %q", gotErr)
	}

	// Retry failed raw-footage.mp4 and verify simulated host completes without network access.
	mustClick(t, tt, "Retry raw-footage.mp4")
	tt.Advance(200 * time.Millisecond)
	shot(t, tt, "dropzone-01-en-retrying")
	tt.Advance(900 * time.Millisecond)

	items := d.State.Items()
	if items[2].Status != dropzone.StatusUploaded {
		t.Fatalf("expected retried raw-footage.mp4 to reach StatusUploaded, got %v (%q)", items[2].Status, items[2].Error)
	}
	if !slices.Contains(d.HostStored, "raw-footage.mp4") {
		t.Fatalf("expected HostStored to record uploaded raw-footage.mp4, got %v", d.HostStored)
	}

	// L3: Removing one item from selection keeps HostStored intact and preserves the specific removal receipt.
	mustClick(t, tt, "Remove launch-deck.pdf")
	tt.Frame()
	if d.LastSummary != galleryText("en", "dropzoneDemoRemovedSelectionReceipt", map[string]any{"name": "launch-deck.pdf"}) {
		t.Fatalf("expected removal receipt to remain visible after OnChange, got %q", d.LastSummary)
	}

	// Clear current selection: current list becomes 0, while HostStored records stay untouched.
	mustClick(t, tt, "Clear selection")
	tt.Frame()
	if d.State.Len() != 0 {
		t.Fatalf("expected 0 items after Clear selection, got %d", d.State.Len())
	}
	if len(d.HostStored) != 3 {
		t.Fatalf("clearing current selection must not delete HostStored records: %v", d.HostStored)
	}
	shot(t, tt, "dropzone-01-en-empty")

	// Trigger native file picker hook on empty dropzone prompt.
	mustClick(t, tt, "Add files")
	tt.Advance(900 * time.Millisecond)
	if d.State.Len() != 1 || d.State.Items()[0].Name != "picked-swatch.png" || d.State.Items()[0].Thumbnail == nil {
		t.Fatalf("expected picked-swatch.png with decoded Bitmap thumbnail, got %+v", d.State.Items())
	}

	// Explicit Replace overwrites current selection directly without concatenation or confirmation.
	mustClick(t, tt, "Replace with starter kit")
	tt.Advance(500 * time.Millisecond)
	if d.State.Len() != 2 || d.State.Items()[0].Name != "design-tokens.json" {
		t.Fatalf("Replace with starter kit did not overwrite selection cleanly: %+v", d.State.Items())
	}
	if tt.FramePending() {
		t.Fatal("FileDropzone-01 continued requesting animation frames while idle")
	}
}

func TestDropzoneFoldingAndCompanionInputPasteIsolation(t *testing.T) {
	tmp := t.TempDir()
	validDoc := filepath.Join(tmp, "release-notes.md")
	if err := os.WriteFile(validDoc, []byte("# Release Notes\n\n- Added native FileDropzone.\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	oversizedPDF := filepath.Join(tmp, "oversized-bundle.pdf")
	if err := os.WriteFile(oversizedPDF, make([]byte, 6*1024*1024), 0o600); err != nil {
		t.Fatal(err)
	}

	for _, language := range []string{"zh-Hans", "en"} {
		for _, dark := range []bool{false, true} {
			for _, width := range []int{280, 340, 760} {
				t.Run(fmt.Sprintf("%s/dark-%t/%d", language, dark, width), func(t *testing.T) {
					s := New()
					defer s.Close()
					var d *dropzoneDemo
					tt := ui.NewTester(func(c *ui.Context) {
						c.SetTheme(theme.Theme(dark))
						s.Dark = dark
						d = dropzoneExample(&s.Dropzones.Forms, 1, false, language)
						ui.Column(c).Fill().Padding(16).Children(func() {
							s.renderDropzone(c, d)
						})
					}, width, 460)
					tt.SetLocale(language)
					tt.Frame()

					prefix := fmt.Sprintf("dropzone-02-%s-%d-dark-%t", language, width, dark)
					shot(t, tt, prefix+"-empty")

					// Focus companion text input and press Ctrl+V: dropzone must not hijack text field paste.
					noteLabel := dropzoneCopy(language, "CompanionNoteLabel")
					mustClick(t, tt, noteLabel)
					tt.Type("draft memo")
					tt.Key(ui.Ctrl, ui.KeyV)
					tt.Frame()
					if d.NoteDraft != "draft memo" || d.State.Len() != 0 {
						t.Fatalf("companion text field input/paste interfered with dropzone: draft=%q len=%d", d.NoteDraft, d.State.Len())
					}

					// Move focus out of TextInput so its caret-blink timer stops, then add two files
					// to trigger CompactAt=2 folding + 5 MB size rejection and let springs settle.
					tt.Key(0, ui.KeyTab)
					d.State.Configure(d.rules(language, time.Time{}))
					d.State.AddPaths([]string{validDoc, oversizedPDF})
					tt.Frame()
					tt.Advance(1500 * time.Millisecond)
					if d.State.Len() != 2 {
						t.Fatalf("expected 2 items after adding valid + oversized files, got %d", d.State.Len())
					}
					got := d.State.Items()
					if got[0].Status != dropzone.StatusUploaded || got[1].Status != dropzone.StatusFailed || got[1].Retryable {
						t.Fatalf("unexpected item states: %+v", got)
					}
					shot(t, tt, prefix+"-folded")
					if tt.FramePending() {
						t.Fatal("FileDropzone-02 left pending frames after upload and fold settled")
					}
				})
			}
		}
	}
}

func TestDropzonePickerDropsSupersededResults(t *testing.T) {
	picked := writePortableTestPNG(t, t.TempDir(), "picked.png")
	for _, action := range []string{"Clear selection", "Replace with starter kit"} {
		t.Run(action, func(t *testing.T) {
			s := New()
			defer s.Close()
			var published func()
			var deliver func(HostFileSelection)
			s.ConfigureHost(func(fn func()) { published = fn })
			s.ConfigureFilePicker(func(_ dropzone.PickerRequest, fn func(HostFileSelection)) { deliver = fn })
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/FileDropzone-01")
			tt := ui.NewTester(s.View, 1180, 1320)
			tt.SetLocale("en")
			openPicker := func() {
				t.Helper()
				trigger, ok := tt.AccessByRole(ui.RoleButton, "Add files")
				if !ok {
					t.Fatal("picker trigger is missing")
				}
				b := trigger.Bounds
				tt.ClickAt(b.X+b.W/2, b.Y+b.H/2)
			}
			openPicker()
			if deliver == nil {
				t.Fatal("picker did not open")
			}
			deliver(HostFileSelection{Paths: []string{picked}})
			if published == nil {
				t.Fatal("picker did not queue its result on the host")
			}
			mustClick(t, tt, action)
			d := s.Dropzones.Forms[0]
			count, receipt := d.State.Len(), d.LastSummary
			published()
			tt.Advance(time.Second)
			if d.State.Len() != count || d.LastSummary != receipt || d.State.OwnedThumbnailCount() != 0 || slices.Contains(d.HostStored, "picked.png") {
				t.Fatalf("stale picker result modified attachments, preview ownership or host receipt: %+v / %q", d.State.Items(), d.LastSummary)
			}
			deliver, published = nil, nil
			openPicker()
			if deliver == nil {
				t.Fatal("stale picker completion prevented reopening the picker")
			}
			deliver(HostFileSelection{})
			published()
			if d.State.Len() != count || d.LastSummary != receipt {
				t.Fatal("canceling the next picker changed selection or receipt")
			}
		})
	}
}
