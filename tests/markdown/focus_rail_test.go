package markdown_test

import (
	"math"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown/parser"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	markdownui "github.com/mira-lake/mila-ui/ui/markdown"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/prop"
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
	h := testkit.New(t, func() {
		markdownui.Reader(&state, focusRailTestDoc, markdownui.ReaderOptions{
			Height: 200,
		}).Key("reader")
	}, testkit.WithSize(480, 260))
	h.Frame()
	h.Frame()
	if _, ok := untrack2(state.FocusRailBlock); ok {
		t.Fatal("zero-value FocusRail should not report an active block")
	}
	if _, _, ok := untrack3(state.FocusRailRange); ok {
		t.Fatal("zero-value FocusRail should not report a rail range")
	}
	if h.FrameRequested() {
		t.Fatal("idle loop with FocusRail off")
	}

	state.SetFocusRail(true)
	h.Frame()
	h.Frame()
	if _, ok := untrack2(state.FocusRailBlock); !ok {
		t.Fatal("enabling FocusRail did not produce an active block")
	}

	state.SetFocusRail(false)
	h.Frame()
	if _, ok := untrack2(state.FocusRailBlock); ok {
		t.Fatal("disabling FocusRail kept an active block")
	}
	if _, _, ok := untrack3(state.FocusRailRange); ok {
		t.Fatal("disabling FocusRail kept a rail range")
	}
}

func TestFocusRailTracksDifferentHeightBlocksAndAnimates(t *testing.T) {
	var state markdownui.State
	h := testkit.New(t, func() {
		markdownui.Reader(&state, focusRailTestDoc, markdownui.ReaderOptions{
			Height:    200,
			FocusRail: true,
		}).Key("reader")
	}, testkit.WithSize(480, 260))
	h.Frame()
	h.Frame()

	first, ok := untrack2(state.FocusRailBlock)
	if !ok || first.Index != 0 || first.Bottom <= first.Top {
		t.Fatalf("initial block=%+v ok=%v", first, ok)
	}
	top0, h0, ok := untrack3(state.FocusRailRange)
	if !ok || math.Abs(float64(top0-first.Top)) > 0.5 || math.Abs(float64(h0-(first.Bottom-first.Top))) > 0.5 {
		t.Fatalf("initial range=(%g,%g) ok=%v want=(%g,%g)", top0, h0, ok, first.Top, first.Bottom-first.Top)
	}
	if h.FrameRequested() || h.Timers() != 0 {
		t.Fatal("initial placement should settle without idle frames")
	}

	maxY := ui.Untrack(state.Scroll().MaxY)
	if maxY <= 120 {
		t.Fatalf("expected scrollable document, maxY=%g", maxY)
	}

	// Scroll to the tall code block region and verify pure-paint Y + H glide.
	state.Scroll().ScrollTo(0, min(maxY*0.35, maxY-40))
	h.Frame()
	h.AssertBudget("focus-rail-pure-paint", testkit.Budget{Made: testkit.Zero, Measured: testkit.Zero}, func() {
		h.Advance(32 * time.Millisecond)
	})

	midBlock, ok := untrack2(state.FocusRailBlock)
	if !ok || midBlock.Index <= first.Index {
		t.Fatalf("mid block did not advance: first=%+v mid=%+v ok=%v", first, midBlock, ok)
	}
	midTop, midH, ok := untrack3(state.FocusRailRange)
	if !ok || midH <= 0 {
		t.Fatalf("missing mid range: top=%g h=%g ok=%v", midTop, midH, ok)
	}
	if midTop <= top0 || midTop >= midBlock.Top {
		t.Fatalf("expected intermediate animated top between %g and %g, got %g", top0, midBlock.Top, midTop)
	}
	if !h.FrameRequested() && !h.Animating() {
		t.Fatal("expected animation frame while focus rail glides")
	}

	h.Advance(time.Second)
	settledTop, settledH, ok := untrack3(state.FocusRailRange)
	wantH := midBlock.Bottom - midBlock.Top
	if !ok || math.Abs(float64(settledTop-midBlock.Top)) > 0.5 || math.Abs(float64(settledH-wantH)) > 0.5 {
		t.Fatalf("settled mid range=(%g,%g) want=(%g,%g)", settledTop, settledH, midBlock.Top, wantH)
	}
	if math.Abs(float64(settledH-h0)) < 10 {
		t.Fatalf("expected distinct block heights between heading (%g) and tall block (%g)", h0, settledH)
	}
	if h.FrameRequested() || h.Timers() != 0 {
		t.Fatal("focus rail did not stop animating after settling")
	}

	// Scroll to the very bottom and confirm the last block is locked cleanly.
	state.Scroll().ScrollTo(0, maxY)
	h.Frame()
	h.Advance(time.Second)
	lastBlock, ok := untrack2(state.FocusRailBlock)
	if !ok || lastBlock.Index <= midBlock.Index {
		t.Fatalf("expected bottom scroll to lock last block: mid=%+v last=%+v ok=%v", midBlock, lastBlock, ok)
	}
	if h.FrameRequested() || h.Timers() != 0 {
		t.Fatal("bottom lock did not settle")
	}

	// Verify continuous text selection and copy still work with FocusRail active.
	r := h.MustFind("Final short closing line.")
	h.ClickAt(ui.Point{X: r.X + 4, Y: r.Y + 4})
	h.Key(ui.Cmd, ui.KeyA)
	h.Key(ui.Cmd, ui.KeyC)
	if !strings.Contains(h.Clipboard(), "Reading Focus") || !strings.Contains(h.Clipboard(), "Final short closing line.") {
		t.Fatalf("continuous selection broken with FocusRail: %q", h.Clipboard())
	}
}

func TestFocusRailCoexistsWithTrackHeadingsAndCustomBlockHook(t *testing.T) {
	var state markdownui.State
	hookCalls := 0
	state.Native.Block = func(d *parser.Document, i int) bool {
		hookCalls++
		return false
	}

	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill)).Children(func() {
			ui.Button("Jump").OnClick(func() {
				heads := ui.Untrack(state.Headings)
				if len(heads) > 1 {
					state.ScrollToHeading(heads[1].ID, 12)
				}
			})
			markdownui.Reader(&state, focusRailTestDoc, markdownui.ReaderOptions{
				Height:        200,
				TrackHeadings: true,
				FocusRail:     true,
			}).Key("reader")
		})
	}, testkit.WithSize(480, 280), testkit.WithReduceMotion(true))
	h.Frame()
	h.Frame()

	if hookCalls == 0 {
		t.Fatal("custom Native.Block hook was not called")
	}
	if state.Native.Block == nil {
		t.Fatal("custom Native.Block hook was not preserved")
	}
	heads := ui.Untrack(state.Headings)
	if len(heads) != 2 {
		t.Fatalf("headings=%+v, want 2", heads)
	}
	before, ok := untrack2(state.FocusRailBlock)
	if !ok || before.Index != 0 {
		t.Fatalf("before=%+v ok=%v", before, ok)
	}
	h.MustClick("Jump")
	h.Frame()
	h.Frame()
	after, ok := untrack2(state.FocusRailBlock)
	if !ok || after.Index <= before.Index {
		t.Fatalf("ScrollToHeading did not advance focus rail: before=%+v after=%+v", before, after)
	}
}

func TestFocusRailReduceMotionPausedAndSourceSwitch(t *testing.T) {
	for _, mode := range []string{"policy-reduce", "pref-reduce", "paused"} {
		t.Run(mode, func(t *testing.T) {
			var state markdownui.State
			sourceSig := ui.NewSignal(focusRailTestDoc)
			h := testkit.New(t, func() {
				if mode == "policy-reduce" {
					motion.Adopt(motion.Policy{ReduceMotion: true})
				}
				markdownui.Reader(&state, sourceSig, markdownui.ReaderOptions{
					Height:    200,
					FocusRail: true,
					Paused:    prop.Flag(mode == "paused"),
				}).Key("reader")
			}, testkit.WithSize(480, 260), testkit.WithReduceMotion(mode == "pref-reduce"))
			h.Frame()
			h.Frame()

			state.Scroll().ScrollTo(0, ui.Untrack(state.Scroll().MaxY))
			h.Frame()
			h.Frame()

			block, ok := untrack2(state.FocusRailBlock)
			if !ok || block.Index == 0 {
				t.Fatalf("expected last block immediately: block=%+v ok=%v", block, ok)
			}
			top, rh, ok := untrack3(state.FocusRailRange)
			if !ok || math.Abs(float64(top-block.Top)) > 0.5 || math.Abs(float64(rh-(block.Bottom-block.Top))) > 0.5 {
				t.Fatalf("expected immediate snap: range=(%g,%g) block=%+v", top, rh, block)
			}
			if h.FrameRequested() || h.Timers() != 0 {
				t.Fatal("reduced/paused mode should not schedule animation frames")
			}

			sourceSig.Set("# Replacement\n\nSingle replacement paragraph.\n")
			state.Scroll().ScrollTo(0, 0)
			h.Frame()
			h.Frame()
			replaced, ok := untrack2(state.FocusRailBlock)
			if !ok || replaced.Index != 0 || replaced.Bottom <= replaced.Top {
				t.Fatalf("replacement block=%+v ok=%v", replaced, ok)
			}
			if h.FrameRequested() || h.Timers() != 0 {
				t.Fatal("source switch left an idle loop")
			}
		})
	}
}

func TestFocusRailContainerSkipsUntrackedRows(t *testing.T) {
	var rail markdownui.FocusRailState
	h := testkit.New(t, func() {
		markdownui.FocusRail(&rail, markdownui.FocusRailOptions{
			Height: 160,
		}, func(sc *markdownui.FocusRailScope) {
			ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
				ui.Box().Key("tool-0").Style(s.Width(s.Fill), s.Height(40))
				sc.Track("msg-0", func() {
					ui.Box().Style(s.Width(s.Fill), s.Height(60))
				})
				ui.Box().Key("tool-1").Style(s.Width(s.Fill), s.Height(80))
				sc.Track("msg-1", func() {
					ui.Box().Style(s.Width(s.Fill), s.Height(140))
				})
				ui.Box().Key("tool-2").Style(s.Width(s.Fill), s.Height(40))
				sc.Track("msg-2", func() {
					ui.Box().Style(s.Width(s.Fill), s.Height(50))
				})
			})
		}).Key("thread")
	}, testkit.WithSize(420, 220), testkit.WithReduceMotion(true))
	h.Frame()
	h.Frame()

	first, ok := untrack2(rail.ActiveBlock)
	if !ok || first.Index != 0 || math.Abs(float64(first.Bottom-first.Top-60)) > 1 {
		t.Fatalf("first tracked block=%+v ok=%v, want index 0 height ~60", first, ok)
	}
	if first.Top < 40 {
		t.Fatalf("expected untracked tool row above first tracked block, got top=%g", first.Top)
	}

	// The anchor is inside the untracked tool row between the first two messages.
	rail.Scroll().ScrollTo(0, 126)
	h.Frame()
	h.Frame()
	if gap, ok := untrack2(rail.ActiveBlock); !ok || gap.Index != 0 {
		t.Fatalf("tool row changed active message: %+v ok=%v", gap, ok)
	}

	rail.Scroll().ScrollTo(0, ui.Untrack(rail.Scroll().MaxY))
	h.Frame()
	h.Frame()
	last, ok := untrack2(rail.ActiveBlock)
	if !ok || last.Index != 2 || math.Abs(float64(last.Bottom-last.Top-50)) > 1 {
		t.Fatalf("last tracked block=%+v ok=%v, want index 2 height ~50", last, ok)
	}
	if h.FrameRequested() || h.Timers() != 0 {
		t.Fatal("idle loop after FocusRail container settled")
	}
}

func TestFocusRailSiblingsSameTotalHeightReflowAndWindowHidden(t *testing.T) {
	var left, right markdownui.FocusRailState
	h0Sig := ui.NewSignal[float32](60)
	h1Sig := ui.NewSignal[float32](140)

	h := testkit.New(t, func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
			markdownui.FocusRail(&left, markdownui.FocusRailOptions{
				Height: 160,
			}, func(sc *markdownui.FocusRailScope) {
				ui.Column().Style(s.Width(s.Fill)).Children(func() {
					sc.Track("b0", func() {
						ui.Box().Style(s.Width(s.Fill), s.Dynamic(func() s.Attr { return s.Height(h0Sig.Get()) }))
					})
					sc.Track("b1", func() {
						ui.Box().Style(s.Width(s.Fill), s.Dynamic(func() s.Attr { return s.Height(h1Sig.Get()) }))
					})
				})
			}).Key("left")
			markdownui.FocusRail(&right, markdownui.FocusRailOptions{
				Height: 160,
			}, func(sc *markdownui.FocusRailScope) {
				ui.Column().Style(s.Width(s.Fill)).Children(func() {
					sc.Track("r0", func() { ui.Box().Style(s.Width(s.Fill), s.Height(90)) })
					sc.Track("r1", func() { ui.Box().Style(s.Width(s.Fill), s.Height(110)) })
				})
			}).Key("right")
		})
	}, testkit.WithSize(520, 220))
	h.Frame()
	h.Frame()

	lb, ok := untrack2(left.ActiveBlock)
	if !ok || math.Abs(float64(lb.Bottom-lb.Top-60)) > 1 {
		t.Fatalf("left initial block=%+v ok=%v, want height 60", lb, ok)
	}
	rb, ok := untrack2(right.ActiveBlock)
	if !ok || math.Abs(float64(rb.Bottom-rb.Top-90)) > 1 {
		t.Fatalf("right initial block=%+v ok=%v, want height 90", rb, ok)
	}

	// Change block heights from 60/140 to 100/100 (same total height 200).
	h0Sig.Set(100)
	h1Sig.Set(100)
	h.Frame()
	h.Frame()
	h.Advance(time.Second)
	lb, ok = untrack2(left.ActiveBlock)
	if !ok || math.Abs(float64(lb.Bottom-lb.Top-100)) > 1 {
		t.Fatalf("same-total-height reflow not measured: block=%+v ok=%v", lb, ok)
	}
	_, lh, ok := untrack3(left.Range)
	if !ok || math.Abs(float64(lh-100)) > 1 {
		t.Fatalf("same-total-height range not updated: h=%g ok=%v", lh, ok)
	}

	// Hide window mid-transition, scroll to bottom, then restore: should snap cleanly.
	left.Scroll().ScrollTo(0, ui.Untrack(left.Scroll().MaxY))
	h.Frame()
	h.SetWindowHidden(true)
	h.Frame()
	if _, ok := untrack2(left.ActiveBlock); ok {
		t.Fatal("hidden window should clear active focus rail block")
	}
	if h.Timers() != 0 {
		t.Fatalf("hidden window left %d timer(s)", h.Timers())
	}
	h.SetWindowHidden(false)
	h.Frame()
	h.Frame()
	lb, ok = untrack2(left.ActiveBlock)
	if !ok || lb.Index != 1 {
		t.Fatalf("restored block=%+v ok=%v, want index 1", lb, ok)
	}
	top, rh, ok := untrack3(left.Range)
	if !ok || math.Abs(float64(top-lb.Top)) > 0.5 || math.Abs(float64(rh-(lb.Bottom-lb.Top))) > 0.5 {
		t.Fatalf("expected immediate snap after restore: range=(%g,%g) block=%+v", top, rh, lb)
	}
	if h.FrameRequested() || h.Timers() != 0 {
		t.Fatal("idle loop after window restore")
	}
}

func TestFocusRailCustomBlockReplacementAndHostKeyIsolation(t *testing.T) {
	var state markdownui.State
	replaced := 0
	state.Native.Block = func(d *parser.Document, i int) bool {
		if d.Block(i).Kind == parser.Paragraph {
			replaced++
			ui.Box().Key("focus-block").Style(s.Width(s.Fill), s.Height(72))
			return true
		}
		return false
	}
	h := testkit.New(t, func() {
		markdownui.Reader(&state, "# Title\n\nReplaced paragraph.\n", markdownui.ReaderOptions{
			Height:        180,
			FocusRail:     true,
			TrackHeadings: true,
		}).Key("custom")
	}, testkit.WithSize(420, 240), testkit.WithReduceMotion(true))
	h.Frame()
	h.Frame()
	if replaced == 0 {
		t.Fatal("custom replacing block hook was not called")
	}
	if _, ok := untrack2(state.FocusRailBlock); !ok {
		t.Fatal("FocusRail failed with custom replacing block using 'focus-block' key")
	}
}

func TestFocusRailSubHalfDipViewportDoesNotLoopInvalidate(t *testing.T) {
	var state markdownui.State
	heightSig := ui.NewSignal[float32](200.0)
	h := testkit.New(t, func() {
		ui.DynamicOn(heightSig.Get, func(height float32) {
			markdownui.Reader(&state, focusRailTestDoc, markdownui.ReaderOptions{
				Height:    height,
				FocusRail: true,
			}).Key("subdip")
		})
	}, testkit.WithSize(480, 260), testkit.WithReduceMotion(true))
	h.Frame()
	h.Frame()
	if _, ok := untrack2(state.FocusRailBlock); !ok {
		t.Fatal("expected active focus rail block")
	}
	if h.FrameRequested() {
		t.Fatal("expected settled focus rail without pending frames")
	}

	heightSig.Set(200.25)
	h.Frame()
	h.Frame()
	h.Frame()
	if h.FrameRequested() {
		t.Fatal("sub-0.5 DIP height delta caused an infinite invalidate loop")
	}
}

func TestRailLiveEnableKeepsView(t *testing.T) {
	for _, opts := range []markdownui.ReaderOptions{{Height: 140}, {Find: true, Height: 140}, {TrackHeadings: true, Height: 140}, {FocusRail: true, Height: 140}} {
		var st markdownui.State
		h := testkit.New(t, func() { markdownui.Reader(&st, "# Head\n\n"+strings.Repeat("paragraph.\n\n", 20), opts) }, testkit.WithSize(440, 320))
		h.SettleFrames(3)
		if st.FocusRail() != opts.FocusRail {
			t.Error("rail option missing")
		}
		old := st.View()
		st.SetFocusRail(true)
		h.SettleFrames(3)
		if _, ok := st.FocusRailBlock(); !ok || old != st.View() {
			t.Errorf("missing rail or lost view, find=%v outline=%v", opts.Find, opts.TrackHeadings)
		}
	}
}
func TestStandaloneRailHandoff(t *testing.T) {
	var st markdownui.FocusRailState
	page := ui.NewSignal(40)
	exit := &ui.Transition{Animation: ui.Animation{Duration: 250 * time.Millisecond}, Opacity: true}
	h := testkit.New(t, func() {
		ui.For(func() []int { return []int{page.Get()} }, func(i int) int { return i }, func(i int) {
			markdownui.FocusRail(&st, markdownui.FocusRailOptions{Height: 120}, func(sc *markdownui.FocusRailScope) { sc.Track("row", func() { ui.Box().Style(s.Height(float32(i))) }) }).Style(ui.Animate(exit), s.Exit(s.Opacity(0)))
		})
	}, testkit.WithSize(440, 320))
	h.SettleFrames(3)
	page.Set(90)
	h.SettleFrames(3)
	if b, ok := st.ActiveBlock(); !ok || b.Bottom-b.Top != 90 {
		t.Fatalf("wrong page %v", b)
	}
}
func TestRailRangeSubscription(t *testing.T) {
	var st markdownui.State
	var top float32
	h := testkit.New(t, func() {
		markdownui.Reader(&st, focusRailTestDoc, markdownui.ReaderOptions{Height: 180, FocusRail: true})
		ui.Effect(func() { top, _, _ = st.FocusRailRange() })
	}, testkit.WithSize(440, 320))
	h.SettleFrames(3)
	st.Scroll().ScrollTo(0, st.Scroll().MaxY())
	h.Frame()
	h.Advance(50 * time.Millisecond)
	if x, _, _ := st.FocusRailRange(); x != top || x == 0 {
		t.Errorf("range subscription %g, rendered %g", top, x)
	}
}

func TestStandaloneRailEqualHeightReorder(t *testing.T) {
	var st markdownui.FocusRailState
	order := ui.NewSignal([3]int{1, 0, 2})
	shift := ui.NewSignal(float32(0))
	h := testkit.New(t, func() {
		markdownui.FocusRail(&st, markdownui.FocusRailOptions{Height: 120}, func(sc *markdownui.FocusRailScope) {
			ui.For(func() []int { rows := order.Get(); return rows[:] }, func(i int) int { return i }, func(i int) {
				if i == 0 {
					ui.Box().Style(s.Height(40))
					return
				}
				sc.Track(i, func() {
					ui.Box().Style(s.Height(40))
				}).Style(s.Dynamic(func() s.Attr { return s.Translate(0, shift.Get()) }))
			})
		})
	}, testkit.WithSize(420, 240), testkit.WithReduceMotion(true))
	check := func(top float32) {
		t.Helper()
		h.SettleFrames(3)
		if b, ok := st.ActiveBlock(); !ok || b.Top != top || b.Bottom != top+40 || b.Index != 0 {
			t.Errorf("active block %+v, want [%.1f, %.1f]", b, top, top+40)
		}
		if y, height, ok := st.Range(); !ok || y != top || height != 40 || h.FrameRequested() {
			t.Errorf("rail at %g height %g, want %g height 40 and no extra frame", y, height, top)
		}
	}
	check(0)
	order.Set([3]int{0, 2, 1})
	check(40)
	shift.Set(-12)
	check(28)
}
