package dropzone_test

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"io"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/dropzone"
	"github.com/mira-lake/mila-ui/ui/prop"
)

var preparationFormatOnce sync.Once
var preparationProbe atomic.Pointer[decodeProbe]

type decodeProbe struct {
	started       chan struct{}
	release       chan struct{}
	secondStarted chan struct{}
	secondRelease chan struct{}
	calls         atomic.Int32
	decoded       atomic.Int32
	size          int
}

// A registered synthetic image format blocks exactly at metadata decoding.
// This exercises real public drop/paste paths without timing-dependent large
// files, private imports, or production test hooks.
func blockPreparation(t *testing.T) *decodeProbe {
	t.Helper()
	preparationFormatOnce.Do(func() {
		image.RegisterFormat("mila-dropzone-test", "mila-dz-test", func(io.Reader) (image.Image, error) {
			preparationProbe.Load().decoded.Add(1)
			return image.NewRGBA(image.Rect(0, 0, 2, 2)), nil
		}, func(r io.Reader) (image.Config, error) {
			p := preparationProbe.Load()
			p.calls.Add(1)
			var suffix []byte
			if p.secondStarted != nil {
				suffix, _ = io.ReadAll(r)
			}
			if bytes.HasSuffix(suffix, []byte("-second")) {
				close(p.secondStarted)
				<-p.secondRelease
			} else {
				p.started <- struct{}{}
				<-p.release
			}
			return image.Config{ColorModel: color.RGBAModel, Width: p.size, Height: p.size}, nil
		})
	})
	p := &decodeProbe{started: make(chan struct{}, 32), release: make(chan struct{}), size: 2}
	preparationProbe.Store(p)
	t.Cleanup(func() { preparationProbe.Store(nil) })
	return p
}

func preparationView(t *testing.T, s *dropzone.State) *testkit.Harness {
	t.Helper()
	tt := testkit.New(t, func() {
		dropzone.View(s, dropzone.Options{Label: prop.Str("Attachments"), MaxFiles: func() int { return 20 }})
	}, testkit.WithSize(640, 480), testkit.WithReduceMotion(true))
	tt.SetLocale("en")
	tt.Frame()
	return tt
}

func dropPreparation(t *testing.T, tt *testkit.Harness, paths ...string) {
	t.Helper()
	b, ok := tt.Find("Attachments")
	if !ok || !tt.DropFiles(ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2}, paths...) {
		t.Fatal("drop target did not accept file event")
	}
}

func TestSingleFilePasteDuringEarlierDropCompletion(t *testing.T) {
	for _, replace := range []bool{false, true} {
		p := blockPreparation(t)
		release := sync.OnceFunc(func() { close(p.release) })
		s := dropzone.NewState()
		t.Cleanup(func() {
			release()
			s.Close()
			s.FlushAsync()
		})
		tt := testkit.New(t, func() {
			dropzone.View(s, dropzone.Options{Label: prop.Str("Attachments"), SingleFile: prop.True})
		}, testkit.WithSize(640, 480), testkit.WithReduceMotion(true))
		tt.SetLocale("en")
		tt.Frame()
		dir := t.TempDir()
		first := writeTempFile(t, dir, "first.png", []byte("mila-dz-test"))
		second := writeTempFile(t, dir, "second.txt", []byte("second"))
		dropPreparation(t, tt, first)
		waitForDecoders(t, p, 1)
		b, ok := tt.Find("Attachments")
		if !ok {
			t.Fatal("missing prompt")
		}
		tt.MoveTo(ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2})
		tt.Frame()
		clip, err := transfer.FileData(second)
		if err != nil {
			t.Fatal(err)
		}
		tt.SetClipboardData(clip)
		tt.Key(ui.Cmd, ui.KeyV)
		release()
		if replace {
			s.Replace([]dropzone.Item{{Name: "other.txt"}})
		}
		s.FlushAsync()
		tt.Frame()
		want := "second.txt"
		if replace {
			want = "other.txt"
		}
		if items := s.Summaries(); len(items) != 1 || items[0].Name != want {
			t.Fatalf("explicit replace = %t: selection = %v, want %s", replace, items, want)
		}
	}
}

func waitForDecoders(t *testing.T, p *decodeProbe, n int) {
	t.Helper()
	for range n {
		select {
		case <-p.started:
		case <-time.After(3 * time.Second):
			t.Fatal("preparation did not reach decoder")
		}
	}
}

func TestPreparationAdmissionAndCancellationAcrossInstances(t *testing.T) {
	for _, action := range []string{"clear", "replace", "close", "single-file"} {
		t.Run(action, func(t *testing.T) {
			p := blockPreparation(t)
			a, b := dropzone.NewState(), dropzone.NewState()
			t.Cleanup(func() {
				a.Close()
				b.Close()
				close(p.release)
				a.FlushAsync()
				b.FlushAsync()
			})
			ta, tb := preparationView(t, a), preparationView(t, b)
			path := writeTempFile(t, t.TempDir(), "asset.png", []byte("mila-dz-test"))
			// Two decoders run; six batches wait across two windows/instances.
			for range 4 {
				dropPreparation(t, ta, path, path)
				dropPreparation(t, tb, path, path)
			}
			waitForDecoders(t, p, 2)
			dropPreparation(t, ta, path)
			if !strings.Contains(a.Error(), "busy") {
				t.Fatalf("ninth batch should report saturation, got %q", a.Error())
			}
			switch action {
			case "clear":
				a.Clear()
				b.Clear()
			case "replace":
				a.Replace([]dropzone.Item{{ID: "new", Name: "new.txt"}})
				b.Replace(nil)
			case "close":
				a.Close()
				b.Close()
			case "single-file":
				a.Configure(dropzone.Rules{SingleFile: true})
				a.AddCandidates([]dropzone.Candidate{{Name: "new.txt"}})
				b.Clear()
			}
			// Release the two already running operations. Queued batches and
			// the second file of each running batch must never enter decoding.
			p.release <- struct{}{}
			p.release <- struct{}{}
			a.FlushAsync()
			b.FlushAsync()
			if got := p.calls.Load(); got != 2 {
				t.Fatalf("cancellation allowed obsolete decoding: got %d calls", got)
			}
			want := 0
			if action == "replace" || action == "single-file" {
				want = 1
			}
			if a.Len() != want || b.Len() != 0 || a.PendingAsync() || b.PendingAsync() || a.OwnedThumbnailCount() != 0 {
				t.Fatal("obsolete results survived cancellation")
			}
			// Released admission permits are reusable by a fresh selection.
			fresh := dropzone.NewState()
			defer fresh.Close()
			tf := preparationView(t, fresh)
			text := writeTempFile(t, t.TempDir(), "new.txt", []byte("text"))
			dropPreparation(t, tf, text)
			fresh.FlushAsync()
			if fresh.Len() != 1 || fresh.Error() != "" {
				t.Fatal("canceled work did not release admission capacity")
			}
		})
	}
}

func TestPreparationAdoptsInInputOrder(t *testing.T) {
	for _, tc := range []struct {
		name   string
		single bool
		reject bool
		want   []string
	}{
		{name: "first fills available room", want: []string{"cover.png"}},
		{name: "latest valid replacement", single: true, want: []string{"cover.png", "scan.jpg"}},
		{name: "rejected replacement leaves earlier selection", single: true, reject: true, want: []string{"cover.png"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := blockPreparation(t)
			p.secondStarted, p.secondRelease = make(chan struct{}), make(chan struct{})
			releaseSecond := sync.OnceFunc(func() { close(p.secondRelease) })
			s := dropzone.NewState()
			t.Cleanup(func() {
				s.Close()
				close(p.release)
				releaseSecond()
				s.FlushAsync()
			})
			var adopted []string
			accept := ui.NewSignal("image/*")
			view := testkit.New(t, func() {
				dropzone.View(s, dropzone.Options{
					Label: prop.Str("Attachments"), Accept: accept.Get, SingleFile: prop.Flag(tc.single), MaxFiles: func() int { return 1 },
					OnChange: func(items []dropzone.ItemSummary) { adopted = append(adopted, items[0].Name) },
				})
			}, testkit.WithSize(640, 480), testkit.WithReduceMotion(true))
			view.SetLocale("en")
			view.Frame()
			dir := t.TempDir()
			dropPreparation(t, view, writeTempFile(t, dir, "cover.png", []byte("mila-dz-test")))
			waitForDecoders(t, p, 1)
			dropPreparation(t, view, writeTempFile(t, dir, "scan.jpg", []byte("mila-dz-test-second")))
			select {
			case <-p.secondStarted:
			case <-time.After(3 * time.Second):
				t.Fatal("second batch did not reach decoder")
			}
			if tc.reject {
				accept.Set(".png")
			}
			// Release the second decoder after DropFiles finishes its frames so
			// only background completion can request this next frame.
			releaseSecond()
			testkit.WaitUntil(t, nil, 3*time.Second, view.FrameRequested)
			view.Frame()
			if len(adopted) != 0 || s.Error() != "" {
				t.Fatalf("applied selection %v or error %q before the first batch was ready", adopted, s.Error())
			}
			p.release <- struct{}{}
			s.FlushAsync()
			if !slices.Equal(adopted, tc.want) || s.Len() != 1 || s.Items()[0].Name != tc.want[len(tc.want)-1] || s.PendingAsync() {
				t.Fatalf("adopted %v with final selection %+v, want %v", adopted, s.Items(), tc.want)
			}
			if wantsError := tc.reject || !tc.single; (s.Error() != "") != wantsError {
				t.Fatalf("error after adopting in order = %q; want error: %t", s.Error(), wantsError)
			}
		})
	}
}

func TestPreparationRejectsOversizedInputBeforeStartingWork(t *testing.T) {
	s := dropzone.NewState()
	defer s.Close()
	tt := preparationView(t, s)
	paths := make([]string, 129)
	for i := range paths {
		paths[i] = "asset.png"
	}
	dropPreparation(t, tt, paths...)
	if s.PendingAsync() || !strings.Contains(s.Error(), "busy") {
		t.Fatal("oversized path batch was not refused synchronously")
	}
	s.ClearError()
	if err := tt.Click("Attachments"); err != nil {
		t.Fatal(err)
	}
	// The budget applies before cloning the clipboard payload into a job.
	tt.SetClipboardData(transfer.New(transfer.NewItem(transfer.Bytes(transfer.PNG, make([]byte, (64<<20)+1)))))
	tt.Key(ui.Cmd, ui.KeyV)
	if s.PendingAsync() || !strings.Contains(s.Error(), "busy") {
		t.Fatal("oversized PNG was not refused synchronously")
	}
}

func TestPreparationPreviewBudgetPreservesAttachment(t *testing.T) {
	p := blockPreparation(t)
	p.size = 4096 // RGBA alone fills the budget; encoded bytes need room too.
	close(p.release)
	s := dropzone.NewState()
	defer s.Close()
	tt := preparationView(t, s)
	path := writeTempFile(t, t.TempDir(), "large.png", []byte("mila-dz-test"))
	dropPreparation(t, tt, path)
	s.FlushAsync()
	if s.Len() != 1 || s.Error() != "" || s.OwnedThumbnailCount() != 0 || p.decoded.Load() != 0 {
		t.Fatal("preview budget must skip decoding while preserving the attachment")
	}
}

func TestPreparationSkipsPreviewsRejectedByValidation(t *testing.T) {
	p := blockPreparation(t)
	close(p.release)
	for _, o := range []dropzone.Options{{Accept: prop.Str(".pdf")}, {MaxSize: func() int64 { return 1 }}} {
		s := dropzone.NewState()
		func() {
			defer s.Close()
			o.Label = prop.Str("Attachments")
			tt := testkit.New(t, func() {
				dropzone.View(s, o)
			}, testkit.WithSize(640, 480), testkit.WithReduceMotion(true))
			path := writeTempFile(t, t.TempDir(), "invalid.png", []byte("mila-dz-test"))
			dropPreparation(t, tt, path)
			s.FlushAsync()
			if p.calls.Load() != 0 || s.OwnedThumbnailCount() != 0 {
				t.Fatal("validation-rejected image entered the decoder")
			}
			if prop.ReadText(o.Accept) != "" && (s.Len() != 0 || s.Error() == "") {
				t.Fatal("type rejection was lost")
			}
			if o.MaxSize != nil && o.MaxSize() > 0 && (s.Len() != 1 || s.Items()[0].Status != dropzone.StatusFailed) {
				t.Fatal("size failure row was lost")
			}
		}()
	}
}

func TestImperativeIngestionSkipsPreviewsForOversizedFiles(t *testing.T) {
	p := blockPreparation(t)
	close(p.release)
	path := writeTempFile(t, t.TempDir(), "oversized.png", []byte("mila-dz-test"))
	for _, source := range []string{"path", "candidate"} {
		t.Run(source, func(t *testing.T) {
			s := dropzone.NewState()
			defer s.Close()
			s.Configure(dropzone.Rules{MaxSize: 1})
			var added []dropzone.Item
			if source == "path" {
				added = s.AddPaths([]string{path})
			} else {
				added = s.AddCandidates([]dropzone.Candidate{{Path: path, Size: 12}})
			}
			if len(added) != 1 || added[0].Status != dropzone.StatusFailed || added[0].Thumbnail != nil || p.calls.Load() != 0 {
				t.Fatalf("oversized %s entered preview decoding: added=%+v decodes=%d", source, added, p.calls.Load())
			}
		})
	}
}

func TestPickedPathsBudgetBeforeDecode(t *testing.T) {
	p := blockPreparation(t)
	close(p.release)
	dir := t.TempDir()
	s := dropzone.NewState()
	defer s.Close()
	s.Configure(dropzone.Rules{MaxFiles: 2, Accept: ".png"})
	first := writeTempFile(t, dir, "first.png", []byte("mila-dz-test"))
	second := writeTempFile(t, dir, "second.png", []byte("mila-dz-test"))
	extra := writeTempFile(t, dir, "extra.png", []byte("mila-dz-test"))
	if len(s.AddPaths([]string{first})) != 1 || p.decoded.Load() != 1 {
		t.Fatal("failed to seed existing preview")
	}
	var counts []int
	applied := func(rows []dropzone.ItemSummary) { counts = append(counts, len(rows)) }
	if !s.EnqueuePaths(nil, []string{first, second, second, extra}, dropzone.BatchOptions{OnApplied: applied}) || !s.FlushAsync() {
		t.Fatal("failed to deliver a partially accepted batch")
	}
	if !slices.Equal(counts, []int{1}) || s.Len() != 2 || s.Items()[1].Path != second || s.Error() == "" || s.OwnedThumbnailCount() != 2 || p.decoded.Load() != 2 {
		t.Fatalf("one free slot: counts %v items %v error %q decodes %d", counts, s.Summaries(), s.Error(), p.decoded.Load())
	}
	if !s.EnqueuePaths(nil, []string{extra}, dropzone.BatchOptions{OnApplied: applied}) || !s.FlushAsync() || !slices.Equal(counts, []int{1, 0}) || p.decoded.Load() != 2 || s.Error() == "" {
		t.Fatalf("full selection: counts %v error %q decodes %d", counts, s.Error(), p.decoded.Load())
	}
	s.Clear()
	p.size = 4096
	if !s.EnqueuePaths(nil, []string{second}, dropzone.BatchOptions{OnApplied: applied}) || !s.FlushAsync() || !slices.Equal(counts, []int{1, 0, 1}) || p.decoded.Load() != 2 || s.Len() != 1 || s.OwnedThumbnailCount() != 0 {
		t.Fatal("byte budget must omit a costly preview without losing its row")
	}
}

func TestPickedPathsCancelIsLocalToRequest(t *testing.T) {
	p := blockPreparation(t)
	release := sync.OnceFunc(func() { close(p.release) })
	s := dropzone.NewState()
	defer func() { release(); s.Close(); s.FlushAsync() }()
	dir := t.TempDir()
	a := writeTempFile(t, dir, "first.png", []byte("mila-dz-test"))
	b := writeTempFile(t, dir, "second.png", []byte("mila-dz-test"))
	c := writeTempFile(t, dir, "other.txt", []byte("other"))
	done := make(chan struct{})
	unexpected := func([]dropzone.ItemSummary) { t.Error("obsolete picker delivered") }
	if !s.EnqueuePaths(nil, []string{a, b}, dropzone.BatchOptions{Done: done, OnApplied: unexpected}) {
		t.Fatal("picker refused")
	}
	waitForDecoders(t, p, 1)
	received := 0
	if !s.EnqueuePaths(nil, []string{c}, dropzone.BatchOptions{OnApplied: func(rows []dropzone.ItemSummary) { received += len(rows) }}) {
		t.Fatal("second picker refused")
	}
	close(done)
	release()
	s.FlushAsync()
	if p.calls.Load() != 1 || p.decoded.Load() != 0 || s.PendingAsync() || s.Len() != 1 || s.Items()[0].Path != c || received != 1 || s.Error() != "" || s.OwnedThumbnailCount() != 0 {
		t.Fatalf("cancellation affected queue: %v calls=%d decodes=%d received=%d", s.Summaries(), p.calls.Load(), p.decoded.Load(), received)
	}
	if s.EnqueuePaths(nil, []string{a}, dropzone.BatchOptions{Done: done, OnApplied: unexpected}) || s.PendingAsync() {
		t.Fatal("admitted a canceled request")
	}
}

func TestPickedPathsRevalidateBeforeDelivery(t *testing.T) {
	p := blockPreparation(t)
	close(p.release)
	path := writeTempFile(t, t.TempDir(), "pick.png", []byte("mila-dz-test"))
	s := dropzone.NewState()
	defer s.Close()
	active := false
	current := func() bool { return active }
	count := -1
	applied := func(rows []dropzone.ItemSummary) { count = len(rows) }
	if s.EnqueuePaths(nil, []string{path}, dropzone.BatchOptions{Valid: current, OnApplied: applied}) || s.PendingAsync() {
		t.Fatal("admitted an invalid request")
	}
	active = true
	if !s.EnqueuePaths(nil, []string{path}, dropzone.BatchOptions{Valid: current, OnApplied: applied}) {
		t.Fatal("picker refused")
	}
	active = false
	if s.FlushAsync() || s.Len() != 0 || s.OwnedThumbnailCount() != 0 || count != -1 || s.Error() != "" || p.decoded.Load() != 1 {
		t.Fatal("stale picker delivered its prepared image")
	}
	active = true
	if !s.EnqueuePaths(nil, []string{path}, dropzone.BatchOptions{Valid: current, OnApplied: applied}) {
		t.Fatal("retry refused")
	}
	s.Configure(dropzone.Rules{Accept: ".pdf"})
	if !s.FlushAsync() || count != 0 || s.Len() != 0 || s.OwnedThumbnailCount() != 0 || s.Error() == "" {
		t.Fatal("delivery bypassed current file filter")
	}
}

func TestPasteAdmissionAndReceipts(t *testing.T) {
	st := dropzone.NewState()
	defer st.Close()
	var ctx *ui.Context
	tt := testkit.New(t, func() { ctx = ui.Current() })
	tt.Frame()
	valid := false
	reads := 0
	var receipts [][]dropzone.ItemSummary
	o := dropzone.BatchOptions{
		Valid:     func() bool { return valid },
		OnApplied: func(rows []dropzone.ItemSummary) { receipts = append(receipts, rows) },
	}
	tt.SetClipboardData(transfer.New(transfer.NewItem(transfer.Lazy(transfer.PNG, func() ([]byte, error) {
		reads++
		valid = false
		return []byte("broken"), nil
	}))))
	if got := st.PasteClipboard(ctx, false, o); got != dropzone.PasteNone || reads != 0 {
		t.Fatalf("invalid before read: outcome=%v reads=%d", got, reads)
	}
	valid = true
	if got := st.PasteClipboard(ctx, false, o); got != dropzone.PasteRejected || reads != 1 || st.PendingAsync() {
		t.Fatalf("invalid after read: outcome=%v reads=%d", got, reads)
	}
	valid = true
	tt.SetClipboardData(transfer.New(transfer.NewItem(
		transfer.Bytes(transfer.URIList, []byte(strings.Repeat("file:///a.txt\r\n", 129))),
		transfer.Bytes(transfer.Text, []byte("fallback")),
		transfer.Lazy(transfer.PNG, func() ([]byte, error) {
			t.Error("fell back to PNG after a nonempty file list")
			return nil, nil
		}),
	)))
	if got := st.PasteClipboard(ctx, true, o); got != dropzone.PasteRejected || st.Error() == "" || st.PendingAsync() || len(receipts) != 0 {
		t.Fatalf("oversized list: outcome=%v error=%q receipts=%v", got, st.Error(), receipts)
	}

	st.Configure(dropzone.Rules{Accept: ".txt", MaxSize: 1})
	dir := t.TempDir()
	a := writeTempFile(t, dir, "a.txt", []byte("oversized"))
	b := writeTempFile(t, dir, "b.bin", []byte("b"))
	for _, paths := range [][]string{{b}, {a, b}} {
		data, err := transfer.FileData(paths...)
		if err != nil {
			t.Fatal(err)
		}
		tt.SetClipboardData(data)
		if st.PasteClipboard(ctx, false, o) != dropzone.PasteAdmitted {
			t.Fatal("paths not queued")
		}
	}
	tt.SetClipboardData(transfer.New(transfer.NewItem(transfer.Bytes(transfer.PNG, []byte("broken")))))
	if st.PasteClipboard(ctx, false, o) != dropzone.PasteAdmitted || !st.FlushAsync() {
		t.Fatal("invalid PNG should be refused at delivery")
	}
	if len(receipts) != 3 || len(receipts[0]) != 0 || len(receipts[1]) != 1 || len(receipts[2]) != 0 ||
		receipts[1][0].Path != a || receipts[1][0].Status != dropzone.StatusFailed || st.Error() == "" {
		t.Fatalf("unexpected delivery order or rows: %v error=%q", receipts, st.Error())
	}
	receipts[1][0].Name = "changed"
	if st.Summaries()[0].Name != "a.txt" {
		t.Fatal("receipt aliases the selection")
	}
}

func newClipboardPasteHarness(t *testing.T, locale string) (*dropzone.State, *testkit.Harness, *ui.Context) {
	t.Helper()
	st := dropzone.NewState()
	t.Cleanup(st.Close)
	var ctx *ui.Context
	tt := testkit.New(t, func() {
		ctx = ui.Current()
		ui.Watch(ctx.Locale, func(_, _ string) {
			st.Sync(ctx, dropzone.Options{})
		})
	})
	tt.SetLocale(locale)
	tt.Frame()
	return st, tt, ctx
}

func TestPasteClipboardPNGReadFailure(t *testing.T) {
	rawErr := errors.New("platform-clipboard-backend-failure: 0xdeadbeef")

	t.Run("png-only read failure surfaces localized error and consumes paste", func(t *testing.T) {
		for _, tc := range []struct {
			locale string
			want   string
		}{
			{locale: "en", want: "Could not read clipboard image"},
			{locale: "zh-Hans", want: "无法读取剪贴板图片"},
		} {
			t.Run(tc.locale, func(t *testing.T) {
				st, tt, ctx := newClipboardPasteHarness(t, tc.locale)

				appliedCalls := 0
				reads := 0
				tt.SetClipboardData(transfer.New(transfer.NewItem(transfer.Lazy(transfer.PNG, func() ([]byte, error) {
					reads++
					return nil, rawErr
				}))))

				// HasClipboardAttachment inspects formats only and must never trigger lazy reads.
				if !st.HasClipboardAttachment(ctx, false) || reads != 0 {
					t.Fatalf("HasClipboardAttachment triggered read or missed PNG: reads=%d", reads)
				}

				seq0 := st.ErrorSeq()
				got := st.PasteClipboard(ctx, false, dropzone.BatchOptions{
					OnApplied: func([]dropzone.ItemSummary) { appliedCalls++ },
				})
				if got != dropzone.PasteRejected || reads != 1 {
					t.Fatalf("outcome = %v reads = %d, want PasteRejected and 1", got, reads)
				}
				seq1 := st.ErrorSeq()
				if seq1 <= seq0 {
					t.Fatalf("ErrorSeq did not advance: %d -> %d", seq0, seq1)
				}
				if st.Error() != tc.want {
					t.Fatalf("Error() = %q, want %q", st.Error(), tc.want)
				}
				if strings.Contains(st.Error(), "0xdeadbeef") || strings.Contains(st.Error(), "platform-clipboard") {
					t.Fatalf("Error() leaked raw platform error: %q", st.Error())
				}
				if st.PendingAsync() || st.Len() != 0 || appliedCalls != 0 {
					t.Fatalf("unexpected side effects: pending=%t len=%d applied=%d", st.PendingAsync(), st.Len(), appliedCalls)
				}

				// Consecutive identical read failures still advance ErrorSeq.
				if got := st.PasteClipboard(ctx, false, dropzone.BatchOptions{}); got != dropzone.PasteRejected || st.ErrorSeq() <= seq1 {
					t.Fatalf("repeated read failure: outcome=%v seq=%d->%d", got, seq1, st.ErrorSeq())
				}

				// Built-in error key re-translates cleanly on locale switch.
				nextLocale, nextWant := "zh-Hans", "无法读取剪贴板图片"
				if tc.locale == "zh-Hans" {
					nextLocale, nextWant = "en", "Could not read clipboard image"
				}
				tt.SetLocale(nextLocale)
				tt.Frame()
				if st.Error() != nextWant {
					t.Fatalf("re-translated Error() = %q, want %q", st.Error(), nextWant)
				}
			})
		}
	})

	t.Run("invalidation during lazy read suppresses error", func(t *testing.T) {
		for _, mode := range []string{"done", "valid", "close"} {
			t.Run(mode, func(t *testing.T) {
				st, tt, ctx := newClipboardPasteHarness(t, "en")

				done := make(chan struct{})
				valid := true
				appliedCalls := 0
				o := dropzone.BatchOptions{
					Done:      done,
					Valid:     func() bool { return valid },
					OnApplied: func([]dropzone.ItemSummary) { appliedCalls++ },
				}

				tt.SetClipboardData(transfer.New(transfer.NewItem(transfer.Lazy(transfer.PNG, func() ([]byte, error) {
					switch mode {
					case "done":
						close(done)
					case "valid":
						valid = false
					case "close":
						st.Close()
					}
					return nil, rawErr
				}))))

				seqBefore := st.ErrorSeq()
				got := st.PasteClipboard(ctx, false, o)
				if got != dropzone.PasteRejected {
					t.Fatalf("%s: outcome = %v, want PasteRejected", mode, got)
				}
				if st.Error() != "" || st.ErrorSeq() != seqBefore || st.PendingAsync() || st.Len() != 0 || appliedCalls != 0 {
					t.Fatalf("%s: polluted state err=%q seq=%d->%d pending=%t len=%d applied=%d",
						mode, st.Error(), seqBefore, st.ErrorSeq(), st.PendingAsync(), st.Len(), appliedCalls)
				}
			})
		}
	})

	t.Run("selection replacement during lazy read preserves new selection error", func(t *testing.T) {
		for _, tc := range []struct {
			name    string
			mutate  func(*dropzone.State)
			wantErr string
			wantLen int
		}{
			{
				name: "clear",
				mutate: func(st *dropzone.State) {
					st.Clear()
				},
			},
			{
				name: "replace",
				mutate: func(st *dropzone.State) {
					st.Replace([]dropzone.Item{{ID: "new", Name: "new.txt"}})
				},
				wantLen: 1,
			},
			{
				name: "replace-with-error",
				mutate: func(st *dropzone.State) {
					st.Replace([]dropzone.Item{{ID: "new", Name: "new.txt"}})
					st.SetError("new selection error")
				},
				wantErr: "new selection error",
				wantLen: 1,
			},
		} {
			t.Run(tc.name, func(t *testing.T) {
				st, tt, ctx := newClipboardPasteHarness(t, "en")

				var seqAfterMutate uint64
				appliedCalls := 0
				tt.SetClipboardData(transfer.New(transfer.NewItem(transfer.Lazy(transfer.PNG, func() ([]byte, error) {
					tc.mutate(st)
					seqAfterMutate = st.ErrorSeq()
					return nil, rawErr
				}))))

				got := st.PasteClipboard(ctx, false, dropzone.BatchOptions{
					OnApplied: func([]dropzone.ItemSummary) { appliedCalls++ },
				})
				if got != dropzone.PasteRejected {
					t.Fatalf("%s: outcome = %v, want PasteRejected", tc.name, got)
				}
				if st.Error() != tc.wantErr || st.ErrorSeq() != seqAfterMutate || st.PendingAsync() || st.Len() != tc.wantLen || appliedCalls != 0 {
					t.Fatalf("%s: polluted new selection err=%q (want %q) seq=%d (want %d) pending=%t len=%d (want %d) applied=%d",
						tc.name, st.Error(), tc.wantErr, st.ErrorSeq(), seqAfterMutate, st.PendingAsync(), st.Len(), tc.wantLen, appliedCalls)
				}
			})
		}
	})

	t.Run("empty png without error returns PasteNone silently", func(t *testing.T) {
		st, tt, ctx := newClipboardPasteHarness(t, "en")

		appliedCalls := 0
		tt.SetClipboardData(transfer.New(transfer.NewItem(transfer.Lazy(transfer.PNG, func() ([]byte, error) {
			return nil, nil
		}))))
		seqBefore := st.ErrorSeq()
		got := st.PasteClipboard(ctx, false, dropzone.BatchOptions{
			OnApplied: func([]dropzone.ItemSummary) { appliedCalls++ },
		})
		if got != dropzone.PasteNone || st.Error() != "" || st.ErrorSeq() != seqBefore || st.PendingAsync() || appliedCalls != 0 {
			t.Fatalf("empty PNG: outcome=%v err=%q seq=%d->%d pending=%t applied=%d",
				got, st.Error(), seqBefore, st.ErrorSeq(), st.PendingAsync(), appliedCalls)
		}
	})

	t.Run("allowWithText with text and failing png records error and preserves text fallback", func(t *testing.T) {
		st, tt, ctx := newClipboardPasteHarness(t, "en")

		appliedCalls := 0
		tt.SetClipboardData(transfer.New(transfer.NewItem(
			transfer.Bytes(transfer.Text, []byte("fallback text")),
			transfer.Lazy(transfer.PNG, func() ([]byte, error) {
				return nil, rawErr
			}),
		)))
		seqBefore := st.ErrorSeq()
		got := st.PasteClipboard(ctx, true, dropzone.BatchOptions{
			OnApplied: func([]dropzone.ItemSummary) { appliedCalls++ },
		})
		if got != dropzone.PasteNone {
			t.Fatalf("allowWithText+Text outcome = %v, want PasteNone", got)
		}
		if st.Error() != "Could not read clipboard image" || st.ErrorSeq() <= seqBefore {
			t.Fatalf("allowWithText+Text error=%q seq=%d->%d", st.Error(), seqBefore, st.ErrorSeq())
		}
		if st.PendingAsync() || st.Len() != 0 || appliedCalls != 0 {
			t.Fatalf("allowWithText+Text unexpected side effects: pending=%t len=%d applied=%d", st.PendingAsync(), st.Len(), appliedCalls)
		}

		// Invalidation during lazy read with allowWithText+Text suppresses error and still returns PasteNone.
		st.ClearError()
		valid := true
		seqAfterClear := st.ErrorSeq()
		tt.SetClipboardData(transfer.New(transfer.NewItem(
			transfer.Bytes(transfer.Text, []byte("fallback text")),
			transfer.Lazy(transfer.PNG, func() ([]byte, error) {
				valid = false
				return nil, rawErr
			}),
		)))
		if got := st.PasteClipboard(ctx, true, dropzone.BatchOptions{Valid: func() bool { return valid }}); got != dropzone.PasteNone || st.Error() != "" || st.ErrorSeq() != seqAfterClear {
			t.Fatalf("invalidated allowWithText+Text: outcome=%v err=%q seq=%d->%d", got, st.Error(), seqAfterClear, st.ErrorSeq())
		}

		// Selection replacement during lazy read with allowWithText+Text preserves new selection error and returns PasteNone.
		var seqAfterReplace uint64
		tt.SetClipboardData(transfer.New(transfer.NewItem(
			transfer.Bytes(transfer.Text, []byte("fallback text")),
			transfer.Lazy(transfer.PNG, func() ([]byte, error) {
				st.Replace([]dropzone.Item{{ID: "new", Name: "new.txt"}})
				st.SetError("new selection error")
				seqAfterReplace = st.ErrorSeq()
				return nil, rawErr
			}),
		)))
		if got := st.PasteClipboard(ctx, true, dropzone.BatchOptions{}); got != dropzone.PasteNone || st.Error() != "new selection error" || st.ErrorSeq() != seqAfterReplace {
			t.Fatalf("replaced allowWithText+Text: outcome=%v err=%q seq=%d (want %d)", got, st.Error(), st.ErrorSeq(), seqAfterReplace)
		}
	})

	t.Run("view renders alert on keyboard paste png read failure", func(t *testing.T) {
		st := dropzone.NewState()
		defer st.Close()
		tt := preparationView(t, st)
		if err := tt.Click("Attachments"); err != nil {
			t.Fatal(err)
		}
		tt.SetClipboardData(transfer.New(transfer.NewItem(transfer.Lazy(transfer.PNG, func() ([]byte, error) {
			return nil, rawErr
		}))))
		tt.Key(ui.Cmd, ui.KeyV)
		tt.Frame()
		if st.Error() != "Could not read clipboard image" || !tt.HasText("Could not read clipboard image") {
			t.Fatalf("view did not surface clipboard read error: err=%q", st.Error())
		}
	})

	t.Run("non-png and unselected png clipboards do not report image read error", func(t *testing.T) {
		st, tt, ctx := newClipboardPasteHarness(t, "en")

		seq0 := st.ErrorSeq()

		// Plain text only.
		tt.SetClipboard("plain text")
		if got := st.PasteClipboard(ctx, true, dropzone.BatchOptions{}); got != dropzone.PasteNone || st.Error() != "" || st.ErrorSeq() != seq0 {
			t.Fatalf("plain text: outcome=%v err=%q seq=%d->%d", got, st.Error(), seq0, st.ErrorSeq())
		}

		// Web URI list only.
		tt.SetClipboardData(transfer.New(transfer.NewItem(transfer.Bytes(transfer.URIList, []byte("https://example.com/docs\r\n")))))
		if got := st.PasteClipboard(ctx, true, dropzone.BatchOptions{}); got != dropzone.PasteNone || st.Error() != "" || st.ErrorSeq() != seq0 {
			t.Fatalf("web URI: outcome=%v err=%q seq=%d->%d", got, st.Error(), seq0, st.ErrorSeq())
		}

		// Text + failing PNG when allowWithText is false must neither read PNG nor report error.
		pngReads := 0
		tt.SetClipboardData(transfer.New(transfer.NewItem(
			transfer.Bytes(transfer.Text, []byte("plain text")),
			transfer.Lazy(transfer.PNG, func() ([]byte, error) {
				pngReads++
				return nil, rawErr
			}),
		)))
		if st.HasClipboardAttachment(ctx, false) || pngReads != 0 {
			t.Fatalf("allowWithText=false HasClipboardAttachment: reads=%d", pngReads)
		}
		if got := st.PasteClipboard(ctx, false, dropzone.BatchOptions{}); got != dropzone.PasteNone || pngReads != 0 || st.Error() != "" || st.ErrorSeq() != seq0 {
			t.Fatalf("allowWithText=false with Text+PNG: outcome=%v reads=%d err=%q seq=%d->%d", got, pngReads, st.Error(), seq0, st.ErrorSeq())
		}

		// Non-empty corrupt PNG keeps existing async validation path (distinct message).
		tt.SetClipboardData(transfer.New(transfer.NewItem(transfer.Bytes(transfer.PNG, []byte("not-a-png")))))
		if got := st.PasteClipboard(ctx, false, dropzone.BatchOptions{}); got != dropzone.PasteAdmitted || !st.FlushAsync() {
			t.Fatalf("corrupt PNG did not use async validation path: outcome=%v", got)
		}
		if !strings.Contains(st.Error(), "Clipboard image is invalid") {
			t.Fatalf("corrupt PNG error = %q, want invalid clipboard image notice", st.Error())
		}
	})
}

func TestPNGReceiptDuringReentrantChange(t *testing.T) {
	png := encodeSamplePNG(t, 12, 12, previewColor)
	for _, action := range []string{"keep", "remove", "replace", "clear", "close", "cancel"} {
		t.Run(action, func(t *testing.T) {
			st := dropzone.NewState()
			defer st.Close()
			done := make(chan struct{})
			st.Configure(dropzone.Rules{SingleFile: true, OnChange: func(rows []dropzone.ItemSummary) {
				st.Configure(dropzone.Rules{})
				switch action {
				case "remove":
					st.Remove(rows[0].ID)
				case "replace":
					st.Replace([]dropzone.Item{{ID: rows[0].ID, Name: "new.txt"}})
				case "clear":
					st.Clear()
				case "close":
					st.Close()
				case "cancel":
					close(done)
				}
			}})
			calls := 0
			o := dropzone.BatchOptions{Done: done, OnApplied: func(rows []dropzone.ItemSummary) {
				calls++
				if len(rows) != 1 || !rows[0].HasData || rows[0].Name != "shot.png" || (rows[0].Thumbnail != nil) != (action == "keep") {
					t.Errorf("unexpected receipt: %v", rows)
				}
			}}
			if !st.EnqueuePNGBytes(nil, "shot.png", png, o) || !st.FlushAsync() {
				t.Fatal("PNG delivery failed")
			}
			want := 0
			if action == "keep" || action == "remove" {
				want = 1
			}
			if calls != want {
				t.Fatalf("callbacks=%d want %d", calls, want)
			}
		})
	}
}

func TestCanceledWorkerIsNotPending(t *testing.T) {
	p := blockPreparation(t)
	s := dropzone.NewState()
	defer func() { close(p.release); s.FlushAsync(); s.Close() }()
	path := writeTempFile(t, t.TempDir(), "a.png", []byte("mila-dz-test"))
	if !s.EnqueuePaths(nil, []string{path}, dropzone.BatchOptions{}) {
		t.Fatal("enqueue")
	}
	waitForDecoders(t, p, 1)
	s.Clear()
	if s.PendingAsync() {
		t.Fatal("cleared selection waiting for worker cleanup")
	}
}

func TestReadyBatchesHoldAdmission(t *testing.T) {
	data := solidPNG(t, 2, color.RGBA{A: 255})
	synctest.Test(t, func(t *testing.T) {
		st := dropzone.NewState()
		defer st.Close()
		st.Configure(dropzone.Rules{MaxFiles: 10})
		receipts := 0
		add := func() bool {
			return st.EnqueuePNGBytes(nil, "paste.png", data, dropzone.BatchOptions{OnApplied: func([]dropzone.ItemSummary) { receipts++ }})
		}
		for range 8 {
			if !add() {
				t.Fatal(st.Error())
			}
			synctest.Wait()
		}
		if add() || receipts != 0 {
			t.Fatal("undelivered batches lost their reservations")
		}
		st.FlushAsync()
		if receipts != 8 || st.Len() != 8 || !add() {
			t.Fatalf("receipts=%d files=%d error=%s", receipts, st.Len(), st.Error())
		}
		st.FlushAsync()
	})
}
