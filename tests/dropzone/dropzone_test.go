package dropzone_test

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/dropzone"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var sampleWebP2x2 = []byte{
	0x52, 0x49, 0x46, 0x46, 0x1e, 0x00, 0x00, 0x00, 0x57, 0x45, 0x42, 0x50,
	0x56, 0x50, 0x38, 0x4c, 0x11, 0x00, 0x00, 0x00, 0x2f, 0x01, 0x40, 0x00,
	0x00, 0x07, 0xd0, 0xca, 0x22, 0xf5, 0xbd, 0xff, 0x81, 0x88, 0xe8, 0x7f,
	0x00, 0x00,
}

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
		{1535, "1 KB"},
		{1536, "2 KB"},
		{289_792, "283 KB"},
		{1 << 20, "1 MB"},
		{(1 << 20) + (1 << 18), "1.3 MB"},
		{1_887_437, "1.8 MB"},
		{5 * 1024 * 1024, "5 MB"},
		{(10 << 20) - 1, "10 MB"},
		{14_260_634, "14 MB"},
		{math.MaxInt64 - (1 << 19), "8796093022207 MB"},
		{math.MaxInt64, "8796093022208 MB"},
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

	tt := testkit.New(t, func() {
		ui.Column().Style(s.Padding(24), s.Width(s.Fill)).Children(func() {
			dropzone.View(st, dropzone.Options{
				Label:    prop.Str("Add launch assets"),
				Accept:   prop.Str(".pdf,image/*"),
				MaxFiles: func() int { return 4 },
				MaxSize:  func() int64 { return 10 * 1024 * 1024 },
			})
		})
	}, testkit.WithSize(640, 480), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.Frame()

	if tt.FrameRequested() {
		t.Fatal("idle empty dropzone must not request animation frames")
	}

	box, ok := tt.Find("Add launch assets")
	if !ok {
		t.Fatal("dropzone trigger not found")
	}
	if !tt.DropFiles(ui.Point{X: box.X + box.W/2, Y: box.Y + box.H/2}, imgPath, pdfPath) {
		t.Fatal("DropFiles was not accepted by dropzone")
	}
	st.FlushAsync()
	tt.Frame()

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
	var eventLog []string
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
		OnChange: func(items []dropzone.ItemSummary) {
			eventLog = append(eventLog, "change")
		},
		OnRemove: func(item dropzone.Item) {
			eventLog = append(eventLog, "remove:"+item.ID)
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

	eventLog = nil
	// Remove only the second report.pdf; first report.pdf stays uploading at 45%.
	if !st.Remove(added[1].ID) {
		t.Fatal("expected second report.pdf removal")
	}
	// OnChange runs before OnRemove so removal receipts are not overwritten by count summaries.
	if !slices.Equal(eventLog, []string{"change", "remove:" + added[1].ID}) {
		t.Fatalf("expected OnChange before OnRemove, got %v", eventLog)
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

func TestUploadCancellationRejectsSynchronousReceipt(t *testing.T) {
	s := dropzone.NewState()
	defer s.Close()
	var active, completed bool
	var canceled int
	var sizes []int
	s.Configure(dropzone.Rules{
		OnUpload: func(_ dropzone.Item, attempt dropzone.UploadAttempt) func() {
			return func() {
				canceled++
				active = attempt.Active()
				completed = attempt.Complete()
			}
		},
		OnChange: func(items []dropzone.ItemSummary) { sizes = append(sizes, len(items)) },
	})
	item := s.AddCandidates([]dropzone.Candidate{{Name: "notes.txt"}})[0]
	if !s.Remove(item.ID) || active || completed || canceled != 1 || !slices.Equal(sizes, []int{1, 0}) {
		t.Fatalf("Remove allowed a canceled receipt: active=%v completed=%v cancels=%d selection sizes=%v", active, completed, canceled, sizes)
	}
}

func TestReplacementDuringUploadStartRunsLateCancel(t *testing.T) {
	s := dropzone.NewState()
	defer s.Close()
	var canceled int
	s.Configure(dropzone.Rules{OnUpload: func(item dropzone.Item, attempt dropzone.UploadAttempt) func() {
		s.Replace([]dropzone.Item{{ID: item.ID, Name: "replacement.txt"}})
		return func() {
			canceled++
			if attempt.Complete() {
				t.Error("obsolete upload wrote into replacement")
			}
		}
	}})
	s.AddCandidates([]dropzone.Candidate{{Name: "notes.txt"}})
	if got := s.Items(); len(got) != 1 || got[0].Name != "replacement.txt" || got[0].Status != dropzone.StatusNone || canceled != 1 {
		t.Fatalf("replacement = %+v, cancels = %d", got, canceled)
	}
}

func TestClearAfterSynchronousUploadCompletionDoesNotCancel(t *testing.T) {
	s := dropzone.NewState()
	defer s.Close()
	canceled := false
	s.Configure(dropzone.Rules{
		OnUpload: func(_ dropzone.Item, attempt dropzone.UploadAttempt) func() {
			attempt.Complete()
			return func() { canceled = true }
		},
		OnChange: func(items []dropzone.ItemSummary) {
			if len(items) > 0 && items[0].Status == dropzone.StatusUploaded {
				s.Clear()
			}
		},
	})
	s.AddCandidates([]dropzone.Candidate{{Name: "notes.txt"}})
	if s.Len() != 0 || canceled {
		t.Fatalf("completed upload followed by Clear: selection = %d, canceled = %t", s.Len(), canceled)
	}
}

func TestRetryPublishesStartBeforeSynchronousResult(t *testing.T) {
	s := dropzone.NewStateWithItems([]dropzone.Item{{ID: "notes", Name: "notes.txt", Status: dropzone.StatusFailed, Retryable: true}})
	defer s.Close()
	var changes []dropzone.Status
	s.Configure(dropzone.Rules{
		OnUpload: func(_ dropzone.Item, attempt dropzone.UploadAttempt) func() {
			attempt.Complete()
			return nil
		},
		OnChange: func(items []dropzone.ItemSummary) { changes = append(changes, items[0].Status) },
	})
	if !s.Retry("notes") || !slices.Equal(changes, []dropzone.Status{dropzone.StatusUploading, dropzone.StatusUploaded}) {
		t.Fatalf("retry notifications = %v, want uploading then uploaded", changes)
	}
}

func TestExplicitIDCollisionAvoidanceWebPPixelCapAndDataOwnership(t *testing.T) {
	// Restoring explicit "dz-1" / mixed empty+explicit IDs must never collide with later auto-allocated IDs.
	st := dropzone.NewStateWithItems([]dropzone.Item{
		{ID: "", Name: "unnamed-first.pdf", Size: 512, Status: dropzone.StatusUploaded},
		{ID: "dz-1", Name: "restored-one.pdf", Size: 1024, Status: dropzone.StatusUploaded},
		{ID: "dz-3", Name: "restored-three.pdf", Size: 2048, Status: dropzone.StatusUploaded},
	})
	defer st.Close()
	st.Configure(dropzone.Rules{Locale: "en", MaxFiles: 8})

	// Pass WebP bytes in Candidate.Data, then mutate the caller's slice immediately after AddCandidates.
	callerWebP := bytes.Clone(sampleWebP2x2)
	added := st.AddCandidates([]dropzone.Candidate{
		{Name: "hero-banner.webp", Size: int64(len(callerWebP)), Data: callerWebP},
	})
	if len(added) != 1 {
		t.Fatalf("expected 1 added WebP candidate, got %d", len(added))
	}
	// Mutate caller's backing slice in place to verify DecodeBitmap kept an isolated clone.
	for i := range callerWebP {
		callerWebP[i] = 0xff
	}
	if added[0].Thumbnail == nil || st.OwnedThumbnailCount() != 1 {
		t.Fatalf("expected owned WebP thumbnail, got thumb=%v count=%d", added[0].Thumbnail, st.OwnedThumbnailCount())
	}
	// Force re-decode after ReleasePixels to ensure cloned backing bytes remain valid.
	added[0].Thumbnail.ReleasePixels()

	seen := make(map[string]bool)
	for _, it := range st.Items() {
		if it.ID == "" || seen[it.ID] {
			t.Fatalf("duplicate or empty item ID detected: %q in %+v", it.ID, st.Items())
		}
		seen[it.ID] = true
	}

	// Oversized pixel dimensions (> 4096 px wide, despite tiny encoded byte size) must skip DecodeBitmap.
	wideBannerPNG := encodeSamplePNG(t, 4200, 4, color.RGBA{R: 120, G: 80, B: 200, A: 255})
	wideAdded := st.AddCandidates([]dropzone.Candidate{
		{Name: "ultra-wide.png", Size: int64(len(wideBannerPNG)), Data: wideBannerPNG},
	})
	if len(wideAdded) != 1 {
		t.Fatalf("expected oversized-dimension image to still enter selection as file row, got %d", len(wideAdded))
	}
	if wideAdded[0].Thumbnail != nil || st.OwnedThumbnailCount() != 1 {
		t.Fatalf("image exceeding 4096px dimension cap must fall back to file icon without allocating bitmap: thumb=%v count=%d", wideAdded[0].Thumbnail, st.OwnedThumbnailCount())
	}

	// Render frame to ensure re-decoding the WebP bitmap after caller slice mutation succeeds cleanly.
	tt := testkit.New(t, func() {
		dropzone.View(st, dropzone.Options{MaxFiles: func() int { return 8 }})
	}, testkit.WithSize(480, 360), testkit.WithReduceMotion(true))
	_ = tt.Image()
}

func TestClipboardPasteFilesAndScreenshotsWithoutHijackingTextInput(t *testing.T) {
	dir := t.TempDir()
	docPath := writeTempFile(t, dir, "notes.md", []byte("# Launch Notes\n"))
	shotPNG := encodeSamplePNG(t, 16, 16, color.RGBA{R: 56, G: 117, B: 184, A: 255})

	st := dropzone.NewState()
	defer st.Close()
	textDraft := ui.NewSignal("")

	tt := testkit.New(t, func() {
		ui.Column().Style(s.Padding(16), s.Gap(12), s.Width(s.Fill)).Children(func() {
			dropzone.View(st, dropzone.Options{
				Label:    prop.Str("Drop or paste assets"),
				MaxFiles: func() int { return 5 },
			})
			ui.TextInput(textDraft).Label("Message body").Style(s.Width(s.Fill))
		})
	}, testkit.WithSize(640, 480), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.Frame()

	// 1. Focus the text input and hover the dropzone: pasting files/text MUST NOT be hijacked by dropzone.
	if err := tt.Click("Message body"); err != nil {
		t.Fatal(err)
	}
	dzBox, ok := tt.Find("Drop or paste assets")
	if !ok {
		t.Fatal("dropzone not found")
	}
	tt.MoveTo(ui.Point{X: dzBox.X + 20, Y: dzBox.Y + 20})
	fileClip, err := transfer.FileData(docPath)
	if err != nil {
		t.Fatal(err)
	}
	tt.SetClipboardData(fileClip)
	tt.Key(ui.Cmd, ui.KeyV)
	st.FlushAsync()
	tt.Frame()
	if st.Len() != 0 {
		t.Fatalf("dropzone hijacked paste while TextInput had focus: %+v", st.Items())
	}

	// Verify plain text paste into TextInput still works cleanly while hovering dropzone.
	tt.SetClipboard("hello composer")
	tt.Key(ui.Cmd, ui.KeyV)
	if textDraft.Peek() != "hello composer" {
		t.Fatalf("TextInput did not receive pasted text: got %q", textDraft.Peek())
	}

	// 2. Move focus to dropzone trigger and paste file clipboard -> file is added off-thread!
	tt.SetClipboardData(fileClip)
	if err := tt.Click("Drop or paste assets"); err != nil {
		t.Fatal(err)
	}
	st.ClearError()
	tt.Key(ui.Cmd, ui.KeyV)
	st.FlushAsync()
	tt.Frame()
	if st.Len() != 1 || st.Items()[0].Name != "notes.md" {
		t.Fatalf("expected pasted file notes.md in dropzone, got %+v", st.Items())
	}

	// 3. Paste two PNG screenshots sequentially -> both added with distinct IDs and owned thumbnails!
	pngClip := transfer.New(transfer.NewItem(transfer.Bytes(transfer.PNG, shotPNG)))
	tt.SetClipboardData(pngClip)
	tt.Key(ui.Cmd, ui.KeyV)
	st.FlushAsync()
	tt.Frame()
	tt.Key(ui.Cmd, ui.KeyV)
	st.FlushAsync()
	tt.Frame()
	if st.Len() != 3 {
		t.Fatalf("expected 3 items after two PNG screenshot pastes, got %d", st.Len())
	}
	if st.Items()[1].ID == st.Items()[2].ID || st.OwnedThumbnailCount() != 2 {
		t.Fatalf("expected distinct screenshot IDs and 2 owned thumbnails, got count=%d", st.OwnedThumbnailCount())
	}
}

func TestCompactFoldingAccessibilityAnnouncementsAndKeyboardFocus(t *testing.T) {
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

	tt := testkit.New(t, func() {
		ui.Column().Style(s.Padding(16), s.Width(s.Fill)).Children(func() {
			dropzone.View(st, dropzone.Options{
				Label:         prop.Str("Add receipts"),
				Accept:        prop.Str("image/*,.pdf"),
				MaxFiles:      func() int { return 3 },
				MaxSize:       func() int64 { return 4096 },
				CompactAt:     2,
				ListPlacement: dropzone.ListInside,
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
	}, testkit.WithSize(640, 560), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.Frame()
	_ = tt.Announcements()

	// Expanded prompt attaches BOTH description and note to trigger's accessible Description.
	accExpanded, ok := tt.AccessByRole(ui.RoleButton, "Add receipts")
	if !ok {
		t.Fatal("Add receipts button missing from accessibility tree")
	}
	if !strings.Contains(accExpanded.Description, "Drop, paste, or choose files") || !strings.Contains(accExpanded.Description, "Accepted: image/*,.pdf") {
		t.Fatalf("expected expanded button Description to contain both guidance and note, got %q", accExpanded.Description)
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

	// Adding a file emits exactly one polite announcement, and ordinary frames do not repeat it.
	anns := tt.Announcements()
	if len(anns) != 1 || !strings.Contains(anns[0], "1 file added") {
		t.Fatalf("expected single polite announcement for file add, got %q", anns)
	}
	tt.Frame()
	if dup := tt.Announcements(); len(dup) != 0 {
		t.Fatalf("ordinary rebuild must not re-announce: %q", dup)
	}

	// Active progress bar exposes numeric Min=0, Max=100, Now=62.
	firstID := st.Items()[0].ID
	attempts[firstID].SetProgress(62)
	tt.Frame()
	progInfo, ok := tt.AccessByRole(ui.RoleProgress, "Uploading receipt-01.pdf")
	if !ok || progInfo.Min != 0 || progInfo.Max != 100 || progInfo.Now != 62 {
		t.Fatalf("expected progress bar Range(0, 100, 62), got ok=%t %+v", ok, progInfo)
	}

	attempts[firstID].Complete()
	tt.Frame()
	if upAnns := tt.Announcements(); len(upAnns) != 1 || !strings.Contains(upAnns[0], "receipt-01.pdf uploaded") {
		t.Fatalf("expected upload completion announcement once, got %q", upAnns)
	}

	// Reject disallowed file type (.zip) with RoleAlert banner.
	st.AddPaths([]string{badZip})
	tt.Frame()
	if !strings.Contains(st.Error(), "archive.zip") || !tt.HasText("archive.zip is not an accepted file type.") {
		t.Fatalf("expected type rejection alert, got %q", st.Error())
	}

	// Add second valid PDF and oversized PDF -> reaches CompactAt=2 (folds prompt) and marks oversized non-retryable failed.
	st.AddPaths([]string{secondPDF, hugePDF})
	tt.Frame()
	_ = tt.Announcements()
	if st.Len() != 3 {
		t.Fatalf("expected 3 items, got %d", st.Len())
	}
	if tt.HasText("Accepted: image/*,.pdf") {
		t.Fatal("folded prompt at CompactAt=2 should collapse the bottom note")
	}
	// Compact prompt: Description retains guidance without collapsed note.
	accCompact, ok := tt.AccessByRole(ui.RoleButton, "Add receipts")
	if !ok || !strings.Contains(accCompact.Description, "Drop, paste, or choose files") || strings.Contains(accCompact.Description, "Accepted:") {
		t.Fatalf("unexpected compact button Description: %q", accCompact.Description)
	}
	if !tt.HasText("File is larger than 4 KB") {
		t.Fatal("oversized file should display size failure reason")
	}
	if _, hasOversizedRetry := tt.Find("Retry oversized.pdf"); hasOversizedRetry {
		t.Fatal("oversized file must not show a Retry button")
	}

	// Fail secondPDF upload so it becomes retryable, verify polite failure announcement, then verify Retry -> moves focus to Remove.
	secondID := st.Items()[1].ID
	attempts[secondID].Fail("Connection lost", true)
	tt.Frame()
	if failAnns := tt.Announcements(); len(failAnns) != 1 || !strings.Contains(failAnns[0], "Connection lost") {
		t.Fatalf("expected failure announcement once, got %q", failAnns)
	}
	if !tt.HasText("Connection lost") {
		t.Fatal("expected concise visible Connection lost reason")
	}
	if _, hasFailedAcc := tt.AccessNamed("Failed: Connection lost"); !hasFailedAcc {
		t.Fatal("expected accessible Failed: Connection lost label")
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

	sizeCaption := dropzone.FormatFileSize(14_800_000)
	var ltrSizeBox, rtlSizeBox ui.Rect
	for _, dir := range []ui.Direction{ui.LeftToRight, ui.RightToLeft} {
		for _, width := range []int{640, 380, 280} {
			tt := testkit.New(t, func() {
				ui.Column().Style(s.Width(s.Fill), s.Padding(8)).Children(func() {
					dropzone.View(st, dropzone.Options{
						Label: prop.Str("Add launch assets"),
						OnUpload: func(item dropzone.Item, attempt dropzone.UploadAttempt) func() {
							return nil
						},
					})
				})
			}, testkit.WithSize(float32(width), 420))
			tt.SetLocale("en")
			tt.SetDirection(dir)
			tt.Frame()
			if tt.FrameRequested() {
				t.Fatalf("seeded dropzone must not request idle frames (width=%d dir=%v)", width, dir)
			}
			retryBox, ok := tt.Find("Retry launch-cut-4k-master.mov")
			if !ok {
				t.Fatalf("retry action missing at width=%d", width)
			}
			if width <= 440 && retryBox.W > 34 {
				t.Fatalf("expected compact icon-only retry button <= 34 DIP at width=%d, got %.1f", width, retryBox.W)
			}
			if width == 280 {
				sb, ok := tt.Find(sizeCaption)
				if !ok {
					t.Fatalf("row size caption %q not found at width=280", sizeCaption)
				}
				if dir == ui.LeftToRight {
					ltrSizeBox = sb
				} else {
					rtlSizeBox = sb
				}
			}
		}
	}

	// Verify logical PaddingStart(14) at width=280 (hideLeading=true):
	// Outer padding(8) + border(1) + PaddingStart(14) = 23 DIP inset on left in LTR, and 280 - 23 = 257 right edge in RTL.
	if ltrSizeBox.X < 21 || ltrSizeBox.X > 25 {
		t.Fatalf("expected LTR metadata start X near 23 DIPs (8+1+14), got %.1f", ltrSizeBox.X)
	}
	rtlRightEdge := rtlSizeBox.X + rtlSizeBox.W
	if rtlRightEdge < 255 || rtlRightEdge > 259 {
		t.Fatalf("expected RTL metadata end X+W near 257 DIPs (280 - 23), got %.1f (box=%+v)", rtlRightEdge, rtlSizeBox)
	}

	// Clicking prompt when OnPickFiles is nil surfaces platform boundary message and settles shake cleanly.
	stNoPicker := dropzone.NewState()
	defer stNoPicker.Close()
	tt := testkit.New(t, func() {
		dropzone.View(stNoPicker, dropzone.Options{Label: prop.Str("Choose files")})
	}, testkit.WithSize(480, 320), testkit.WithMode(theme.AppearanceDark))
	tt.SetLocale("en")
	tt.Frame()
	if err := tt.Click("Choose files"); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(stNoPicker.Error(), "Native file picker is unavailable") {
		t.Fatalf("expected honest picker boundary message, got %q", stNoPicker.Error())
	}
	// Advance clock past 420ms refusal shake and ensure zero permanent frame requests remain.
	tt.Advance(600 * time.Millisecond)
	if tt.FrameRequested() {
		t.Fatal("refusal shake animation must settle completely with zero lingering frame requests")
	}
}

func TestDropzoneKeepsFallbackStateAcrossFrames(t *testing.T) {
	path := writeTempFile(t, t.TempDir(), "notes.txt", []byte("notes"))
	mounted := ui.NewSignal(true)
	var changes [][]dropzone.ItemSummary
	tt := testkit.New(t, func() {
		ui.Show(mounted, func() {
			dropzone.View(nil, dropzone.Options{
				Label:    prop.Str("Attachments"),
				OnChange: func(items []dropzone.ItemSummary) { changes = append(changes, items) },
			})
		})
	}, testkit.WithSize(640, 480), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.Frame()
	prompt, ok := tt.AccessByRole(ui.RoleButton, "Attachments")
	if !ok || !tt.DropFiles(ui.Point{X: prompt.Bounds.X + prompt.Bounds.W/2, Y: prompt.Bounds.Y + prompt.Bounds.H/2}, path) {
		t.Fatal("fallback prompt did not accept the drop")
	}
	deadline := time.Now().Add(time.Second)
	for len(changes) == 0 && time.Now().Before(deadline) {
		tt.Frame()
		time.Sleep(time.Millisecond)
	}
	if len(changes) != 1 || len(changes[0]) != 1 || changes[0][0].Name != "notes.txt" || !tt.HasText("notes.txt") {
		t.Fatalf("next frame did not adopt the fallback selection: %v", changes)
	}
	mounted.Set(false)
	tt.Frame()
	mounted.Set(true)
	tt.Frame()
	if tt.HasText("notes.txt") {
		t.Fatal("remount retained the previous fallback selection")
	}
}

func TestClosedDropzoneCannotOpenPickerOrAcceptDrop(t *testing.T) {
	st := dropzone.NewState()
	picks := 0
	tt := testkit.New(t, func() {
		dropzone.View(st, dropzone.Options{
			Label:       prop.Str("Attachments"),
			OnPickFiles: func(dropzone.PickerRequest) { picks++ },
		})
	}, testkit.WithSize(640, 480), testkit.WithReduceMotion(true))
	st.Close()
	tt.Frame()
	prompt, ok := tt.AccessByRole(ui.RoleButton, "Attachments")
	if !ok {
		t.Fatal("closed dropzone prompt missing")
	}
	pt := ui.Point{X: prompt.Bounds.X + prompt.Bounds.W/2, Y: prompt.Bounds.Y + prompt.Bounds.H/2}
	tt.ClickAt(pt)
	if !prompt.Disabled || picks != 0 || tt.DropFiles(pt, "notes.txt") {
		t.Fatalf("closed dropzone remained interactive: disabled=%v picks=%d", prompt.Disabled, picks)
	}
}

func TestRemoveDeliversOriginalCallbackAfterReentrantClose(t *testing.T) {
	s := dropzone.NewState()
	defer s.Close()
	var removed []dropzone.Item
	s.Configure(dropzone.Rules{
		OnChange: func(items []dropzone.ItemSummary) {
			if len(items) == 0 {
				s.Close()
			}
		},
		OnRemove: func(item dropzone.Item) { removed = append(removed, item) },
	})
	id := s.AddCandidates([]dropzone.Candidate{{Name: "notes.txt", Data: []byte("notes")}})[0].ID
	if !s.Remove(id) || len(removed) != 1 || removed[0].ID != id || string(removed[0].Data) != "notes" {
		t.Fatalf("explicit removal lost its receipt after OnChange closed the state: %v", removed)
	}
}

func TestInMemoryCandidateSizeUsesPayloadBytes(t *testing.T) {
	s := dropzone.NewState()
	defer s.Close()
	s.Configure(dropzone.Rules{
		MaxSize: 3,
		OnUpload: func(dropzone.Item, dropzone.UploadAttempt) func() {
			t.Error("oversized in-memory attachment began uploading")
			return nil
		},
	})
	s.AddCandidates([]dropzone.Candidate{{Name: "notes.txt", Data: []byte("notes")}})
	items := s.Summaries()
	if len(items) != 1 || items[0].Size != 5 || items[0].Status != dropzone.StatusFailed || items[0].Retryable {
		t.Fatalf("in-memory size limit result = %+v", items)
	}
}

func TestPathPreparationKeepsSignificantWhitespace(t *testing.T) {
	dir := t.TempDir()
	t.Chdir(dir)
	padded := " notes.txt"
	writeTempFile(t, dir, "notes.txt", []byte("different file"))
	writeTempFile(t, dir, padded, []byte("notes"))
	candidates := dropzone.PreparePaths([]string{padded}, "en")
	if len(candidates) != 1 || candidates[0].Path != padded || candidates[0].Size != 5 || candidates[0].ReadError != "" {
		t.Fatalf("preparing %q selected a different file: %+v", padded, candidates)
	}
}

func TestDropzoneStateReplacementAnnouncesNewSelection(t *testing.T) {
	a, b := dropzone.NewState(), dropzone.NewState()
	defer a.Close()
	defer b.Close()
	useB := ui.NewSignal(false)
	tt := testkit.New(t, func() {
		ui.DynamicOn(useB.Get, func(swapped bool) {
			st := a
			if swapped {
				st = b
			}
			dropzone.View(st, dropzone.Options{})
		})
	}, testkit.WithSize(640, 480), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.Frame()
	a.AddCandidates([]dropzone.Candidate{{Name: "first.txt"}})
	tt.Frame()
	if len(tt.Announcements()) != 1 {
		t.Fatal("first State did not announce its selection")
	}
	b.AddCandidates([]dropzone.Candidate{{Name: "second.txt"}})
	useB.Set(true)
	tt.Frame()
	if got := tt.Announcements(); len(got) != 1 {
		t.Fatalf("new State's first announcement was suppressed: %v", got)
	}
}

func TestUploadRetryRestartsProgressAnimation(t *testing.T) {
	st := dropzone.NewState()
	defer st.Close()
	var attempt dropzone.UploadAttempt
	tt := testkit.New(t, func() {
		dropzone.View(st, dropzone.Options{OnUpload: func(_ dropzone.Item, a dropzone.UploadAttempt) func() {
			attempt = a
			return nil
		}})
	}, testkit.WithSize(640, 480))
	tt.SetLocale("en")
	tt.Frame()
	id := st.AddCandidates([]dropzone.Candidate{{Name: "notes.txt"}})[0].ID
	tt.Frame()
	attempt.SetProgress(80)
	tt.Frame()
	tt.Advance(time.Second)
	if bar, ok := tt.AccessByRole(ui.RoleProgress, "Uploading notes.txt"); !ok || bar.Now != 80 {
		t.Fatalf("first upload did not reach 80%%: %+v", bar)
	}
	// Host callbacks can fail and restart an attempt before a view frame runs.
	if !attempt.Fail("Try again", true) || !st.Retry(id) || !attempt.SetProgress(10) {
		t.Fatal("could not start the next upload attempt")
	}
	tt.Frame()
	if bar, ok := tt.AccessByRole(ui.RoleProgress, "Uploading notes.txt"); !ok || bar.Now > 10 {
		t.Fatalf("retry reused the prior attempt's progress: %+v", bar)
	}
	tt.Advance(time.Second)
	if bar, ok := tt.AccessByRole(ui.RoleProgress, "Uploading notes.txt"); !ok || bar.Now != 10 {
		t.Fatalf("retry did not settle at 10%%: %+v", bar)
	}
}

func TestPickerAcceptWildcardOverridesOtherRules(t *testing.T) {
	for _, accept := range []string{".pdf, */*, image/png", "*.ignored, *, .pdf"} {
		t.Run(accept, func(t *testing.T) {
			st := dropzone.NewState()
			defer st.Close()
			var request dropzone.PickerRequest
			tt := testkit.New(t, func() {
				dropzone.View(st, dropzone.Options{
					Label: prop.Str("Attachments"), Accept: prop.Str(accept),
					OnPickFiles: func(req dropzone.PickerRequest) { request = req },
				})
			}, testkit.WithSize(640, 480), testkit.WithReduceMotion(true))
			if err := tt.Click("Attachments"); err != nil {
				t.Fatal(err)
			}
			if request.Accept != accept || len(request.Filter.Extensions) != 0 || len(request.Filter.MIMETypes) != 0 {
				t.Fatalf("picker restricted a wildcard accept rule: %+v", request)
			}
			if added := st.AddCandidates([]dropzone.Candidate{{Name: "notes.txt"}}); len(added) != 1 {
				t.Fatal("validator did not accept a file permitted by the wildcard")
			}
		})
	}
}

func TestDropzoneStopsRefusalMotionWhenUnavailable(t *testing.T) {
	for _, cause := range []string{"disabled", "window", "route"} {
		t.Run(cause, func(t *testing.T) {
			state := dropzone.NewState()
			defer state.Close()
			unavailable := ui.NewSignal(false)
			tt := testkit.New(t, func() {
				ui.Column().Style(s.Size(s.Fill, s.Fill)).
					Disabled(func() bool { return unavailable.Get() && cause == "disabled" }).
					Hidden(func() bool { return unavailable.Get() && cause == "route" }).
					Children(func() {
						dropzone.View(state, dropzone.Options{Label: prop.Str("Choose files")})
					})
			}, testkit.WithSize(500, 400))
			if err := tt.Click("Choose files"); err != nil {
				t.Fatal(err)
			}
			tt.MoveTo(ui.Point{X: 499, Y: 399})
			tt.Advance(40 * time.Millisecond)
			if !tt.FrameRequested() {
				t.Fatal("refusal shake did not start")
			}
			unavailable.Set(true)
			if cause == "window" {
				tt.SetWindowHidden(true)
			}
			tt.Frame()
			if cause == "disabled" {
				// Ancestor Disabled is sampled passively in Measure/Draw and published
				// via c.Post so reactive subscribers never run inside layout or paint.
				tt.Frame()
			}
			if tt.FrameRequested() {
				t.Fatal("unavailable dropzone still requested motion frames")
			}
			unavailable.Set(false)
			if cause == "window" {
				tt.SetWindowHidden(false)
			}
			tt.Frame()
			if cause == "disabled" {
				// Ancestor Disabled is sampled passively in Measure/Draw and published
				// via c.Post so reactive subscribers never run inside layout or paint.
				tt.Frame()
			}
			if tt.FrameRequested() {
				t.Fatal("dropzone resumed obsolete motion")
			}
		})
	}
}
