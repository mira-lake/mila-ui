package markdown_test

import (
	"math"
	"strconv"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown/parser"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	markdownui "github.com/mira-lake/mila-ui/ui/markdown"
)

func TestOutlineFollowsHostRenderer(t *testing.T) {
	var state markdownui.State
	var hiddenID string
	var jumped, jumpedHidden bool
	source := "# Start\n\n> ## Nested\n>\n> Quoted text.\n\n" +
		strings.Repeat("Selectable prose.\n\n", 30) + "## Destination\n\n" +
		strings.Repeat("Remaining prose.\n\n", 10)

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill)).Children(func() {
			ui.Button("Jump to destination").OnClick(func() {
				jumpedHidden = state.ScrollToHeading(hiddenID, 16)
				for _, hd := range ui.Untrack(state.Headings) {
					if hd.Label == "Destination" {
						jumped = state.ScrollToHeading(hd.ID, 16)
					}
				}
			})
			markdownui.Reader(&state, source, markdownui.MarkdownReaderOptions{
				Height:        220,
				TrackHeadings: true,
			}).Key("reader")
		})
	}, testkit.WithSize(500, 300))
	h.Frame()
	h.Frame()

	headings := ui.Untrack(state.Headings)
	if len(headings) != 3 || headings[1].Label != "Nested" || headings[2].Label != "Destination" {
		t.Fatalf("initial headings = %+v", headings)
	}
	nested, destination := headings[1], headings[2]
	hiddenID = nested.ID

	state.Native.Block = func(doc *parser.Document, block int) bool {
		if doc.Block(block).Kind != parser.Quote {
			return false
		}
		ui.Text("Quote omitted")
		return true
	}
	state.Refresh()
	h.Frame()
	h.Frame()
	h.Advance(time.Second)

	if !h.HasText("Quote omitted") || h.HasText("Nested") {
		t.Fatal("host renderer did not replace the blockquote")
	}
	headings = ui.Untrack(state.Headings)
	if len(headings) != 2 || headings[1].ID != destination.ID || headings[1].Label != destination.Label ||
		headings[1].Position >= destination.Position {
		t.Fatalf("headings after replacing the quote = %+v", headings)
	}

	h.MustClick("Jump to destination")
	h.Advance(2 * time.Second)
	if !jumped || jumpedHidden || math.Abs(float64(ui.Untrack(state.Scroll().Y)-(headings[1].Position-16))) > 1 ||
		ui.Untrack(state.NavigationHeading) != destination.ID {
		t.Fatalf("jump missed the destination: y=%g headings=%+v active=%q scrolling=%t",
			ui.Untrack(state.Scroll().Y), headings, ui.Untrack(state.NavigationHeading), ui.Untrack(state.Scroll().Scrolling))
	}

	state.Native.Block = nil
	state.Refresh()
	h.Frame()
	h.Frame()
	h.Advance(time.Second)
	headings = ui.Untrack(state.Headings)
	if len(headings) != 3 || headings[1].ID != nested.ID || headings[2].ID != destination.ID {
		t.Fatalf("headings after restoring the quote = %+v", headings)
	}
	if h.FrameRequested() {
		t.Fatal("outline did not settle")
	}
}

func TestOutlineSettlesAfterZoomAndRemount(t *testing.T) {
	var state markdownui.State
	mountedSig := ui.NewSignal(true)
	hiddenSig := ui.NewSignal(false)

	h := testkit.New(t, func() {
		ui.Show(mountedSig.Get, func() {
			ui.Column().Key("document").Hidden(hiddenSig).Children(func() {
				markdownui.Reader(&state, "# First\n\nReading text.\n\n## Second", markdownui.MarkdownReaderOptions{
					Height:        180,
					TrackHeadings: true,
					Paused:        hiddenSig.Get,
				}).Key("reader")
			})
		})
	}, testkit.WithSize(500, 300))
	h.SetZoom(1.25)
	h.Frame()
	h.Frame()
	headings := ui.Untrack(state.Headings)
	if len(headings) != 2 || headings[1].Position <= 0 || h.FrameRequested() {
		t.Fatalf("zoomed outline did not settle: headings=%+v pending=%t", headings, h.FrameRequested())
	}
	firstID := headings[0].ID

	hiddenSig.Set(true)
	h.Frame()
	h.Frame()
	if len(ui.Untrack(state.Headings)) != 0 || h.FrameRequested() {
		t.Fatalf("hidden outline retained geometry or work: headings=%+v pending=%t",
			ui.Untrack(state.Headings), h.FrameRequested())
	}

	mountedSig.Set(false)
	h.Frame()
	mountedSig.Set(true)
	hiddenSig.Set(false)
	h.Frame()
	h.Frame()
	headings = ui.Untrack(state.Headings)
	if len(headings) != 2 || headings[0].ID != firstID || headings[1].Position <= 0 || h.FrameRequested() {
		t.Fatalf("remounted outline did not settle: headings=%+v pending=%t", headings, h.FrameRequested())
	}
}

func TestOutlineLabelsFollowParserExtensions(t *testing.T) {
	var state markdownui.State
	h := testkit.New(t, func() {
		markdownui.Reader(&state, "# ~~Draft~~", markdownui.MarkdownReaderOptions{
			Height:        180,
			TrackHeadings: true,
		})
	}, testkit.WithSize(500, 300))
	h.Frame()
	h.Frame()
	headings := ui.Untrack(state.Headings)
	if len(headings) != 1 || headings[0].Label != "Draft" {
		t.Fatalf("default heading = %+v", headings)
	}
	id := headings[0].ID

	state.Native.Extensions = parser.ExtTables
	state.Refresh()
	h.Frame()
	h.Frame()
	headings = ui.Untrack(state.Headings)
	if !h.HasText("~~Draft~~") || len(headings) != 1 || headings[0].ID != id || headings[0].Label != "~~Draft~~" {
		t.Fatalf("heading after changing parser extensions = %+v, visible text = %v", headings, h.Texts())
	}
}

func TestOutlineSourceReplacementStopsOldGlide(t *testing.T) {
	var state markdownui.State
	sourceSig := ui.NewSignal("# Original\n\n" + strings.Repeat("Original paragraph.\n\n", 50) +
		"## Destination\n\n" + strings.Repeat("Original tail.\n\n", 10))

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill)).Children(func() {
			ui.Button("Jump").OnClick(func() {
				heads := ui.Untrack(state.Headings)
				if len(heads) != 2 || !state.ScrollToHeading(heads[1].ID, 0) {
					t.Fatal("could not start heading glide")
				}
			})
			markdownui.Reader(&state, sourceSig, markdownui.MarkdownReaderOptions{
				Height:        180,
				TrackHeadings: true,
			}).Key("reader")
		})
	}, testkit.WithSize(450, 300))
	h.Frame()
	h.Frame()

	h.MustClick("Jump")
	h.Advance(32 * time.Millisecond)
	if !ui.Untrack(state.Scroll().Scrolling) {
		t.Fatal("expected an in-flight glide")
	}

	position := ui.Untrack(state.Scroll().Y)
	sourceSig.Set("# Replacement\n\n" + strings.Repeat("Replacement paragraph.\n\n", 70))
	h.Frame()
	h.Advance(time.Second)
	headings := ui.Untrack(state.Headings)
	if math.Abs(float64(ui.Untrack(state.Scroll().Y)-position)) > 1 || ui.Untrack(state.Scroll().Scrolling) ||
		len(headings) != 1 || headings[0].Label != "Replacement" || ui.Untrack(state.NavigationHeading) != "" {
		t.Fatalf("replacement inherited old navigation: y=%g (was %g), headings=%+v, scrolling=%t",
			ui.Untrack(state.Scroll().Y), position, headings, ui.Untrack(state.Scroll().Scrolling))
	}
}

func TestOutlineRejectsNaNOffset(t *testing.T) {
	var state markdownui.State
	const source = "# First\n\n## Second\n"
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill)).Children(func() {
			ui.Button("Jump").OnClick(func() {
				defer func() {
					if failure := recover(); failure != nil {
						t.Errorf("NaN offset panicked: %v", failure)
					}
				}()
				heads := ui.Untrack(state.Headings)
				if state.ScrollToHeading(heads[1].ID, float32(math.NaN())) {
					t.Error("NaN offset accepted")
				}
			})
			markdownui.Reader(&state, source, markdownui.MarkdownReaderOptions{
				Height:        180,
				TrackHeadings: true,
			}).Key("reader")
		})
	}, testkit.WithSize(450, 300))
	h.Frame()
	h.Frame()
	if len(ui.Untrack(state.Headings)) != 2 {
		t.Fatalf("headings = %+v", ui.Untrack(state.Headings))
	}
	h.MustClick("Jump")
}

func TestOutlineTrackingOffRejectsPreviousHeadings(t *testing.T) {
	var state markdownui.State
	trackingSig := ui.NewSignal(true)
	h := testkit.New(t, func() {
		ui.DynamicOn(trackingSig.Get, func(track bool) {
			markdownui.Reader(&state, "# First\n\n## Second\n", markdownui.MarkdownReaderOptions{
				Height:        180,
				TrackHeadings: track,
			})
		})
	}, testkit.WithSize(450, 300))
	h.Frame()
	h.Frame()
	if len(ui.Untrack(state.Headings)) != 2 {
		t.Fatalf("headings = %+v", ui.Untrack(state.Headings))
	}
	trackingSig.Set(false)
	h.Frame()
	if len(ui.Untrack(state.Headings)) != 0 {
		t.Fatalf("tracking disabled, but previous headings were still reported: %+v", ui.Untrack(state.Headings))
	}
	trackingSig.Set(true)
	h.Frame()
	h.Frame()
	if len(ui.Untrack(state.Headings)) != 2 {
		t.Fatalf("resuming tracking did not restore headings: %+v", ui.Untrack(state.Headings))
	}
}

func TestMarkdownDeactivateCancelsHeadingGlideAndFind(t *testing.T) {
	for _, cause := range []string{"hidden route", "unmount", "window hidden"} {
		t.Run(cause, func(t *testing.T) {
			var state markdownui.State
			source := "# First\n\n" + strings.Repeat("Reader paragraph.\n\n", 50) +
				"## Last\n\n" + strings.Repeat("Reader tail.\n\n", 15)
			mountedSig := ui.NewSignal(true)
			hiddenSig := ui.NewSignal(false)

			h := testkit.New(t, func() {
				ui.Column().Style(s.Width(s.Fill)).Children(func() {
					ui.Button("Jump").KeepFocus().OnClick(func() {
						heads := ui.Untrack(state.Headings)
						if len(heads) < 2 || !state.ScrollToHeading(heads[1].ID, 0) {
							t.Fatal("could not start heading glide")
						}
					})
					ui.Show(mountedSig.Get, func() {
						ui.Column().Key("route").Hidden(hiddenSig).Children(func() {
							markdownui.Reader(&state, source, markdownui.MarkdownReaderOptions{
								Find:          true,
								Height:        180,
								TrackHeadings: true,
							}).Key("reader")
						})
					})
				})
			}, testkit.WithSize(500, 340))
			h.SetLocale("zh-Hans")
			h.Frame()
			h.Frame()

			h.MustClick("文内查找")
			h.Type("Reader")
			h.Frame()
			if !h.Focused("查找内容") {
				t.Fatal("expected an active find field")
			}

			h.MustClick("Jump")
			h.Advance(32 * time.Millisecond)
			if !ui.Untrack(state.Scroll().Scrolling) {
				t.Fatal("expected an in-flight glide")
			}

			switch cause {
			case "hidden route":
				hiddenSig.Set(true)
			case "unmount":
				mountedSig.Set(false)
			case "window hidden":
				h.SetWindowHidden(true)
			}
			h.Frame()
			stoppedY := ui.Untrack(state.Scroll().Y)

			mountedSig.Set(true)
			hiddenSig.Set(false)
			h.SetWindowHidden(false)
			h.Frame()
			h.Advance(2 * time.Second)
			if math.Abs(float64(ui.Untrack(state.Scroll().Y)-stoppedY)) > 2 ||
				ui.Untrack(state.Scroll().Scrolling) || ui.Untrack(state.NavigationHeading) != "" {
				t.Fatalf("return inherited old outline navigation: y=%g (stopped %g), target=%q, scrolling=%t",
					ui.Untrack(state.Scroll().Y), stoppedY, ui.Untrack(state.NavigationHeading), ui.Untrack(state.Scroll().Scrolling))
			}
			if _, ok := h.Find("查找内容"); ok {
				t.Fatal("return reopened the previous find field")
			}
		})
	}
}

func TestOutlineOmitsReplacedHeadingAndStopsItsGlide(t *testing.T) {
	var state markdownui.State
	replaced := false
	state.Native.Block = func(doc *parser.Document, i int) bool {
		if !replaced || doc.Block(i).Kind != parser.Heading || doc.Block(i).Level != 2 {
			return false
		}
		ui.Text("Alternative content")
		return true
	}
	source := "# First\n\n" + strings.Repeat("Paragraph.\n\n", 50) +
		"## Destination\n\n" + strings.Repeat("Tail.\n\n", 10)

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill)).Children(func() {
			ui.Button("Jump").OnClick(func() {
				heads := ui.Untrack(state.Headings)
				if len(heads) != 2 || !state.ScrollToHeading(heads[1].ID, 0) {
					t.Fatal("could not start heading glide")
				}
			})
			markdownui.Reader(&state, source, markdownui.MarkdownReaderOptions{
				Height:        180,
				TrackHeadings: true,
			}).Key("reader")
		})
	}, testkit.WithSize(450, 300))
	h.Frame()
	h.Frame()

	h.MustClick("Jump")
	h.Advance(32 * time.Millisecond)
	stoppedY := ui.Untrack(state.Scroll().Y)
	replaced = true
	state.Refresh()
	h.Frame()
	h.Frame()
	h.Advance(2 * time.Second)
	headings := ui.Untrack(state.Headings)
	if len(headings) != 1 || headings[0].Label != "First" ||
		math.Abs(float64(ui.Untrack(state.Scroll().Y)-stoppedY)) > 2 ||
		ui.Untrack(state.Scroll().Scrolling) || ui.Untrack(state.NavigationHeading) != "" {
		t.Fatalf("outline kept a replaced heading or its glide: headings=%+v, y=%g (stopped %g)",
			headings, ui.Untrack(state.Scroll().Y), stoppedY)
	}
}

func TestOutlineNestedDuplicates(t *testing.T) {
	var state markdownui.State
	const source = "# 重复\n\n> ## 重复\n\n### 重复\n\n# Hidden"
	state.Native.Block = func(doc *parser.Document, i int) bool {
		b := doc.Block(i)
		return b.Kind == parser.Heading && b.Start == strings.Index(source, "# Hidden")
	}
	h := testkit.New(t, func() {
		markdownui.Reader(&state, source, markdownui.MarkdownReaderOptions{Height: 100, TrackHeadings: true})
	}, testkit.WithSize(440, 260), testkit.WithReduceMotion(true))
	h.SettleFrames(3)
	heads := ui.Untrack(state.Headings)
	if len(heads) != 3 {
		t.Fatalf("rendered headings = %+v", heads)
	}
	revision, _, ok := strings.Cut(heads[0].ID, ":")
	if !ok || revision == "" {
		t.Fatalf("missing revision in %q", heads[0].ID)
	}
	for i, prefix := range []string{"# 重复", "## 重复", "### 重复"} {
		want := revision + ":" + strconv.Itoa(strings.Index(source, prefix))
		got := heads[i]
		if got.ID != want || got.Label != "重复" || got.Level != i+1 || (i > 0 && got.Position <= heads[i-1].Position) {
			t.Fatalf("heading %d, want ID %q, got %+v", i, want, heads)
		}
		if !state.ScrollToHeading(want, 0) || ui.Untrack(state.NavigationHeading) != want {
			t.Fatalf("could not navigate to %q", want)
		}
		h.Frame()
	}
}

func TestOutlineJumpWithBalancedReflow(t *testing.T) {
	var st markdownui.State
	shift := ui.NewSignal(float32(0))
	st.Native.Block = func(d *parser.Document, i int) bool {
		if d.Block(i).Kind != parser.Paragraph {
			return false
		}
		ui.Box().Style(s.Dynamic(func() s.Attr {
			h := shift.Get()
			if i > 3 {
				h = -h
			}
			return s.Height(500 + h)
		}))
		return true
	}
	h := testkit.New(t, func() {
		markdownui.Reader(&st, "# Start\n\nfirst\n\n# Goal\n\nlast", markdownui.MarkdownReaderOptions{Height: 180, TrackHeadings: true})
	}, testkit.WithSize(400, 300))
	h.SettleFrames(3)
	dest := st.Headings()[1]
	st.ScrollToHeading(dest.ID, 10)
	h.Frame()
	shift.Set(90)
	h.SettleFrames(3)
	h.Advance(time.Second)
	h.SettleFrames(3)
	if goal := st.Headings()[1]; math.Abs(float64(goal.Position-dest.Position-90)) > 1 || math.Abs(float64(st.Scroll().Y()-goal.Position+10)) > 1 {
		t.Errorf("old=%g new=%g scroll=%g", dest.Position, goal.Position, st.Scroll().Y())
	}
}

func TestOutlineHostJumpWhileDisabledOrPaused(t *testing.T) {
	source := "# Start\n\n" + strings.Repeat("Body.\n\n", 20) +
		"# Goal\n\n" + strings.Repeat("Tail.\n\n", 10)
	for _, mode := range []string{"disabled", "paused"} {
		t.Run(mode, func(t *testing.T) {
			var st markdownui.State
			h := testkit.New(t, func() {
				markdownui.Reader(&st, source, markdownui.MarkdownReaderOptions{
					Height:        180,
					TrackHeadings: true,
					Paused:        func() bool { return mode == "paused" },
				}).Disabled(mode == "disabled")
			}, testkit.WithSize(420, 260))
			h.SettleFrames(3)
			heads := st.Headings()
			if len(heads) != 2 {
				t.Fatalf("headings = %+v", heads)
			}
			goal := heads[1]
			jump := func(reduced bool) float32 {
				t.Helper()
				h.SetReduceMotion(reduced)
				st.Scroll().ScrollTo(0, 0)
				h.Frame()
				if !st.ScrollToHeading(goal.ID, 12) {
					t.Fatalf("reduced=%t: host jump rejected", reduced)
				}
				h.Frame()
				y := st.Scroll().Y()
				if math.Abs(float64(y-(goal.Position-12))) > 0.5 || st.Scroll().Scrolling() || st.NavigationHeading() != goal.ID {
					t.Errorf("reduced=%t: first frame y=%g, want %g, scrolling=%t, heading=%q, want %q",
						reduced, y, goal.Position-12, st.Scroll().Scrolling(), st.NavigationHeading(), goal.ID)
				}
				h.Advance(time.Second)
				if st.Scroll().Y() != y || st.NavigationHeading() != goal.ID || h.FrameRequested() {
					t.Errorf("reduced=%t: jump did not settle at %g with heading %q", reduced, y, goal.ID)
				}
				return st.Scroll().Y()
			}
			if normal, reduced := jump(false), jump(true); normal != reduced {
				t.Errorf("reduced motion changed destination from %g to %g", normal, reduced)
			}
		})
	}
}
