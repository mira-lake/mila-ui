package markdown_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	markdownui "github.com/mira-lake/mila-ui/ui/markdown"
)

func TestReaderHeadingIdentityReflowAndIsolation(t *testing.T) {
	var a, b markdownui.State
	initial := "Introduction.\n\n# 中文 **标题**\n\n" + strings.Repeat("Body wraps and remains selectable. ", 30) +
		"\n\n### 重复\n\nTail.\n\n## 重复\n\nEnd.\n\n```md\n# false heading\n```\n"
	sourceSig := ui.NewSignal(initial)
	widthSig := ui.NewSignal[float32](520)
	sizeSig := ui.NewSignal[float32](14)

	h := testkit.New(t, func() {
		ui.Column().Style(s.Dynamic(func() s.Attr { return s.Width(widthSig.Get()) })).Children(func() {
			ui.DynamicOn(sizeSig.Get, func(bodySize float32) {
				markdownui.Reader(&a, sourceSig, markdownui.MarkdownReaderOptions{
					Height:        180,
					BodySize:      bodySize,
					TrackHeadings: true,
				}).Key("a")
			})
			markdownui.Reader(&b, "# Separate\n", markdownui.MarkdownReaderOptions{
				Height:        80,
				TrackHeadings: true,
			}).Key("b")
		})
	}, testkit.WithSize(600, 340), testkit.WithReduceMotion(true))
	h.Frame()
	h.Frame()

	heads := ui.Untrack(a.Headings)
	if len(heads) != 3 || heads[0].Label != "中文 标题" || heads[1].ID == heads[2].ID {
		t.Fatalf("headings=%+v", heads)
	}
	old := heads[1].Position
	widthSig.Set(260)
	sizeSig.Set(18)
	h.Frame()
	h.Frame()
	h.Frame()
	heads = ui.Untrack(a.Headings)
	if heads[1].Position <= old {
		t.Fatalf("reflow was not measured: %g <= %g", heads[1].Position, old)
	}

	sourceSig.Set("# Reordered\n\n" + initial)
	h.Frame()
	h.Frame()
	h.Frame()
	heads = ui.Untrack(a.Headings)
	if len(heads) != 4 || heads[0].Label != "Reordered" {
		t.Fatalf("reordered headings=%+v", heads)
	}
	if ui.Untrack(b.Scroll().Y) != 0 {
		t.Fatal("reader scroll leaked")
	}
	if h.FrameRequested() {
		t.Fatal("idle loop")
	}

	// Original reader still offers native continuous rendered copying.
	r := h.MustFind("Reordered")
	h.ClickAt(ui.Point{X: r.X + 4, Y: r.Y + 8})
	h.Key(ui.Cmd, ui.KeyA)
	h.Key(ui.Cmd, ui.KeyC)
	if !strings.Contains(h.Clipboard(), "false heading") || !strings.Contains(h.Clipboard(), "Body wraps") {
		t.Fatalf("continuous selection lost: %q", h.Clipboard())
	}

	sourceSig.Set("# Replacement\n\nShort.\n")
	h.Frame()
	h.Frame()
	h.Frame()
	heads = ui.Untrack(a.Headings)
	if len(heads) != 1 || heads[0].Label != "Replacement" {
		t.Fatalf("replacement headings=%+v", heads)
	}
}

func TestMeasuredJumpRepeatAndManualInterrupt(t *testing.T) {
	var a markdownui.State
	source := "# First\n\n" + strings.Repeat("Selectable body paragraph.\n\n", 50) + "## Last\n\nShort.\n"

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill)).Children(func() {
			ui.Button("Jump").OnClick(func() {
				heads := ui.Untrack(a.Headings)
				if len(heads) > 1 {
					a.ScrollToHeading(heads[1].ID, 16)
				}
			})
			markdownui.Reader(&a, source, markdownui.MarkdownReaderOptions{Height: 180, TrackHeadings: true})
		})
	}, testkit.WithSize(420, 260))
	h.Frame()
	h.Frame()

	h.MustClick("Jump")
	h.Advance(time.Second)
	if ui.Untrack(a.Scroll().Y) < 100 {
		t.Fatalf("real measured jump failed: y=%g", ui.Untrack(a.Scroll().Y))
	}
	end := ui.Untrack(a.Scroll().Y)
	h.Wheel(ui.Point{X: 150, Y: 110}, 0, -160, false, 0)
	h.Advance(time.Second)
	if ui.Untrack(a.Scroll().Y) >= end || ui.Untrack(a.NavigationHeading) != "" {
		t.Fatalf("manual input did not release target: end=%g y=%g pinned=%q",
			end, ui.Untrack(a.Scroll().Y), ui.Untrack(a.NavigationHeading))
	}

	h.MustClick("Jump")
	h.Advance(time.Second)
	if ui.Untrack(a.Scroll().Y) < end-1 {
		t.Fatalf("repeat navigation failed: y=%g end=%g", ui.Untrack(a.Scroll().Y), end)
	}
	h.Advance(time.Second)
	if h.FrameRequested() || h.Timers() != 0 {
		t.Fatal("jump did not settle")
	}
}

func BenchmarkHeadingScrollSnapshot(b *testing.B) {
	var state markdownui.State
	var source strings.Builder
	for range 120 {
		source.WriteString("## A heading\n\n")
		source.WriteString(strings.Repeat("Long selectable paragraph content. ", 60))
		source.WriteString("\n\n")
	}
	text := source.String()
	h := testkit.New(b, func() {
		markdownui.Reader(&state, text, markdownui.MarkdownReaderOptions{
			Height:        400,
			TrackHeadings: true,
		})
	}, testkit.WithSize(640, 500), testkit.WithReduceMotion(true))
	h.Frame()
	h.Frame()
	headings := ui.Untrack(state.Headings)
	b.ReportMetric(float64(len(text)), "source-bytes")
	b.ReportMetric(float64(len(headings)), "headings")
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		state.Scroll().ScrollTo(0, float32(i%100)*30)
		h.Frame()
	}
	if h.FrameRequested() {
		b.Fatal("idle frame loop")
	}
}

func BenchmarkScrollToHeading1000(b *testing.B) {
	var state markdownui.State
	source := strings.Repeat("## Heading\n\n", 1000)
	h := testkit.New(b, func() {
		markdownui.Reader(&state, source, markdownui.MarkdownReaderOptions{
			Height:        160,
			TrackHeadings: true,
		})
	}, testkit.WithSize(420, 200), testkit.WithReduceMotion(true))
	h.Frame()
	h.Frame()
	headings := ui.Untrack(state.Headings)
	if len(headings) != 1000 {
		b.Fatalf("got %d headings", len(headings))
	}
	id := headings[len(headings)-1].ID
	b.ReportAllocs()
	for b.Loop() {
		if !state.ScrollToHeading(id, 0) {
			b.Fatal("last heading unavailable")
		}
	}
}

func TestReaderHeadingEditsStayConsistentAndMonotonic(t *testing.T) {
	var state markdownui.State
	edit := func(rev, count int) string {
		var b strings.Builder
		for i := range count {
			fmt.Fprintf(&b, "## Revision %d heading %d\n\nBody paragraph.\n\n", rev, i)
		}
		return b.String()
	}
	sourceSig := ui.NewSignal(edit(0, 4))
	h := testkit.New(t, func() {
		markdownui.Reader(&state, sourceSig, markdownui.MarkdownReaderOptions{
			TrackHeadings: true,
		})
	}, testkit.WithSize(480, 460), testkit.WithReduceMotion(true))
	h.Frame()
	h.Frame()

	for rev := 1; rev <= 20; rev++ {
		count := rev%4 + 1
		sourceSig.Set(edit(rev, count))
		h.Frame()
		h.Frame()
		headings := ui.Untrack(state.Headings)
		if len(headings) != count || headings[0].Label != fmt.Sprintf("Revision %d heading 0", rev) {
			t.Fatalf("revision %d returned headings %+v", rev, headings)
		}
		for i := 1; i < count; i++ {
			if headings[i].Position <= headings[i-1].Position {
				t.Fatalf("revision %d has invalid heading positions: %+v", rev, headings)
			}
		}
	}
}

func TestHeadingJumpUsesCommittedLayoutWithoutAllocations(t *testing.T) {
	var state markdownui.State
	const original = "# First\n\n## Destination"
	sourceSig := ui.NewSignal(original)

	h := testkit.New(t, func() {
		markdownui.Reader(&state, sourceSig, markdownui.MarkdownReaderOptions{
			Height:        80,
			TrackHeadings: true,
		})
	}, testkit.WithSize(400, 200), testkit.WithReduceMotion(true))
	h.Frame()
	h.Frame()

	headings := ui.Untrack(state.Headings)
	if len(headings) != 2 {
		t.Fatalf("got %d headings", len(headings))
	}
	id := headings[1].ID
	headings[1] = markdownui.Heading{}
	if allocs := testing.AllocsPerRun(100, func() {
		if !state.ScrollToHeading(id, 0) {
			t.Fatal("editing a snapshot invalidated the destination")
		}
	}); allocs != 0 {
		t.Errorf("single heading jump allocated %g times", allocs)
	}
	if state.ScrollToHeading("unknown", 0) || ui.Untrack(state.NavigationHeading) != id {
		t.Error("unknown heading changed the destination")
	}

	sourceSig.Set("# Replaced")
	h.Frame()
	h.Frame()
	if state.ScrollToHeading(id, 0) {
		t.Error("jump accepted previous document's heading ID after replacement")
	}
	sourceSig.Set(original)
	h.Frame()
	h.Frame()
	if !state.ScrollToHeading(id, 0) {
		t.Error("committed document refused its destination")
	}
}

func TestReaderRetiresOutlineContentAndResumesCleanly(t *testing.T) {
	for _, cause := range []string{"disable", "unmount"} {
		t.Run(cause, func(t *testing.T) {
			var state markdownui.State
			mountedSig := ui.NewSignal(true)
			trackingSig := ui.NewSignal(true)

			h := testkit.New(t, func() {
				ui.Show(mountedSig.Get, func() {
					ui.DynamicOn(trackingSig.Get, func(track bool) {
						markdownui.Reader(&state, "# First\n\n## Second", markdownui.MarkdownReaderOptions{
							Height:        100,
							TrackHeadings: track,
							FocusRail:     true,
						})
					})
				})
			}, testkit.WithSize(400, 220), testkit.WithReduceMotion(true))
			h.Frame()
			h.Frame()

			headings := ui.Untrack(state.Headings)
			if len(headings) != 2 {
				t.Fatalf("initial headings = %v", headings)
			}
			if !state.ScrollToHeading(headings[1].ID, 0) {
				t.Fatal("could not pin the second heading")
			}
			h.Frame()
			if ui.Untrack(state.NavigationHeading) != headings[1].ID {
				t.Fatalf("pinned = %q, want %q", ui.Untrack(state.NavigationHeading), headings[1].ID)
			}

			mountedSig.Set(cause != "unmount")
			trackingSig.Set(cause != "disable")
			h.Frame()
			h.Frame()
			if ui.Untrack(state.NavigationHeading) != "" || len(ui.Untrack(state.Headings)) != 0 {
				t.Fatalf("retired outline retained headings or pin: heads=%v pin=%q",
					ui.Untrack(state.Headings), ui.Untrack(state.NavigationHeading))
			}
			if _, active := untrack2(state.FocusRailBlock); cause == "disable" && !active {
				t.Fatal("disabling headings also disabled the focus rail")
			}

			mountedSig.Set(true)
			trackingSig.Set(true)
			h.Frame()
			h.Frame()
			headings = ui.Untrack(state.Headings)
			if len(headings) != 2 || headings[0].Label != "First" || headings[1].Label != "Second" {
				t.Fatalf("resumed outline did not restore both headings: %v", headings)
			}
		})
	}
}

func TestMarkdownReaderScrollSettlesWithoutExtraFrameAndReflowsOnWidthChange(t *testing.T) {
	const sections = 24
	doc := strings.Repeat("## Section\n\n"+strings.Repeat("Scrollable prose that wraps when narrowed. ", 18)+"\n\n", sections)
	for _, track := range []bool{false, true} {
		t.Run(fmt.Sprintf("headings=%t", track), func(t *testing.T) {
			var state markdownui.State
			width := ui.NewSignal[float32](520)
			h := testkit.New(t, func() {
				ui.Column().Style(s.Dynamic(func() s.Attr { return s.Width(width.Get()) })).Children(func() {
					markdownui.Reader(&state, doc, markdownui.MarkdownReaderOptions{Height: 200, TrackHeadings: track})
				})
			}, testkit.WithSize(560, 280), testkit.WithReduceMotion(true))
			h.SettleFrames(3)
			if h.FrameRequested() {
				t.Fatal("reader did not settle after initial mount")
			}

			secondHeading := func() float32 {
				t.Helper()
				heads := ui.Untrack(state.Headings)
				if len(heads) != sections || heads[1].Position <= heads[0].Position {
					t.Fatalf("unexpected heading positions: %+v", heads)
				}
				return heads[1].Position
			}
			scroll := func(y float32) {
				t.Helper()
				state.Scroll().ScrollTo(0, y)
				h.Frame()
				if got := ui.Untrack(state.Scroll().Y); got < y-1 || got > y+1 {
					t.Fatalf("scroll to %g reached %g", y, got)
				}
				if h.FrameRequested() {
					t.Fatalf("scroll to %g requested an extra frame", y)
				}
			}
			var before float32
			if track {
				before = secondHeading()
			}
			scroll(90)
			scroll(210)
			if track {
				if after := secondHeading(); after != before {
					t.Fatalf("pure scroll changed heading position from %g to %g", before, after)
				}
				view := ui.Untrack(state.View)
				width.Set(260)
				h.SettleFrames(3)
				if view == nil || ui.Untrack(state.View) != view || h.FrameRequested() {
					t.Fatal("width reflow did not settle in the same native view")
				}
				if after := secondHeading(); after <= before {
					t.Fatalf("narrowing should move the second heading down: before=%g after=%g", before, after)
				}
				return
			}

			for _, hidden := range []bool{false, true} {
				state.SetFocusRail(true)
				h.SettleFrames(3)
				if _, ok := untrack2(state.FocusRailBlock); !ok {
					t.Fatal("enabling FocusRail did not activate block tracking")
				}
				if hidden {
					h.SetWindowHidden(true)
					h.Frame()
				}
				state.SetFocusRail(false)
				h.Frame()
				if hidden {
					h.SetWindowHidden(false)
				}
				h.SettleFrames(2)
				if _, ok := untrack2(state.FocusRailBlock); ok {
					t.Fatalf("FocusRail stayed active after disable (hidden=%t)", hidden)
				}
			}
			scroll(300)
		})
	}
}
