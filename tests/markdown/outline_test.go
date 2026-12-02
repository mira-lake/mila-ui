package markdown_test

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	markdownui "github.com/mira-lake/mila-ui/ui/markdown"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestReaderHeadingIdentityReflowAndIsolation(t *testing.T) {
	var a, b markdownui.State
	source := "Introduction.\n\n# 中文 **标题**\n\n" + strings.Repeat("Body wraps and remains selectable. ", 30) + "\n\n### 重复\n\nTail.\n\n## 重复\n\nEnd.\n\n```md\n# false heading\n```\n"
	width := float32(520)
	size := float32(14)
	var heads []markdownui.Heading
	tt := ui.NewTester(func(c *ui.Context) {
		c.DisableAnimations()
		ui.Column(c).Width(width).Children(func() {
			markdownui.MarkdownReader(c.Key("a"), &a, source, markdownui.MarkdownReaderOptions{Height: 180, BodySize: size, TrackHeadings: true})
			markdownui.MarkdownReader(c.Key("b"), &b, "# Separate\n", markdownui.MarkdownReaderOptions{Height: 80, TrackHeadings: true})
		})
		heads = a.Headings(c)
	}, 600, 340)
	tt.Frame()
	tt.Frame()
	if len(heads) != 3 || heads[0].Label != "中文 标题" || heads[1].ID == heads[2].ID {
		t.Fatalf("headings=%+v", heads)
	}
	old := heads[1].Position
	width = 260
	size = 18
	tt.Frame()
	tt.Frame()
	tt.Frame()
	if heads[1].Position <= old {
		t.Fatalf("reflow was not measured: %g <= %g", heads[1].Position, old)
	}
	// Exercise repeated identity navigation through a real input callback.
	source = "# Reordered\n\n" + source
	tt.Frame()
	tt.Frame()
	tt.Frame()
	if len(heads) != 4 || heads[0].Label != "Reordered" {
		t.Fatal(heads)
	}
	if b.Scroll.Y != 0 {
		t.Fatal("reader scroll leaked")
	}
	if tt.FramePending() {
		t.Fatal("idle loop")
	}
	// Original reader still offers native continuous rendered copying.
	r, ok := tt.Find("Reordered")
	if !ok {
		t.Fatal("default native heading missing")
	}
	tt.ClickAt(r.X+4, r.Y+8)
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Key(ui.Cmd, ui.KeyC)
	if !strings.Contains(tt.Clipboard(), "false heading") || !strings.Contains(tt.Clipboard(), "Body wraps") {
		t.Fatalf("continuous selection lost: %q", tt.Clipboard())
	}
	source = "# Replacement\n\nShort.\n"
	tt.Frame()
	tt.Frame()
	tt.Frame()
	if len(heads) != 1 || heads[0].Label != "Replacement" {
		t.Fatal(heads)
	}
}
func TestMeasuredJumpRepeatAndManualInterrupt(t *testing.T) {
	var a markdownui.State
	var heads []markdownui.Heading
	source := "# First\n\n" + strings.Repeat("Selectable body paragraph.\n\n", 50) + "## Last\n\nShort.\n"
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Button(c, "Jump").OnClick(func() {
			if len(heads) > 1 {
				a.ScrollToHeading(c, heads[1].ID, 16)
			}
		})
		markdownui.MarkdownReader(c, &a, source, markdownui.MarkdownReaderOptions{Height: 180, TrackHeadings: true})
		heads = a.Headings(c)
	}, 420, 260)
	tt.Frame()
	tt.Frame()
	if err := tt.Click("Jump"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if a.Scroll.Y < 100 {
		t.Fatal("real measured jump failed")
	}
	end := a.Scroll.Y
	tt.Wheel(150, 110, 0, -160)
	tt.Advance(time.Second)
	if a.Scroll.Y >= end || a.NavigationHeading() != "" {
		t.Fatalf("manual input did not release target: end=%g y=%g pinned=%q", end, a.Scroll.Y, a.NavigationHeading())
	}
	if err := tt.Click("Jump"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if a.Scroll.Y < end-1 {
		t.Fatal("repeat navigation failed")
	}
	tt.Advance(time.Second)
	if tt.FramePending() {
		t.Fatal("jump did not settle")
	}
}

func BenchmarkHeadingScrollSnapshot(b *testing.B) {
	var state markdownui.State
	var source strings.Builder
	for i := 0; i < 120; i++ {
		source.WriteString("## A heading\n\n")
		source.WriteString(strings.Repeat("Long selectable paragraph content. ", 60))
		source.WriteString("\n\n")
	}
	text := source.String()
	var headings []markdownui.Heading
	tt := ui.NewTester(func(c *ui.Context) {
		c.DisableAnimations()
		markdownui.MarkdownReader(c, &state, text, markdownui.MarkdownReaderOptions{Height: 400, TrackHeadings: true})
		headings = state.Headings(c)
	}, 640, 500)
	tt.Frame()
	tt.Frame()
	b.ReportMetric(float64(len(text)), "source-bytes")
	b.ReportMetric(float64(len(headings)), "headings")
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		state.Scroll.Y = float32(i%100) * 30
		tt.Frame()
	}
	if tt.FramePending() {
		b.Fatal("idle frame loop")
	}
}

func BenchmarkScrollToHeading1000(b *testing.B) {
	var state markdownui.State
	source := strings.Repeat("## Heading\n\n", 1000)
	var measure bool
	tt := ui.NewTester(func(c *ui.Context) {
		markdownui.MarkdownReader(c, &state, source, markdownui.MarkdownReaderOptions{
			Height: 160, TrackHeadings: true, ReduceMotion: true,
		})
		if measure {
			measure = false
			headings := state.Headings(c)
			if len(headings) != 1000 {
				b.Fatalf("got %d headings", len(headings))
			}
			id := headings[len(headings)-1].ID
			b.ReportAllocs()
			for b.Loop() {
				if !state.ScrollToHeading(c, id, 0) {
					b.Fatal("last heading unavailable")
				}
			}
		}
	}, 420, 200)
	tt.Frame()
	measure = true
	tt.Frame()
}

func TestReaderHeadingHandlesStayBoundedAcrossSourceEdits(t *testing.T) {
	var state markdownui.State
	var source string
	var headings []markdownui.Heading
	var registered int
	edit := func(rev, count int) {
		var b strings.Builder
		for i := range count {
			fmt.Fprintf(&b, "## Revision %d heading %d\n\nBody paragraph.\n\n", rev, i)
		}
		source = b.String()
	}
	edit(0, 4)
	tt := ui.NewTester(func(c *ui.Context) {
		c.DisableAnimations()
		markdownui.MarkdownReader(c, &state, source, markdownui.MarkdownReaderOptions{TrackHeadings: true})
		headings = state.Headings(c)
		// Read the pinned SDK's window focus registry through reflection.
		registered = reflect.ValueOf(c).Elem().FieldByName("rt").Elem().FieldByName("refs").Len()
	}, 480, 460)
	tt.Frame()
	want := registered
	for rev := 1; rev <= 20; rev++ {
		count := rev%4 + 1
		edit(rev, count)
		tt.Frame()
		if len(headings) != count || headings[0].Label != fmt.Sprintf("Revision %d heading 0", rev) {
			t.Fatalf("revision %d returned headings %+v", rev, headings)
		}
		for i := 1; i < count; i++ {
			if headings[i].Position <= headings[i-1].Position {
				t.Fatalf("revision %d has invalid heading positions: %+v", rev, headings)
			}
		}
		if registered != want {
			t.Fatalf("revision %d registered %d handles, want %d", rev, registered, want)
		}
	}
}

func TestHeadingJumpUsesCommittedLayoutWithoutAllocations(t *testing.T) {
	var state markdownui.State
	const original = "# First\n\n## Destination"
	source := original
	var check func(*ui.Context)
	tt := ui.NewTester(func(c *ui.Context) {
		markdownui.MarkdownReader(c, &state, source, markdownui.MarkdownReaderOptions{
			Height: 80, TrackHeadings: true, ReduceMotion: true,
		})
		if f := check; f != nil {
			check = nil
			f(c)
		}
	}, 400, 200)
	var id string
	check = func(c *ui.Context) {
		headings := state.Headings(c)
		if len(headings) != 2 {
			t.Fatalf("got %d headings", len(headings))
		}
		id = headings[1].ID
		headings[1] = markdownui.Heading{}
		if allocs := testing.AllocsPerRun(100, func() {
			if !state.ScrollToHeading(c, id, 0) {
				t.Fatal("editing a snapshot invalidated the destination")
			}
		}); allocs != 0 {
			t.Errorf("single heading jump allocated %g times", allocs)
		}
		if state.ScrollToHeading(c, "unknown", 0) || state.NavigationHeading() != id {
			t.Error("unknown heading changed the destination")
		}
	}
	tt.Frame()
	source = "# Replaced"
	tt.Frame()
	source = original
	check = func(c *ui.Context) {
		if state.ScrollToHeading(c, id, 0) {
			t.Error("jump used the previous document's layout in the replacement build")
		}
	}
	tt.Frame()
	check = func(c *ui.Context) {
		if !state.ScrollToHeading(c, id, 0) {
			t.Error("committed document refused its destination")
		}
	}
	tt.Frame()
}

func TestReaderRetiresOutlineContentAndReusesHandles(t *testing.T) {
	for _, cause := range []string{"disable", "unmount"} {
		t.Run(cause, func(t *testing.T) {
			var state markdownui.State
			mounted, tracking := true, true
			var headings []markdownui.Heading
			pin := false
			tt := ui.NewTester(func(c *ui.Context) {
				if mounted {
					markdownui.MarkdownReader(c, &state, "# First\n\n## Second", markdownui.MarkdownReaderOptions{
						Height: 100, TrackHeadings: tracking, FocusRail: true, ReduceMotion: true,
					})
				}
				headings = state.Headings(c)
				if pin && len(headings) == 2 {
					pin = false
					state.ScrollToHeading(c, headings[1].ID, 0)
				}
			}, 400, 220)
			tt.Frame()
			if len(headings) != 2 {
				t.Fatalf("initial headings = %v", headings)
			}
			pin = true
			tt.Frame()
			if state.NavigationHeading() != headings[1].ID {
				t.Fatal("could not pin the second heading")
			}
			o := reflect.ValueOf(&state).Elem().FieldByName("outline")
			markers := o.FieldByName("markers")
			slots := markers.Pointer()
			mounted, tracking = cause != "unmount", cause != "disable"
			tt.Frame()
			tt.Frame()
			if o.FieldByName("source").String() != "" || o.FieldByName("revision").String() != "" ||
				o.FieldByName("ready").Bool() || state.NavigationHeading() != "" || len(headings) != 0 || markers.Len() != 0 || markers.Cap() < 2 {
				t.Fatal("retired outline kept its previous document or discarded its slots")
			}
			for m := range 2 {
				slot := markers.Slice(0, 2).Index(m)
				if !slot.FieldByName("heading").IsZero() || slot.FieldByName("handle").IsZero() {
					t.Errorf("retired slot %d kept heading data or lost its handle", m)
				}
			}
			if _, active := state.FocusRailBlock(); cause == "disable" && !active {
				t.Fatal("disabling headings also disabled the focus rail")
			}
			mounted, tracking = true, true
			tt.Frame()
			tt.Frame()
			if len(headings) != 2 || headings[0].Label != "First" || headings[1].Label != "Second" || markers.Pointer() != slots {
				t.Fatalf("resumed outline did not reuse slots for both headings: %v", headings)
			}
		})
	}
}
