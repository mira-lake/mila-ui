package dropzone_test

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/dropzone"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func encodeSamplePNG(t *testing.T, w, h int, c color.RGBA) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.SetRGBA(x, y, c)
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func writeTempFile(t *testing.T, dir, name string, content []byte) string {
	t.Helper()
	full := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(full, content, 0o600); err != nil {
		t.Fatal(err)
	}
	return full
}

func TestValidationAndFormattingAlgorithms(t *testing.T) {
	cases := []struct {
		bytes int64
		want  string
	}{
		{-5, "0 B"},
		{0, "0 B"},
		{512, "512 B"},
		{1024, "1 KB"},
		{289_792, "283 KB"},
		{1_887_437, "1.8 MB"},
		{5 * 1024 * 1024, "5 MB"},
		{14_260_634, "14 MB"},
	}
	for _, tc := range cases {
		if got := dropzone.FormatFileSize(tc.bytes); got != tc.want {
			t.Fatalf("FormatFileSize(%d) = %q, want %q", tc.bytes, got, tc.want)
		}
	}

	spec := dropzone.ParseAccept(" .PDF , image/* , video/quicktime , .pdf ")
	if len(spec.Extensions) != 1 || spec.Extensions[0] != "pdf" {
		t.Fatalf("unexpected extensions: %+v", spec.Extensions)
	}
	if len(spec.MIMETypes) != 2 || spec.MIMETypes[0] != "image/*" || spec.MIMETypes[1] != "video/quicktime" {
		t.Fatalf("unexpected mime types: %+v", spec.MIMETypes)
	}

	if !dropzone.MatchesAccept(".pdf,image/*", "guide.PDF", "") {
		t.Fatal("expected uppercase .PDF to match .pdf")
	}
	if !dropzone.MatchesAccept(".pdf,image/*", "hero.jpg", "") {
		t.Fatal("expected hero.jpg to match image/*")
	}
	if dropzone.MatchesAccept(".pdf,image/*", "archive.zip", "") {
		t.Fatal("expected archive.zip to be rejected")
	}
	if !dropzone.MatchesAccept("", "anything.bin", "") {
		t.Fatal("empty accept should allow all files")
	}

	if dropzone.ClassifyFile("clip.mov", "") != dropzone.CategoryVideo || dropzone.FileIcon("clip.mov", "") == nil {
		t.Fatal("expected video classification and non-nil icon")
	}
	if dropzone.ClassifyFile("bundle.tar.gz", "") != dropzone.CategoryArchive || dropzone.FileIcon("bundle.tar.gz", "") == nil {
		t.Fatal("expected archive classification")
	}
	if dropzone.ClassifyFile("spec.md", "") != dropzone.CategoryDocument {
		t.Fatal("expected document classification")
	}
}

func TestDropFilesThumbnailsAndLifecycleRelease(t *testing.T) {
	dir := t.TempDir()
	pngData := encodeSamplePNG(t, 24, 24, color.RGBA{R: 217, G: 119, B: 87, A: 255})
	imgPath := writeTempFile(t, dir, "lounge-chair.png", pngData)
	pdfPath := writeTempFile(t, dir, "brand-guidelines.pdf", bytes.Repeat([]byte("%PDF-1.4\n"), 200))

	st := dropzone.NewState()
	defer st.Close()
	appTheme := theme.Theme(true)

	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(appTheme)
		ui.Column(c).Padding(24).FillWidth().Children(func() {
			dropzone.View(c, st, dropzone.Options{
				Label:        "Add launch assets",
				Accept:       ".pdf,image/*",
				MaxFiles:     4,
				MaxSize:      10 * 1024 * 1024,
				ReduceMotion: true,
			})
		})
	}, 640, 480)
	tt.SetLocale("en")

	if tt.FramePending() {
		t.Fatal("idle empty dropzone must not request animation frames")
	}

	box, ok := tt.Find("Add launch assets")
	if !ok {
		t.Fatal("dropzone trigger not found")
	}
	if !tt.DropFiles(box.X+box.W/2, box.Y+box.H/2, imgPath, pdfPath) {
		t.Fatal("DropFiles was not accepted by dropzone")
	}

	items := st.Items()
	if len(items) != 2 {
		t.Fatalf("expected 2 items after drop, got %d", len(items))
	}
	if items[0].Thumbnail == nil || st.OwnedThumbnailCount() != 1 {
		t.Fatalf("expected 1 owned decoded bitmap thumbnail for PNG, got thumb=%v count=%d", items[0].Thumbnail, st.OwnedThumbnailCount())
	}
	if !tt.HasText("lounge-chair.png") || !tt.HasText("brand-guidelines.pdf") {
		t.Fatal("dropped file rows did not render")
	}

	// Removing from current selection releases owned thumbnail and keeps local OS file intact.
	if !st.Remove(items[0].ID) {
		t.Fatal("Remove failed")
	}
	if st.OwnedThumbnailCount() != 0 {
		t.Fatalf("expected owned thumbnail count 0 after removal, got %d", st.OwnedThumbnailCount())
	}
	if _, err := os.Stat(imgPath); err != nil {
		t.Fatalf("removing item from selection must never delete local file: %v", err)
	}
}

func TestSameNameDistinctIdentityAndStaleUploadRejection(t *testing.T) {
	dir := t.TempDir()
	pathA := writeTempFile(t, dir, "sub-a/report.pdf", []byte("alpha-report-v1"))
	pathB := writeTempFile(t, dir, "sub-b/report.pdf", []byte("alpha-report-v1"))

	attempts := make(map[string]dropzone.UploadAttempt)
	canceled := make(map[string]int)

	st := dropzone.NewState()
	defer st.Close()
	st.Configure(dropzone.Rules{
		Locale:   "en",
		MaxFiles: 5,
		OnUpload: func(item dropzone.Item, attempt dropzone.UploadAttempt) func() {
			attempts[item.ID] = attempt
			return func() {
				canceled[item.ID]++
			}
		},
	})

	added := st.AddPaths([]string{pathA, pathB})
	if len(added) != 2 {
		t.Fatalf("two distinct files sharing basename report.pdf must both be added, got %d", len(added))
	}
	if added[0].ID == added[1].ID {
		t.Fatalf("items must have distinct IDs, got %q", added[0].ID)
	}

	firstAttempt := attempts[added[0].ID]
	secondAttempt := attempts[added[1].ID]
	if !firstAttempt.SetProgress(45) {
		t.Fatal("expected active progress update on first report.pdf")
	}

	// Remove only the second report.pdf; first report.pdf stays uploading at 45%.
	if !st.Remove(added[1].ID) {
		t.Fatal("expected second report.pdf removal")
	}
	if canceled[added[1].ID] != 1 {
		t.Fatalf("expected cancel callback for removed item, got %d", canceled[added[1].ID])
	}
	if secondAttempt.SetProgress(80) || secondAttempt.Complete() || secondAttempt.Fail("late error", true) {
		t.Fatal("late upload callbacks for removed item must be rejected")
	}
	if st.Len() != 1 || st.Items()[0].ID != added[0].ID || st.Items()[0].Progress != 45 {
		t.Fatalf("removing second report.pdf corrupted first item: %+v", st.Items())
	}

	// Explicit Replace per input-interactions cancels in-flight uploads and rejects stale completions.
	st.Replace([]dropzone.Item{{Name: "replacement.txt", Size: 128, Status: dropzone.StatusUploaded}})
	if canceled[added[0].ID] != 1 {
		t.Fatalf("Replace must cancel superseded upload, got %d", canceled[added[0].ID])
	}
	if firstAttempt.Complete() {
		t.Fatal("late upload completion from prior epoch must not write into replaced selection")
	}
	if st.Len() != 1 || st.Items()[0].Name != "replacement.txt" {
		t.Fatalf("Replace did not directly overwrite selection: %+v", st.Items())
	}

	// Explicit Clear empties immediately without confirmation or keeping old items.
	st.Clear()
	if st.Len() != 0 {
		t.Fatalf("Clear must empty selection directly, got %d", st.Len())
	}
}

func TestClipboardPasteFilesAndScreenshotsWithoutHijackingTextInput(t *testing.T) {
	dir := t.TempDir()
	docPath := writeTempFile(t, dir, "notes.md", []byte("# Launch Notes\n"))
	shotPNG := encodeSamplePNG(t, 16, 16, color.RGBA{R: 56, G: 117, B: 184, A: 255})

	st := dropzone.NewState()
	defer st.Close()
	var textDraft string

	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(false))
		ui.Column(c).Padding(16).Gap(12).FillWidth().Children(func() {
			c.Key("dz")
			dropzone.View(c, st, dropzone.Options{
				Label:        "Drop or paste assets",
				MaxFiles:     5,
				ReduceMotion: true,
			})
			c.Key("draft-input")
			ui.TextInput(c, &textDraft).Label("Message body").FillWidth()
		})
	}, 640, 480)
	tt.SetLocale("en")

	// 1. Focus the text input and hover the dropzone: pasting files/text MUST NOT be hijacked by dropzone.
	if err := tt.Click("Message body"); err != nil {
		t.Fatal(err)
	}
	dzBox, ok := tt.Find("Drop or paste assets")
	if !ok {
		t.Fatal("dropzone not found")
	}
	tt.Move(dzBox.X+20, dzBox.Y+20)
	fileClip, err := transfer.FileData(docPath)
	if err != nil {
		t.Fatal(err)
	}
	tt.SetClipboardData(fileClip)
	tt.Key(ui.Cmd, ui.KeyV)
	if st.Len() != 0 {
		t.Fatalf("dropzone hijacked paste while TextInput had focus: %+v", st.Items())
	}

	// Verify plain text paste into TextInput still works cleanly while hovering dropzone.
	tt.SetClipboard("hello composer")
	tt.Key(ui.Cmd, ui.KeyV)
	if textDraft != "hello composer" {
		t.Fatalf("TextInput did not receive pasted text: got %q", textDraft)
	}

	// 2. Move focus to dropzone trigger and paste file clipboard -> file is added!
	tt.SetClipboardData(fileClip)
	if err := tt.Click("Drop or paste assets"); err != nil {
		t.Fatal(err)
	}
	st.ClearError()
	tt.Key(ui.Cmd, ui.KeyV)
	if st.Len() != 1 || st.Items()[0].Name != "notes.md" {
		t.Fatalf("expected pasted file notes.md in dropzone, got %+v", st.Items())
	}

	// 3. Paste two PNG screenshots sequentially -> both added with distinct IDs and owned thumbnails!
	pngClip := transfer.New(transfer.NewItem(transfer.Bytes(transfer.PNG, shotPNG)))
	tt.SetClipboardData(pngClip)
	tt.Key(ui.Cmd, ui.KeyV)
	tt.Key(ui.Cmd, ui.KeyV)
	if st.Len() != 3 {
		t.Fatalf("expected 3 items after two PNG screenshot pastes, got %d", st.Len())
	}
	if st.Items()[1].ID == st.Items()[2].ID || st.OwnedThumbnailCount() != 2 {
		t.Fatalf("expected distinct screenshot IDs and 2 owned thumbnails, got count=%d", st.OwnedThumbnailCount())
	}
}

func TestCompactFoldingPlacementValidationAndKeyboardFocus(t *testing.T) {
	dir := t.TempDir()
	validPDF := writeTempFile(t, dir, "receipt-01.pdf", bytes.Repeat([]byte("a"), 2048))
	secondPDF := writeTempFile(t, dir, "receipt-02.pdf", bytes.Repeat([]byte("b"), 3072))
	hugePDF := writeTempFile(t, dir, "oversized.pdf", bytes.Repeat([]byte("c"), 8192))
	badZip := writeTempFile(t, dir, "archive.zip", []byte("PK"))

	var pickedReq dropzone.PickerRequest
	pickQueue := [][]string{{validPDF}}
	attempts := make(map[string]dropzone.UploadAttempt)

	st := dropzone.NewState()
	defer st.Close()

	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		ui.Column(c).Padding(16).FillWidth().Children(func() {
			dropzone.View(c, st, dropzone.Options{
				Label:         "Add receipts",
				Accept:        "image/*,.pdf",
				MaxFiles:      3,
				MaxSize:       4096,
				CompactAt:     2,
				ListPlacement: dropzone.ListInside,
				ReduceMotion:  true,
				OnPickFiles: func(req dropzone.PickerRequest) {
					pickedReq = req
					if len(pickQueue) > 0 {
						next := pickQueue[0]
						pickQueue = pickQueue[1:]
						st.AddPaths(next)
					}
				},
				OnUpload: func(item dropzone.Item, attempt dropzone.UploadAttempt) func() {
					attempts[item.ID] = attempt
					return nil
				},
			})
		})
	}, 640, 560)
	tt.SetLocale("en")

	// Expanded prompt shows note before reaching CompactAt=2.
	if !tt.HasText("Accepted: image/*,.pdf") {
		t.Fatal("expanded prompt should show accepted note")
	}

	// Activate native picker button via click.
	if err := tt.Click("Add receipts"); err != nil {
		t.Fatal(err)
	}
	if !pickedReq.Multiple || pickedReq.Accept != "image/*,.pdf" || len(pickedReq.Filter.Extensions) != 1 {
		t.Fatalf("unexpected PickerRequest: %+v", pickedReq)
	}
	if st.Len() != 1 {
		t.Fatalf("expected 1 picked file, got %d", st.Len())
	}
	attempts[st.Items()[0].ID].Complete()
	tt.Frame()

	// Reject disallowed file type (.zip) with RoleAlert banner.
	st.AddPaths([]string{badZip})
	tt.Frame()
	if !strings.Contains(st.Error(), "archive.zip") || !tt.HasText("archive.zip is not an accepted file type.") {
		t.Fatalf("expected type rejection alert, got %q", st.Error())
	}

	// Add second valid PDF and oversized PDF -> reaches CompactAt=2 (folds prompt) and marks oversized non-retryable failed.
	st.AddPaths([]string{secondPDF, hugePDF})
	tt.Frame()
	if st.Len() != 3 {
		t.Fatalf("expected 3 items, got %d", st.Len())
	}
	if tt.HasText("Accepted: image/*,.pdf") {
		t.Fatal("folded prompt at CompactAt=2 should collapse the bottom note")
	}
	if !tt.HasText("File is larger than 4 KB") {
		t.Fatal("oversized file should display size failure reason")
	}
	if _, hasOversizedRetry := tt.Find("Retry oversized.pdf"); hasOversizedRetry {
		t.Fatal("oversized file must not show a Retry button")
	}

	// Fail secondPDF upload so it becomes retryable, then verify Retry -> moves focus to Remove.
	secondID := st.Items()[1].ID
	attempts[secondID].Fail("Connection lost", true)
	tt.Frame()
	if !tt.HasText("Failed: Connection lost") {
		t.Fatal("expected Failed: Connection lost status")
	}
	if err := tt.Click("Retry receipt-02.pdf"); err != nil {
		t.Fatal(err)
	}
	if !tt.Focused("Remove receipt-02.pdf") {
		t.Fatal("activating Retry should move focus to that row's Remove button")
	}

	// Keyboard ArrowUp / ArrowDown between rows and Delete focus restoration.
	tt.Key(0, ui.KeyUp)
	if !tt.Focused("Remove receipt-01.pdf") {
		t.Fatal("ArrowUp should move focus to previous row's Remove button")
	}
	tt.Key(0, ui.KeyDown)
	if !tt.Focused("Remove receipt-02.pdf") {
		t.Fatal("ArrowDown should move focus to next row's Remove button")
	}

	// Delete removes receipt-02.pdf and moves focus to neighbor oversized.pdf's Remove button.
	tt.Key(0, ui.KeyDelete)
	if !tt.Focused("Remove oversized.pdf") {
		t.Fatal("removing middle row should focus next neighbor's Remove button")
	}
	// Backspace removes oversized.pdf and moves focus to previous neighbor receipt-01.pdf.
	tt.Key(0, ui.KeyBackspace)
	if !tt.Focused("Remove receipt-01.pdf") {
		t.Fatal("removing last row should focus previous neighbor's Remove button")
	}
	// Removing the final remaining row restores focus to the dropzone prompt button!
	tt.Key(0, ui.KeyDelete)
	if st.Len() != 0 || !tt.Focused("Add receipts") {
		t.Fatalf("removing final item should restore focus to prompt button, len=%d", st.Len())
	}
}

func TestNarrowContainersRTLMotionSettlementAndUnavailablePicker(t *testing.T) {
	st := dropzone.NewStateWithItems([]dropzone.Item{
		{ID: "1", Name: "very-long-quarterly-architecture-specification-v2.pdf", Size: 290_000, Status: dropzone.StatusUploaded},
		{ID: "2", Name: "launch-cut-4k-master.mov", Size: 14_800_000, Status: dropzone.StatusFailed, Error: "Connection lost", Retryable: true},
	})
	defer st.Close()

	for _, dir := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		for _, width := range []int{640, 380, 280} {
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(theme.Theme(false))
				ui.Column(c).FillWidth().Padding(8).Children(func() {
					dropzone.View(c, st, dropzone.Options{
						Label: "Add launch assets",
						OnUpload: func(item dropzone.Item, attempt dropzone.UploadAttempt) func() {
							return nil
						},
					})
				})
			}, width, 420)
			tt.SetLocale("en")
			tt.SetDirection(dir)
			if tt.FramePending() {
				t.Fatalf("seeded dropzone must not request idle frames (width=%d dir=%v)", width, dir)
			}
			retryBox, ok := tt.Find("Retry launch-cut-4k-master.mov")
			if !ok {
				t.Fatalf("retry action missing at width=%d", width)
			}
			if width <= 440 && retryBox.W > 34 {
				t.Fatalf("expected compact icon-only retry button <= 34 DIP at width=%d, got %.1f", width, retryBox.W)
			}
		}
	}

	// Clicking prompt when OnPickFiles is nil surfaces platform boundary message and settles shake cleanly.
	stNoPicker := dropzone.NewState()
	defer stNoPicker.Close()
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(theme.Theme(true))
		dropzone.View(c, stNoPicker, dropzone.Options{Label: "Choose files"})
	}, 480, 320)
	tt.SetLocale("en")
	if err := tt.Click("Choose files"); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(stNoPicker.Error(), "Native file picker is unavailable") {
		t.Fatalf("expected honest picker boundary message, got %q", stNoPicker.Error())
	}
	// Advance clock past 420ms refusal shake and ensure zero permanent frame requests remain.
	tt.Advance(600 * time.Millisecond)
	if tt.FramePending() {
		t.Fatal("refusal shake animation must settle completely with zero lingering frame requests")
	}
}
