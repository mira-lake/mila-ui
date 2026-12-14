package composer_test

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/composer"
	"github.com/mira-lake/mila-ui/ui/dropzone"
	"github.com/mira-lake/mila-ui/ui/imageviewer"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func makeTestPNG(t *testing.T, w, h int, fill color.RGBA) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.SetRGBA(x, y, fill)
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("encode test png: %v", err)
	}
	return buf.Bytes()
}

type attachmentFixture struct {
	update              func()
	state               *composer.State
	files               *dropzone.State
	viewer              *imageviewer.State
	status              composer.Status
	dzOpts              dropzone.Options
	dock                composer.DockOptions
	longChars           int
	longLines           int
	dark                bool
	zeroBoilerplate     bool
	attachmentsDisabled bool
	submits             []composer.SubmitEvent
	onSubmit            func(composer.SubmitEvent)
	stops               int
	attachmentEvents    int
	svc                 *ui.Context
}

func setupAttachments(t *testing.T, width, height int, configure func(*attachmentFixture)) (*attachmentFixture, *testkit.Harness) {
	t.Helper()
	f := &attachmentFixture{
		state:  composer.NewState(),
		files:  dropzone.NewState(),
		viewer: &imageviewer.State{},
	}
	if configure != nil {
		configure(f)
	}
	tt := newTester(t, func() {
		c := ui.Current()
		f.svc = c
		rev := ui.NewSignal(0)
		f.update = func() { rev.Set(rev.Peek() + 1) }
		ui.Watch(rev.Get, func(_, _ int) { c.SetTheme(theme.Theme(f.dark)) })
		structKey := func() struct {
			st  *composer.State
			dis bool
		} {
			rev.Get()
			return struct {
				st  *composer.State
				dis bool
			}{f.state, f.attachmentsDisabled}
		}
		ui.DynamicOn(structKey, func(_ struct {
			st  *composer.State
			dis bool
		}) {
			attOpts := composer.AttachmentOptions{
				Enabled:                prop.Flag(!f.attachmentsDisabled),
				Dropzone:               f.dzOpts,
				LongPasteThreshold:     f.longChars,
				LongPasteLineThreshold: f.longLines,
				OnAttachmentsChange: func() {
					f.attachmentEvents++
				},
			}
			if !f.zeroBoilerplate {
				attOpts.Files = f.files
				attOpts.ImageViewer = f.viewer
			}

			composer.Composer(f.state, composer.Options{
				Status:      func() composer.Status { rev.Get(); return f.status },
				Attachments: attOpts,
				Dock:        f.dock,
				OnSubmit: func(ev composer.SubmitEvent) {
					f.submits = append(f.submits, ev)
					if f.onSubmit != nil {
						f.onSubmit(ev)
					}
				},
				OnStop: func() {
					f.stops++
				},
			})
		})
	}, float32(width), float32(height))
	tt.SetLocale("en")
	tt.Frame()
	t.Cleanup(func() {
		f.state.Close()
		if f.files != nil {
			f.files.Close()
		}
		if f.viewer != nil {
			f.viewer.Close()
		}
	})
	return f, tt
}

func TestAttachmentChipsNonEmptySubmitAndRemove(t *testing.T) {
	f, tt := setupAttachments(t, 760, 480, func(f *attachmentFixture) {
		f.status = composer.StatusStreaming
	})

	// Empty draft during Streaming shows Stop.
	if _, ok := tt.Find("Stop"); !ok {
		t.Fatal("expected Stop button when draft and attachments are empty during streaming")
	}

	// Enqueue PNG bytes + add code file candidate.
	pngBytes := makeTestPNG(t, 64, 48, color.RGBA{R: 56, G: 132, B: 228, A: 255})
	if !f.files.EnqueuePNGBytes(f.svc, "diagram.png", pngBytes) {
		t.Fatal("EnqueuePNGBytes returned false")
	}
	f.files.FlushAsync()
	f.files.AddCandidates([]dropzone.Candidate{{
		Name: "router_retry.go",
		Size: 4096,
		Data: []byte("package router\n"),
	}})
	tt.Frame()

	// Attachments make the draft non-empty: Streaming Stop switches to Send ("Queue message").
	if _, ok := tt.Find("Queue message"); !ok {
		t.Fatal("expected Queue message send action while streaming with attachments")
	}
	if _, ok := tt.Find("Inspect image diagram.png"); !ok {
		t.Fatal("image thumbnail chip not rendered")
	}
	if _, ok := tt.Find("router_retry.go"); !ok {
		t.Fatal("code file chip not rendered")
	}

	// Submit via send button and verify zero-copy summaries + readable raw data.
	if err := tt.Click("Queue message"); err != nil {
		t.Fatalf("click send with attachments: %v", err)
	}
	if len(f.submits) != 1 {
		t.Fatalf("submit count = %d, want 1", len(f.submits))
	}
	ev := f.submits[0]
	if len(ev.Attachments) != 2 {
		t.Fatalf("SubmitEvent.Attachments len = %d, want 2", len(ev.Attachments))
	}
	if ev.Attachments[0].Name != "diagram.png" || ev.Attachments[1].Name != "router_retry.go" {
		t.Fatalf("unexpected attachment names: %+v", ev.Attachments)
	}
	if raw, ok := f.files.ItemData(ev.Attachments[0].ID); !ok || len(raw) != len(pngBytes) {
		t.Fatalf("ItemData for diagram.png failed: ok=%v len=%d", ok, len(raw))
	}

	// Remove both chips via their remove buttons; Stop should return.
	prevEvents := f.attachmentEvents
	if err := tt.Click("Remove diagram.png"); err != nil {
		t.Fatalf("remove image chip: %v", err)
	}
	if err := tt.Click("Remove router_retry.go"); err != nil {
		t.Fatalf("remove code chip: %v", err)
	}
	tt.Frame()
	if f.files.Len() != 0 {
		t.Fatalf("files.Len() = %d, want 0 after removal", f.files.Len())
	}
	if f.attachmentEvents <= prevEvents {
		t.Fatal("OnAttachmentsChange did not fire on chip removal")
	}
	if _, ok := tt.Find("Stop"); !ok {
		t.Fatal("expected Stop button to return once all attachments are removed")
	}
}

func TestImageAttachmentOpensAndInvalidatesImageViewer(t *testing.T) {
	f, tt := setupAttachments(t, 800, 560, nil)
	pngBytes := makeTestPNG(t, 120, 80, color.RGBA{R: 28, G: 168, B: 120, A: 255})
	f.files.AddPNGBytes("chart.png", pngBytes)
	tt.Frame()

	if f.viewer.IsOpen() {
		t.Fatal("image viewer should start closed")
	}
	if err := tt.Click("Inspect image chart.png"); err != nil {
		t.Fatalf("click image chip: %v", err)
	}
	tt.Frame()

	if !f.viewer.IsOpen() {
		t.Fatal("clicking image attachment chip did not open ImageViewer")
	}
	cur := f.viewer.Current()
	if cur.Title != "chart.png" || cur.Image == nil {
		t.Fatalf("unexpected ImageViewer item: %+v", cur)
	}

	// Escape closes the lightbox cleanly.
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if f.viewer.IsOpen() {
		t.Fatal("Escape did not close ImageViewer")
	}

	// Re-open, then remove the item externally: next frame must invalidate stale lightbox.
	if err := tt.Click("Inspect image chart.png"); err != nil {
		t.Fatalf("re-open image chip: %v", err)
	}
	tt.Frame()
	if !f.viewer.IsOpen() {
		t.Fatal("ImageViewer failed to reopen")
	}
	f.files.Clear()
	tt.Frame()
	if f.viewer.IsOpen() {
		t.Fatal("removing attached image did not close stale ImageViewer")
	}
}

func TestWholeCardFileDropAndValidationFeedback(t *testing.T) {
	f, tt := setupAttachments(t, 760, 480, func(f *attachmentFixture) {
		f.dzOpts = dropzone.Options{
			Accept: prop.Str("image/*,.go"),
		}
	})

	dir := t.TempDir()
	goPath := filepath.Join(dir, "worker.go")
	if err := os.WriteFile(goPath, []byte("package worker\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	pngPath := filepath.Join(dir, "capture.png")
	if err := os.WriteFile(pngPath, makeTestPNG(t, 32, 32, color.RGBA{R: 220, G: 90, B: 60, A: 255}), 0o600); err != nil {
		t.Fatal(err)
	}
	badPath := filepath.Join(dir, "archive.zip")
	if err := os.WriteFile(badPath, []byte("PK"), 0o600); err != nil {
		t.Fatal(err)
	}
	subDir := filepath.Join(dir, "folder")
	if err := os.Mkdir(subDir, 0o700); err != nil {
		t.Fatal(err)
	}

	editorRect, ok := tt.Find("Message composer")
	if !ok {
		t.Fatal("composer editor not found")
	}
	dropX := editorRect.X + editorRect.W/2
	dropY := editorRect.Y + editorRect.H/2

	// Drop valid files onto the composer card.
	if !tt.DropFiles(ui.Point{X: dropX, Y: dropY}, goPath, pngPath) {
		t.Fatal("composer card did not accept DropFiles")
	}
	f.files.FlushAsync()
	tt.Frame()
	if f.files.Len() != 2 {
		t.Fatalf("files.Len() = %d, want 2", f.files.Len())
	}

	// Drop a directory -> surfaces quiet dismissible inline refusal.
	if !tt.DropFiles(ui.Point{X: dropX, Y: dropY}, subDir) {
		t.Fatal("DropFiles for folder not delivered")
	}
	f.files.FlushAsync()
	tt.Frame()
	if f.files.Error() == "" {
		t.Fatal("expected folder refusal error on dropzone.State")
	}
	if _, ok := tt.Find("Dismiss attachment notice"); !ok {
		t.Fatal("dismiss button for validation notice not rendered")
	}
	if err := tt.Click("Dismiss attachment notice"); err != nil {
		t.Fatalf("dismiss error notice: %v", err)
	}
	tt.Frame()
	if f.files.Error() != "" {
		t.Fatalf("error not cleared after dismiss: %q", f.files.Error())
	}

	// Drop unsupported file type -> surfaces refusal notice.
	tt.DropFiles(ui.Point{X: dropX, Y: dropY}, badPath)
	f.files.FlushAsync()
	tt.Frame()
	if f.files.Error() == "" {
		t.Fatal("expected unsupported file type refusal error")
	}
}

func TestLongPasteAutoCollapsePopoverRestoreAndShortPasteNative(t *testing.T) {
	f, tt := setupAttachments(t, 760, 520, nil)

	if err := tt.Click("Message composer"); err != nil {
		t.Fatalf("focus editor: %v", err)
	}

	// 1. Short plain text pastes natively into State.Text without collapsing.
	tt.SetClipboard("short inline paste")
	tt.Key(ui.Ctrl, ui.KeyV)
	tt.Frame()
	if f.state.Text != "short inline paste" {
		t.Fatalf("short paste text = %q, want %q", f.state.Text, "short inline paste")
	}
	if len(f.state.PastedSnippets()) != 0 {
		t.Fatalf("short paste should not collapse, got %d snippets", len(f.state.PastedSnippets()))
	}

	// 2. Long multi-line text (>= 10 lines) collapses into a PastedSnippet card.
	var lines []string
	for i := 1; i <= 14; i++ {
		lines = append(lines, "goroutine 1 [running]: github.com/example/service/handler.go")
	}
	longTrace := strings.Join(lines, "\n")
	prevEvents := f.attachmentEvents
	tt.SetClipboard(longTrace)
	tt.Key(ui.Ctrl, ui.KeyV)
	tt.Frame()

	if f.state.Text != "short inline paste" {
		t.Fatalf("long paste leaked into editor text: %q", f.state.Text)
	}
	snips := f.state.PastedSnippets()
	if len(snips) != 1 {
		t.Fatalf("pasted snippets len = %d, want 1", len(snips))
	}
	if snips[0].LineCount != 14 || snips[0].Text != longTrace {
		t.Fatalf("unexpected pasted snippet: lines=%d len=%d", snips[0].LineCount, len(snips[0].Text))
	}
	if f.attachmentEvents <= prevEvents {
		t.Fatal("OnAttachmentsChange did not fire on long-paste collapse")
	}

	// 3. Submit includes PastedSnippets cleanly.
	tt.Key(ui.Ctrl, ui.KeyEnter)
	tt.Frame()
	if len(f.submits) != 1 || len(f.submits[0].PastedSnippets) != 1 {
		t.Fatalf("SubmitEvent.PastedSnippets missing: %+v", f.submits)
	}

	// 4. Click collapsed card -> upward popover opens -> Restore to editor moves full text into draft.
	if err := tt.Click("Preview pasted text (14 lines)"); err != nil {
		t.Fatalf("open pasted snippet popover: %v", err)
	}
	tt.Frame()
	if _, ok := tt.Find("Pasted text preview"); !ok {
		t.Fatal("pasted text preview popover did not open")
	}
	if err := tt.Click("Restore to editor"); err != nil {
		t.Fatalf("click Restore to editor: %v", err)
	}
	tt.Frame()
	if len(f.state.PastedSnippets()) != 0 {
		t.Fatalf("pasted snippet not removed after restore: %d", len(f.state.PastedSnippets()))
	}
	if !strings.Contains(f.state.Text, longTrace) {
		t.Fatalf("restored text missing from editor draft: %q", f.state.Text)
	}

	// 5. Add a card programmatically and remove it from chip X button.
	f.state.AddPastedSnippet(strings.Repeat("a", 650))
	tt.Frame()
	if len(f.state.PastedSnippets()) != 1 {
		t.Fatal("AddPastedSnippet failed")
	}
	if err := tt.Click("Remove pasted text (1 lines)"); err != nil {
		t.Fatalf("remove pasted chip: %v", err)
	}
	tt.Frame()
	if len(f.state.PastedSnippets()) != 0 {
		t.Fatal("pasted chip remove button did not remove snippet")
	}

	// 6. Add another card, open its popover, and remove it from the popover footer button.
	f.state.AddPastedSnippet(strings.Repeat("b", 650))
	tt.Frame()
	if err := tt.Click("Preview pasted text (1 lines)"); err != nil {
		t.Fatalf("open pasted card popover for remove: %v", err)
	}
	tt.Frame()
	if err := tt.Click("Remove"); err != nil {
		t.Fatalf("click Remove inside pasted popover footer: %v", err)
	}
	tt.Frame()
	if len(f.state.PastedSnippets()) != 0 {
		t.Fatal("popover footer Remove button did not remove snippet")
	}
	if _, ok := tt.Find("Pasted text preview"); ok {
		t.Fatal("pasted text preview popover remained open after footer Remove")
	}
}

func TestLongPasteDisabledThresholdPastesNatively(t *testing.T) {
	f, tt := setupAttachments(t, 760, 460, func(f *attachmentFixture) {
		f.longChars = -1
	})
	if err := tt.Click("Message composer"); err != nil {
		t.Fatalf("focus editor: %v", err)
	}
	big := strings.Repeat("line of text\n", 15)
	tt.SetClipboard(big)
	tt.Key(ui.Ctrl, ui.KeyV)
	tt.Frame()
	if len(f.state.PastedSnippets()) != 0 {
		t.Fatalf("expected long-paste collapse disabled when LongPasteThreshold < 0, got %d snippets", len(f.state.PastedSnippets()))
	}
	if f.state.Text != big {
		t.Fatalf("expected full text pasted natively when disabled; got len=%d want=%d", len(f.state.Text), len(big))
	}
}

func TestTextSafeClipboardAttachmentPaste(t *testing.T) {
	f, tt := setupAttachments(t, 760, 480, nil)
	if err := tt.Click("Message composer"); err != nil {
		t.Fatalf("focus editor: %v", err)
	}

	// 1. PNG-only clipboard attaches image on Ctrl+V without polluting editor text.
	pngBytes := makeTestPNG(t, 48, 48, color.RGBA{R: 120, G: 80, B: 220, A: 255})
	tt.SetClipboardData(transfer.New(transfer.NewItem(transfer.Bytes(transfer.PNG, pngBytes))))
	tt.Key(ui.Ctrl, ui.KeyV)
	f.files.FlushAsync()
	tt.Frame()
	if f.files.Len() != 1 || f.state.Text != "" {
		t.Fatalf("PNG-only paste failed: files=%d text=%q", f.files.Len(), f.state.Text)
	}

	// 2. Mixed PNG + Text clipboard yields to text paste inside focused editor (text-safe).
	tt.SetClipboardData(transfer.New(transfer.NewItem(
		transfer.Bytes(transfer.PNG, pngBytes),
		transfer.Bytes(transfer.Text, []byte("copied spreadsheet cell")),
	)))
	tt.Key(ui.Ctrl, ui.KeyV)
	f.files.FlushAsync()
	tt.Frame()
	if f.files.Len() != 1 {
		t.Fatalf("mixed PNG+Text clipboard must not hijack text paste: files=%d", f.files.Len())
	}
	if f.state.Text != "copied spreadsheet cell" {
		t.Fatalf("mixed clipboard text = %q, want %q", f.state.Text, "copied spreadsheet cell")
	}

	// 3. FileList clipboard (even alongside text) attaches the file.
	tmpFile := filepath.Join(t.TempDir(), "notes.md")
	if err := os.WriteFile(tmpFile, []byte("# notes\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	fileClip, err := transfer.FileData(tmpFile)
	if err != nil {
		t.Fatal(err)
	}
	uriBytes, err := fileClip.Read(transfer.URIList)
	if err != nil {
		t.Fatal(err)
	}
	tt.SetClipboardData(transfer.New(
		transfer.NewItem(transfer.Bytes(transfer.Text, []byte(tmpFile))),
		transfer.NewItem(transfer.Bytes(transfer.URIList, uriBytes)),
	))
	tt.Key(ui.Ctrl, ui.KeyV)
	f.files.FlushAsync()
	tt.Frame()
	if f.files.Len() != 2 {
		t.Fatalf("FileList clipboard did not attach file: files=%d", f.files.Len())
	}
	if f.state.Text != "copied spreadsheet cell" {
		t.Fatalf("FileList paste leaked path into editor text: %q", f.state.Text)
	}

	// 4. ClearAttachments clears both external dropzone files and pasted snippets while preserving draft text.
	f.state.AddPastedSnippet(strings.Repeat("z", 700))
	f.state.ClearAttachments(f.files)
	tt.Frame()
	if f.files.Len() != 0 || len(f.state.PastedSnippets()) != 0 {
		t.Fatalf("ClearAttachments left items behind: files=%d snippets=%d", f.files.Len(), len(f.state.PastedSnippets()))
	}
	if f.state.Text != "copied spreadsheet cell" {
		t.Fatalf("ClearAttachments unexpectedly modified draft text: %q", f.state.Text)
	}
}

func TestZeroBoilerplateModeAndClearHelpers(t *testing.T) {
	f, tt := setupAttachments(t, 760, 480, func(f *attachmentFixture) {
		f.zeroBoilerplate = true
		f.dark = true
	})

	if err := tt.Click("Message composer"); err != nil {
		t.Fatalf("focus editor: %v", err)
	}

	// Paste a PNG screenshot with nil Files and nil ImageViewer (zero-boilerplate mode).
	pngBytes := makeTestPNG(t, 40, 40, color.RGBA{R: 70, G: 180, B: 210, A: 255})
	tt.SetClipboardData(transfer.New(transfer.NewItem(transfer.Bytes(transfer.PNG, pngBytes))))
	tt.Key(ui.Ctrl, ui.KeyV)
	f.state.AddPastedSnippet(strings.Repeat("x", 700))
	tt.Frame()

	if f.state.DraftEmpty(false) {
		t.Fatal("DraftEmpty(false) should be false when pasted snippets exist")
	}

	f.state.ClearDraft()
	tt.Frame()
	if len(f.state.PastedSnippets()) != 0 || !f.state.DraftEmpty(false) {
		t.Fatal("ClearDraft did not clear pasted snippets and internal files")
	}
}

func TestUploadFailureRetryChip(t *testing.T) {
	attempts := 0
	var lastAttempt dropzone.UploadAttempt
	f, tt := setupAttachments(t, 760, 480, func(f *attachmentFixture) {
		f.dzOpts = dropzone.Options{
			OnUpload: func(_ dropzone.Item, attempt dropzone.UploadAttempt) func() {
				attempts++
				lastAttempt = attempt
				return nil
			},
		}
	})

	f.files.AddCandidates([]dropzone.Candidate{{
		Name: "trace.log",
		Size: 1024,
	}})
	tt.Frame()
	if attempts != 1 {
		t.Fatalf("upload attempts = %d, want 1", attempts)
	}

	lastAttempt.SetProgress(55)
	tt.Frame()
	if !tt.HasText("55%") {
		t.Fatal("upload progress is missing from the file chip")
	}

	lastAttempt.Fail("network timeout", true)
	tt.Frame()

	if err := tt.Click("Retry trace.log"); err != nil {
		t.Fatalf("click retry on failed attachment chip: %v", err)
	}
	tt.Frame()
	if attempts != 2 {
		t.Fatalf("retry upload attempts = %d, want 2", attempts)
	}
}

func TestZeroBoilerplateScreenshotOnlyDeliversOriginalBytes(t *testing.T) {
	var submittedBytes []byte
	var submittedBytesOK bool
	var queued composer.TurnBlock
	f, tt := setupAttachments(t, 760, 480, func(f *attachmentFixture) {
		f.zeroBoilerplate = true
		f.onSubmit = func(ev composer.SubmitEvent) {
			if len(ev.Attachments) == 1 {
				submittedBytes, submittedBytesOK = ev.AttachmentData(ev.Attachments[0].ID)
				queued = f.state.EnqueueSubmissionWithPolicy(ev, composer.TurnSourceUser, composer.QueuePriorityFIFO, false)
			}
		}
	})

	if err := tt.Click("Message composer"); err != nil {
		t.Fatalf("focus editor: %v", err)
	}

	pngBytes := makeTestPNG(t, 48, 36, color.RGBA{R: 70, G: 180, B: 210, A: 255})
	tt.SetClipboardData(transfer.New(transfer.NewItem(transfer.Bytes(transfer.PNG, pngBytes))))
	tt.Key(ui.Ctrl, ui.KeyV)
	f.state.FlushAttachments()
	tt.Frame()

	if f.state.Text != "" || len(f.state.PastedSnippets()) != 0 {
		t.Fatalf("expected screenshot-only draft, got text=%q snippets=%d", f.state.Text, len(f.state.PastedSnippets()))
	}
	if f.state.DraftEmpty(false) {
		t.Fatal("DraftEmpty(false) should be false with a pasted screenshot in zero-boilerplate mode")
	}

	if err := tt.Click("Send"); err != nil {
		t.Fatalf("click Send for screenshot-only draft: %v", err)
	}
	tt.Frame()

	if len(f.submits) != 1 {
		t.Fatalf("submits = %d, want 1", len(f.submits))
	}
	if len(f.submits[0].Attachments) != 1 {
		t.Fatalf("submitted attachments = %d, want 1", len(f.submits[0].Attachments))
	}
	if len(queued.Messages) != 1 || len(queued.Messages[0].Attachments) != 1 {
		t.Fatalf("queued screenshot = %+v", queued)
	}
	if file, ok := queued.Messages[0].Attachments[0].File(); !ok || !bytes.Equal(file.Data, pngBytes) {
		t.Fatal("queued screenshot lost its original bytes")
	}
	if !submittedBytesOK || !bytes.Equal(submittedBytes, pngBytes) {
		t.Fatalf("AttachmentData ok=%v len=%d, want exact %d-byte PNG", submittedBytesOK, len(submittedBytes), len(pngBytes))
	}
	directBytes, ok := f.state.AttachmentData(f.submits[0].Attachments[0].ID)
	if !ok || !bytes.Equal(directBytes, pngBytes) {
		t.Fatalf("State.AttachmentData ok=%v len=%d, want exact %d-byte PNG", ok, len(directBytes), len(pngBytes))
	}

	f.state.Close()
	tt.Frame()
	if _, ok := f.state.AttachmentData(f.submits[0].Attachments[0].ID); ok {
		t.Fatal("State.Close must release internally owned attachment data")
	}
}

func TestPendingPreparationGatesSubmitUntilReady(t *testing.T) {
	f, tt := setupAttachments(t, 760, 480, nil)
	if err := tt.Click("Message composer"); err != nil {
		t.Fatalf("focus editor: %v", err)
	}
	tt.Type("inspect chart")
	tt.Frame()

	pngBytes := makeTestPNG(t, 64, 64, color.RGBA{R: 120, G: 180, B: 90, A: 255})
	if !f.files.EnqueuePNGBytes(f.svc, "chart.png", pngBytes) {
		t.Fatal("EnqueuePNGBytes returned false")
	}
	if !f.files.PendingAsync() {
		t.Fatal("expected PendingAsync to be true immediately after EnqueuePNGBytes")
	}

	// Keyboard submit while preparation batch is still pending must not omit the attachment.
	tt.Key(ui.Ctrl, ui.KeyEnter)
	if len(f.submits) != 0 {
		t.Fatalf("submits while preparing = %d, want 0", len(f.submits))
	}

	f.files.FlushAsync()
	tt.Frame()

	tt.Key(ui.Ctrl, ui.KeyEnter)
	tt.Frame()
	if len(f.submits) != 1 {
		t.Fatalf("submits after preparation = %d, want 1", len(f.submits))
	}
	if len(f.submits[0].Attachments) != 1 || f.submits[0].Attachments[0].Name != "chart.png" {
		t.Fatalf("submitted attachments = %+v, want chart.png", f.submits[0].Attachments)
	}
}

func TestImageViewerInvalidatesOnSameIDReplacementAndDisable(t *testing.T) {
	f, tt := setupAttachments(t, 760, 480, nil)
	pngA := makeTestPNG(t, 32, 32, color.RGBA{R: 200, G: 60, B: 60, A: 255})
	pngB := makeTestPNG(t, 32, 32, color.RGBA{R: 60, G: 60, B: 200, A: 255})

	added := f.files.AddCandidates([]dropzone.Candidate{{
		Name:     "old.png",
		MIMEType: "image/png",
		Data:     pngA,
	}})
	if len(added) != 1 {
		t.Fatalf("added = %d, want 1", len(added))
	}
	sameID := added[0].ID
	tt.Frame()

	if err := tt.Click("Inspect image old.png"); err != nil {
		t.Fatalf("open image viewer: %v", err)
	}
	tt.Frame()
	if !f.viewer.IsOpen() {
		t.Fatal("expected image viewer to open")
	}

	// 1. Replace image with a text file under the exact same ID -> viewer must close.
	f.files.Replace([]dropzone.Item{{
		ID:       sameID,
		Name:     "notes.txt",
		MIMEType: "text/plain",
		Size:     128,
	}})
	tt.Frame()
	if f.viewer.IsOpen() {
		t.Fatal("viewer remained open after replacing image with text file under same ID")
	}

	// 2. Replace image with a different bitmap under the exact same ID -> viewer must close.
	addedA := f.files.AddCandidates([]dropzone.Candidate{{Name: "a.png", MIMEType: "image/png", Data: pngA}})
	addedB := f.files.AddCandidates([]dropzone.Candidate{{Name: "b.png", MIMEType: "image/png", Data: pngB}})
	if len(addedA) != 1 || len(addedB) != 1 {
		t.Fatalf("failed to seed images: %d %d", len(addedA), len(addedB))
	}
	itemA, itemB := addedA[0], addedB[0]
	f.files.Replace([]dropzone.Item{itemA})
	tt.Frame()
	if err := tt.Click("Inspect image a.png"); err != nil {
		t.Fatalf("open image viewer on a.png: %v", err)
	}
	tt.Frame()
	if !f.viewer.IsOpen() {
		t.Fatal("expected image viewer to open on a.png")
	}
	itemB.ID = itemA.ID
	f.files.Replace([]dropzone.Item{itemB})
	tt.Frame()
	if f.viewer.IsOpen() {
		t.Fatal("viewer remained open after replacing bitmap under same ID")
	}

	// 3. Disabling attachments while open -> viewer must close.
	if err := tt.Click("Inspect image b.png"); err != nil {
		t.Fatalf("open image viewer on b.png: %v", err)
	}
	tt.Frame()
	if !f.viewer.IsOpen() {
		t.Fatal("expected image viewer to open on b.png")
	}
	f.attachmentsDisabled = true
	f.update()
	tt.Frame()
	if f.viewer.IsOpen() {
		t.Fatal("viewer remained open after disabling Attachments.Enabled")
	}
}

func TestDisablingAttachmentsRestoresStreamingStopAction(t *testing.T) {
	f, tt := setupAttachments(t, 760, 480, func(f *attachmentFixture) {
		f.zeroBoilerplate = true
		f.status = composer.StatusStreaming
	})

	if err := tt.Click("Message composer"); err != nil {
		t.Fatalf("focus editor: %v", err)
	}
	pngBytes := makeTestPNG(t, 32, 32, color.RGBA{R: 40, G: 160, B: 220, A: 255})
	tt.SetClipboardData(transfer.New(transfer.NewItem(transfer.Bytes(transfer.PNG, pngBytes))))
	tt.Key(ui.Ctrl, ui.KeyV)
	f.state.FlushAttachments()
	tt.Frame()

	if _, ok := tt.Find("Queue message"); !ok {
		t.Fatal("expected Queue message button while screenshot is attached during streaming")
	}

	f.attachmentsDisabled = true
	f.update()
	tt.Frame()

	if _, ok := tt.Find("Stop"); !ok {
		t.Fatal("expected Stop button after disabling Attachments.Enabled with empty text")
	}
	if err := tt.Click("Stop"); err != nil {
		t.Fatalf("click Stop after disabling attachments: %v", err)
	}
	tt.Frame()
	if f.stops != 1 || len(f.submits) != 0 {
		t.Fatalf("stops=%d submits=%d, want stops=1 submits=0", f.stops, len(f.submits))
	}
}

func TestKeyboardTabReachesAttachmentRemoveAndRestoresFocus(t *testing.T) {
	f, tt := setupAttachments(t, 760, 480, nil)
	f.files.AddCandidates([]dropzone.Candidate{
		{Name: "notes.txt", Size: 64, MIMEType: "text/plain"},
		{Name: "plan.md", Size: 128, MIMEType: "text/markdown"},
	})
	tt.Frame()

	reached := false
	for i := 0; i < 16; i++ {
		tt.Key(0, ui.KeyTab)
		tt.Frame()
		if tt.Focused("Remove notes.txt") {
			reached = true
			break
		}
	}
	if !reached {
		t.Fatal("Tab traversal never reached Remove notes.txt")
	}

	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if f.files.Len() != 1 {
		t.Fatalf("files after keyboard remove = %d, want 1", f.files.Len())
	}
	if !tt.Focused("Remove plan.md") {
		t.Fatal("expected focus to move to next chip's Remove plan.md after removing notes.txt")
	}

	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if f.files.Len() != 0 {
		t.Fatalf("files after removing last chip = %d, want 0", f.files.Len())
	}
	if !tt.Focused("Message composer") {
		t.Fatal("expected focus to return to editor after removing the last attachment chip")
	}
}

func TestLongPasteThresholdBoundariesAndDisableRule(t *testing.T) {
	// Inclusive rune boundary: 599 stays inline, 600 collapses when line threshold is disabled (-1).
	f, tt := setupAttachments(t, 760, 480, func(f *attachmentFixture) {
		f.longChars = 600
		f.longLines = -1
	})
	if err := tt.Click("Message composer"); err != nil {
		t.Fatalf("focus editor: %v", err)
	}
	underChars := strings.Repeat("a", 599)
	tt.SetClipboard(underChars)
	tt.Key(ui.Ctrl, ui.KeyV)
	tt.Frame()
	if len(f.state.PastedSnippets()) != 0 || f.state.Text != underChars {
		t.Fatalf("599-rune paste should stay inline: snippets=%d len=%d", len(f.state.PastedSnippets()), len(f.state.Text))
	}

	f.state.ClearDraft()
	tt.Frame()
	exactChars := strings.Repeat("b", 600)
	tt.SetClipboard(exactChars)
	tt.Key(ui.Ctrl, ui.KeyV)
	tt.Frame()
	if len(f.state.PastedSnippets()) != 1 {
		t.Fatalf("exact 600-rune paste with LongPasteLineThreshold=-1 should collapse: snippets=%d", len(f.state.PastedSnippets()))
	}

	// Inclusive line boundary: 9 lines stays inline, 10 lines collapses when char threshold is disabled.
	f2, tt2 := setupAttachments(t, 760, 480, func(f *attachmentFixture) {
		f.longChars = -1
		f.longLines = 10
	})
	if err := tt2.Click("Message composer"); err != nil {
		t.Fatalf("focus editor 2: %v", err)
	}
	nineLines := strings.TrimSuffix(strings.Repeat("x\n", 9), "\n")
	tt2.SetClipboard(nineLines)
	tt2.Key(ui.Ctrl, ui.KeyV)
	tt2.Frame()
	if len(f2.state.PastedSnippets()) != 0 {
		t.Fatalf("9-line paste should stay inline: snippets=%d", len(f2.state.PastedSnippets()))
	}
	f2.state.ClearDraft()
	tt2.Frame()
	tenLines := strings.TrimSuffix(strings.Repeat("y\n", 10), "\n")
	tt2.SetClipboard(tenLines)
	tt2.Key(ui.Ctrl, ui.KeyV)
	tt2.Frame()
	if len(f2.state.PastedSnippets()) != 1 {
		t.Fatalf("exact 10-line paste should collapse: snippets=%d", len(f2.state.PastedSnippets()))
	}

	// Both -1 disables auto-collapse completely.
	f3, tt3 := setupAttachments(t, 760, 480, func(f *attachmentFixture) {
		f.longChars = -1
		f.longLines = -1
	})
	if err := tt3.Click("Message composer"); err != nil {
		t.Fatalf("focus editor 3: %v", err)
	}
	tt3.SetClipboard(exactChars)
	tt3.Key(ui.Ctrl, ui.KeyV)
	tt3.Frame()
	if len(f3.state.PastedSnippets()) != 0 || f3.state.Text != exactChars {
		t.Fatalf("both -1 should disable auto-collapse: snippets=%d len=%d", len(f3.state.PastedSnippets()), len(f3.state.Text))
	}
}

func TestHiddenQueueCheckoutWaitsForFilePreparation(t *testing.T) {
	state := composer.NewState()
	files := dropzone.NewState()
	defer files.Close()
	enabled := true
	var svc *ui.Context
	var submits int
	tt := newTester(t, func() {
		c := ui.Current()
		svc = c
		composer.Composer(state, composer.Options{
			SubmitShortcut: composer.SubmitEnter,
			Orchestration:  composer.OrchestrationOptions{Enabled: enabled},
			Attachments:    composer.AttachmentOptions{Enabled: prop.True, Files: files},
			OnSubmit:       func(composer.SubmitEvent) { submits++ },
		})
	}, 720, 480)
	tt.SetLocale("en")
	tt.Frame()
	block := state.EnqueueBlock("queued", nil, nil)
	if !state.CheckoutBlock(block.ID) {
		t.Fatal("checkout failed")
	}
	enabled = false
	tt.Frame()
	click(t, tt, "Message composer")
	if !files.EnqueuePNGBytes(svc, "plot.png", makeTestPNG(t, 64, 64, color.RGBA{A: 255})) || !files.PendingAsync() {
		t.Fatal("expected pending file")
	}
	if state.CommitCheckout() {
		t.Fatal("checkout committed while file preparation was pending")
	}
	tt.Key(0, ui.KeyEnter)
	files.FlushAsync()
	tt.Frame()
	if state.HasActiveCheckout() {
		tt.Key(0, ui.KeyEnter)
	}
	atts := state.OrchestrationBlocks()[0].Messages[0].Attachments
	if submits != 0 || state.HasActiveCheckout() || len(atts) != 1 || atts[0].Name != "plot.png" {
		t.Fatalf("submits %d checkout %v attachments %+v", submits, state.HasActiveCheckout(), atts)
	}
}

func TestCheckoutRestoresFileOnlyDraft(t *testing.T) {
	for _, tc := range []struct {
		name        string
		switchBlock bool
		finish      func(*composer.State) bool
	}{
		{name: "cancel", finish: (*composer.State).CancelCheckout},
		{name: "commit", finish: (*composer.State).CommitCheckout},
		{name: "switch and cancel", switchBlock: true, finish: (*composer.State).CancelCheckout},
		{name: "remove", finish: func(s *composer.State) bool {
			_, ok := s.RemoveBlock(s.CheckedOutBlockID())
			return ok
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			files := dropzone.NewState()
			t.Cleanup(files.Close)
			state := composer.NewState()
			t.Cleanup(state.Close)
			tt := newTester(t, func() {
				composer.Composer(state, composer.Options{
					Orchestration: composer.OrchestrationOptions{Enabled: true},
					Attachments:   composer.AttachmentOptions{Enabled: prop.True, Files: files},
				})
			}, 720, 480)
			tt.Frame()

			original := dropzone.Item{ID: "draft-file", Name: "notes.txt", Data: []byte("unsent notes\n")}
			files.Replace([]dropzone.Item{original})
			a := state.EnqueueBlock("first", nil, nil)
			b := state.EnqueueBlock("second", nil, nil)
			if !state.CheckoutBlock(a.ID) || files.Len() != 0 {
				t.Fatal("checkout did not move the file out of the active draft")
			}
			if !state.HasStashedDraft() {
				t.Error("checkout did not report the file-only stash")
			}
			if tc.switchBlock {
				if !state.CheckoutBlock(b.ID) || state.Text != "second" {
					t.Fatal("checkout did not switch to the second block")
				}
				if !state.HasStashedDraft() {
					t.Error("switching blocks lost the file-only stash")
				}
			}
			if !tc.finish(state) || state.HasActiveCheckout() || state.HasStashedDraft() {
				t.Fatal("checkout did not end")
			}
			got := files.Items()
			if len(got) != 1 || got[0].Name != original.Name || !bytes.Equal(got[0].Data, original.Data) {
				t.Fatalf("restored files = %+v, want %q with bytes %q", got, original.Name, original.Data)
			}
			if state.Text != "" {
				t.Fatalf("restored draft text = %q, want empty", state.Text)
			}
		})
	}
}

func TestCheckoutReleasesFileOnlyStashWhenClearedOrClosed(t *testing.T) {
	for _, tc := range []struct {
		name    string
		discard func(*composer.State)
	}{
		{"clear all drafts", (*composer.State).ClearAllDraftSlots},
		{"close", (*composer.State).Close},
	} {
		t.Run(tc.name, func(t *testing.T) {
			files := dropzone.NewState()
			t.Cleanup(files.Close)
			state := composer.NewState()
			t.Cleanup(state.Close)
			tt := newTester(t, func() {
				composer.Composer(state, composer.Options{
					Orchestration: composer.OrchestrationOptions{Enabled: true},
					Attachments:   composer.AttachmentOptions{Enabled: prop.True, Files: files},
				})
			}, 720, 480)
			tt.Frame()

			var upload dropzone.UploadAttempt
			cancels := 0
			files.Configure(dropzone.Rules{OnUpload: func(_ dropzone.Item, a dropzone.UploadAttempt) func() {
				upload = a
				return func() { cancels++ }
			}})
			files.AddCandidates([]dropzone.Candidate{{Name: "draft.txt", Data: []byte("notes")}})
			block := state.EnqueueBlock("queued", nil, nil)
			if !state.CheckoutBlock(block.ID) || !upload.Active() || cancels != 0 {
				t.Fatal("checkout did not preserve the active upload in the stash")
			}
			tc.discard(state)
			if upload.Active() || cancels != 1 || state.HasStashedDraft() {
				t.Fatalf("discard left a stash or failed to cancel its upload once: cancels = %d", cancels)
			}
			if state.HasActiveCheckout() {
				if !state.CancelCheckout() || state.Text != "" || files.Len() != 0 {
					t.Fatal("cancel restored discarded draft content")
				}
			}
		})
	}
}

func TestCheckoutAttachmentCallbackSeesRestoredDraft(t *testing.T) {
	for _, tc := range []struct{ name, text string }{
		{"empty draft", ""},
		{"stashed draft with excluded attachment", "unsent draft"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			state := composer.NewState()
			t.Cleanup(state.Close)
			files := dropzone.NewState()
			t.Cleanup(files.Close)
			var onChange func()
			tt := newTester(t, func() {
				composer.Composer(state, composer.Options{
					Orchestration: composer.OrchestrationOptions{Enabled: true},
					Attachments: composer.AttachmentOptions{
						Enabled: prop.True, Files: files,
						OnAttachmentsChange: func() {
							if onChange != nil {
								onChange()
							}
						},
					},
				})
			}, 720, 480)
			tt.SetLocale("en")
			tt.Frame()
			click(t, tt, "Message composer")

			state.ReplaceDraft(tc.text)
			if tc.text != "" {
				state.AddDraftAttachment(composer.QueuedAttachment{ID: "notes", Name: "notes.md"})
				state.ToggleDraftAttachmentIncluded("notes")
			}
			queued := state.EnqueueBlock("pending", nil, nil)
			if !state.CheckoutBlock(queued.ID) {
				t.Fatal("checkout failed")
			}
			files.Replace([]dropzone.Item{{ID: "queued-file", Name: "queued.txt"}})

			calls := 0
			onChange = func() {
				calls++
				if state.Text != tc.text || (tc.text != "" && state.IsDraftAttachmentIncluded("notes")) {
					t.Errorf("attachment callback saw text %q and included attachments %+v", state.Text, state.IncludedDraftAttachments())
				}
				state.ReplaceDraft("下一条")
			}
			if !state.CancelCheckout() || calls != 1 {
				t.Fatalf("cancel checkout called the attachment callback %d times", calls)
			}
			onChange = nil
			tt.Frame()
			tt.Type("!")
			if state.Text != "下一条!" {
				t.Fatalf("typing after the callback produced %q", state.Text)
			}
		})
	}
}

func TestAttachmentNoticeDismissRequiresAvailableComposer(t *testing.T) {
	for _, ancestor := range []bool{false, true} {
		name := "direct"
		if ancestor {
			name = "ancestor"
		}
		t.Run(name, func(t *testing.T) {
			var state composer.State
			files := dropzone.NewState()
			t.Cleanup(files.Close)
			files.SetError("Unsupported attachment")
			disabled := ui.NewSignal(true)
			tt := newComposerTester(t, 760, 480, false, func() {
				ui.Column().Style(style.Width(style.Fill)).Disabled(func() bool { return disabled.Get() && ancestor }).Children(func() {
					composer.Composer(&state, composer.Options{
						Attachments: composer.AttachmentOptions{Enabled: prop.True, Files: files},
					}).Disabled(func() bool { return disabled.Get() && !ancestor })
				})
			})
			label := "Dismiss attachment notice"
			notice, ok := tt.AccessByRole(ui.RoleButton, label)
			if !ok || !notice.Disabled {
				t.Fatalf("unavailable notice dismiss = %+v (found %v)", notice, ok)
			}
			r := notice.Bounds
			tt.ClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
			if files.Error() == "" {
				t.Fatal("unavailable composer dismissed the notice")
			}
			disabled.Set(false)
			tt.SettleFrames(2)
			click(t, tt, label)
			if files.Error() != "" {
				t.Fatal("available composer did not dismiss the notice")
			}
		})
	}
}

func TestComposerUnavailableRetiresAttachmentPresentations(t *testing.T) {
	for _, mode := range []string{"disabled", "disabled ancestor", "hidden route", "window hidden"} {
		t.Run(mode, func(t *testing.T) {
			var state composer.State
			state.ReplaceDraft("keep this draft")
			state.AddPastedSnippet("first line\nsecond line")
			files := dropzone.NewState()
			t.Cleanup(files.Close)
			png := makeTestPNG(t, 32, 32, color.RGBA{R: 200, A: 255})
			files.AddCandidates([]dropzone.Candidate{{Name: "preview.png", MIMEType: "image/png", Data: png}})
			var viewer imageviewer.State
			unavailable := ui.NewSignal(false)
			tt := newComposerTester(t, 880, 620, false, func() {
				withReducedMotion(func() {
					ui.Column().Style(style.Width(style.Fill)).Disabled(func() bool { return unavailable.Get() && mode == "disabled ancestor" }).
						Hidden(func() bool { return unavailable.Get() && mode == "hidden route" }).Children(func() {
						composer.Composer(&state, composer.Options{
							Attachments: composer.AttachmentOptions{Enabled: prop.True, Files: files, ImageViewer: &viewer},
						}).Disabled(func() bool { return unavailable.Get() && mode == "disabled" })
					})
				})
			})
			setUnavailable := func(value bool) {
				unavailable.Set(value)
				if mode == "window hidden" {
					tt.SetWindowHidden(value)
				}
				tt.SettleFrames(2)
			}

			click(t, tt, "Preview pasted text (2 lines)")
			if !tt.HasText("Pasted text") {
				t.Fatal("pasted-text preview did not open")
			}
			setUnavailable(true)
			setUnavailable(false)
			if tt.HasText("Pasted text") {
				t.Fatal("pasted-text preview reopened after returning")
			}

			click(t, tt, "Inspect image preview.png")
			if !viewer.IsOpen() {
				t.Fatal("attachment viewer did not open")
			}
			setUnavailable(true)
			if viewer.IsOpen() {
				t.Fatal("attachment viewer stayed open while its Composer was unavailable")
			}
			setUnavailable(false)
			if state.Text != "keep this draft" || len(state.PastedSnippets()) != 1 || files.Len() != 1 {
				t.Fatalf("retirement changed the draft or attachments: %q, snippets=%d, files=%d", state.Text, len(state.PastedSnippets()), files.Len())
			}
		})
	}
}

func TestSharedAttachmentViewerRespectsComposerOwnership(t *testing.T) {
	for _, sameID := range []bool{false, true} {
		name := "different item IDs"
		if sameID {
			name = "equal item IDs"
		}
		t.Run(name, func(t *testing.T) {
			var first, second composer.State
			var viewer imageviewer.State
			firstFiles, secondFiles := dropzone.NewState(), dropzone.NewState()
			t.Cleanup(firstFiles.Close)
			t.Cleanup(secondFiles.Close)
			png := makeTestPNG(t, 32, 32, color.RGBA{R: 200, A: 255})
			a := firstFiles.AddCandidates([]dropzone.Candidate{{Name: "first.png", MIMEType: "image/png", Data: png}})[0]
			b := secondFiles.AddCandidates([]dropzone.Candidate{{Name: "second.png", MIMEType: "image/png", Data: png}})[0]
			if !sameID {
				b.ID = a.ID + "-other"
			}
			secondFiles.Replace([]dropzone.Item{b})

			secondEnabled, secondDisabled := ui.NewSignal(true), ui.NewSignal(false)
			tt := newComposerTester(t, 880, 620, false, func() {
				withReducedMotion(func() {
					composer.Composer(&first, composer.Options{
						Attachments: composer.AttachmentOptions{Enabled: prop.True, Files: firstFiles, ImageViewer: &viewer},
					})
					ui.DynamicOn(secondEnabled.Get, func(enabled bool) {
						composer.Composer(&second, composer.Options{
							Attachments: composer.AttachmentOptions{Enabled: prop.Flag(enabled), Files: secondFiles, ImageViewer: &viewer},
						}).Disabled(secondDisabled.Get)
					})
				})
			})
			if _, ok := tt.Find("Inspect image second.png"); !ok {
				t.Fatal("sibling attachment was not initially available")
			}
			click(t, tt, "Inspect image first.png")
			if !viewer.IsOpen() || viewer.Current().Title != "first.png" {
				t.Fatal("the sibling invalidated the first Composer's opening")
			}
			opened := viewer.Request()
			secondEnabled.Set(false)
			tt.Frame()
			if _, ok := tt.Find("Inspect image second.png"); ok || tt.HasText("second.png") {
				t.Error("attachment remained when disabled")
			}
			if !viewer.IsOpen() || viewer.Request() != opened {
				t.Error("disabling sibling attachments closed the viewer")
			}
			secondDisabled.Set(true)
			secondEnabled.Set(true)
			tt.Frame()
			if _, ok := tt.Find("Inspect image second.png"); ok || !tt.HasText("second.png") {
				t.Error("disabled sibling did not show a passive attachment")
			}
			if !viewer.IsOpen() || viewer.Request() != opened || viewer.Current().Origin.Item != a.ID {
				t.Fatal("unavailable sibling retired an opening it did not own")
			}
			firstFiles.Remove(a.ID)
			tt.Frame()
			if viewer.IsOpen() {
				t.Fatal("removing the owner's attachment did not close the viewer")
			}
		})
	}
}

func TestComposerRetiresCallbacksForReplacedFileSource(t *testing.T) {
	state := composer.NewState()
	t.Cleanup(state.Close)
	a, b := dropzone.NewState(), dropzone.NewState()
	t.Cleanup(a.Close)
	t.Cleanup(b.Close)
	source := ui.NewSignal(a)
	mounted := ui.NewSignal(true)
	var attempts []dropzone.UploadAttempt
	var notifications, edits int
	tt := newComposerTester(t, 740, 460, false, func() {
		ui.Show(mounted.Get, func() {
			ui.DynamicOn(source.Get, func(files *dropzone.State) {
				composer.Composer(state, composer.Options{Attachments: composer.AttachmentOptions{
					Enabled: prop.True, Files: files,
					Dropzone: dropzone.Options{
						OnUpload: func(_ dropzone.Item, a dropzone.UploadAttempt) func() { attempts = append(attempts, a); return nil },
						OnChange: func([]dropzone.ItemSummary) { notifications++ },
					},
					OnAttachmentsChange: func() { edits++ },
				}})
			})
		})
	})
	a.AddCandidates([]dropzone.Candidate{{Name: "first.txt", Size: 10}})
	source.Set(b)
	tt.Frame()
	b.AddCandidates([]dropzone.Candidate{{Name: "second.txt", Size: 10}})
	tt.Frame()
	if len(attempts) != 2 || notifications == 0 || edits == 0 {
		t.Fatalf("missing uploads or callbacks: %d %d %d", len(attempts), notifications, edits)
	}
	events, changes := notifications, edits
	if !attempts[0].Complete() {
		t.Fatal("caller-owned upload retired with the composer")
	}
	if notifications != events || edits != changes {
		t.Fatal("old receipt called a retired subscriber")
	}
	if !attempts[1].Complete() || notifications != events+1 || edits != changes+1 {
		t.Fatal("current receipt did not notify the active source once")
	}
	mounted.Set(false)
	tt.Frame()
	events, changes = notifications, edits
	b.AddCandidates([]dropzone.Candidate{{Name: "after.txt", Size: 10}})
	if notifications != events || edits != changes || len(attempts) != 2 {
		t.Fatal("unmounted composer still received file events")
	}
}
