package markdown_test

import (
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/markdown"
)

func mountReaderPages(t *testing.T, state *markdown.State, sources []*ui.Signal[string], options []markdown.MarkdownReaderOptions, extra ...testkit.Option) (*testkit.Harness, *ui.Signal[int]) {
	t.Helper()
	page := ui.NewSignal(0)
	exit := &ui.Transition{Animation: ui.Animation{Duration: 250 * time.Millisecond}, Opacity: true}
	cfg := append([]testkit.Option{testkit.WithSize(480, 320)}, extra...)
	h := testkit.New(t, func() {
		ui.For(func() []int {
			if page.Get() < 0 {
				return nil
			}
			return []int{page.Get()}
		}, func(i int) int { return i }, func(i int) {
			markdown.Reader(state, sources[i], options[i]).Style(ui.Animate(exit), s.Exit(s.Opacity(0)))
		})
	}, cfg...)
	h.SetLocale("en")
	h.SettleFrames(3)
	return h, page
}

func TestReaderReturnsDuringExit(t *testing.T) {
	for _, tc := range []struct {
		name   string
		frames int
	}{{"during exit", 2}, {"before layout", 0}} {
		t.Run(tc.name, func(t *testing.T) {
			var state markdown.State
			src := []*ui.Signal[string]{ui.NewSignal("# First\n\nhit one"), ui.NewSignal("# Second\n\nhit two")}
			opts := markdown.MarkdownReaderOptions{Find: true, TrackHeadings: true, FocusRail: true, Height: 180}
			h, page := mountReaderPages(t, &state, src, []markdown.MarkdownReaderOptions{opts, opts})
			h.MustClick("Find in document")
			h.Type("hit")
			first := state.View()
			page.Set(1)
			h.SettleFrames(tc.frames)
			if !first.Element.Valid() || state.View() == first {
				t.Fatal("expected both readers during exit")
			}
			src[0].Set("# Back\n\nhit hit")
			page.Set(0)
			h.SettleFrames(3)
			src[1].Set("# Late\n\nhit")
			src[0].Set("# Back\n\nhit hit hit")
			h.Advance(time.Second)
			h.SettleFrames(2)
			if state.View() == nil || !state.View().Element.Valid() || !h.HasText("hit hit hit") || state.FindCount() != 3 || state.FindQuery() != "hit" {
				t.Fatalf("return lost the reader: mounted=%t, query=%q, hits=%d, texts=%v", state.View() != nil, state.FindQuery(), state.FindCount(), h.Texts())
			}
			if heads := state.Headings(); len(heads) != 1 || heads[0].Label != "Back" {
				t.Fatalf("headings on return: %+v", heads)
			}
			if _, ok := state.FocusRailBlock(); !ok {
				t.Fatal("no active reading block on return")
			}
			h.Key(0, ui.KeyEscape)
			if state.FindOpen() {
				t.Fatal("Escape did not close find on return")
			}
			h.Key(ui.Cmd, ui.KeyF)
			h.Key(0, ui.KeyEnter)
			if !h.Focused("Find text") || state.FindCurrent() != 2 {
				t.Fatalf("navigation on return: %v", h.Texts())
			}
			page.Set(-1)
			h.Advance(time.Second)
			if _, ok := state.FocusRailBlock(); state.View() != nil || state.FindOpen() || state.FindCount() != 0 || len(state.Headings()) != 0 || ok {
				t.Fatal("reader still active after the last page exited")
			}
		})
	}
}

func TestReaderHandoffDropsOldMarkers(t *testing.T) {
	for _, tc := range []struct {
		name, source, heading string
		track                 bool
	}{
		{"different heading", "# New", "New", true},
		{"no heading", "Body", "", true},
		{"tracking off", "# New", "", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var state markdown.State
			sources := []*ui.Signal[string]{ui.NewSignal("# Old\n\n" + strings.Repeat("old data ", 150)), ui.NewSignal(tc.source)}
			opts := markdown.MarkdownReaderOptions{TrackHeadings: true, FocusRail: true, Height: 180}
			next := opts
			next.TrackHeadings = tc.track
			h, page := mountReaderPages(t, &state, sources, []markdown.MarkdownReaderOptions{opts, next})
			old := state.Headings()
			if len(old) != 1 || old[0].Label != "Old" {
				t.Fatalf("initial headings: %+v", old)
			}
			page.Set(1)
			h.SettleFrames(3)
			for _, phase := range []string{"during exit", "after exit"} {
				heads := state.Headings()
				if tc.heading == "" && len(heads) != 0 || tc.heading != "" && (len(heads) != 1 || heads[0].Label != tc.heading) {
					t.Errorf("%s: headings=%+v, want %q", phase, heads, tc.heading)
				}
				b, ok := state.FocusRailBlock()
				text := "New"
				if tc.source == "Body" {
					text = "Body"
				}
				if bounds := h.MustFind(text); !ok || b.Index != 0 || b.Bottom-b.Top < bounds.H-1 || b.Bottom-b.Top > bounds.H+1 {
					t.Errorf("%s: active block %+v, ok=%v, text height %g", phase, b, ok, bounds.H)
				}
				h.Advance(time.Second)
			}
		})
	}
}

func TestReaderReturnHonorsExplicitClose(t *testing.T) {
	var state markdown.State
	src := []*ui.Signal[string]{ui.NewSignal("hit"), ui.NewSignal("other hit")}
	opts := markdown.MarkdownReaderOptions{Find: true, Height: 180}
	h, page := mountReaderPages(t, &state, src, []markdown.MarkdownReaderOptions{opts, opts})
	h.MustClick("Find in document")
	h.Type("hit")
	page.Set(1)
	h.SettleFrames(2)
	h.Key(0, ui.KeyEscape)
	page.Set(0)
	h.SettleFrames(3)
	if state.FindOpen() || state.FindCount() != 0 || state.FindQuery() != "hit" {
		t.Fatal("return undid Escape")
	}
	state.View().Element.Focus()
	h.Key(ui.Cmd, ui.KeyF)
	page.Set(1)
	h.Advance(time.Second)
	if state.View() == nil || !state.FindOpen() || state.FindCount() != 1 || !h.HasText("other hit") {
		t.Fatalf("second return lost the reader: %v", h.Texts())
	}
}

func TestReaderHandoffIgnoresPendingFindRefresh(t *testing.T) {
	// Compare the host activity of identical replacements. An extra
	// refresh from the previous reader must not re-enter the new host.
	check := func(pending bool) int {
		var state markdown.State
		reads := 0
		opts := markdown.MarkdownReaderOptions{Find: true, Height: 180}
		next := opts
		next.Paused = func() bool { reads++; return false }
		src := []*ui.Signal[string]{ui.NewSignal("hit one"), ui.NewSignal("")}
		h, page := mountReaderPages(t, &state, src, []markdown.MarkdownReaderOptions{opts, next})
		h.MustClick("Find in document")
		h.Type("hit")
		if pending {
			src[0].Set("hit two")
		}
		page.Set(1)
		reads = 0
		h.Frame()
		observed := reads
		src[1].Set("hit hit")
		h.SettleFrames(2)
		if state.FindCount() != 2 {
			t.Fatalf("new reader did not refresh: %v", h.Texts())
		}
		return observed
	}
	if base, withPost := check(false), check(true); base != withPost {
		t.Fatalf("new host reads with pending refresh = %d, without = %d", withPost, base)
	}
}

func TestReaderHandoffReleasesHeadingNavigation(t *testing.T) {
	for _, settled := range []bool{false, true} {
		var state markdown.State
		body := strings.Repeat("Paragraph.\n\n", 40)
		src := []*ui.Signal[string]{ui.NewSignal("# First\n\n" + body + "## Last\n\n" + body), ui.NewSignal("# Second\n\n" + body)}
		opts := markdown.MarkdownReaderOptions{TrackHeadings: true, Height: 180}
		h, page := mountReaderPages(t, &state, src, []markdown.MarkdownReaderOptions{opts, opts}, testkit.WithReduceMotion(settled))
		heads := state.Headings()
		if len(heads) != 2 || !state.ScrollToHeading(heads[1].ID, 0) {
			t.Fatal("could not start heading jump")
		}
		h.Advance(32 * time.Millisecond)
		if settled {
			h.Advance(time.Second)
			if state.NavigationHeading() != heads[1].ID {
				t.Fatalf("heading jump did not settle: %q, y=%g, want %g", state.NavigationHeading(), state.Scroll().Y(), heads[1].Position)
			}
		} else if !state.Scroll().Scrolling() {
			t.Fatal("expected heading glide")
		}
		page.Set(1)
		h.SettleFrames(2)
		if state.NavigationHeading() != "" || state.Scroll().Scrolling() {
			t.Fatal("navigation carried into new page")
		}
	}
}

func TestReaderResetThenUnmountAndRemount(t *testing.T) {
	var state markdown.State
	var ctx *ui.Context
	mounted := ui.NewSignal(true)
	src := ui.NewSignal("# Alpha\n\nhit one\n\n```go\nrun()\n```\n")
	h := testkit.New(t, func() {
		ctx = ui.Current()
		ui.Show(mounted.Get, func() {
			markdown.Reader(&state, src, markdown.MarkdownReaderOptions{
				Height:        220,
				CopySource:    true,
				CopyCode:      true,
				TrackHeadings: true,
				FocusRail:     true,
				Find:          true,
			})
		})
	}, testkit.WithSize(520, 320), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.SettleFrames(3)

	h.MustClick("Copy original Markdown")
	h.MustClick("Find in document")
	h.Type("hit")
	h.Frame()
	if state.View() == nil || !state.FindOpen() || state.FindCount() != 1 || len(state.Headings()) != 1 {
		t.Fatalf("reader did not activate before Reset: view=%v open=%v count=%d heads=%d timers=%d",
			state.View() != nil, state.FindOpen(), state.FindCount(), len(state.Headings()), h.Timers())
	}

	// Reset removes the focused find field. Its queued caret blink can
	// survive removal, but the copy receipt must be cancelled immediately.
	blink, ok := h.NextTimer()
	if !ctx.FocusTakesText() || !ok || h.Timers() != 2 {
		t.Fatalf("expected the find caret and copy receipt before Reset, timers=%d", h.Timers())
	}
	state.Reset()
	state.Reset()
	if ctx.FocusTakesText() {
		t.Fatal("find field still takes text after Reset")
	}
	if next, pending := h.NextTimer(); pending && (h.Timers() != 1 || next != blink) {
		t.Fatalf("expected only the original caret blink due in %v, got %d timers, next in %v", blink, h.Timers(), next)
	}
	if state.View() != nil || state.FindOpen() || state.FindCount() != 0 || len(state.Headings()) != 0 {
		t.Fatalf("Reset left live state: view=%v open=%v count=%d heads=%d timers=%d",
			state.View() != nil, state.FindOpen(), state.FindCount(), len(state.Headings()), h.Timers())
	}

	h.SettleFrames(2)
	h.AssertZeroIdleRepaints(100)
	h.AssertIdle("after Reset")

	mounted.Set(false)
	h.SettleFrames(2)
	mounted.Set(true)
	h.SettleFrames(3)

	if state.View() == nil || len(state.Headings()) != 1 || state.Headings()[0].Label != "Alpha" {
		t.Fatalf("remount after Reset failed: view=%v heads=%+v", state.View() != nil, state.Headings())
	}
	if _, ok := state.FocusRailBlock(); !ok {
		t.Fatal("remount after Reset lost FocusRail tracking")
	}
	state.View().Element.Focus()
	h.Key(ui.Cmd, ui.KeyF)
	h.Frame()
	if !state.FindOpen() || state.FindCount() != 1 {
		t.Fatalf("remount after Reset broke Find: open=%v count=%d", state.FindOpen(), state.FindCount())
	}
}
