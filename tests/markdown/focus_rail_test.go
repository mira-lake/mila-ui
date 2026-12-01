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

const focusRailTestDoc = `# Reading Focus

Short opening paragraph.

## Dense Implementation

` + "```go\n" + `package example

import "fmt"

func run(items []string) int {
	total := 0
	for i, item := range items {
		if len(item) == 0 {
			continue
		}
		fmt.Println(i, item)
		total += len(item)
	}
	return total
}
` + "```\n\n" + `> A multi-line blockquote that provides context and stands apart
> from the surrounding paragraphs so its vertical span is distinct.

| Component | Height | Role |
| --- | --- | --- |
| Heading | Compact | Anchor |
| Code fence | Tall | Reference |
| Summary | Short | Closing |

- First list item describing layout behavior
- Second list item describing scroll tracking
- Third list item describing reduced motion
- Fourth list item describing viewport clipping

Final short closing line.
`

func TestFocusRailZeroValueDefaultOff(t *testing.T) {
	var state markdownui.State
	enabled := false
	tt := ui.NewTester(func(c *ui.Context) {
		markdownui.MarkdownReader(c.Key("reader"), &state, focusRailTestDoc, markdownui.MarkdownReaderOptions{
			Height:    200,
			FocusRail: enabled,
		})
	}, 480, 260)
	tt.Frame()
	tt.Frame()
	if _, ok := state.FocusRailBlock(); ok {
		t.Fatal("zero-value FocusRail should not report an active block")
	}
	if _, _, ok := state.FocusRailRange(); ok {
		t.Fatal("zero-value FocusRail should not report a rail range")
	}
	if tt.FramePending() {
		t.Fatal("idle loop with FocusRail off")
	}

	enabled = true
	tt.Frame()
	tt.Frame()
	if _, ok := state.FocusRailBlock(); !ok {
		t.Fatal("enabling FocusRail did not produce an active block")
	}

	enabled = false
	tt.Frame()
	if _, ok := state.FocusRailBlock(); ok {
		t.Fatal("disabling FocusRail kept an active block")
	}
	if _, _, ok := state.FocusRailRange(); ok {
		t.Fatal("disabling FocusRail kept a rail range")
	}
}

func TestFocusRailTracksDifferentHeightBlocksAndAnimates(t *testing.T) {
	var state markdownui.State
	tt := ui.NewTester(func(c *ui.Context) {
		markdownui.MarkdownReader(c.Key("reader"), &state, focusRailTestDoc, markdownui.MarkdownReaderOptions{
			Height:    200,
			FocusRail: true,
		})
	}, 480, 260)
	tt.Frame()
	tt.Frame()

	first, ok := state.FocusRailBlock()
	if !ok || first.Index != 0 || first.Bottom <= first.Top {
		t.Fatalf("initial block=%+v ok=%v", first, ok)
	}
	top0, h0, ok := state.FocusRailRange()
	if !ok || math.Abs(float64(top0-first.Top)) > 0.5 || math.Abs(float64(h0-(first.Bottom-first.Top))) > 0.5 {
		t.Fatalf("initial range=(%g,%g) ok=%v want=(%g,%g)", top0, h0, ok, first.Top, first.Bottom-first.Top)
	}
	if tt.FramePending() {
		t.Fatal("initial placement should settle without idle frames")
	}

	if state.Scroll.MaxY <= 120 {
		t.Fatalf("expected scrollable document, maxY=%g", state.Scroll.MaxY)
	}

	// Scroll to the tall code block region and verify smooth Y + H transition.
	state.Scroll.Y = min(state.Scroll.MaxY*0.35, state.Scroll.MaxY-40)
	tt.Frame()
	tt.Advance(32 * time.Millisecond)

	midBlock, ok := state.FocusRailBlock()
	if !ok || midBlock.Index <= first.Index {
		t.Fatalf("mid block did not advance: first=%+v mid=%+v ok=%v", first, midBlock, ok)
	}
	midTop, midH, ok := state.FocusRailRange()
	if !ok || midH <= 0 {
		t.Fatalf("missing mid range: top=%g h=%g ok=%v", midTop, midH, ok)
	}
	if midTop <= top0 || midTop >= midBlock.Top {
		t.Fatalf("expected intermediate animated top between %g and %g, got %g", top0, midBlock.Top, midTop)
	}
	if !tt.FramePending() {
		t.Fatal("expected animation frame while focus rail glides")
	}

	tt.Advance(time.Second)
	settledTop, settledH, ok := state.FocusRailRange()
	wantH := midBlock.Bottom - midBlock.Top
	if !ok || math.Abs(float64(settledTop-midBlock.Top)) > 0.5 || math.Abs(float64(settledH-wantH)) > 0.5 {
		t.Fatalf("settled mid range=(%g,%g) want=(%g,%g)", settledTop, settledH, midBlock.Top, wantH)
	}
	if math.Abs(float64(settledH-h0)) < 10 {
		t.Fatalf("expected distinct block heights between heading (%g) and tall block (%g)", h0, settledH)
	}
	if tt.FramePending() {
		t.Fatal("focus rail did not stop animating after settling")
	}

	// Scroll to the very bottom and confirm the last block is locked cleanly.
	state.Scroll.Y = state.Scroll.MaxY
	tt.Frame()
	tt.Advance(time.Second)
	lastBlock, ok := state.FocusRailBlock()
	if !ok || lastBlock.Index <= midBlock.Index {
		t.Fatalf("expected bottom scroll to lock last block: mid=%+v last=%+v ok=%v", midBlock, lastBlock, ok)
	}
	if tt.FramePending() {
		t.Fatal("bottom lock did not settle")
	}

	// Verify continuous text selection and copy still work with FocusRail active.
	r, found := tt.Find("Final short closing line.")
	if !found {
		t.Fatal("closing text not found")
	}
	tt.ClickAt(r.X+4, r.Y+4)
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Key(ui.Cmd, ui.KeyC)
	if !strings.Contains(tt.Clipboard(), "Reading Focus") || !strings.Contains(tt.Clipboard(), "Final short closing line.") {
		t.Fatalf("continuous selection broken with FocusRail: %q", tt.Clipboard())
	}
}

func TestFocusRailCoexistsWithTrackHeadingsAndCustomBlockHook(t *testing.T) {
	var state markdownui.State
	hookCalls := 0
	customHook := func(c *ui.Context, d *parser.Document, i int) bool {
		hookCalls++
		return false
	}
	state.Native.Block = customHook

	var heads []markdownui.Heading
	tt := ui.NewTester(func(c *ui.Context) {
		c.DisableAnimations()
		ui.Button(c, "Jump").OnClick(func() {
			if len(heads) > 1 {
				state.ScrollToHeading(c, heads[1].ID, 12)
			}
		})
		markdownui.MarkdownReader(c.Key("reader"), &state, focusRailTestDoc, markdownui.MarkdownReaderOptions{
			Height:        200,
			TrackHeadings: true,
			FocusRail:     true,
		})
		heads = state.Headings(c)
	}, 480, 280)
	tt.Frame()
	tt.Frame()

	if hookCalls == 0 {
		t.Fatal("custom Native.Block hook was not called")
	}
	if state.Native.Block == nil {
		t.Fatal("custom Native.Block hook was not restored")
	}
	if len(heads) != 2 {
		t.Fatalf("headings=%+v, want 2", heads)
	}
	before, ok := state.FocusRailBlock()
	if !ok || before.Index != 0 {
		t.Fatalf("before=%+v ok=%v", before, ok)
	}
	if err := tt.Click("Jump"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	after, ok := state.FocusRailBlock()
	if !ok || after.Index <= before.Index {
		t.Fatalf("ScrollToHeading did not advance focus rail: before=%+v after=%+v", before, after)
	}
}

func TestFocusRailReduceMotionHiddenAndSourceSwitch(t *testing.T) {
	for _, mode := range []string{"option-reduce", "pref-reduce", "instant", "paused"} {
		t.Run(mode, func(t *testing.T) {
			var state markdownui.State
			source := focusRailTestDoc
			tt := ui.NewTesterWith(func(c *ui.Context) {
				if mode == "instant" {
					c.DisableAnimations()
				}
				markdownui.MarkdownReader(c.Key("reader"), &state, source, markdownui.MarkdownReaderOptions{
					Height:       200,
					FocusRail:    true,
					ReduceMotion: mode == "option-reduce",
					Paused:       mode == "paused",
				})
			}, 480, 260, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: mode == "pref-reduce"}})
			tt.Frame()
			tt.Frame()

			state.Scroll.Y = state.Scroll.MaxY
			tt.Frame()

			block, ok := state.FocusRailBlock()
			if !ok || block.Index == 0 {
				t.Fatalf("expected last block immediately: block=%+v ok=%v", block, ok)
			}
			top, h, ok := state.FocusRailRange()
			if !ok || math.Abs(float64(top-block.Top)) > 0.5 || math.Abs(float64(h-(block.Bottom-block.Top))) > 0.5 {
				t.Fatalf("expected immediate snap: range=(%g,%g) block=%+v", top, h, block)
			}
			if tt.FramePending() {
				t.Fatal("reduced/instant/paused mode should not schedule animation frames")
			}

			// Switch to a shorter replacement document and confirm stale geometry is cleared.
			source = "# Replacement\n\nSingle replacement paragraph.\n"
			state.Scroll.Y = 0
			tt.Frame()
			tt.Frame()
			replaced, ok := state.FocusRailBlock()
			if !ok || replaced.Index != 0 || replaced.Bottom <= replaced.Top {
				t.Fatalf("replacement block=%+v ok=%v", replaced, ok)
			}
			if tt.FramePending() {
				t.Fatal("source switch left an idle loop")
			}
		})
	}
}

func TestFocusRailContainerSkipsUntrackedRows(t *testing.T) {
	var rail markdownui.FocusRailState
	tt := ui.NewTester(func(c *ui.Context) {
		c.DisableAnimations()
		markdownui.FocusRail(c.Key("thread"), &rail, markdownui.FocusRailOptions{
			Height:  160,
			Enabled: true,
		}, func(sc *markdownui.FocusRailScope) {
			ui.Column(c).FillWidth().Gap(8).Children(func() {
				// Untracked tool-call row before first visible text block.
				ui.Box(c.Key("tool-0")).FillWidth().Height(40)
				sc.Track(c, "msg-0", func() {
					ui.Box(c).FillWidth().Height(60)
				})
				// Untracked tool-call row between tracked blocks.
				ui.Box(c.Key("tool-1")).FillWidth().Height(80)
				sc.Track(c, "msg-1", func() {
					ui.Box(c).FillWidth().Height(140)
				})
				ui.Box(c.Key("tool-2")).FillWidth().Height(40)
				sc.Track(c, "msg-2", func() {
					ui.Box(c).FillWidth().Height(50)
				})
			})
		})
	}, 420, 220)
	tt.Frame()
	tt.Frame()

	first, ok := rail.ActiveBlock()
	if !ok || first.Index != 0 || math.Abs(float64(first.Bottom-first.Top-60)) > 1 {
		t.Fatalf("first tracked block=%+v ok=%v, want index 0 height ~60", first, ok)
	}
	if first.Top < 40 {
		t.Fatalf("expected untracked tool row above first tracked block, got top=%g", first.Top)
	}

	// Scroll to bottom: locks onto the 3rd tracked block (index 2, height ~50).
	rail.Scroll.Y = rail.Scroll.MaxY
	tt.Frame()
	last, ok := rail.ActiveBlock()
	if !ok || last.Index != 2 || math.Abs(float64(last.Bottom-last.Top-50)) > 1 {
		t.Fatalf("last tracked block=%+v ok=%v, want index 2 height ~50", last, ok)
	}
	if tt.FramePending() {
		t.Fatal("idle loop after FocusRail container settled")
	}
}

func TestFocusRailSiblingsSameTotalHeightReflowAndWindowHidden(t *testing.T) {
	var left, right markdownui.FocusRailState
	h0, h1 := float32(60), float32(140)
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Row(c).FillWidth().Gap(12).Children(func() {
			markdownui.FocusRail(c.Key("left"), &left, markdownui.FocusRailOptions{
				Height:  160,
				Enabled: true,
			}, func(sc *markdownui.FocusRailScope) {
				ui.Column(c).FillWidth().Children(func() {
					sc.Track(c, "b0", func() { ui.Box(c).FillWidth().Height(h0) })
					sc.Track(c, "b1", func() { ui.Box(c).FillWidth().Height(h1) })
				})
			})
			markdownui.FocusRail(c.Key("right"), &right, markdownui.FocusRailOptions{
				Height:  160,
				Enabled: true,
			}, func(sc *markdownui.FocusRailScope) {
				ui.Column(c).FillWidth().Children(func() {
					sc.Track(c, "r0", func() { ui.Box(c).FillWidth().Height(90) })
					sc.Track(c, "r1", func() { ui.Box(c).FillWidth().Height(110) })
				})
			})
		})
	}, 520, 220)
	tt.Frame()
	tt.Frame()

	lb, ok := left.ActiveBlock()
	if !ok || math.Abs(float64(lb.Bottom-lb.Top-60)) > 1 {
		t.Fatalf("left initial block=%+v ok=%v, want height 60", lb, ok)
	}
	rb, ok := right.ActiveBlock()
	if !ok || math.Abs(float64(rb.Bottom-rb.Top-90)) > 1 {
		t.Fatalf("right initial block=%+v ok=%v, want height 90", rb, ok)
	}

	// Change block heights from 60/140 to 100/100 (same total height 200).
	h0, h1 = 100, 100
	tt.Frame()
	tt.Advance(time.Second)
	lb, ok = left.ActiveBlock()
	if !ok || math.Abs(float64(lb.Bottom-lb.Top-100)) > 1 {
		t.Fatalf("same-total-height reflow not measured: block=%+v ok=%v", lb, ok)
	}
	_, lh, ok := left.Range()
	if !ok || math.Abs(float64(lh-100)) > 1 {
		t.Fatalf("same-total-height range not updated: h=%g ok=%v", lh, ok)
	}

	// Hide window mid-transition, scroll to bottom, then restore: should snap cleanly.
	left.Scroll.Y = left.Scroll.MaxY
	tt.Frame()
	tt.SetWindowHidden(true)
	tt.Frame()
	if _, ok := left.ActiveBlock(); ok {
		t.Fatal("hidden window should clear active focus rail block")
	}
	tt.SetWindowHidden(false)
	tt.Frame()
	lb, ok = left.ActiveBlock()
	if !ok || lb.Index != 1 {
		t.Fatalf("restored block=%+v ok=%v, want index 1", lb, ok)
	}
	top, h, ok := left.Range()
	if !ok || math.Abs(float64(top-lb.Top)) > 0.5 || math.Abs(float64(h-(lb.Bottom-lb.Top))) > 0.5 {
		t.Fatalf("expected immediate snap after restore: range=(%g,%g) block=%+v", top, h, lb)
	}
	if tt.FramePending() {
		t.Fatal("idle loop after window restore")
	}
}

func TestFocusRailCustomBlockReplacementAndHostKeyIsolation(t *testing.T) {
	var state markdownui.State
	replaced := 0
	state.Native.Block = func(c *ui.Context, d *parser.Document, i int) bool {
		if d.Block(i).Kind == parser.Paragraph {
			replaced++
			ui.Box(c.Key("focus-block")).FillWidth().Height(72)
			return true
		}
		return false
	}
	tt := ui.NewTester(func(c *ui.Context) {
		c.DisableAnimations()
		markdownui.MarkdownReader(c.Key("custom"), &state, "# Title\n\nReplaced paragraph.\n", markdownui.MarkdownReaderOptions{
			Height:        180,
			FocusRail:     true,
			TrackHeadings: true,
		})
	}, 420, 240)
	tt.Frame()
	tt.Frame()
	if replaced == 0 {
		t.Fatal("custom replacing block hook was not called")
	}
	if _, ok := state.FocusRailBlock(); !ok {
		t.Fatal("FocusRail failed with custom replacing block using 'focus-block' key")
	}
}

func TestFocusRailSubHalfDipViewportDoesNotLoopInvalidate(t *testing.T) {
	var state markdownui.State
	height := float32(200.0)
	tt := ui.NewTester(func(c *ui.Context) {
		c.DisableAnimations()
		markdownui.MarkdownReader(c.Key("subdip"), &state, focusRailTestDoc, markdownui.MarkdownReaderOptions{
			Height:       height,
			FocusRail:    true,
			ReduceMotion: true,
		})
	}, 480, 260)
	tt.Frame()
	tt.Frame()
	if _, ok := state.FocusRailBlock(); !ok {
		t.Fatal("expected active focus rail block")
	}
	if tt.FramePending() {
		t.Fatal("expected settled focus rail without pending frames")
	}

	// Perturb height by a sub-0.5 DIP fractional delta and verify paint settles without looping.
	height = 200.25
	tt.Frame()
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("sub-0.5 DIP height delta caused an infinite invalidate loop")
	}
}
