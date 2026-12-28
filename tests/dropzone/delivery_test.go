package dropzone_test

import (
	"fmt"
	"image/color"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/dropzone"
)

func TestPNGIntegrityWithoutPreview(t *testing.T) {
	data := encodeSamplePNG(t, 4097, 2, previewColor)
	bad := data[:len(data)-12]
	if _, ok := dropzone.PreparePNGBytes("", bad, "en"); ok {
		t.Error("accepted missing IEND")
	}
	st := dropzone.NewState()
	defer st.Close()
	calls := 0
	st.Configure(dropzone.Rules{OnUpload: func(dropzone.Item, dropzone.UploadAttempt) func() { calls++; return nil }})
	st.EnqueuePNGBytes(nil, "", bad, dropzone.BatchOptions{})
	st.FlushAsync()
	if calls != 0 || st.Len() != 0 || st.Error() == "" {
		t.Fatalf("corrupt image reached selection: uploads=%d rows=%d", calls, st.Len())
	}
}

func TestRevalidateAfterDecoderReplacesSelection(t *testing.T) {
	st := dropzone.NewState()
	defer st.Close()
	st.Configure(dropzone.Rules{MaxFiles: 2})
	next := candidateWithDecoder(t, func() { st.Replace([]dropzone.Item{{ID: "dz-1", Name: "inner.txt"}}) })
	st.AddCandidates([]dropzone.Candidate{{Name: "first.txt"}, next})
	got := st.Summaries()
	if len(got) != 2 || got[0].ID == got[1].ID || got[1].Name != "first.txt" || st.Error() == "" {
		t.Fatalf("selection after decoder: %+v", got)
	}
}

func TestCandidateBytesTakePrecedence(t *testing.T) {
	st := dropzone.NewState()
	defer st.Close()
	calls := 0
	st.Configure(dropzone.Rules{MaxSize: 1, OnUpload: func(dropzone.Item, dropzone.UploadAttempt) func() { calls++; return nil }})
	got := st.AddCandidates([]dropzone.Candidate{{Name: "x.txt", Path: "x.txt", Size: 1, Data: []byte("hello")}})
	if len(got) != 1 || got[0].Size != 5 || got[0].Path != "" || got[0].Status != dropzone.StatusFailed || calls != 0 {
		t.Fatalf("ambiguous source: %+v uploads=%d", got, calls)
	}
}

func TestAddPathsOnlyDecodesAdmittedFiles(t *testing.T) {
	path := writeTempFile(t, t.TempDir(), "file.png", countedPreviewData())
	st := dropzone.NewState()
	defer st.Close()
	st.Configure(dropzone.Rules{MaxFiles: 1})
	for _, want := range []int64{1, 0} {
		before := previewDecodes.Load()
		st.AddPaths([]string{path, path, path})
		if got := previewDecodes.Load() - before; got != want {
			t.Errorf("decoded %d times, want %d", got, want)
		}
	}
}

func TestEditedPNGRefreshesPreparedPreview(t *testing.T) {
	c, ok := dropzone.PreparePNGBytes("", solidPNG(t, 24, color.RGBA{R: 255, A: 255}), "en")
	if !ok {
		t.Fatal("prepare")
	}
	c.Data = solidPNG(t, 24, previewColor)
	st := dropzone.NewState()
	defer st.Close()
	got := st.AddCandidates([]dropzone.Candidate{c})
	checkThumbnailColor(t, got[0].Thumbnail, previewColor)
}

func TestRestoreSkipsImageIO(t *testing.T) {
	data := countedPreviewData()
	rows := []dropzone.Item{{Name: "file.png", Path: writeTempFile(t, t.TempDir(), "file.png", data)}, {Name: "image.png", Data: data, Status: dropzone.StatusFailed}}
	before := previewDecodes.Load()
	st := dropzone.NewStateWithItems(rows)
	defer st.Close()
	st.Replace(rows)
	if got := previewDecodes.Load() - before; got != 0 || st.OwnedThumbnailCount() != 0 {
		t.Fatalf("restore decoded %d images", got)
	}
}

func TestRestoreInterruptedUpload(t *testing.T) {
	st := dropzone.NewState()
	defer st.Close()
	var a dropzone.UploadAttempt
	st.Configure(dropzone.Rules{OnUpload: func(_ dropzone.Item, b dropzone.UploadAttempt) func() { a = b; return nil }})
	st.AddCandidates([]dropzone.Candidate{{Name: "pending.txt"}})
	a.SetProgress(50)
	old := a
	st.Replace(st.Items())
	it := st.Items()[0]
	if old.Complete() || it.Status != dropzone.StatusFailed || it.Progress != 0 || !st.Retry(it.ID) || !a.Active() {
		t.Fatalf("interrupted upload: %+v", it)
	}
}

func TestLiveErrorTranslation(t *testing.T) {
	st := dropzone.NewState()
	defer st.Close()
	var a dropzone.UploadAttempt
	rules := dropzone.Rules{Locale: "en", Accept: ".pdf", MaxSize: 4, OnUpload: func(_ dropzone.Item, b dropzone.UploadAttempt) func() { a = b; return nil }}
	st.Configure(rules)
	st.AddCandidates([]dropzone.Candidate{{Name: "huge.pdf", Size: 5}, {Name: "ok.pdf"}, {Name: "host.pdf", ReadError: "host"}, {Name: "bad.txt"}})
	a.Fail("", true)
	errSeq, annSeq := st.ErrorSeq(), st.AnnounceSeq()
	rules.Locale = "zh-Hans"
	st.Configure(rules)
	rows := st.Items()
	if !strings.Contains(rows[0].Error, "文件") || rows[1].Error != "上传失败" || rows[2].Error != "host" || strings.Contains(st.Error(), "accepted") || st.ErrorSeq() != errSeq || st.AnnounceSeq() != annSeq {
		t.Errorf("translated feedback: %q %+v", st.Error(), rows)
	}
	st.Clear()
	rules.Locale = "en"
	st.Configure(rules)
	st.EnqueuePaths(nil, []string{t.TempDir() + "/missing.pdf"}, dropzone.BatchOptions{})
	rules.Locale = "zh-Hans"
	st.Configure(rules)
	st.FlushAsync()
	if !strings.Contains(st.Announcement(), "无法读取本地文件") {
		t.Error(st.Announcement())
	}
}

func TestChangeSeesCurrentMemo(t *testing.T) {
	st := dropzone.NewState()
	defer st.Close()
	var length *ui.Memo[int]
	tt := testkit.New(t, func() {
		length = ui.NewMemo(st.Len)
		ui.Textf("%d", length)
	})
	tt.Frame()
	st.Configure(dropzone.Rules{OnChange: func(rows []dropzone.ItemSummary) {
		if n := length.Peek(); n != len(rows) {
			t.Errorf("memo length %d, change length %d", n, len(rows))
		}
	}})
	st.AddCandidates([]dropzone.Candidate{{Name: "file"}})
	tt.Frame()
	st.Clear()
}

func TestProgressDoesNotInvalidateUnchangedRows(t *testing.T) {
	st := dropzone.NewState()
	defer st.Close()
	var a dropzone.UploadAttempt
	tt := testkit.New(t, func() {
		dropzone.View(st, dropzone.Options{OnUpload: func(_ dropzone.Item, b dropzone.UploadAttempt) func() { a = b; return nil }})
	})
	st.AddCandidates([]dropzone.Candidate{{Name: "file"}})
	a.SetProgress(20)
	tt.Frame()
	rev := st.Version()
	if !a.SetProgress(10) || st.Version() != rev {
		t.Error("regressive progress invalidated state")
	}
	st.StashSelection()
	st.Replace(make([]dropzone.Item, 30))
	tt.Frame()
	if alloc := testing.AllocsPerRun(10, func() { a.SetProgress(20); ui.Flush() }); alloc > 1 {
		t.Errorf("unchanged progress allocated %.0f times", alloc)
	}
}

func BenchmarkUploadProgress(b *testing.B) {
	for _, n := range []int{5, 100} {
		for _, stash := range []bool{false, true} {
			b.Run(fmt.Sprintf("rows=%d/stashed=%t", n, stash), func(b *testing.B) {
				st := dropzone.NewState()
				defer st.Close()
				var a dropzone.UploadAttempt
				tt := testkit.New(b, func() {
					dropzone.View(st, dropzone.Options{MaxFiles: func() int { return n }, OnUpload: func(_ dropzone.Item, x dropzone.UploadAttempt) func() { a = x; return nil }})
				})
				if !stash {
					st.Replace(make([]dropzone.Item, n-1))
				}
				st.AddCandidates([]dropzone.Candidate{{Name: "file"}})
				if stash {
					st.StashSelection()
					st.Replace(make([]dropzone.Item, n))
				}
				tt.Frame()
				b.ReportAllocs()
				b.ResetTimer()
				for i := range b.N {
					a.SetProgress(100 * float32(i+1) / float32(b.N))
					ui.Flush()
				}
			})
		}
	}
}

func TestTranslateSelectionOnce(t *testing.T) {
	for _, restore := range []bool{false, true} {
		st := dropzone.NewState()
		defer st.Close()
		rules := dropzone.Rules{Locale: "en", MaxSize: 1, Accept: ".pdf"}
		st.Configure(rules)
		st.AddCandidates([]dropzone.Candidate{{Name: "a.pdf", Size: 2}, {Name: "b.pdf", Size: 3}, {Name: "c.png"}})
		rules.Locale = "zh-Hans"
		rev := st.Version()
		if restore {
			id := st.StashSelection()
			st.Configure(rules)
			rev = st.Version()
			st.RestoreSelection(id)
		} else {
			st.Configure(rules)
		}
		if n := st.Version() - rev; n != 1 {
			t.Errorf("restore=%v published %d revisions", restore, n)
		}
		for _, r := range st.Items() {
			if r.Error == "" || strings.Contains(r.Error, "larger") {
				t.Errorf("stale row %q", r.Error)
			}
		}
	}
}

func TestSingleFilePublishesOnceWithoutCancellation(t *testing.T) {
	st := dropzone.NewState()
	defer st.Close()
	st.Configure(dropzone.Rules{SingleFile: true})
	before := st.Version()
	st.AddCandidates([]dropzone.Candidate{{Name: "one"}})
	if n := st.Version() - before; n != 1 {
		t.Errorf("published %d revisions", n)
	}
}
