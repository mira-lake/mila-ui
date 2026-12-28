package dropzone_test

import (
	"bytes"
	"image/color"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/dropzone"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestHeadlessSyncEnqueueAndSequences(t *testing.T) {
	dir := t.TempDir()
	codePath := writeTempFile(t, dir, "main.go", []byte("package main\nfunc main() {}\n"))
	shotPNG := encodeSamplePNG(t, 12, 12, color.RGBA{R: 48, G: 132, B: 214, A: 255})

	st := dropzone.NewState()
	defer st.Close()

	var uploaded []string
	var ctx *ui.Context
	opts := dropzone.Options{
		Accept:   prop.Str("image/*,text/*"),
		MaxFiles: func() int { return 4 },
		MaxSize:  func() int64 { return 1 << 20 },
		OnUpload: func(item dropzone.Item, attempt dropzone.UploadAttempt) func() {
			uploaded = append(uploaded, item.Name)
			attempt.Complete()
			return nil
		},
	}

	tt := testkit.New(t, func() {
		ctx = ui.Current()
		// Headless host: Sync without rendering dropzone.View.
		ui.Watch(ctx.Locale, func(_, _ string) {
			st.Sync(ctx, opts)
		})
	}, testkit.WithSize(480, 320))
	tt.SetLocale("en")
	tt.Frame()

	if !st.EnqueuePaths(ctx, []string{codePath}, dropzone.BatchOptions{}) {
		t.Fatal("EnqueuePaths rejected valid local file")
	}
	if !st.EnqueuePNGBytes(ctx, "capture.png", shotPNG, dropzone.BatchOptions{}) {
		t.Fatal("EnqueuePNGBytes rejected valid PNG bytes")
	}
	// Let background workers post drain onto the UI thread and wake the window.
	testkit.WaitUntil(t, nil, 3*time.Second, func() bool {
		if tt.FrameRequested() {
			tt.Frame()
		}
		return !st.PendingAsync()
	})
	tt.Frame()

	if st.Len() != 2 {
		t.Fatalf("expected 2 items after headless enqueue+sync, got %d (err=%q)", st.Len(), st.Error())
	}
	summaries := st.Summaries()
	if summaries[0].Name != "main.go" || summaries[0].Category != dropzone.CategoryCode || summaries[0].HasData {
		t.Fatalf("unexpected first summary: %+v", summaries[0])
	}
	if summaries[1].Name != "capture.png" || summaries[1].Category != dropzone.CategoryImage || !summaries[1].HasData || summaries[1].Thumbnail == nil {
		t.Fatalf("unexpected second summary: %+v", summaries[1])
	}
	if len(uploaded) != 2 || uploaded[0] != "main.go" || uploaded[1] != "capture.png" {
		t.Fatalf("expected FIFO OnUpload calls [main.go capture.png], got %v", uploaded)
	}

	// Repeated identical errors and announcements still advance ErrorSeq and AnnounceSeq.
	errSeq0 := st.ErrorSeq()
	st.SetError("Limit reached")
	errSeq1 := st.ErrorSeq()
	st.SetError("Limit reached")
	errSeq2 := st.ErrorSeq()
	if errSeq1 <= errSeq0 || errSeq2 <= errSeq1 {
		t.Fatalf("ErrorSeq must advance on repeated identical errors: %d -> %d -> %d", errSeq0, errSeq1, errSeq2)
	}

	annSeq0 := st.AnnounceSeq()
	st.AddPNGBytes("second.png", shotPNG)
	annSeq1 := st.AnnounceSeq()
	st.AddPNGBytes("third.png", shotPNG)
	annSeq2 := st.AnnounceSeq()
	if annSeq1 <= annSeq0 || annSeq2 <= annSeq1 {
		t.Fatalf("AnnounceSeq must advance on repeated identical announcements: %d -> %d -> %d", annSeq0, annSeq1, annSeq2)
	}
}

func TestTextSafeClipboardAttachmentHelpers(t *testing.T) {
	dir := t.TempDir()
	docPath := writeTempFile(t, dir, "notes.ts", []byte("export const ready = true;\n"))
	shotPNG := encodeSamplePNG(t, 10, 10, color.RGBA{R: 20, G: 180, B: 120, A: 255})

	st := dropzone.NewState()
	defer st.Close()

	draft := ui.NewSignal("")
	var ctx *ui.Context
	tt := testkit.New(t, func() {
		ctx = ui.Current()
		ui.Watch(ctx.Locale, func(_, _ string) {
			st.Sync(ctx, dropzone.Options{MaxFiles: func() int { return 6 }})
		})
		// Simulate a headless composer that checks clipboard attachments before text paste.
		ui.Shortcut(ui.Cmd, ui.KeyV, func() {
			if !ctx.ShortcutRepeated() && st.HasClipboardAttachment(ctx, !ctx.FocusTakesText()) {
				st.PasteClipboard(ctx, !ctx.FocusTakesText(), dropzone.BatchOptions{})
			}
		})
		ui.TextInput(draft).Label("Prompt input").Style(s.Width(s.Fill))
	}, testkit.WithSize(640, 320))
	tt.SetLocale("en")
	tt.Frame()

	// Focus the text input.
	if err := tt.Click("Prompt input"); err != nil {
		t.Fatal(err)
	}

	// 1. Plain text only: attachment probes leave the text untouched; TextInput receives text.
	tt.SetClipboard("plain prompt text")
	if st.HasClipboardAttachment(ctx, false) || st.HasClipboardAttachment(ctx, true) {
		t.Fatal("plain text clipboard must not report an attachment")
	}
	if st.PasteClipboard(ctx, false, dropzone.BatchOptions{}) != dropzone.PasteNone {
		t.Fatal("PasteClipboard must return PasteNone for plain text only")
	}
	tt.Key(ui.Cmd, ui.KeyV)
	if draft.Peek() != "plain prompt text" || st.Len() != 0 {
		t.Fatalf("plain text paste failed: draft=%q items=%d", draft.Peek(), st.Len())
	}

	// 2. Clipboard with BOTH PNG and Text: allowWithText=false yields to text paste; allowWithText=true attaches PNG.
	mixedClip := transfer.New(transfer.NewItem(
		transfer.Bytes(transfer.Text, []byte(" + rich")),
		transfer.Bytes(transfer.PNG, shotPNG),
	))
	tt.SetClipboardData(mixedClip)
	if st.HasClipboardAttachment(ctx, false) {
		t.Fatal("PNG+Text clipboard with allowWithText=false must yield to text")
	}
	if !st.HasClipboardAttachment(ctx, true) {
		t.Fatal("PNG+Text clipboard with allowWithText=true must detect PNG attachment")
	}
	if st.PasteClipboard(ctx, false, dropzone.BatchOptions{}) != dropzone.PasteNone {
		t.Fatal("PasteClipboard(allowWithText=false) must not consume PNG+Text clipboard")
	}
	tt.Key(ui.Cmd, ui.KeyV)
	if draft.Peek() != "plain prompt text + rich" || st.Len() != 0 {
		t.Fatalf("PNG+Text paste should have gone to TextInput: draft=%q items=%d", draft.Peek(), st.Len())
	}
	if st.PasteClipboard(ctx, true, dropzone.BatchOptions{}) != dropzone.PasteAdmitted {
		t.Fatal("PasteClipboard(allowWithText=true) should enqueue PNG from mixed clipboard")
	}
	st.FlushAsync()
	if st.Len() != 1 || st.Summaries()[0].MIMEType != "image/png" {
		t.Fatalf("expected 1 PNG attachment after allowWithText=true, got %+v", st.Summaries())
	}

	// 3. Clipboard with PNG only: even with allowWithText=false (text focus active), PNG attaches!
	pngOnly := transfer.New(transfer.NewItem(transfer.Bytes(transfer.PNG, shotPNG)))
	tt.SetClipboardData(pngOnly)
	if !st.HasClipboardAttachment(ctx, false) {
		t.Fatal("PNG-only clipboard must report attachment even when allowWithText=false")
	}
	if st.PasteClipboard(ctx, false, dropzone.BatchOptions{}) != dropzone.PasteAdmitted {
		t.Fatal("PasteClipboard(allowWithText=false) must enqueue PNG-only clipboard")
	}
	st.FlushAsync()
	if st.Len() != 2 {
		t.Fatalf("expected 2 items after PNG-only paste, got %d", st.Len())
	}

	// 4. Clipboard with FileList (even alongside Text): always attaches with allowWithText=false!
	fileClip, err := transfer.FileData(docPath)
	if err != nil {
		t.Fatal(err)
	}
	fileAndText := transfer.New(
		transfer.NewItem(transfer.Bytes(transfer.Text, []byte("notes.ts"))),
		transfer.NewItem(transfer.Bytes(transfer.URIList, mustReadRep(t, fileClip, transfer.URIList))),
	)
	tt.SetClipboardData(fileAndText)
	if !st.HasClipboardAttachment(ctx, false) {
		t.Fatal("URIList+Text clipboard must report file attachment even when allowWithText=false")
	}
	if st.PasteClipboard(ctx, false, dropzone.BatchOptions{}) != dropzone.PasteAdmitted {
		t.Fatal("PasteClipboard(allowWithText=false) must enqueue URIList clipboard")
	}
	st.FlushAsync()
	if st.Len() != 3 || st.Summaries()[2].Name != "notes.ts" {
		t.Fatalf("expected notes.ts appended from URIList clipboard, got %+v", st.Summaries())
	}
}

func mustReadRep(t *testing.T, d transfer.Data, format transfer.Format) []byte {
	t.Helper()
	b, err := d.Read(format)
	if err != nil {
		t.Fatalf("read %s representation: %v", format, err)
	}
	return b
}

func TestZeroCopyForEachSummariesAndOnDemandItemData(t *testing.T) {
	payload := bytes.Repeat([]byte{0x42}, 512<<10) // 512 KiB in-memory payload
	st := dropzone.NewStateWithItems([]dropzone.Item{
		{ID: "mem-1", Name: "SCREENSHOT.PNG", Size: int64(len(payload)), Data: payload},
		{ID: "disk-1", Name: "server.go", Size: 2048, Path: "/virtual/server.go"},
	})
	defer st.Close()

	// ForEach must perform 0 allocations per pass (even with uppercase filename and 512 KiB Data).
	var visited int
	allocs := testing.AllocsPerRun(50, func() {
		visited = 0
		st.ForEach(func(it dropzone.ItemSummary) bool {
			visited++
			if it.ID == "mem-1" && (!it.HasData || it.Category != dropzone.CategoryImage) {
				t.Errorf("unexpected mem-1 summary: %+v", it)
			}
			if it.ID == "disk-1" && (it.HasData || it.Category != dropzone.CategoryCode) {
				t.Errorf("unexpected disk-1 summary: %+v", it)
			}
			return true
		})
	})
	if visited != 2 {
		t.Fatalf("visited=%d, want 2", visited)
	}
	if allocs != 0 {
		t.Fatalf("ForEach allocated %.1f times/run, want 0", allocs)
	}

	// Early stop in ForEach.
	stopped := 0
	st.ForEach(func(dropzone.ItemSummary) bool {
		stopped++
		return false
	})
	if stopped != 1 {
		t.Fatalf("ForEach did not stop early: visited %d", stopped)
	}

	// Summaries must allocate only the slice header (1 alloc), never cloning the 512 KiB Data bytes.
	summaryAllocs := testing.AllocsPerRun(20, func() {
		s := st.Summaries()
		if len(s) != 2 {
			t.Fatalf("len=%d", len(s))
		}
	})
	itemsAllocs := testing.AllocsPerRun(20, func() {
		it := st.Items()
		if len(it) != 2 {
			t.Fatalf("len=%d", len(it))
		}
	})
	if summaryAllocs >= itemsAllocs {
		t.Fatalf("expected Summaries allocs (%.1f) < Items allocs (%.1f)", summaryAllocs, itemsAllocs)
	}

	// ItemData clones on demand and isolates caller mutations; returns false for disk-only or missing IDs.
	gotData, ok := st.ItemData("mem-1")
	if !ok || !bytes.Equal(gotData, payload) {
		t.Fatalf("ItemData(mem-1) ok=%v len=%d, want %d", ok, len(gotData), len(payload))
	}
	gotData[0] = 0xff
	again, ok := st.ItemData("mem-1")
	if !ok || again[0] != 0x42 {
		t.Fatal("mutating ItemData return slice mutated internal State bytes")
	}
	if d, ok := st.ItemData("disk-1"); ok || d != nil {
		t.Fatalf("expected nil, false for path-only item, got len=%d ok=%v", len(d), ok)
	}
	if d, ok := st.ItemData("missing"); ok || d != nil {
		t.Fatalf("expected nil, false for missing item, got len=%d ok=%v", len(d), ok)
	}
}

func TestCodeFileClassificationAndIcons(t *testing.T) {
	exts := []string{
		".go", ".ts", ".tsx", ".js", ".jsx", ".py", ".rs",
		".yaml", ".yml", ".toml", ".sh", ".sql", ".diff", ".patch",
		".c", ".h", ".cpp", ".java", ".rb", ".php", ".swift", ".kt",
	}
	wantIcon := icons.FileCode()
	for _, ext := range exts {
		name := "example" + ext
		mime := dropzone.InferMIMEType(name)
		if mime == "" {
			t.Errorf("InferMIMEType(%q) returned empty string", name)
		}
		if got := dropzone.ClassifyFile(name, ""); got != dropzone.CategoryCode {
			t.Errorf("ClassifyFile(%q, \"\") = %v, want CategoryCode", name, got)
		}
		if got := dropzone.ClassifyFile("noext", mime); got != dropzone.CategoryCode {
			t.Errorf("ClassifyFile(\"noext\", %q) = %v, want CategoryCode", mime, got)
		}
		if got := dropzone.FileIcon(name, ""); got != wantIcon {
			t.Errorf("FileIcon(%q, \"\") did not return icons.FileCode()", name)
		}
		if !dropzone.MatchesAccept("text/*", name, "") {
			t.Errorf("MatchesAccept(\"text/*\", %q, \"\") = false (inferred mime=%q)", name, mime)
		}
	}
}

func TestFolderOnlyDropSurfacesLocalizedRefusal(t *testing.T) {
	root := t.TempDir()
	subDirA := filepath.Join(root, "folder-a")
	subDirB := filepath.Join(root, "folder-b")
	if err := os.MkdirAll(subDirA, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(subDirB, 0o755); err != nil {
		t.Fatal(err)
	}
	filePath := writeTempFile(t, root, "notes.go", []byte("package notes\n"))

	// 1. Synchronous AddPaths with only directories in English and Chinese.
	for _, tc := range []struct {
		locale string
		want   string
	}{
		{locale: "en", want: "Folders cannot be attached"},
		{locale: "zh-Hans", want: "暂不支持添加文件夹"},
	} {
		st := dropzone.NewState()
		st.Configure(dropzone.Rules{Locale: tc.locale})
		seqBefore := st.ErrorSeq()
		added := st.AddPaths([]string{subDirA, subDirB})
		if len(added) != 0 || st.Len() != 0 {
			t.Fatalf("locale %s: expected 0 added items, got %d", tc.locale, st.Len())
		}
		if !strings.Contains(st.Error(), tc.want) {
			t.Fatalf("locale %s: got error %q, want substring %q", tc.locale, st.Error(), tc.want)
		}
		if st.ErrorSeq() <= seqBefore {
			t.Fatalf("locale %s: ErrorSeq did not advance on folder-only refusal", tc.locale)
		}
		st.Close()
	}

	// 2. Headless async EnqueuePaths with only a directory drains cleanly via FlushAsync -> true.
	headless := dropzone.NewState()
	headless.Configure(dropzone.Rules{Locale: "en"})
	headlessSeq := headless.ErrorSeq()
	if !headless.EnqueuePaths(nil, []string{subDirA}, dropzone.BatchOptions{}) {
		t.Fatal("headless EnqueuePaths rejected directory path")
	}
	if !headless.FlushAsync() {
		t.Fatal("FlushAsync should report state change for folder-only refusal batch")
	}
	if headless.Len() != 0 || !strings.Contains(headless.Error(), "Folders cannot be attached") || headless.ErrorSeq() <= headlessSeq {
		t.Fatalf("headless async folder-only drop did not surface refusal: len=%d err=%q seq=%d->%d",
			headless.Len(), headless.Error(), headlessSeq, headless.ErrorSeq())
	}
	headless.Close()

	// 3. Asynchronous drop via dropzone.View with only a directory surfaces refusal banner and advances ErrorSeq.
	st := dropzone.NewState()
	defer st.Close()
	tt := testkit.New(t, func() {
		dropzone.View(st, dropzone.Options{Label: prop.Str("Drop target")})
	}, testkit.WithSize(640, 420), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.Frame()

	box, ok := tt.Find("Drop target")
	if !ok {
		t.Fatal("Drop target not found")
	}
	seqBefore := st.ErrorSeq()
	if !tt.DropFiles(ui.Point{X: box.X + box.W/2, Y: box.Y + box.H/2}, subDirA) {
		t.Fatal("DropFiles was not accepted")
	}
	st.FlushAsync()
	tt.Frame()
	if st.Len() != 0 || !strings.Contains(st.Error(), "Folders cannot be attached") || st.ErrorSeq() <= seqBefore {
		t.Fatalf("async folder-only drop did not surface refusal: len=%d err=%q seq=%d->%d", st.Len(), st.Error(), seqBefore, st.ErrorSeq())
	}
	if !tt.HasText("Folders cannot be attached") {
		t.Fatal("folder refusal alert not rendered in dropzone.View")
	}

	// 4. Mixed batch (directory + file) skips the directory and attaches the file without error.
	if !tt.DropFiles(ui.Point{X: box.X + box.W/2, Y: box.Y + box.H/2}, subDirA, filePath) {
		t.Fatal("mixed DropFiles was not accepted")
	}
	st.FlushAsync()
	tt.Frame()
	if st.Len() != 1 || st.Error() != "" || st.Summaries()[0].Name != "notes.go" {
		t.Fatalf("mixed folder+file drop should attach file cleanly: len=%d err=%q items=%+v", st.Len(), st.Error(), st.Summaries())
	}
}

func TestForEachStopsSafelyOnMutation(t *testing.T) {
	t.Run("clear-inside-callback", func(t *testing.T) {
		st := dropzone.NewStateWithItems([]dropzone.Item{
			{ID: "a", Name: "a.txt", Size: 1},
			{ID: "b", Name: "b.txt", Size: 2},
			{ID: "c", Name: "c.txt", Size: 3},
		})
		defer st.Close()

		visited := 0
		st.ForEach(func(dropzone.ItemSummary) bool {
			visited++
			st.Clear()
			return true
		})
		if visited != 1 || st.Len() != 0 {
			t.Fatalf("Clear inside ForEach: visited=%d len=%d, want 1 and 0", visited, st.Len())
		}
	})

	t.Run("remove-inside-callback", func(t *testing.T) {
		st := dropzone.NewStateWithItems([]dropzone.Item{
			{ID: "a", Name: "a.txt", Size: 1},
			{ID: "b", Name: "b.txt", Size: 2},
			{ID: "c", Name: "c.txt", Size: 3},
		})
		defer st.Close()

		visited := 0
		st.ForEach(func(it dropzone.ItemSummary) bool {
			visited++
			st.Remove(it.ID)
			return true
		})
		if visited != 1 || st.Len() != 2 {
			t.Fatalf("Remove inside ForEach: visited=%d len=%d, want 1 and 2", visited, st.Len())
		}
	})

	t.Run("close-inside-callback", func(t *testing.T) {
		st := dropzone.NewStateWithItems([]dropzone.Item{
			{ID: "a", Name: "a.txt", Size: 1},
			{ID: "b", Name: "b.txt", Size: 2},
		})

		visited := 0
		st.ForEach(func(dropzone.ItemSummary) bool {
			visited++
			st.Close()
			return true
		})
		if visited != 1 || st.Len() != 0 {
			t.Fatalf("Close inside ForEach: visited=%d len=%d, want 1 and 0", visited, st.Len())
		}
	})
}

func TestCorruptClipboardPNGRefusedWithNotice(t *testing.T) {
	validPNG := encodeSamplePNG(t, 16, 16, color.RGBA{R: 52, G: 120, B: 210, A: 255})
	truncatedPNG := append([]byte(nil), validPNG[:len(validPNG)-12]...)
	garbagePNG := []byte("not-a-valid-png-payload")
	oversizedValidPNG := encodeSamplePNG(t, 4200, 4, color.RGBA{R: 20, G: 160, B: 90, A: 255})

	// 1. Synchronous PreparePNGBytes and AddPNGBytes reject garbage and truncated PNGs with localized error.
	for _, tc := range []struct {
		name    string
		payload []byte
		locale  string
		want    string
	}{
		{name: "garbage-en", payload: garbagePNG, locale: "en", want: "Clipboard image is invalid"},
		{name: "truncated-en", payload: truncatedPNG, locale: "en", want: "Clipboard image is invalid"},
		{name: "garbage-zh", payload: garbagePNG, locale: "zh-Hans", want: "剪贴板图片无效或已损坏"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, ok := dropzone.PreparePNGBytes("", tc.payload, tc.locale); ok {
				t.Fatalf("PreparePNGBytes accepted %s payload", tc.name)
			}
			st := dropzone.NewState()
			defer st.Close()
			st.Configure(dropzone.Rules{Locale: tc.locale})
			seqBefore := st.ErrorSeq()
			if _, ok := st.AddPNGBytes("", tc.payload); ok {
				t.Fatalf("AddPNGBytes accepted %s payload", tc.name)
			}
			if st.Len() != 0 || !strings.Contains(st.Error(), tc.want) || st.ErrorSeq() <= seqBefore {
				t.Fatalf("AddPNGBytes %s: len=%d err=%q seq=%d->%d, want substring %q",
					tc.name, st.Len(), st.Error(), seqBefore, st.ErrorSeq(), tc.want)
			}
		})
	}

	// 2. Async clipboard paste: corrupt PNG-only is refused with notice; mixed corrupt PNG+Text falls back to TextInput;
	// oversized valid PNG still attaches without a thumbnail.
	st := dropzone.NewState()
	defer st.Close()
	var ctx *ui.Context
	draft := ui.NewSignal("")
	tt := testkit.New(t, func() {
		ctx = ui.Current()
		ui.Watch(ctx.Locale, func(_, _ string) {
			st.Sync(ctx, dropzone.Options{})
		})
		ui.TextInput(draft).Label("Composer input").Style(s.Width(s.Fill))
	}, testkit.WithSize(640, 320))
	tt.SetLocale("en")
	tt.Frame()
	if err := tt.Click("Composer input"); err != nil {
		t.Fatal(err)
	}

	for _, payload := range [][]byte{garbagePNG, truncatedPNG} {
		seqBefore := st.ErrorSeq()
		tt.SetClipboardData(transfer.New(transfer.NewItem(transfer.Bytes(transfer.PNG, payload))))
		if st.PasteClipboard(ctx, false, dropzone.BatchOptions{}) != dropzone.PasteAdmitted {
			t.Fatal("PasteClipboard did not consume PNG-only clipboard")
		}
		if !st.FlushAsync() {
			t.Fatal("FlushAsync should report state change when refusing corrupt PNG")
		}
		if st.Len() != 0 || !strings.Contains(st.Error(), "Clipboard image is invalid") || st.ErrorSeq() <= seqBefore {
			t.Fatalf("corrupt PNG paste did not surface refusal: len=%d err=%q seq=%d->%d",
				st.Len(), st.Error(), seqBefore, st.ErrorSeq())
		}
	}

	// Mixed corrupt PNG + Text with allowWithText=false falls back cleanly to text without dropzone error.
	st.ClearError()
	tt.SetClipboardData(transfer.New(transfer.NewItem(
		transfer.Bytes(transfer.Text, []byte("fallback text")),
		transfer.Bytes(transfer.PNG, garbagePNG),
	)))
	if st.HasClipboardAttachment(ctx, false) || st.PasteClipboard(ctx, false, dropzone.BatchOptions{}) != dropzone.PasteNone {
		t.Fatal("mixed corrupt PNG+Text with allowWithText=false must yield to text paste")
	}
	tt.Key(ui.Cmd, ui.KeyV)
	if draft.Peek() != "fallback text" || st.Len() != 0 || st.Error() != "" {
		t.Fatalf("mixed corrupt PNG+Text did not preserve clean text fallback: draft=%q len=%d err=%q",
			draft.Peek(), st.Len(), st.Error())
	}

	// Valid oversized PNG (dimensions above thumbnail decode cap) still attaches without a thumbnail.
	tt.SetClipboardData(transfer.New(transfer.NewItem(transfer.Bytes(transfer.PNG, oversizedValidPNG))))
	if st.PasteClipboard(ctx, false, dropzone.BatchOptions{}) != dropzone.PasteAdmitted {
		t.Fatal("PasteClipboard did not consume oversized valid PNG")
	}
	st.FlushAsync()
	if st.Len() != 1 || st.Error() != "" {
		t.Fatalf("oversized valid PNG should attach cleanly: len=%d err=%q", st.Len(), st.Error())
	}
	if sum := st.Summaries()[0]; sum.Thumbnail != nil || sum.MIMEType != "image/png" {
		t.Fatalf("oversized valid PNG summary unexpected: %+v", sum)
	}
}
