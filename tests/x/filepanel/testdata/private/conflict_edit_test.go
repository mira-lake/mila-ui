package filepanel

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestConflictTypingAllocations(t *testing.T) {
	w := newEffectHost(t, "doc.go", false, false)
	w.opts.OnDraftChange = nil
	w.Tester = ui.NewTester(func() { Panel(&w.state, w.data, w.opts) }, 760, 560)
	t.Cleanup(w.Close)
	w.Frame()
	w.ClickAt(w.state.codeHandle.Bounds().Center())
	text := strings.Repeat("line\n", 10000)
	w.Key(ui.Cmd, ui.KeyA)
	w.Type(text)
	w.Frame()
	p := &w.state.save
	q := p.queue
	report := func() { w.opts.reportEdit(p, "doc.go", true, "", w.state.Code.Buffer) }
	plain := testing.AllocsPerRun(10, report)
	q.conflict = &Document{Path: "doc.go", Revision: "2", Content: "R"}
	if got := testing.AllocsPerRun(10, report); got > plain {
		t.Fatalf("report allocations %g, without conflict %g", got, plain)
	}
}
