package markdown_test

import (
	"bytes"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	native "github.com/egoist/mygo/ui/markdown"
	markdownui "github.com/mira-lake/mila-ui/ui/markdown"
)

func TestStreamSoftRevealSettlesWithoutReplayingHistory(t *testing.T) {
	var state markdownui.MarkdownState
	source, streaming := "Already read.\n\n", false
	revealed := false
	builds := 0
	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		revealed = native.Revealed(markdownui.MarkdownReader(c, &state, source, markdownui.MarkdownReaderOptions{Streaming: streaming, BodySize: 20}))
	}, 600, 300)
	r, ok := tt.Find("Already read.")
	if !ok {
		t.Fatal("historical text missing")
	}
	tt.Press(r.X+1, r.Y+r.H/2)
	tt.Move(r.X+55, r.Y+r.H/2)
	tt.Release(r.X+55, r.Y+r.H/2)
	tt.Key(ui.Cmd, ui.KeyC)
	selection := tt.Clipboard()
	if selection == "" {
		t.Fatal("historical selection missing")
	}
	history := append([]byte(nil), tt.Image().Pix...)
	streaming = true
	source += "New **中文** and English."
	tt.Frame()
	tt.Advance(160 * time.Millisecond)
	if revealed {
		t.Fatal("fresh text skipped its soft arrival")
	}
	tt.SetClipboard("")
	tt.Key(ui.Cmd, ui.KeyC)
	if tt.Clipboard() != selection {
		t.Fatal("soft arrival replaced historical selection")
	}
	bounds, ok := tt.Find("New 中文 and English.")
	if !ok {
		t.Fatal("available text never reached native layout")
	}
	for y := 0; y < 20; y++ {
		start := tt.Image().PixOffset(0, y)
		if !bytes.Equal(history[start:start+tt.Image().Stride], tt.Image().Pix[start:start+tt.Image().Stride]) {
			t.Fatal("appending replayed already-read text")
		}
	}
	// Host completion must keep the same native text and selection owner while
	// the final glyphs continue to settle.
	streaming = false
	tt.Frame()
	if revealed {
		t.Fatal("host completion cut off the final entrance")
	}
	tt.Advance(time.Second)
	if !revealed {
		t.Fatal("final glyphs never settled")
	}
	tt.SetClipboard("")
	tt.Key(ui.Cmd, ui.KeyC)
	if tt.Clipboard() != selection {
		t.Fatal("completion replaced historical selection")
	}
	settled, _ := tt.Find("New 中文 and English.")
	if bounds != settled {
		t.Fatal("reveal moved native selection/layout geometry")
	}
	image := append([]byte(nil), tt.Image().Pix...)
	before := builds
	tt.Advance(2 * time.Second)
	if builds != before || tt.FramePending() || !bytes.Equal(image, tt.Image().Pix) {
		t.Fatal("settled reader kept animating")
	}
	if state.Native.Reveal != nil {
		t.Fatal("default effect replaced caller-owned configuration")
	}
}

func TestStreamReducedMotionPresentsAvailableTextImmediately(t *testing.T) {
	var state markdownui.MarkdownState
	source := "中文与 English remain immediately readable."
	revealed := false
	tt := ui.NewTesterWith(func(c *ui.Context) {
		revealed = native.Revealed(markdownui.MarkdownReader(c, &state, source, markdownui.MarkdownReaderOptions{Streaming: true}))
	}, 600, 200, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	if !revealed || !tt.HasText(source) || tt.FramePending() {
		t.Fatal("reduced motion delayed available text")
	}
}
