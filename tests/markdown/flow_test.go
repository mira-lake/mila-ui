package markdown_test

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/markdown"
)

func flowSample(count int) string {
	var b strings.Builder
	for i := 1; i <= count; i++ {
		fmt.Fprintf(&b, "### Section %03d\n\n- Examine the **input**.\n- Compare the expected and observed results.\n\n", i)
		fmt.Fprintf(&b, "```go\ncheck(%d)\n```\n\n", i)
		fmt.Fprintf(&b, "| Key | Result |\n| --- | --- |\n| Entry %03d | Ready |\n\n", i)
	}
	return b.String()
}

func flowReader(t *testing.T, src *ui.Signal[string], o markdown.ReaderOptions) (*ui.Tester, *ui.ScrollState) {
	t.Helper()
	scroll := ui.NewScrollState()
	h := testkit.New(t, func() {
		ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill)).TrackScroll(scroll).Children(func() {
			markdown.Reader(nil, src, o)
		})
	}, testkit.WithSize(740, 620), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	for range 4 {
		h.Frame()
	}
	return h.Tester, scroll
}

func followingFlowReader(t *testing.T, src *ui.Signal[string]) (*ui.Tester, *ui.ScrollState) {
	t.Helper()
	scroll := ui.NewScrollState()
	h := testkit.New(t, func() {
		ui.ScrollView().FollowEnd().Style(s.Width(s.Fill), s.Height(s.Fill)).TrackScroll(scroll).Children(func() {
			markdown.Reader(nil, src, markdown.ReaderOptions{
				HideHeader: true, Flow: &markdown.FlowLayout{}, Streaming: func() bool { return true },
			})
		})
	}, testkit.WithSize(740, 860), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	for range 4 {
		h.Frame()
	}
	return h.Tester, scroll
}

func TestReaderFlowStartsShortTail(t *testing.T) {
	src := ui.NewSignal(flowSample(60))
	tt, scroll := followingFlowReader(t, src)
	before := tt.Stats().Made
	src.Set(src.Peek() + "### Appendix\n\n")
	for range 3 {
		tt.Frame()
	}
	if !tt.HasText("Appendix") || tt.HasText("Section 024") || scroll.MaxY()-scroll.Y() > 1 {
		t.Fatal("lost the end of the windowed document")
	}
	// Starting a heading needs a few nodes. Rebuilding even one of the
	// previous sections with its code and tables takes hundreds.
	if made := tt.Stats().Made - before; made > 80 {
		t.Fatalf("a single heading built %d nodes", made)
	}
}

func TestReaderFlowFollowsBatchedSections(t *testing.T) {
	src := ui.NewSignal(flowSample(60))
	tt, scroll := followingFlowReader(t, src)
	for _, count := range []int{72, 96} {
		before := tt.Stats().Made
		src.Set(flowSample(count))
		tt.Frame()
		last, ok := tt.Find(fmt.Sprintf("Entry %03d", count))
		if !ok || last.Y < 0 || last.Y+last.H > 860 || scroll.MaxY()-scroll.Y() > 1 {
			t.Fatalf("did not follow batch ending at %d", count)
		}
		// A full section has three samples. At this height the last
		// three sections cover the screen and the buffer above it.
		// Mounting a fourth while guessing the new end wastes a layout.
		if made := tt.Stats().Made - before; made > 800 {
			t.Fatalf("batch ending at %d built %d nodes", count, made)
		}
	}
}

func TestReaderFlowReadingInsideGrowingTail(t *testing.T) {
	src := ui.NewSignal(flowSample(60) +
		"### Tail\n\n```\n" + strings.Repeat("line\n", 67) +
		"```\n\n### Still reading\n\n```\n" + strings.Repeat("Next\n", 38))
	tt, scroll := followingFlowReader(t, src)
	scroll.ScrollTo(0, scroll.MaxY()-530)
	for range 3 {
		tt.Frame()
	}
	before, ok := tt.Find("Still reading")
	if !ok || before.Y < 0 || before.Y+before.H > 860 {
		t.Fatal("expected a heading inside the last section")
	}
	for range 12 {
		src.Set(src.Peek() + "one more line\n")
		tt.Frame()
		if now, ok := tt.Find("Still reading"); !ok || math.Abs(float64(now.Y-before.Y)) > 1 {
			t.Fatalf("growing code block displaced the reader from %.1f to %.1f", before.Y, now.Y)
		}
	}
}

func TestReaderFlowCopy(t *testing.T) {
	src := ui.NewSignal(flowSample(96))
	tt, scroll := flowReader(t, src, markdown.ReaderOptions{HideHeader: true, CopyCode: true, Flow: &markdown.FlowLayout{}})
	if tt.HasText("Section 048") || !tt.HasText("Section 001") {
		t.Fatal("expected the beginning and a windowed middle")
	}
	if err := tt.Click("Copy code"); err != nil || tt.Clipboard() != "check(1)\n" {
		t.Fatalf("code copy: %v, %q", err, tt.Clipboard())
	}
	heading, ok := tt.Find("Section 001")
	if !ok {
		t.Fatal("first heading missing")
	}
	at := ui.Point{X: heading.X + 4, Y: heading.Center().Y}
	tt.ClickAt(at)
	tt.Key(ui.Cmd|ui.Shift, ui.KeyC)
	if tt.Clipboard() != src.Peek() {
		t.Fatalf("copy without selection returned %d of %d bytes", len(tt.Clipboard()), len(src.Peek()))
	}
	tt.RightClickAt(at)
	if err := tt.ChooseMenuItem("Copy as Markdown"); err != nil || tt.Clipboard() != src.Peek() {
		t.Fatalf("context menu copy: %v", err)
	}
	tt.ClickAt(at)
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Key(ui.Cmd, ui.KeyC)
	check := func() {
		t.Helper()
		text := tt.Clipboard()
		if strings.Count(text, "Section ") != 96 || !strings.Contains(text, "Entry 048") || !strings.Contains(text, "check(96)") || strings.Contains(text, "```") {
			t.Fatalf("incomplete text: %d sections, %d bytes", strings.Count(text, "Section "), len(text))
		}
	}
	check()
	for _, format := range []transfer.Format{transfer.HTML, transfer.Markdown} {
		data, err := tt.ClipboardData().Read(format)
		if err != nil || !strings.Contains(string(data), "check(48)") {
			t.Fatalf("missing %v copy: %v", format, err)
		}
	}
	tt.Key(ui.Cmd|ui.Shift, ui.KeyC)
	if md := tt.Clipboard(); strings.Count(md, "### Section ") != 96 || !strings.Contains(md, "```go\ncheck(48)") || !strings.Contains(md, "Entry 096") {
		t.Fatalf("selected Markdown has %d sections", strings.Count(md, "### Section "))
	}
	scroll.ScrollTo(0, scroll.MaxY()/2)
	tt.Frame()
	tt.Key(ui.Cmd, ui.KeyC)
	check()
	scroll.ScrollTo(0, 0)
	tt.Frame()
	tt.ClickAt(at)
	tt.Frame()
	if tt.HasText("Section 048") {
		t.Fatal("clearing the selection kept the whole document mounted")
	}
}

func TestReaderFlowDragAcrossSections(t *testing.T) {
	src := ui.NewSignal(flowSample(96))
	tt, scroll := flowReader(t, src, markdown.ReaderOptions{HideHeader: true, Flow: &markdown.FlowLayout{}})
	next, ok := tt.Find("Section 004")
	if !ok {
		t.Fatal("missing next section")
	}
	scroll.ScrollTo(0, next.Y-250)
	for range 3 {
		tt.Frame()
	}
	entry, ok1 := tt.Find("Entry 003")
	next, ok2 := tt.Find("Section 004")
	if !ok1 || !ok2 || entry.Y < 0 || next.Y > 580 {
		t.Fatalf("section boundary missing: %+v %+v", entry, next)
	}
	tt.Drag(ui.Point{X: entry.X + 1, Y: entry.Center().Y}, ui.Point{X: next.X + next.W - 2, Y: next.Center().Y})
	tt.Key(ui.Cmd, ui.KeyC)
	text := tt.Clipboard()
	if !strings.Contains(text, "Entry 003") || !strings.Contains(text, "Section 004") || strings.Contains(text, "Entry 004") {
		t.Fatalf("cross-section copy %q", text)
	}
	tt.Key(ui.Cmd|ui.Shift, ui.KeyC)
	if !strings.Contains(tt.Clipboard(), "### Section 004") {
		t.Fatalf("Markdown copy %q", tt.Clipboard())
	}
	scroll.ScrollTo(0, scroll.MaxY()*0.8)
	for range 3 {
		tt.Frame()
	}
	tt.Key(ui.Cmd, ui.KeyC)
	if tt.Clipboard() != text || tt.HasText("Section 048") {
		t.Fatal("scrolled selection lost or unexpectedly expanded")
	}
}

func TestReaderFlowReplacesDocument(t *testing.T) {
	src := ui.NewSignal(flowSample(60))
	tt, scroll := flowReader(t, src, markdown.ReaderOptions{HideHeader: true, Flow: &markdown.FlowLayout{}})
	full := src.Peek()
	for _, content := range []string{"short **message**", full + "[jump](#section-001)", full + "[^note]\n\n[^note]: note text", full + "[key]: /sample\n\n[link][key]"} {
		src.Set(content)
		for range 3 {
			tt.Frame()
		}
		if content != "short **message**" && !tt.HasText("Section 030") {
			t.Fatal("document-wide semantics lost")
		}
		label := "Section 001"
		if content == "short **message**" {
			label = "short message"
		}
		b, ok := tt.Find(label)
		if !ok || math.Abs(float64(scroll.Y())) > 1 {
			t.Fatal("could not return to single view", label)
		}
		tt.ClickAt(ui.Point{X: b.X + 5, Y: b.Center().Y})
		tt.SetClipboard("")
		tt.Key(ui.Cmd|ui.Shift, ui.KeyC)
		if tt.Clipboard() != content {
			t.Fatalf("fallback copied %d of %d bytes", len(tt.Clipboard()), len(content))
		}
		src.Set(full)
		for range 3 {
			tt.Frame()
		}
		if tt.HasText("Section 030") {
			t.Fatal("return to windowed document failed")
		}
	}
}

func TestReaderFlowRetainedState(t *testing.T) {
	var state markdown.State
	defer state.Reset()
	h := testkit.New(t, func() {
		markdown.Reader(&state, flowSample(48), markdown.ReaderOptions{
			HideHeader: true, Find: true, TrackHeadings: true, Flow: &markdown.FlowLayout{},
		})
	}, testkit.WithSize(740, 620), testkit.WithReduceMotion(true))
	h.Frame()
	state.SetFindOpen(true)
	state.SetFindQuery("Section")
	for range 4 {
		h.Frame()
	}
	if ui.Untrack(state.View) == nil || ui.Untrack(state.FindCount) != 48 || len(ui.Untrack(state.Headings)) != 48 {
		t.Fatalf("retained reader: %d matches, %d headings", ui.Untrack(state.FindCount), len(ui.Untrack(state.Headings)))
	}
}

func TestReaderFlowSelectionDuringAppend(t *testing.T) {
	full := flowSample(96)
	src := ui.NewSignal(flowSample(6))
	tt, _ := flowReader(t, src, markdown.ReaderOptions{HideHeader: true, Flow: &markdown.FlowLayout{}, Streaming: func() bool { return true }})
	b, ok := tt.Find("Section 001")
	if !ok {
		t.Fatal("missing first section")
	}
	start := ui.Point{X: b.X + 1, Y: b.Center().Y}
	tt.Drag(start, ui.Point{X: start.X + 65, Y: start.Y})
	tt.Key(ui.Cmd, ui.KeyC)
	selected := tt.Clipboard()
	src.Set(full)
	tt.Frame()
	tt.SetClipboard("")
	tt.Key(ui.Cmd, ui.KeyC)
	if selected == "" || tt.Clipboard() != selected {
		t.Fatalf("selection across append %q, want %q", tt.Clipboard(), selected)
	}
	tt.ClickAt(start)
	tt.Frame()
	if tt.HasText("Section 048") {
		t.Fatal("reader kept all sections after clearing selection")
	}
}

func TestReaderFlowStopsReveal(t *testing.T) {
	for _, stop := range []string{"pause", "hidden", "reduce-motion"} {
		t.Run(stop, func(t *testing.T) {
			src := ui.NewSignal(flowSample(48))
			live, paused := ui.NewSignal(false), ui.NewSignal(false)
			h := testkit.New(t, func() {
				ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
					markdown.Reader(nil, src, markdown.ReaderOptions{HideHeader: true, Flow: &markdown.FlowLayout{}, Streaming: live.Get, Paused: paused.Get})
				})
			}, testkit.WithSize(740, 620))
			h.Frame()
			h.Frame()
			b := h.MustFind("Section 001")
			h.Drag(ui.Point{X: b.X + 1, Y: b.Center().Y}, ui.Point{X: b.X + 66, Y: b.Center().Y})
			h.Key(ui.Cmd, ui.KeyC)
			selected := h.Clipboard()
			live.Set(true)
			src.Set(src.Peek() + "A last sentence that should appear without delay.")
			h.Frame()
			h.Advance(16 * time.Millisecond)
			if h.Timers() == 0 {
				t.Fatal("no animation in the live tail")
			}
			live.Set(false)
			h.Frame()
			if h.Timers() == 0 {
				t.Fatal("completion cut off the final entrance")
			}
			switch stop {
			case "pause":
				paused.Set(true)
			case "hidden":
				h.SetWindowHidden(true)
			case "reduce-motion":
				h.SetReduceMotion(true)
			}
			h.Frame()
			if h.Timers() != 0 {
				t.Fatalf("tail kept %d timers", h.Timers())
			}
			h.SetWindowHidden(false)
			h.Frame()
			h.SetClipboard("")
			h.Key(ui.Cmd, ui.KeyC)
			if selected == "" || h.Clipboard() != selected {
				t.Fatalf("lost selection %q, got %q", selected, h.Clipboard())
			}
		})
	}
}

func TestReaderFlowMenu(t *testing.T) {
	old, next := flowSample(48), "New document.\n\n"+flowSample(50)
	for _, op := range []string{"live", "append", "disable", "replace", "unmount"} {
		t.Run(op, func(t *testing.T) {
			src := ui.NewSignal(old)
			show, off := ui.NewSignal(true), ui.NewSignal(false)
			var flow markdown.FlowLayout
			var root ui.Element
			h := testkit.New(t, func() {
				ui.ScrollView().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
					ui.Show(show.Get, func() {
						root = markdown.Reader(nil, src, markdown.ReaderOptions{
							HideHeader: true, Flow: &flow,
						}).Disabled(off.Get)
					})
				})
			}, testkit.WithSize(740, 620), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.SettleFrames(4)
			r, ok := h.Find("Section 001")
			if !ok || h.HasText("Section 024") {
				t.Fatal("expected windowed Flow")
			}
			h.SetClipboard("keep")
			h.RightClickAt(r.Center())
			const item = "Copy as Markdown"
			if !slices.Contains(h.Menu(), item) {
				t.Fatal("menu missing")
			}
			want := "keep"
			switch op {
			case "live":
				want = old
			case "append":
				want = old + "Tail.\n"
				src.Set(want)
			case "disable":
				off.Set(true)
			case "replace":
				src.Set(next)
			case "unmount":
				show.Set(false)
			}
			h.SettleFrames(3)
			if op == "unmount" && root.Valid() {
				t.Fatal("reader still mounted")
			}
			if op == "replace" && !h.HasText("New document.") {
				t.Fatal("replacement not shown")
			}
			if err := h.ChooseMenuItem(item); err != nil && want != "keep" {
				t.Fatal(err)
			}
			if got := h.Clipboard(); got != want {
				t.Errorf("clipboard=%d bytes, old=%t new=%t, want %d bytes",
					len(got), got == old, got == next, len(want))
			}
		})
	}
}
