//go:build mila_enhanced

package gallery

import (
	"github.com/egoist/mygo/ui"
	mila "github.com/mira-lake/mila-ui"
	"strings"
	"testing"
	"time"
)

func TestIntegratedWReadingOriginalScrollAndLatest(t *testing.T) {
	for _, width := range []int{1280, 390} {
		d := NewWorkbenchScenesDemo(nil, func(fn func()) { fn() })
		d.Home = false
		d.Pane = mila.WorkbenchConversation
		d.ToolClosed = true
		s := d.Sessions[0]
		history := s.History.State
		history.Window = mila.HistoryWindow{Latest: true, EndLoaded: true, Before: "before"}
		history.Following = true
		var ctx *ui.Context
		tt := ui.NewTester(func(c *ui.Context) { ctx = c; d.View(c) }, width, 844)
		tt.Frame()
		b := history.Scroll.Bounds(ctx)
		if b.H <= 0 {
			t.Fatalf("width %d missing real reader viewport: %+v", width, b)
		}
		tt.Scroll(b.X+b.W-4, b.Y+30, 0, -100)
		tt.Frame()
		if history.Following {
			t.Fatalf("width %d real wheel failed to pause", width)
		}
		if history.Anchor.ID == "" || history.Scroll.ReadAnchor == nil {
			t.Fatalf("width %d missing original anchor", width)
		}
		old := history.Anchor
		tt.Scroll(b.X+b.W-4, b.Y+30, 30, 0)
		tt.Frame()
		if history.Anchor != old {
			t.Fatal("horizontal motion changed anchor")
		}
		history.Latest()
		tt.Frame()
		if !history.Following || history.Scroll.ReadAnchor != nil {
			t.Fatal("latest retained old anchor")
		}
		d.selectSession(1)
		tt.Frame()
		if s.History != d.Sessions[0].History || history.Ref.Session == d.Sessions[1].History.State.Ref.Session {
			t.Fatal("original owner lost")
		}
		d.Close()
	}
}

func TestIntegratedWLocateBindsReplacementBeforeAnchor(t *testing.T) {
	d := NewWorkbenchScenesDemo(nil, func(fn func()) { fn() })
	defer d.Close()
	d.Home = false
	d.Pane = mila.WorkbenchConversation
	d.ToolClosed = true
	s := d.Sessions[0]
	h := s.History.State
	f := s.History.Flow.Flows[0]
	var ctx *ui.Context
	tt := ui.NewTester(func(c *ui.Context) { ctx = c; d.View(c) }, 390, 844)
	tt.Frame()
	stale, _ := h.Locate("stale")
	q, _ := h.Locate("replacement")
	rounds := []mila.MessageRound{{ID: "replacement", Records: []mila.MessageRecord{{Key: "original-body", NativeID: "record-v1", Kind: mila.MessageAssistant, Text: strings.Repeat("原记录，绝不以同文第一处替代。\n\n", 80)}}}}
	if !f.Sync(f.Ref, rounds) {
		t.Fatal("accepted source rejected")
	}
	anchor := mila.HistoryAnchor{ID: "replacement/original-body", Offset: 0}
	if !h.Accept(q, mila.HistoryResult{Window: mila.HistoryWindow{After: "next"}, ResultAnchor: anchor}, "") {
		t.Fatal("current locate rejected")
	}
	if h.Accept(stale, mila.HistoryResult{}, "") {
		t.Fatal("obsolete locate accepted")
	}
	tt.Frame()
	if h.Scroll.ReadAnchor == nil {
		t.Fatal("new handle not pinned")
	}
	row := f.RecordHandle("replacement", "original-body").Bounds(ctx)
	viewport := h.Scroll.Bounds(ctx)
	if row.H <= 0 || row.Y != viewport.Y {
		t.Fatalf("replacement geometry %+v viewport %+v", row, viewport)
	}
}

func TestIntegratedWExplicitAcceptedTailEvent(t *testing.T) {
	d := NewWorkbenchScenesDemo(nil, func(fn func()) { fn() })
	defer d.Close()
	d.Home = false
	d.Pane = mila.WorkbenchConversation
	d.ToolClosed = true
	original := d.Sessions[0]
	original.History.State.Window = mila.HistoryWindow{Latest: true, EndLoaded: true}
	original.History.State.Following = true
	tt := ui.NewTester(d.View, 390, 844)
	tt.Frame()
	flow := original.History.Flow.Flows[0]
	before := flow.Rounds[len(flow.Rounds)-1].Records
	other := d.Sessions[1].History.Flow.Flows[0]
	otherText := other.Rounds[len(other.Rounds)-1].Records[len(other.Rounds[len(other.Rounds)-1].Records)-1].Text
	original.History.Flow.appendBody(flow)
	tt.Frame()
	after := flow.Rounds[len(flow.Rounds)-1].Records
	p := after[len(after)-1]
	if !strings.HasPrefix(p.Text, before[len(before)-1].Text) || !p.Reveal.AppendTail || p.Reveal.Historical || p.Reveal.Revision == "initial" {
		t.Fatal("not an explicit original append")
	}
	if other.Rounds[len(other.Rounds)-1].Records[len(other.Rounds[len(other.Rounds)-1].Records)-1].Text != otherText {
		t.Fatal("other session changed")
	}
	if !tt.FramePending() {
		t.Fatal("visible accepted append has no live motion")
	}
	d.Reading.ReduceMotion = true
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("host reduce motion did not stop the live tail")
	}
	d.Reading.ReduceMotion = false
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("reenable replayed the same accepted event")
	}
}

func TestGalleryWorkingConsumesActiveAndStopFacts(t *testing.T) {
	s := &State{}
	tt := ui.NewTester(func(c *ui.Context) { s.workingMetrics(c) }, 390, 844)
	tt.Frame()
	if !tt.FramePending() {
		t.Fatal("active synthetic Working never sweeps")
	}
	s.WorkingMetrics.Disconnected = true
	tt.Frame()
	// The active-to-quiet face finishes its finite 300ms color transition.
	tt.Advance(350 * time.Millisecond)
	if tt.FramePending() {
		t.Fatal("disconnected Working still animates")
	}
	s.WorkingMetrics.Disconnected = false
	tt.Frame()
	if !tt.FramePending() {
		t.Fatal("active Working not resumed")
	}
	s.WorkingMetrics.Reduced = true
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("reduced Working still animates")
	}
}
