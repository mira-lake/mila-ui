package ui

import (
	"bytes"
	"fmt"
	"testing"
	"time"
)

func TestTextMotionUsesSpanLocalClustersWithoutRelayout(t *testing.T) {
	frame := TextMotionFrame{Glyphs: []TextGlyphMotion{{Opacity: 1}, {Opacity: 1}}, Active: true, FrameRate: 30}
	builds := 0
	tt := NewTester(func(c *Context) {
		builds++
		RichText(c, Span{Text: "xx"}, Span{Text: "AB", Motion: &frame}).FontSize(20)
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

func TestTextMotionRetainedLayoutMatchesNativeSingleLine(t *testing.T) {
	for _, direction := range []Direction{LeftToRight, RightToLeft} {
		for _, label := range []string{"A long status that needs native truncation", "第一行\n第二行\n第三行"} {
			for _, marker := range []string{"", "..."} {
				t.Run(fmt.Sprintf("%s/%s/%q", direction, label, marker), func(t *testing.T) {
					frame := &TextMotionFrame{}
					native := NewTester(func(c *Context) {
						Column(c).Size(200, 80).Direction(direction).Children(func() {
							RichText(c, Span{Text: label, Motion: frame}).Width(92).SingleLine().Ellipsis(marker).FontSize(14).FontWeight(500)
						})
					}, 200, 80)
					retained := NewTester(func(c *Context) {
						Column(c).Size(200, 80).Direction(direction).Children(func() {
							layout := ShapeRichTextWith([]Span{{Text: label, Motion: frame}}, Font{Family: c.Theme().Font, Size: 14, Weight: 500}, TextShape{Width: 92, MaxLines: 1, Ellipsis: marker, Direction: direction})
							_, h := layout.Size()
							Box(c).Size(92, h).Draw(func(p *Painter, r Rect) { p.TextLayout(layout, r.X, r.Y, p.Theme().Text) })
						})
					}, 200, 80)
					if !bytes.Equal(native.Image().Pix, retained.Image().Pix) {
						t.Fatal("retained truncation differs from native single-line text")
					}
				})
			}
		}
	}
}

func TestTextMotionFrameRate(t *testing.T) {
	for _, rates := range [][]float32{{0}, {30}, {60}, {30, 0}, {0, 30}, {30, 60}, {60, 30}} {
		tt := NewTester(func(c *Context) {
			var spans []Span
			for _, rate := range rates {
				spans = append(spans, Span{Text: "x", Motion: &TextMotionFrame{Active: true, FrameRate: rate}})
			}
			RichText(c, spans...)
		}, 100, 40)
		var fastest float32
		full := false
		for _, rate := range rates {
			full = full || rate == 0
			fastest = max(fastest, rate)
		}
		if !tt.rt.repainting || tt.rt.repaintFull != full || (!full && tt.rt.repaintRate != fastest) {
			t.Fatalf("rates %v: full=%v, fastest=%v", rates, tt.rt.repaintFull, tt.rt.repaintRate)
		}
	}
}

func TestTextMotionSweepFrameRate(t *testing.T) {
	sweep := func(rate float32, frame *TextSweepFrame) Span {
		return Span{Text: "sweep", Sweep: &TextSweep{Strength: 1, FrameRate: rate, Frame: frame}}
	}
	motion := func(rate float32) Span {
		return Span{Text: "motion", Motion: &TextMotionFrame{Active: true, FrameRate: rate}}
	}
	on := &TextSweepFrame{Strength: 1}
	off := &TextSweepFrame{}
	for _, tc := range []struct {
		name                string
		spans               []Span
		wantFrame, wantFull bool
		rate                float32
	}{
		{"zero sweep", []Span{{Text: "text", Sweep: &TextSweep{}}}, true, true, 0},
		{"display", []Span{sweep(0, nil)}, true, true, 0},
		{"negative rate", []Span{sweep(-1, on)}, true, true, 0},
		{"clock", []Span{sweep(30, nil)}, true, false, 30},
		{"shared frame", []Span{sweep(60, on)}, true, false, 60},
		{"paused", []Span{sweep(0, off)}, false, false, 0},
		{"faster sweep", []Span{motion(30), sweep(60, on)}, true, false, 60},
		{"faster motion", []Span{sweep(30, nil), motion(60)}, true, false, 60},
		{"uncapped sweep", []Span{motion(60), sweep(0, on)}, true, true, 0},
		{"uncapped motion", []Span{sweep(60, on), motion(0)}, true, true, 0},
		{"paused sweep with motion", []Span{sweep(0, off), motion(30)}, true, false, 30},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tt := NewTester(func(c *Context) { RichText(c, tc.spans...) }, 200, 40)
			if tt.rt.repainting != tc.wantFrame || tt.rt.repaintFull != tc.wantFull || tt.rt.repaintRate != tc.rate {
				t.Fatalf("requested=%v, full=%v, rate=%v", tt.rt.repainting, tt.rt.repaintFull, tt.rt.repaintRate)
			}
		})
	}
}
