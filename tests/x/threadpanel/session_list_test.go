package threadpanel_test

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/markdown"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/threadpanel"
)

func TestSessionListCanvasReadingPosition(t *testing.T) {
	const count = 10000
	data := make([]int, count)
	for i := range data {
		data[i] = i
	}
	items := ui.NewSignalFunc(data, slices.Equal[[]int])
	visible := ui.NewSignal(true)
	tailHeight := ui.NewSignal(float32(100))
	var state threadpanel.SessionCanvasState
	var mounted, made int
	tt := panelTester(t, func() {
		theme.Adopt(ui.NewSignal(theme.AppearanceDark))
		ui.Show(visible, func() {
			threadpanel.SessionListCanvas(&state, items, func(n int) int { return n }, func(n int) {
				made++
				mounted++
				ui.OnCleanup(func() { mounted-- })
				ui.Text(fmt.Sprintf("message %d", n)).Style(s.Width(s.Fill), s.Height(func() float32 {
					if n == count {
						return tailHeight.Get()
					}
					return float32(70 + n%7*36)
				}))
			}, threadpanel.SessionCanvasOptions{
				MaxWidth: 540, BodyPaddingTop: 24, BodyPaddingBottom: 12, LatestLabel: prop.Str("Latest message"),
				BottomDock: func() { ui.Text("dock").Style(s.Width(s.Fill), s.Height(56)) },
			})
		})
	}, 900, 600)
	settle := func() {
		t.Helper()
		for range 4 {
			tt.Frame()
		}
		if mounted > 20 {
			t.Fatalf("mounted %d messages", mounted)
		}
	}
	find := func(text string) ui.Rect {
		t.Helper()
		box, ok := tt.Find(text)
		if !ok || box.Empty() {
			t.Fatalf("missing %q", text)
		}
		return box
	}
	settle()
	first, dock := find("message 0"), find("dock")
	if first.X != dock.X || first.W != dock.W || first.W != 540 || first.Y != 24 || state.ScrollBounds().W != 900 {
		t.Fatalf("reading column: first=%+v dock=%+v track=%+v", first, dock, state.ScrollBounds())
	}
	if made > 24 || state.ScrollToRow(-1) || state.ScrollToRow(count) || state.ScrollToRowEnd(-1) || state.ScrollToRowEnd(count) {
		t.Fatalf("initial builds=%d or invalid row accepted", made)
	}
	state.FollowLatest()
	settle()
	items.Set(append(data, count))
	settle()
	tailHeight.Set(520)
	settle()
	track := state.ScrollBounds()
	last := find("message 10000")
	if !almostEqual(last.Y+last.H+12, track.Y+track.H, 1) || state.Scroll.Y() != state.Scroll.MaxY() {
		t.Fatalf("latest row=%+v track=%+v at %g/%g", last, track, state.Scroll.Y(), state.Scroll.MaxY())
	}
	if !state.ScrollToRow(4321) {
		t.Fatal("offscreen row not accepted")
	}
	settle()
	anchor := find("message 4321")
	if !almostEqual(anchor.Y, track.Y, 1) {
		t.Fatalf("jump landed at %v, want %v", anchor.Y, track.Y)
	}
	tt.Scroll(track.Center(), 0, 38)
	settle()
	y := find("message 4321").Y
	if !almostEqual(y, track.Y-38, 1) {
		t.Fatalf("wheel left row at %v", y)
	}
	tailHeight.Set(670)
	items.Set(append(items.Peek(), count+1))
	settle()
	if pos := find("message 4321").Y; pos != y {
		t.Fatalf("append moved reader: %v -> %v", y, pos)
	}
	visible.Set(false)
	settle()
	if mounted != 0 || state.ScrollToRow(0) || state.ScrollToRowEnd(0) || !state.ScrollBounds().Empty() || state.AtEnd() {
		t.Fatal("unmounted list retained rows or commands")
	}
	visible.Set(true)
	settle()
	if pos := find("message 4321").Y; !almostEqual(y, pos, 1) {
		t.Fatalf("remount moved row: %v -> %v", y, pos)
	}
	state.ScrollToRow(0)
	settle()
	visible.Set(false)
	settle()
	visible.Set(true)
	settle()
	if pos := find("message 0").Y; pos != first.Y || state.Scroll.Y() != 0 {
		t.Fatalf("remount lost the start of the transcript: %v at %v", pos, state.Scroll.Y())
	}
	if err := tt.Click("Latest message"); err != nil {
		t.Fatal(err)
	}
	settle()
	find("message 10001")
	if !state.AtEnd() || state.Scroll.Y() != state.Scroll.MaxY() || made > 120 {
		t.Fatalf("jump to latest: %v of %v, %d rows built", state.Scroll.Y(), state.Scroll.MaxY(), made)
	}
}

func TestLiveListReplacementKeepsReadingPosition(t *testing.T) {
	values := make([]int, 1024)
	for i := range values {
		values[i] = i
	}
	items := ui.NewSignalFunc(values, slices.Equal[[]int])
	revision := ui.NewSignal(0)
	var state threadpanel.SessionCanvasState
	state.FollowLatest()
	h := panelTester(t, func() {
		theme.Adopt(ui.NewSignal(theme.AppearanceLight))
		ui.DynamicOn(revision.Get, func(int) {
			threadpanel.SessionListCanvas(&state, items, func(i int) int { return i }, func(i int) {
				ui.Text(fmt.Sprintf("row %d", i)).Style(s.Width(s.Fill), s.Height(float32(60+i%5*26)))
			}, threadpanel.SessionCanvasOptions{})
		})
	}, 700, 460)
	settle := func() {
		for range 4 {
			h.Frame()
		}
	}
	settle()
	if !state.AtEnd() {
		t.Fatal("initial list did not follow")
	}
	h.Scroll(state.ScrollBounds().Center(), 0, -4)
	settle()
	foot := func() float32 {
		t.Helper()
		r, ok := h.Find("row 1023")
		if !ok {
			t.Fatal("tail row not visible")
		}
		return r.Y + r.H
	}
	before := foot()
	if state.AtEnd() {
		t.Fatal("reader is still following")
	}
	revision.Set(1)
	settle()
	if state.AtEnd() || !almostEqual(foot(), before, 1) {
		t.Fatal("replacement pulled the list to the end", before, foot())
	}
	if !state.ScrollToRowEnd(555) {
		t.Fatal("footer request failed")
	}
	settle()
	b, ok := h.Find("row 555")
	viewport := state.ScrollBounds()
	if !ok || !almostEqual(b.Y+b.H, viewport.Y+viewport.H, 1) {
		t.Fatalf("footer not aligned %+v in %+v", b, viewport)
	}
}

func TestSessionListCanvasTallRowWheel(t *testing.T) {
	data := make([]int, 10000)
	for i := range data {
		data[i] = i
	}
	var state threadpanel.SessionCanvasState
	state.FollowLatest()
	visible := ui.NewSignal(true)
	tt := panelTester(t, func() {
		theme.Adopt(ui.NewSignal(theme.AppearanceDark))
		ui.Show(visible, func() {
			threadpanel.SessionListCanvas(&state, data, func(i int) int { return i }, func(i int) {
				if i == len(data)-1 {
					ui.Text("Large reply").Style(s.Height(180000))
					ui.Text("Last line")
				} else {
					ui.Text("Short reply").Style(s.Height(124))
				}
			}, threadpanel.SessionCanvasOptions{LatestLabel: prop.Str("Latest")})
		})
	}, 800, 520)
	tail := func() float32 {
		t.Helper()
		for range 4 {
			tt.Frame()
		}
		line, ok := tt.Find("Last line")
		if !ok {
			t.Fatal("last line missing")
		}
		return line.Y
	}
	y := tail()
	tt.SendScroll(state.ScrollBounds().Center(), ui.ScrollEvent{DY: -3})
	tt.Advance(time.Second)
	if got := tail() - y; got != 3 {
		t.Fatalf("small wheel change moved %v DIPs", got)
	}
	if _, ok := tt.Find("Latest"); !ok {
		t.Fatal("rounded offset hid the jump button")
	}
	visible.Set(false)
	tt.Frame()
	visible.Set(true)
	if got := tail() - y; got != 3 {
		t.Fatalf("rounded offset refollowed on return, moved %v DIPs", got)
	}
	tt.SendScroll(state.ScrollBounds().Center(), ui.ScrollEvent{DY: -40})
	tt.Advance(time.Second)
	if got := tail() - y; got != 43 {
		t.Fatalf("wheel moved %v DIPs", got)
	}
	tt.MoveTo(state.ScrollBounds().Center())
	tt.Key(0, ui.KeyPageUp)
	if got := tail() - y; got < 400 || got > 600 {
		t.Fatalf("page up after wheel moved %v DIPs from the end", got)
	}
	tt.Key(0, ui.KeyPageDown)
	if got := tail() - y; got != 43 {
		t.Fatalf("page down did not undo page up, %v DIPs from the end", got)
	}
	if err := tt.Click("Latest"); err != nil || tail() != y {
		t.Fatal("failed to resume following", err)
	}
}

func TestSessionListCanvasLiveReply(t *testing.T) {
	t.Run("existing-link", func(t *testing.T) { testLiveReplyReturn(t, true) })
	t.Run("new-link", func(t *testing.T) { testLiveReplyReturn(t, false) })
}

func testLiveReplyReturn(t *testing.T, linked bool) {
	data := make([]int, 10000)
	for i := range data {
		data[i] = i
	}
	var body strings.Builder
	for i := range 90 {
		fmt.Fprintf(&body, "### Part %d\n\n- Input\n- Output\n\n", i)
		fmt.Fprintf(&body, "```go\n%s```\n\nA paragraph.\n\n", strings.Repeat("step()\n", 2+i%8))
	}
	if linked {
		body.WriteString("[start](#part-0)\n\n")
	}
	var state threadpanel.SessionCanvasState
	state.FollowLatest()
	var flow markdown.FlowLayout
	src := ui.NewSignal(body.String())
	live := ui.NewSignal(false)
	visible := ui.NewSignal(true)
	tt := panelTester(t, func() {
		theme.Adopt(ui.NewSignal(theme.AppearanceDark))
		ui.Show(visible, func() {
			threadpanel.SessionListCanvas(&state, data, func(i int) int { return i }, func(i int) {
				if i == len(data)-1 {
					threadpanel.SessionReply(nil, src, threadpanel.SessionReplyOptions{Flow: &flow, Streaming: live.Get})
				} else {
					ui.Text("Short reply").Style(s.Height(130))
				}
			}, threadpanel.SessionCanvasOptions{})
		})
	}, 840, 680)
	for range 5 {
		tt.Frame()
	}
	tt.SendScroll(state.ScrollBounds().Center(), ui.ScrollEvent{DY: -6400, Precise: true})
	for range 5 {
		tt.Frame()
	}
	var name string
	var y float32
	for _, node := range tt.AccessAll() {
		if node.Role == ui.RoleHeading && node.Bounds.Y > 0 && node.Bounds.Y+node.Bounds.H < 680 {
			name, y = node.Name, node.Bounds.Y
			break
		}
	}
	if name == "" || tt.HasText("Part 45") != linked {
		t.Fatal("missing visible heading or unexpected document layout")
	}
	live.Set(true)
	src.Set(src.Peek() + "[jump](#part-1)\n")
	for frame := range 4 {
		if frame == 2 {
			visible.Set(false)
			tt.Frame()
			visible.Set(true)
		}
		tt.Frame()
		b, ok := tt.Find(name)
		if !ok || math.Abs(float64(b.Y-y)) > 1 {
			t.Fatalf("frame %d: %s moved from %.1f to %v", frame, name, y, b)
		}
	}
}

func TestSessionListCanvasEmptyAndFirstDelivery(t *testing.T) {
	var state threadpanel.SessionCanvasState
	state.FollowLatest()
	items := ui.NewSignalFunc([]int(nil), slices.Equal[[]int])
	tt := panelTester(t, func() {
		theme.Adopt(ui.NewSignal(theme.AppearanceLight))
		threadpanel.SessionListCanvas(&state, items, func(n int) int { return n }, func(n int) {
			ui.Text(fmt.Sprintf("turn %d", n)).Style(s.Height(160))
		}, threadpanel.SessionCanvasOptions{
			FullBleed: true,
			Body:      func() { t.Fatal("list should supply its own body") },
		})
	}, 800, 480)
	tt.Frame()
	if state.ScrollToRow(0) || state.ScrollBounds().Empty() {
		t.Fatal("empty list did not provide an empty reading track")
	}
	items.Set([]int{1, 2, 3, 4, 5})
	tt.Frame()
	tt.Frame()
	last, ok := tt.Find("turn 5")
	track := state.ScrollBounds()
	if !ok || last.Y < track.Y || last.Y+last.H > track.Y+track.H || state.Scroll.Y() != state.Scroll.MaxY() {
		t.Fatalf("first delivery did not follow the end: %v in %v", last, track)
	}
	items.Set(nil)
	tt.Frame()
	if state.ScrollToRow(1) || state.Scroll.MaxY() != 0 || tt.HasText("turn 5") {
		t.Fatal("cleared list retained rows or a scroll range")
	}
}
