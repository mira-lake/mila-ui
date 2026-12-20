package markdown_test

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/markdown"
)

func TestReaderFlowFitsTablesAfterPaneResize(t *testing.T) {
	const last = "Review every entry in the final column"
	const table = "| Document | Description | Notes |\n| --- | --- | --- |\n" +
		"| Review the boundary cases | Complete the regional verification steps | " + last + " |\n\n"
	var layout markdown.FlowLayout
	visible := ui.NewSignal(true)
	width := ui.NewSignal(float32(760))
	src := table + flowSample(60)
	h := testkit.New(t, func() {
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			ui.ScrollView().Style(s.Width(width), s.Height(s.Fill)).Children(func() {
				ui.Show(visible, func() {
					markdown.Reader(nil, src, markdown.MarkdownReaderOptions{
						HideHeader: true, Flow: &layout, BodySize: 16,
					})
				})
			})
		})
	}, testkit.WithSize(840, 620))
	h.SettleFrames(6)
	rightColumn := func() float32 {
		t.Helper()
		cell := h.MustAccessByRole(ui.RoleCell, last)
		if cell.Offscreen || cell.Bounds.W <= 0 || cell.Bounds.X+cell.Bounds.W > width.Peek()+1 {
			t.Fatalf("last cell outside %.1f wide pane: %+v", width.Peek(), cell.Bounds)
		}
		return cell.Bounds.X
	}
	wide := rightColumn()
	resize := func(steps ...float32) (float32, int) {
		t.Helper()
		before := h.Stats().Made
		for _, w := range steps {
			width.Set(w)
			h.Frame()
		}
		for i := 0; i < 6 && h.FrameRequested(); i++ {
			h.Frame()
		}
		if h.FrameRequested() {
			t.Fatal("table fit did not settle")
		}
		return rightColumn(), h.Stats().Made - before
	}
	narrow, single := resize(426)
	if narrow >= wide {
		t.Fatalf("columns did not shrink: %.1f to %.1f", wide, narrow)
	}
	again, opening := resize(468, 540, 603, 679, 724, 750, 760)
	back, closing := resize(743, 706, 654, 568, 517, 468, 426)
	if again != wide || back != narrow {
		t.Fatalf("after resize columns at %.1f and %.1f, want %.1f and %.1f", again, back, wide, narrow)
	}
	// The intermediate widths of a moving pane should cost no more than
	// two direct resizes of the same table.
	if made := max(opening, closing); made > 2*single {
		t.Fatalf("moving pane built %d nodes, direct resize built %d", made, single)
	}

	// A virtualized row returns with the same document but a new reader.
	reopen := func(w float32) {
		t.Helper()
		visible.Set(false)
		h.SettleFrames(4)
		if _, ok := h.AccessByRole(ui.RoleCell, last); ok {
			t.Fatal("reader remained visible")
		}
		width.Set(w)
		visible.Set(true)
		h.Frame()
	}
	reopen(426)
	if x := rightColumn(); x != narrow {
		t.Fatalf("first frame after return at %.1f, want %.1f", x, narrow)
	}
	h.AssertBudget("same width after return", testkit.Budget{Made: testkit.Zero}, func() {
		h.SettleFrames(6)
	})
	reopen(760)
	h.SettleFrames(6)
	if x := rightColumn(); x != wide {
		t.Fatalf("pane widened while away: column at %.1f, want %.1f", x, wide)
	}
	reopen(426)
	h.SettleFrames(6)
	if x := rightColumn(); x != narrow {
		t.Fatalf("pane narrowed while away: column at %.1f, want %.1f", x, narrow)
	}
}
