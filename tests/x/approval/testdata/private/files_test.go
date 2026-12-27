package approval

import (
	"math"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

func TestDiffStatsSaturateIndependently(t *testing.T) {
	for _, f := range []File{{Added: math.MaxInt}, {Deleted: math.MaxInt}, {Added: math.MaxInt, Deleted: math.MaxInt}} {
		stats := resolveDiffStats(Options{Files: []File{f, {Added: 1, Deleted: 1}, {Added: -1, Deleted: -1}}})()
		if stats.Added != max(f.Added, 1) || stats.Deleted != max(f.Deleted, 1) {
			t.Errorf("stats=%+v for %+v", stats, f)
		}
	}
}

func newFileToolsTest(p *editor.FilePatch) (*ui.Tester, *State) {
	st := &State{mode: ui.NewSignal(fileViewModeDiff), wrap: ui.NewSignal(true)}
	h := ui.NewTester(func() {
		fileTools(ui.Current(), st, File{Name: "item", Patch: p, Text: "source"}, func() bool { return st.mode.Get() == fileViewModeRaw })
	}, 640, 120)
	h.SetLocale("en")
	return h, st
}

func TestFileToolsReadPatchOnActivation(t *testing.T) {
	p := editor.DiffPatch("item", "item", "old", "new")
	h, st := newFileToolsTest(&p)
	defer h.Close()
	// Change the fixture to distinguish a mount-time snapshot from a lazy read.
	p.OldName = "previous"
	if err := h.Click("Copy diff"); err != nil {
		t.Fatal(err)
	}
	if got := h.Clipboard(); got != p.Format() {
		t.Errorf("copy read stale body %q", got)
	}
	r, ok := h.Find("Copy diff")
	if !ok {
		t.Fatal("missing copy button")
	}
	h.Press(r.Center(), 0)
	st.mode.Set(fileViewModeRaw)
	h.Frame()
	h.Release(r.Center())
	if h.Clipboard() == "source" {
		t.Fatal("held copy survived mode change")
	}
}

func BenchmarkFileToolsModeSwitch(b *testing.B) {
	p := editor.DiffPatch("item", "item", "old", strings.Repeat("x", 1<<20))
	h, st := newFileToolsTest(&p)
	defer h.Close()
	b.ReportAllocs()
	for b.Loop() {
		st.mode.Set(fileViewModeRaw)
		h.Frame()
		st.mode.Set(fileViewModeDiff)
		h.Frame()
	}
}
