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

	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/dropzone"
	"github.com/mira-lake/mila-ui/ui/imageviewer"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/composer"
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
	tt := testkit.NewDeferred(t, func() {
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
			f.viewer.Dismiss()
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
	if !f.files.EnqueuePNGBytes(f.svc, "diagram.png", pngBytes, dropzone.BatchOptions{}) {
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
	if want := "short inline paste\n" + longTrace; f.state.Text != want {
		t.Fatalf("restored draft = %q, want %q", f.state.Text, want)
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

	// The dock's neutral resting face must not mask upload failures.
	retry := tt.MustAccessByRole(ui.RoleButton, "Retry trace.log")
	x, y := int(retry.Bounds.Center().X), int(retry.Bounds.Center().Y)
	tok := theme.TokensFor(theme.Theme(f.dark))
	want := theme.Composite(tok.Status.Danger.Surface, tok.Surface.Raised)
	if got := tt.Image().RGBAAt(x, y-10); !colorNearRGB(got, want, 2) {
		t.Errorf("failed chip face = %v, want %v", got, want)
	}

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
	attachment := queued.Messages[0].Attachments[0]
	wantSummary := f.submits[0].Attachments[0]
	wantSummary.Thumbnail = nil
	if summary, ok := attachment.FileSummary(); !ok || summary != wantSummary {
		t.Fatalf("queued image summary = %+v (%v), want %+v", summary, ok, wantSummary)
	}
	if file, ok := attachment.File(); !ok || !bytes.Equal(file.Data, pngBytes) {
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
	if !f.files.EnqueuePNGBytes(f.svc, "chart.png", pngBytes, dropzone.BatchOptions{}) {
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

func TestBlackDockChipBorders(t *testing.T) {
	state := composer.NewState()
	t.Cleanup(state.Close)
	files := dropzone.NewState()
	t.Cleanup(files.Close)
	var upload dropzone.UploadAttempt
	h := testkit.New(t, func() {
		composer.Composer(state, composer.Options{Attachments: composer.AttachmentOptions{
			Enabled: prop.True, Files: files, Dropzone: dropzone.Options{
				OnUpload: func(_ dropzone.Item, a dropzone.UploadAttempt) func() { upload = a; return nil },
			},
		}})
	}, testkit.WithSize(780, 360), testkit.WithMode(theme.AppearanceBlack), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	files.AddCandidates([]dropzone.Candidate{{Name: "trace.log", Size: 1024}})
	h.SettleFrames(3)
	tok := h.Tokens().Peek()
	check := func(want color.RGBA) {
		t.Helper()
		h.Frame()
		r := h.MustAccessByRole(ui.RoleButton, "Remove trace.log").Bounds
		got := h.Image().RGBAAt(int(r.Center().X), int(r.Center().Y)-12)
		if got != want {
			t.Errorf("dock border = %v, want %v", got, want)
		}
	}
	check(testkit.ColorFromStyle(tok.Border.Subtle))
	h.MoveTo(h.MustAccessByRole(ui.RoleButton, "Remove trace.log").Bounds.Center())
	check(testkit.ColorFromStyle(tok.Border.Control))
	h.MoveTo(ui.Point{})
	if !upload.Fail("offline", true) {
		t.Fatal("failed to set upload error")
	}
	check(testkit.ColorFromStyle(tok.Status.Danger.Border))
}

func TestBlackDockReferenceArmedBorder(t *testing.T) {
	state := composer.NewState()
	t.Cleanup(state.Close)
	state.ReplaceDraftWithReferences("@notes.md", []composer.Reference{{ID: "notes", Trigger: composer.TriggerMention, Token: "@notes.md", RuneEnd: 9}})
	h := testkit.New(t, func() {
		composer.Composer(state, composer.Options{Label: prop.Str("Message"), Dock: composer.DockOptions{ShowReferences: prop.True}})
	}, testkit.WithSize(780, 360), testkit.WithMode(theme.AppearanceBlack), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.SettleFrames(3)
	tok := h.Tokens().Peek()
	check := func(want color.RGBA) {
		t.Helper()
		h.SettleFrames(2)
		r := h.MustAccessByRole(ui.RoleButton, "Remove notes.md").Bounds
		got := h.Image().RGBAAt(int(r.Center().X), int(r.Center().Y)-12)
		if got != want {
			t.Errorf("reference border = %v, want %v", got, want)
		}
	}
	check(testkit.ColorFromStyle(tok.TintTone(tok.Accent.Blue, theme.Tint{}).Border))
	if err := h.Focus("Message"); err != nil {
		t.Fatal(err)
	}
	h.Key(0, ui.KeyEnd)
	h.Key(0, ui.KeyBackspace)
	check(testkit.ColorFromStyle(tok.Status.Danger.Border))
}
