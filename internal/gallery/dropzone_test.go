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

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/transfer"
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
	if !ok1 || e1.ID != "file-dropzone-upload" || e1.Index != 454 || e1.NavigationModule != "文件拖放区" {
		t.Fatalf("unexpected FileDropzone-01 registration: %+v (ok=%t)", e1, ok1)
	}
	if !ok2 || e2.ID != "file-dropzone-folding" || e2.Index != 455 || e2.NavigationModule != "文件拖放区" {
		t.Fatalf("unexpected FileDropzone-02 registration: %+v (ok=%t)", e2, ok2)
	}

	for _, route := range []string{"#components/FileDropzone-01", "#components/module/file-dropzone"} {
		for _, width := range []int{390, 1280} {
			s := New()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation(route)
			tt := newGalleryTester(t, s.View, float32(width), 900)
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

	tt := newGalleryTester(t, s.View, 1180, 1320)
	tt.SetLocale("en")
	tt.Frame()
	shot(t, tt, "dropzone-01-en-initial")

	d := s.Dropzones.Forms[0]
	if d == nil || d.State == nil || d.State.Len() != 3 {
		t.Fatalf("expected 3 seeded items in FileDropzone-01, got %v", d)
	}
	// Seeded in default zh-Hans then switched to en -> failed item error must translate to English without wiping items.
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
	if !slices.Contains(d.HostStored.Peek(), "raw-footage.mp4") {
		t.Fatalf("expected HostStored to record uploaded raw-footage.mp4, got %v", d.HostStored.Peek())
	}

	// Removing one item from selection keeps HostStored intact and preserves the specific removal receipt.
	mustClick(t, tt, "Remove launch-deck.pdf")
	tt.Frame()
	if d.LastSummary.Peek() != galleryText("en", "dropzoneDemoRemovedSelectionReceipt", map[string]any{"name": "launch-deck.pdf"}) {
		t.Fatalf("expected removal receipt to remain visible after OnChange, got %q", d.LastSummary.Peek())
	}

	// Clear current selection: current list becomes 0, while HostStored records stay untouched.
	mustClick(t, tt, "Clear selection")
	tt.Frame()
	if d.State.Len() != 0 {
		t.Fatalf("expected 0 items after Clear selection, got %d", d.State.Len())
	}
	if len(d.HostStored.Peek()) != 3 {
		t.Fatalf("clearing current selection must not delete HostStored records: %v", d.HostStored.Peek())
	}
	shot(t, tt, "dropzone-01-en-empty")

	// Trigger native file picker hook on empty dropzone prompt.
	mustClick(t, tt, "Add files")
	d.State.FlushAsync()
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
	if mediaFramePending(tt) {
		t.Fatal("FileDropzone-01 continued requesting animation frames while idle")
	}
}

func TestDropzoneFoldingAndCompanionInputPasteIsolation(t *testing.T) {
	tmp := t.TempDir()
	clipPNG, err := os.ReadFile(writePortableTestPNG(t, tmp, "clipboard.png"))
	if err != nil {
		t.Fatal(err)
	}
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
					var examples [2]*dropzoneDemo
					d := dropzoneExample(&examples, 1, false, language)
					defer d.close()
					tt := newGalleryTester(t, func() {
						ui.Current().SetTheme(theme.Theme(dark))
						ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(16)).Children(func() { d.render(nil, nil) })
					}, float32(width), 460)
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
					if d.NoteDraft.Peek() != "draft memo" || d.State.Len() != 0 {
						t.Fatalf("companion text field input/paste interfered with dropzone: draft=%q len=%d", d.NoteDraft.Peek(), d.State.Len())
					}

					label := "Add files"
					if language == "zh-Hans" {
						label = "添加文件"
					}
					zone, ok := tt.AccessByRole(ui.RoleButton, label)
					if !ok {
						t.Fatal("missing dropzone prompt")
					}
					tt.MoveTo(zone.Bounds.Center())
					tt.SetClipboardData(transfer.New(transfer.NewItem(
						transfer.Bytes(transfer.Text, []byte(" + text")),
						transfer.Bytes(transfer.PNG, clipPNG),
					)))
					tt.Key(ui.Cmd, ui.KeyV)
					tt.Frame()
					if d.NoteDraft.Peek() != "draft memo + text" || d.State.PendingAsync() || d.State.Len() != 0 {
						t.Fatalf("hovered dropzone intercepted paste from the editor: draft=%q pending=%t items=%v", d.NoteDraft.Peek(), d.State.PendingAsync(), d.State.Summaries())
					}

					// Leave the editor and exercise the hover shortcut without zone focus.
					tt.Key(0, ui.KeyTab)
					pad := max(float32(2), zone.Bounds.X/2)
					tt.ClickAt(ui.Point{X: pad, Y: pad})
					tt.MoveTo(zone.Bounds.Center())
					if tt.Focused(noteLabel) || tt.Focused(label) {
						t.Fatal("focus must be outside both paste targets")
					}
					tt.Key(ui.Cmd, ui.KeyV)
					d.State.FlushAsync()
					tt.Frame()
					if items := d.State.Items(); len(items) != 1 || items[0].Source != dropzone.SourceClipboardImage || !bytes.Equal(items[0].Data, clipPNG) || d.NoteDraft.Peek() != "draft memo + text" || d.State.PendingAsync() {
						t.Fatalf("dropzone did not receive the same clipboard image: draft=%q items=%+v", d.NoteDraft.Peek(), d.State.Summaries())
					}
					d.clearSelection(language)
					tt.MoveTo(ui.Point{})
					tt.Frame()

					// Trigger CompactAt=2 folding and a 5 MB size rejection, then let springs settle.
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
					if mediaFramePending(tt) {
						t.Fatal("FileDropzone-02 left pending frames after upload and fold settled")
					}
				})
			}
		}
	}
}

func TestDropzoneFoldingSampleActionsStayWithPrompt(t *testing.T) {
	for _, locale := range []string{"en", "zh-Hans"} {
		t.Run(locale, func(t *testing.T) {
			s := New()
			defer s.Close()
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/FileDropzone-02")
			tt := newGalleryTester(t, s.View, 1440, 780)
			tt.SetLocale(locale)
			tt.Frame()
			sample := dropzoneCopy(locale, "ReplaceTwoSamples")
			clearLabel := dropzoneCopy(locale, "ClearSelection")
			add, haveSample := tt.Find(sample)
			clearButton, haveClear := tt.Find(clearLabel)
			prompt, havePrompt := tt.Find(dropzoneCopy(locale, "CompanionNoteLabel"))
			if !haveSample || !haveClear || !havePrompt || add.Y < 0 || add.Y+add.H > prompt.Y || clearButton.Y != add.Y || prompt.Y+prompt.H > 780 {
				t.Fatalf("sample actions and prompt must share the initial view: %v %v %v", add, clearButton, prompt)
			}
			tt.ClickAt(add.Center())
			d := s.Dropzones.Forms[1]
			if after, ok := tt.Find(clearLabel); !ok || after != clearButton || d.State.Len() != 2 {
				t.Fatal("filling the example must show two files without shifting Clear")
			}
			tt.ClickAt(clearButton.Center())
			if after, ok := tt.Find(sample); !ok || after != add || d.State.Len() != 0 {
				t.Fatal("clearing the sample did not restore the initial state")
			}
		})
	}
}

func TestDropzonePickerDropsSupersededResults(t *testing.T) {
	picked := writePortableTestPNG(t, t.TempDir(), "picked.png")
	for _, action := range []string{"Clear selection", "Replace with starter kit", "Disabled", "history"} {
		t.Run(action, func(t *testing.T) {
			s := New()
			defer s.Close()
			var published func()
			var deliver func(HostFileSelection)
			s.ConfigureHost(func(fn func()) { published = fn })
			s.ConfigureFilePicker(func(_ dropzone.PickerRequest, fn func(HostFileSelection)) { deliver = fn })
			s.ComponentsOnly = true
			s.RestoreBrowserLocation("#components/FileDropzone-01")
			tt := newGalleryTester(t, s.View, 1180, 1320)
			tt.SetLocale("en")
			openPicker := func() {
				t.Helper()
				trigger, ok := tt.AccessByRole(ui.RoleButton, "Add files")
				if !ok {
					t.Fatal("picker trigger is missing")
				}
				b := trigger.Bounds
				tt.ClickAt(ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2})
			}
			openPicker()
			if deliver == nil {
				t.Fatal("picker did not open")
			}
			deliver(HostFileSelection{Paths: []string{picked}})
			if published == nil {
				t.Fatal("picker did not queue its result on the host")
			}
			if action == "history" {
				s.RestoreBrowserLocation("#components?q=FileDropzone")
				tt.Frame()
				s.RestoreBrowserLocation("#components/FileDropzone-01")
				tt.Frame()
			} else {
				mustClick(t, tt, action)
			}
			d := s.Dropzones.Forms[0]
			if action == "Disabled" {
				if !d.Disabled.Peek() {
					t.Fatal("could not disable the picker")
				}
				mustClick(t, tt, action)
				if d.Disabled.Peek() {
					t.Fatal("could not re-enable the picker")
				}
			}
			count, receipt := d.State.Len(), d.LastSummary.Peek()
			published()
			if d.State.PendingAsync() {
				t.Fatal("retired dialog started native preparation")
			}
			tt.Advance(time.Second)
			if d.State.Len() != count || d.LastSummary.Peek() != receipt || d.State.OwnedThumbnailCount() != 0 || slices.Contains(d.HostStored.Peek(), "picked.png") {
				t.Fatalf("stale picker result modified attachments, preview ownership or host receipt: %+v / %q", d.State.Items(), d.LastSummary.Peek())
			}
			deliver, published = nil, nil
			openPicker()
			if deliver == nil {
				t.Fatal("stale picker completion prevented reopening the picker")
			}
			deliver(HostFileSelection{})
			published()
			if d.State.Len() != count || d.LastSummary.Peek() != receipt {
				t.Fatal("canceling the next picker changed selection or receipt")
			}
		})
	}
}

func TestDropzoneMountedPickerAndUploadLifetime(t *testing.T) {
	var demos [2]*dropzoneDemo
	d := dropzoneExample(&demos, 0, false, "zh-Hans")
	defer d.close()
	d.Reduced.Set(true)
	var deliver func(HostFileSelection)
	pick := func(_ dropzone.PickerRequest, fn func(HostFileSelection)) { deliver = fn }
	mounted := ui.NewSignal(true)
	tt := newGalleryTester(t, func() {
		ui.Show(mounted, func() { d.render(pick, func(fn, _ func()) { fn() }) })
	}, 760, 700, ui.TesterOptions{ReduceMotion: true})
	tt.SetLocale("en")
	tt.Advance(time.Second)
	if d.State.Items()[2].Error != "Connection lost" {
		t.Fatal("seeded failure did not follow locale")
	}
	d.Delivery.Set("fail")
	tt.Frame()
	mustClick(t, tt, "Retry raw-footage.mp4")
	tt.Advance(150 * time.Millisecond)
	if !d.uploading.Peek() {
		t.Fatal("retry did not begin")
	}
	tt.SetWindowHidden(true)
	tt.Frame()
	if tt.Timers() != 0 {
		t.Fatalf("hidden uploads retained %d timers", tt.Timers())
	}
	tt.Advance(time.Second)
	if d.State.Items()[2].Status != dropzone.StatusUploading {
		t.Fatal("hidden demo published a receipt")
	}
	tt.SetWindowHidden(false)
	tt.Advance(time.Second)
	if d.State.Items()[2].Status != dropzone.StatusFailed || d.uploading.Peek() {
		t.Fatal("failed attempt did not settle")
	}
	d.Delivery.Set("upload")
	tt.Frame()
	mustClick(t, tt, "Retry raw-footage.mp4")
	tt.Advance(time.Second)
	if d.State.Items()[2].Status != dropzone.StatusUploaded || !slices.Contains(d.HostStored.Peek(), "raw-footage.mp4") {
		t.Fatal("retry read a stale upload outcome")
	}
	d.clearSelection("en")
	tt.Advance(time.Second)
	mustClick(t, tt, "Add files")
	old := deliver
	if old == nil {
		t.Fatal("picker did not open")
	}
	mounted.Set(false)
	tt.Frame()
	d.Delivery.Set("local")
	mounted.Set(true)
	tt.Advance(time.Second)
	deliver = nil
	mustClick(t, tt, "Add files")
	if deliver == nil {
		t.Fatal("new mount did not open its own picker")
	}
	path := writePortableTestPNG(t, t.TempDir(), "superseded.png")
	old(HostFileSelection{Paths: []string{path}})
	if d.State.Len() != 0 || d.State.OwnedThumbnailCount() != 0 || d.State.PendingAsync() {
		t.Fatal("previous picker published into a new mount")
	}
	deliver(HostFileSelection{Candidates: []dropzone.Candidate{{Name: "details.md", Data: []byte("Draft")}}})
	tt.Advance(time.Second)
	if items := d.State.Items(); len(items) != 1 || items[0].Name != "details.md" || items[0].Status != dropzone.StatusNone || mediaFramePending(tt) {
		t.Fatalf("local selection did not settle: %+v", items)
	}
	sCheck := New()
	defer sCheck.Close()
	for i, code := range []string{"FileDropzone-01", "FileDropzone-02"} {
		if detail := sCheck.dropzoneSections(i); detail.BuildCode != nil || detail.resolveCode() != compiledExample(code) {
			t.Fatalf("%s expected static compiled example, dynamic=%v", code, detail.BuildCode != nil)
		}
	}

	d.clearSelection("en")
	tt.Advance(time.Second)
	mustClick(t, tt, "Add files")
	deliver(HostFileSelection{Paths: []string{path}})
	d.State.FlushAsync()
	tt.Advance(time.Second)
	if items := d.State.Items(); len(items) != 1 || items[0].Thumbnail == nil || d.State.OwnedThumbnailCount() != 1 {
		t.Fatalf("active picker did not take ownership of the decoded preview: %+v", items)
	}
	d.clearSelection("en")
	if d.State.OwnedThumbnailCount() != 0 {
		t.Fatal("cleared picker kept the decoded preview")
	}
}

func TestDropzoneLocaleChangeDoesNotCopyAttachmentData(t *testing.T) {
	var demos [2]*dropzoneDemo
	d := dropzoneExample(&demos, 0, false, "en")
	defer d.close()
	items := append(d.State.Items(), dropzone.Item{Name: "notes.txt", Size: 1 << 20, Status: dropzone.StatusUploaded})
	allocs := func(data []byte) float64 {
		items[3].Data = data
		d.State.Replace(items)
		return testing.AllocsPerRun(10, func() {
			d.syncLocale("zh-Hans")
			d.syncLocale("en")
		})
	}
	empty := allocs(nil)
	data := bytes.Repeat([]byte("a"), 1<<20)
	full := allocs(data)
	if full > empty {
		t.Fatalf("switching locales allocated more with an in-memory attachment: %.0f > %.0f", full, empty)
	}
	d.syncLocale("zh-Hans")
	rows := d.State.Summaries()
	if len(rows) != 4 || rows[2].Error != dropzoneCopy("zh-Hans", "ConnectionLost") {
		t.Fatalf("localized rows: %+v", rows)
	}
	if got, ok := d.State.ItemData(rows[3].ID); !ok || !bytes.Equal(got, data) {
		t.Fatal("locale switch changed the attachment")
	}
}

func TestDropzonePickerAdmissionAndReceipts(t *testing.T) {
	var demos [2]*dropzoneDemo
	d := dropzoneExample(&demos, 1, false, "en")
	defer d.close()
	d.Delivery.Set("local")
	var deliver func(HostFileSelection)
	var publish func()
	tt := newGalleryTester(t, func() {
		d.render(func(_ dropzone.PickerRequest, fn func(HostFileSelection)) { deliver = fn }, func(fn, _ func()) { publish = fn })
	}, 760, 700, ui.TesterOptions{ReduceMotion: true})
	tt.SetLocale("en")
	open := func() {
		t.Helper()
		deliver, publish = nil, nil
		mustClick(t, tt, "Add files")
		if deliver == nil {
			t.Fatal("dialog is still locked")
		}
	}
	receipt := func(n int) string { return dropzoneCopy("en", "PickedReceipt", map[string]any{"count": n}) }
	dir := t.TempDir()
	first := filepath.Join(dir, "first.png")
	open()
	deliver(HostFileSelection{Paths: []string{first}})
	if publish == nil || d.State.PendingAsync() || d.State.Len() != 0 {
		t.Fatal("native selection bypassed the UI callback")
	}
	// The file must first be inspected once the UI thread has accepted the request.
	writePortableTestPNG(t, dir, "first.png")
	publish()
	if !d.State.PendingAsync() || d.State.Len() != 0 {
		t.Fatal("native paths were prepared before admission to the background queue")
	}
	// The dialog is unlocked as soon as it returns. Canceling a second
	// dialog must leave the first batch intact.
	open()
	deliver(HostFileSelection{})
	publish()
	d.State.FlushAsync()
	tt.Frame()
	if rows := d.State.Summaries(); len(rows) != 1 || rows[0].Thumbnail == nil || rows[0].Path != first || d.LastSummary.Peek() != receipt(1) {
		t.Fatalf("native picker result: %+v receipt=%q", rows, d.LastSummary.Peek())
	}

	open()
	over := make([]string, 129)
	for i := range over {
		over[i] = first
	}
	deliver(HostFileSelection{Paths: over})
	publish()
	if d.State.Error() == "" || d.State.PendingAsync() || d.State.Len() != 1 || d.State.OwnedThumbnailCount() != 1 {
		t.Fatalf("oversized batch passed admission: error=%q pending=%t", d.State.Error(), d.State.PendingAsync())
	}

	// One dialog can supply both prepared items and native paths. Keep the first
	// of the new paths that fits after filtering and deduplication.
	b := writePortableTestPNG(t, dir, "second.png")
	c := writePortableTestPNG(t, dir, "third.png")
	data, err := os.ReadFile(first)
	if err != nil {
		t.Fatal(err)
	}
	memory, ok := dropzone.PreparePNGBytes("memory.png", data, "en")
	if !ok || memory.Thumbnail == nil {
		t.Fatal("could not prepare the in-memory image")
	}
	open()
	deliver(HostFileSelection{
		Candidates: []dropzone.Candidate{memory, {Name: "notes.txt", Data: []byte("memo")}},
		Paths:      []string{filepath.Join(dir, "excluded.bin"), first, b, c},
	})
	publish()
	d.State.FlushAsync()
	tt.Frame()
	rows := d.State.Summaries()
	if len(rows) != 4 || rows[1].Thumbnail != memory.Thumbnail || rows[2].Name != "notes.txt" || rows[3].Path != b || rows[3].Thumbnail == nil || d.State.OwnedThumbnailCount() != 3 || d.State.Error() == "" || d.LastSummary.Peek() != receipt(3) || d.State.PendingAsync() {
		t.Fatalf("mixed result: rows=%+v owned=%d error=%q receipt=%q", rows, d.State.OwnedThumbnailCount(), d.State.Error(), d.LastSummary.Peek())
	}
	d.clearSelection("en")
	tt.Frame()
	if d.State.OwnedThumbnailCount() != 0 {
		t.Fatal("mixed selection left owned previews behind")
	}

	// Free a second slot after admission. Both rows now fit, but only the
	// first image could spend a preview slot when preparation started.
	d.State.AddCandidates([]dropzone.Candidate{{Name: "a.txt"}, {Name: "b.txt"}, {Name: "c.txt"}})
	tt.Frame()
	open()
	deliver(HostFileSelection{Paths: []string{b, c}})
	publish()
	if !d.State.Remove(d.State.Summaries()[0].ID) {
		t.Fatal("could not free a slot")
	}
	d.State.FlushAsync()
	tt.Frame()
	rows = d.State.Summaries()
	if len(rows) != 4 || rows[2].Path != b || rows[2].Thumbnail == nil || rows[3].Path != c || rows[3].Thumbnail != nil || d.State.OwnedThumbnailCount() != 1 || d.LastSummary.Peek() != receipt(2) {
		t.Fatalf("admission did not bound preview work: %+v", rows)
	}
	d.clearSelection("en")
	d.SingleFile.Set(true)
	tt.Frame()
	open()
	deliver(HostFileSelection{Paths: []string{b, c}})
	publish()
	d.State.FlushAsync()
	tt.Frame()
	if rows := d.State.Summaries(); len(rows) != 1 || rows[0].Path != b || d.LastSummary.Peek() != receipt(1) || d.State.Error() == "" {
		t.Fatalf("single selection: %+v receipt=%q error=%q", rows, d.LastSummary.Peek(), d.State.Error())
	}
}

func TestDropzonePickerRetiresQueuedResults(t *testing.T) {
	path := writePortableTestPNG(t, t.TempDir(), "queued.png")
	for _, action := range []string{"unmount", "disable", "clear", "replace"} {
		t.Run(action, func(t *testing.T) {
			var demos [2]*dropzoneDemo
			d := dropzoneExample(&demos, 1, false, "en")
			defer d.close()
			d.Delivery.Set("local")
			mounted := ui.NewSignal(true)
			var deliver func(HostFileSelection)
			tt := newGalleryTester(t, func() {
				ui.Show(mounted, func() {
					d.render(func(_ dropzone.PickerRequest, fn func(HostFileSelection)) { deliver = fn }, func(fn, _ func()) { fn() })
				})
			}, 760, 700, ui.TesterOptions{ReduceMotion: true})
			tt.SetLocale("en")
			d.State.AddCandidates([]dropzone.Candidate{{Name: "keep.txt", Data: []byte("keep")}})
			tt.Frame()
			mustClick(t, tt, "Add files")
			if deliver == nil {
				t.Fatal("picker did not open")
			}
			stale := deliver
			deliver(HostFileSelection{Paths: []string{path}})
			if !d.State.PendingAsync() || d.State.Len() != 1 {
				t.Fatal("expected an admitted batch awaiting UI delivery")
			}
			receipt := d.LastSummary.Peek()
			count := 1
			switch action {
			case "unmount":
				mounted.Set(false)
				tt.Frame()
				mounted.Set(true)
			case "disable":
				d.Disabled.Set(true)
				tt.Frame()
				d.Disabled.Set(false)
			case "clear":
				d.clearSelection("en")
				count, receipt = 0, dropzoneCopy("en", "ClearedReceipt")
			case "replace":
				d.replaceWithStarterKit("en")
				count, receipt = 2, dropzoneCopy("en", "ReplacedReceipt")
			}
			d.State.FlushAsync()
			tt.Frame()
			if d.State.PendingAsync() || d.State.Len() != count || d.State.OwnedThumbnailCount() != 0 || d.LastSummary.Peek() != receipt || d.State.Error() != "" || count == 1 && d.State.Summaries()[0].Name != "keep.txt" {
				t.Fatalf("retired batch affected the selection: %+v pending=%t receipt=%q", d.State.Summaries(), d.State.PendingAsync(), d.LastSummary.Peek())
			}
			deliver = nil
			mustClick(t, tt, "Add files")
			if deliver == nil {
				t.Fatal("retired batch prevented a new dialog")
			}
			stale(HostFileSelection{Paths: []string{path}})
			if d.State.PendingAsync() {
				t.Fatal("late repeated reply reached the queue")
			}
			deliver(HostFileSelection{Paths: []string{path}})
			d.State.FlushAsync()
			tt.Frame()
			if d.State.Len() != count+1 || d.State.OwnedThumbnailCount() != 1 || d.State.PendingAsync() {
				t.Fatalf("next batch failed: %+v", d.State.Summaries())
			}
		})
	}
}
