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
	var a, b markdownui.MarkdownState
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
	var a markdownui.MarkdownState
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
	var state markdownui.MarkdownState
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

func TestReaderHeadingHandlesStayBoundedAcrossSourceEdits(t *testing.T) {
	var state markdownui.MarkdownState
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
