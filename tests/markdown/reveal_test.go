package markdown_test

import (
	"bytes"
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
		markdownui.MarkdownReader(&state, sourceSig, markdownui.MarkdownReaderOptions{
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
		markdownui.MarkdownReader(&state, source, markdownui.MarkdownReaderOptions{Streaming: prop.True})
	}, testkit.WithSize(600, 200), testkit.WithReduceMotion(true))
	h.Frame()

	if !ui.Untrack(state.Revealed) || !h.HasText(source) || h.FrameRequested() || h.Timers() != 0 {
		t.Fatalf("reduced motion delayed available text: revealed=%v frameReq=%v timers=%d",
			ui.Untrack(state.Revealed), h.FrameRequested(), h.Timers())
	}
}
