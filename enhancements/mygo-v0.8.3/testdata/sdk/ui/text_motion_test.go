package ui

import (
	"bytes"
	"testing"
	"time"
)

func TestTextMotionUsesSpanLocalClustersWithoutRelayout(t *testing.T) {
	frame := TextMotionFrame{Glyphs: []TextGlyphMotion{{Opacity: 1}, {Opacity: 1}}, Active: true}
	builds := 0
	tt := NewTester(func(c *Context) {
		builds++
		RichText(c, Span{Text: "xx"}, Span{Text: "AB", Motion: &frame}).FontSize(20).
			Draw(func(p *Painter, _ Rect) { p.AnimationFrameRate(30) })
	}, 200, 80)
	r, ok := tt.Find("xxAB")
	if !ok {
		t.Fatal("missing native text")
	}
	initial := append([]byte(nil), tt.Image().Pix...)
	count := builds
	frame.Glyphs[0] = TextGlyphMotion{Opacity: 0}
	frame.Glyphs[1] = TextGlyphMotion{Opacity: .7, OffsetY: 4, Blur: 1}
	tt.Advance(34 * time.Millisecond)
	after, _ := tt.Find("xxAB")
	if builds != count || after != r || !tt.HasText("xxAB") || bytes.Equal(initial, tt.Image().Pix) {
		t.Fatal("glyph motion rebuilt, changed geometry/semantics, or did not paint")
	}
	// The first span has no motion frame; source indices in the second span
	// must be rebased before looking up its two local poses.
	for y := 0; y < 40; y++ {
		for x := 0; x < 16; x++ {
			i := tt.Image().PixOffset(x, y)
			if !bytes.Equal(initial[i:i+4], tt.Image().Pix[i:i+4]) {
				t.Fatal("a later span's pose affected the prefix")
			}
		}
	}
	frame.Glyphs = nil
	tt.Advance(34 * time.Millisecond)
	if !bytes.Equal(initial, tt.Image().Pix) {
		t.Fatal("missing poses did not restore the ordinary glyphs")
	}
}
