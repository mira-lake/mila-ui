package markdown_test

import (
	"math"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown/parser"
	markdownui "github.com/mira-lake/mila-ui/ui/markdown"
)

func TestOutlineFollowsHostRenderer(t *testing.T) {
	var state markdownui.MarkdownState
	var headings []markdownui.Heading
	var hiddenID string
	var jumped, jumpedHidden bool
	source := "# Start\n\n> ## Nested\n>\n> Quoted text.\n\n" +
		strings.Repeat("Selectable prose.\n\n", 30) + "## Destination\n\n" +
		strings.Repeat("Remaining prose.\n\n", 10)
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Button(c, "Jump to destination").OnClick(func() {
			jumpedHidden = state.ScrollToHeading(c, hiddenID, 16)
			for _, h := range headings {
				if h.Label == "Destination" {
					jumped = state.ScrollToHeading(c, h.ID, 16)
				}
			}
		})
		markdownui.MarkdownReader(c.Key("reader"), &state, source, markdownui.MarkdownReaderOptions{
			Height: 220, TrackHeadings: true,
		})
		headings = state.Headings(c)
	}, 500, 300)
	tt.Frame()
	tt.Frame()
	if len(headings) != 3 || headings[1].Label != "Nested" || headings[2].Label != "Destination" {
		t.Fatalf("initial headings = %+v", headings)
	}
	nested, destination := headings[1], headings[2]
	hiddenID = nested.ID
	state.Native.Block = func(c *ui.Context, doc *parser.Document, block int) bool {
		if doc.Block(block).Kind != parser.Quote {
			return false
		}
		ui.Text(c, "Quote omitted")
		return true
	}
	tt.Frame()
	tt.Advance(time.Second)
	if !tt.HasText("Quote omitted") || tt.HasText("Nested") {
		t.Fatal("host renderer did not replace the blockquote")
	}
	if len(headings) != 2 || headings[1].ID != destination.ID || headings[1].Label != destination.Label ||
		headings[1].Position >= destination.Position {
		t.Fatalf("headings after replacing the quote = %+v", headings)
	}
	if err := tt.Click("Jump to destination"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(2 * time.Second)
	if !jumped || jumpedHidden || math.Abs(float64(state.Scroll.Y-(headings[1].Position-16))) > 0.5 ||
		state.NavigationHeading() != destination.ID {
		t.Fatalf("jump missed the destination: y=%g headings=%+v active=%q scrolling=%t", state.Scroll.Y, headings, state.NavigationHeading(), state.Scroll.Scrolling())
	}
	state.Native.Block = nil
	tt.Frame()
	tt.Advance(time.Second)
	if len(headings) != 3 || headings[1].ID != nested.ID || headings[2].ID != destination.ID {
		t.Fatalf("headings after restoring the quote = %+v", headings)
	}
	if tt.FramePending() {
		t.Fatal("outline did not settle")
	}
}

func TestOutlineSettlesAfterZoomAndRemount(t *testing.T) {
	var state markdownui.MarkdownState
	var headings []markdownui.Heading
	mounted, hidden := true, false
	tt := ui.NewTester(func(c *ui.Context) {
		if mounted {
			ui.Column(c.Key("document")).Hidden(hidden).Children(func() {
				markdownui.MarkdownReader(c.Key("reader"), &state, "# First\n\nReading text.\n\n## Second", markdownui.MarkdownReaderOptions{
					Height: 180, TrackHeadings: true, Paused: hidden,
				})
			})
		}
		headings = state.Headings(c)
	}, 500, 300)
	tt.SetZoom(1.25)
	tt.Frame()
	tt.Frame()
	if len(headings) != 2 || headings[1].Position <= 0 || tt.FramePending() {
		t.Fatalf("zoomed outline did not settle: headings=%+v pending=%t", headings, tt.FramePending())
	}
	firstID := headings[0].ID
	hidden = true
	tt.Frame()
	tt.Frame()
	if len(headings) != 0 || tt.FramePending() {
		t.Fatalf("hidden outline retained geometry or work: headings=%+v pending=%t", headings, tt.FramePending())
	}
	mounted = false
	tt.Frame()
	mounted, hidden = true, false
	tt.Frame()
	tt.Frame()
	if len(headings) != 2 || headings[0].ID != firstID || headings[1].Position <= 0 || tt.FramePending() {
		t.Fatalf("remounted outline did not settle: headings=%+v pending=%t", headings, tt.FramePending())
	}
}

func TestOutlineLabelsFollowParserExtensions(t *testing.T) {
	var state markdownui.MarkdownState
	var headings []markdownui.Heading
	tt := ui.NewTester(func(c *ui.Context) {
		markdownui.MarkdownReader(c, &state, "# ~~Draft~~", markdownui.MarkdownReaderOptions{Height: 180, TrackHeadings: true})
		headings = state.Headings(c)
	}, 500, 300)
	tt.Frame()
	if len(headings) != 1 || headings[0].Label != "Draft" {
		t.Fatalf("default heading = %+v", headings)
	}
	id := headings[0].ID
	state.Native.Extensions = parser.ExtTables
	tt.Frame()
	tt.Frame()
	if !tt.HasText("~~Draft~~") || len(headings) != 1 || headings[0].ID != id || headings[0].Label != "~~Draft~~" {
		t.Fatalf("heading after changing parser extensions = %+v, visible text = %v", headings, tt.Texts())
	}
}

func TestOutlineSourceReplacementStopsOldGlide(t *testing.T) {
	var state markdownui.MarkdownState
	var headings []markdownui.Heading
	source := "# Original\n\n" + strings.Repeat("Original paragraph.\n\n", 50) + "## Destination\n\n" + strings.Repeat("Original tail.\n\n", 10)
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Button(c, "Jump").OnClick(func() {
			if len(headings) != 2 || !state.ScrollToHeading(c, headings[1].ID, 0) {
				t.Fatal("could not start heading glide")
			}
		})
		markdownui.MarkdownReader(c.Key("reader"), &state, source, markdownui.MarkdownReaderOptions{
			Height: 180, TrackHeadings: true,
		})
		headings = state.Headings(c)
	}, 450, 300)
	tt.Frame()
	if err := tt.Click("Jump"); err != nil {
		t.Fatal(err)
	}
	if !state.Scroll.Scrolling() {
		t.Fatal("expected an in-flight glide")
	}
	source = "# Replacement\n\n" + strings.Repeat("Replacement paragraph.\n\n", 70)
	position := state.Scroll.Y
	tt.Frame()
	tt.Advance(time.Second)
	if math.Abs(float64(state.Scroll.Y-position)) > 1 || state.Scroll.Scrolling() || len(headings) != 1 ||
		headings[0].Label != "Replacement" || state.NavigationHeading() != "" {
		t.Fatalf("replacement inherited old navigation: y=%g (was %g), headings=%+v, scrolling=%t", state.Scroll.Y, position, headings, state.Scroll.Scrolling())
	}
}

func TestOutlineRejectsNaNOffset(t *testing.T) {
	var state markdownui.MarkdownState
	var headings []markdownui.Heading
	const source = "# First\n\n## Second\n"
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Button(c, "Jump").OnClick(func() {
			defer func() {
				if failure := recover(); failure != nil {
					t.Errorf("NaN offset panicked: %v", failure)
				}
			}()
			if state.ScrollToHeading(c, headings[1].ID, float32(math.NaN())) {
				t.Error("NaN offset accepted")
			}
		})
		markdownui.MarkdownReader(c.Key("reader"), &state, source, markdownui.MarkdownReaderOptions{Height: 180, TrackHeadings: true})
		headings = state.Headings(c)
	}, 450, 300)
	tt.Frame()
	if len(headings) != 2 {
		t.Fatalf("headings = %+v", headings)
	}
	if err := tt.Click("Jump"); err != nil {
		t.Fatal(err)
	}
}

func TestOutlineTrackingOffRejectsPreviousHeadingsInSameBuild(t *testing.T) {
	var state markdownui.MarkdownState
	var headings []markdownui.Heading
	tracking := true
	tt := ui.NewTester(func(c *ui.Context) {
		markdownui.MarkdownReader(c, &state, "# First\n\n## Second\n", markdownui.MarkdownReaderOptions{
			Height: 180, TrackHeadings: tracking,
		})
		headings = state.Headings(c)
		if !tracking && len(headings) != 0 {
			t.Error("tracking disabled, but previous headings were still reported")
		}
	}, 450, 300)
	tt.Frame()
	if len(headings) != 2 {
		t.Fatalf("headings = %+v", headings)
	}
	tracking = false
	tt.Frame()
	tracking = true
	tt.Frame()
	tt.Frame()
	if len(headings) != 2 {
		t.Fatalf("resuming tracking did not restore headings: %+v", headings)
	}
}

func TestMarkdownDeactivateCancelsHeadingGlideAndFind(t *testing.T) {
	for _, cause := range []string{"hidden route", "unmount", "window hidden"} {
		t.Run(cause, func(t *testing.T) {
			var state markdownui.MarkdownState
			var headings []markdownui.Heading
			source := "# First\n\n" + strings.Repeat("Reader paragraph.\n\n", 50) + "## Last\n\n" +
				strings.Repeat("Reader tail.\n\n", 15)
			mounted, hidden := true, false
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Button(c, "Jump").KeepFocus().OnClick(func() {
					if !state.ScrollToHeading(c, headings[1].ID, 0) {
						t.Fatal("could not start heading glide")
					}
				})
				if mounted {
					ui.Column(c.Key("route")).Hidden(hidden).Children(func() {
						markdownui.MarkdownReader(c.Key("reader"), &state, source, markdownui.MarkdownReaderOptions{
							Find: true, Height: 180, TrackHeadings: true,
						})
					})
					headings = state.Headings(c)
				}
			}, 500, 340)
			tt.Frame()
			if markdownui.FindAvailable() {
				if err := tt.Click("文内查找"); err != nil {
					t.Fatal(err)
				}
				tt.Type("Reader")
				if !tt.Focused("查找内容") {
					t.Fatal("expected an active find field")
				}
			}
			if err := tt.Click("Jump"); err != nil {
				t.Fatal(err)
			}
			if !state.Scroll.Scrolling() {
				t.Fatal("expected an in-flight glide")
			}
			switch cause {
			case "hidden route":
				hidden = true
			case "unmount":
				mounted = false
			case "window hidden":
				tt.SetWindowHidden(true)
			}
			tt.Frame()
			mounted, hidden = true, false
			tt.SetWindowHidden(false)
			tt.Frame()
			tt.Advance(2 * time.Second)
			if state.Scroll.Y > 1 || state.Scroll.Scrolling() || state.NavigationHeading() != "" {
				t.Fatalf("return inherited old outline navigation: y=%g, target=%q, scrolling=%t", state.Scroll.Y, state.NavigationHeading(), state.Scroll.Scrolling())
			}
			if _, ok := tt.Find("查找内容"); ok {
				t.Fatal("return reopened the previous find field")
			}
		})
	}
}

func TestOutlineOmitsReplacedHeadingAndStopsItsGlide(t *testing.T) {
	var state markdownui.MarkdownState
	var headings []markdownui.Heading
	replaced := false
	state.Native.Block = func(c *ui.Context, doc *parser.Document, i int) bool {
		if !replaced || doc.Block(i).Kind != parser.Heading || doc.Block(i).Level != 2 {
			return false
		}
		ui.Text(c, "Alternative content")
		return true
	}
	source := "# First\n\n" + strings.Repeat("Paragraph.\n\n", 50) + "## Destination\n\n" + strings.Repeat("Tail.\n\n", 10)
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Button(c, "Jump").OnClick(func() {
			if len(headings) != 2 || !state.ScrollToHeading(c, headings[1].ID, 0) {
				t.Fatal("could not start heading glide")
			}
		})
		markdownui.MarkdownReader(c.Key("reader"), &state, source, markdownui.MarkdownReaderOptions{
			Height: 180, TrackHeadings: true,
		})
		headings = state.Headings(c)
	}, 450, 300)
	tt.Frame()
	if err := tt.Click("Jump"); err != nil {
		t.Fatal(err)
	}
	replaced = true
	tt.Frame()
	tt.Advance(2 * time.Second)
	if len(headings) != 1 || headings[0].Label != "First" || state.Scroll.Y > 1 ||
		state.Scroll.Scrolling() || state.NavigationHeading() != "" {
		t.Fatalf("outline kept a replaced heading or its glide: headings=%+v, y=%g", headings, state.Scroll.Y)
	}
}
