package markdown_test

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	markdownui "github.com/mira-lake/mila-ui/ui/markdown"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func TestStreamSoftRevealSettlesWithoutReplayingHistory(t *testing.T) {
	var state markdownui.State
	sourceSig := ui.NewSignal("Already read.\n\n")
	streamingSig := ui.NewSignal(false)

	h := testkit.New(t, func() {
		markdownui.Reader(&state, sourceSig, markdownui.ReaderOptions{
			Streaming: streamingSig.Get,
			BodySize:  20,
		})
	}, testkit.WithSize(600, 300))
	h.Frame()

	r := h.MustFind("Already read.")
	h.Press(ui.Point{X: r.X + 1, Y: r.Y + r.H/2}, 0)
	h.MoveTo(ui.Point{X: r.X + 55, Y: r.Y + r.H/2})
	h.Release(ui.Point{X: r.X + 55, Y: r.Y + r.H/2})
	h.Key(ui.Cmd, ui.KeyC)
	selection := h.Clipboard()
	if selection == "" {
		t.Fatal("historical selection missing")
	}
	history := append([]byte(nil), h.Image().Pix...)

	streamingSig.Set(true)
	sourceSig.Set(sourceSig.Peek() + "New **中文** and English.")
	h.Frame()
	h.Advance(160 * time.Millisecond)
	if ui.Untrack(state.Revealed) {
		t.Fatal("fresh text skipped its soft arrival")
	}
	h.SetClipboard("")
	h.Key(ui.Cmd, ui.KeyC)
	if h.Clipboard() != selection {
		t.Fatal("soft arrival replaced historical selection")
	}
	for y := 0; y < 20; y++ {
		start := h.Image().PixOffset(0, y)
		if !bytes.Equal(history[start:start+h.Image().Stride], h.Image().Pix[start:start+h.Image().Stride]) {
			t.Fatal("appending replayed already-read text")
		}
	}

	// Host completion must keep the same native text and selection owner while
	// the final glyphs continue to settle.
	streamingSig.Set(false)
	h.Frame()
	if ui.Untrack(state.Revealed) {
		t.Fatal("host completion cut off the final entrance")
	}
	h.Advance(2 * time.Second)
	if !ui.Untrack(state.Revealed) {
		t.Fatal("final glyphs never settled")
	}
	h.SetClipboard("")
	h.Key(ui.Cmd, ui.KeyC)
	if h.Clipboard() != selection {
		t.Fatal("completion replaced historical selection")
	}
	if _, ok := h.Find("New 中文 and English."); !ok {
		t.Fatal("available text never reached native layout")
	}
	img := append([]byte(nil), h.Image().Pix...)
	h.Advance(2 * time.Second)
	if h.FrameRequested() || h.Timers() != 0 || !bytes.Equal(img, h.Image().Pix) {
		t.Fatalf("settled reader kept animating: frameReq=%v timers=%d", h.FrameRequested(), h.Timers())
	}
	if state.Native.Reveal != nil {
		t.Fatal("default effect replaced caller-owned configuration")
	}
}

func TestStreamReducedMotionPresentsAvailableTextImmediately(t *testing.T) {
	var state markdownui.State
	source := "中文与 English remain immediately readable."
	h := testkit.New(t, func() {
		markdownui.Reader(&state, source, markdownui.ReaderOptions{Streaming: prop.True})
	}, testkit.WithSize(600, 200), testkit.WithReduceMotion(true))
	h.Frame()

	if !ui.Untrack(state.Revealed) || !h.HasText(source) || h.FrameRequested() || h.Timers() != 0 {
		t.Fatalf("reduced motion delayed available text: revealed=%v frameReq=%v timers=%d",
			ui.Untrack(state.Revealed), h.FrameRequested(), h.Timers())
	}
}

func TestRevealAnchorAndReset(t *testing.T) {
	for _, action := range []string{"reset", "finish", "continue", "cancel", "reduce"} {
		t.Run(action, func(t *testing.T) {
			var st markdownui.State
			src := ui.NewSignal("# Start\n\n" + strings.Repeat("before\n\n", 32))
			stream := ui.NewSignal(false)
			h := testkit.New(t, func() {
				markdownui.Reader(&st, src, markdownui.ReaderOptions{Height: 160, Streaming: stream.Get})
			}, testkit.WithSize(420, 280))
			h.SettleFrames(3)
			stream.Set(true)
			h.Frame()
			st.ScrollToAnchor("late")
			src.Set(src.Peek() + strings.Repeat("more text ", 150) + "\n\n## Late\n\nrest")
			h.Frame()
			if st.Revealed() || h.Timers() == 0 {
				t.Fatal("expected active reveal")
			}
			if action == "reset" {
				st.Reset()
				if h.Timers() != 0 {
					t.Errorf("kept %d timers", h.Timers())
				}
				return
			}
			if action == "reduce" {
				h.SetReduceMotion(true)
			} else if action != "continue" {
				stream.Set(false)
			}
			if action == "cancel" {
				st.ScrollToAnchor("")
			}
			h.Frame()
			h.Advance(3 * time.Second)
			h.SettleFrames(4)
			if !st.Revealed() || (st.Scroll().Y() > 50) != (action != "cancel") {
				t.Errorf("revealed=%v y=%g", st.Revealed(), st.Scroll().Y())
			}
		})
	}
}
func TestRefreshNativeBreaksAndWrap(t *testing.T) {
	var st markdownui.State
	h := testkit.New(t, func() { markdownui.Reader(&st, "甲\n乙", markdownui.ReaderOptions{Height: 120}) }, testkit.WithSize(420, 280))
	h.SettleFrames(2)
	st.Native.WrapCode = true
	st.Native.PreserveLineBreaks = true
	st.Refresh()
	h.SettleFrames(3)
	if !st.WrapCode() || !h.HasText("甲\n乙") {
		t.Errorf("wrap=%v texts=%q", st.WrapCode(), h.Texts())
	}
}
