package markdown

import (
	"bytes"
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestSoftRevealCurveAndSourceCorrection(t *testing.T) {
	// At Bezier parameter .5, x=.275 and y=.7625. Elapsed time is x.
	if v := softRevealEase(.275); math.Abs(float64(v-.7625)) > .0001 {
		t.Fatalf("curve=%v", v)
	}
	if softRevealEase(0) != 0 || softRevealEase(1) != 1 {
		t.Fatal("curve endpoints drift")
	}
	now := time.Unix(1, 0)
	rs := revealState{src: "original", shown: 8, marks: []revealMark{{0, now}}}
	tt := ui.NewTester(func(c *ui.Context) { rs.step(c, "replacement", true, &Reveal{Blur: 8, Rise: .35}) }, 400, 100)
	_ = tt
	if rs.fading() {
		t.Fatal("source correction reused old reveal marks")
	}
}

func TestSoftRevealUsesNativeGlyphMotionAndReturnsToExactText(t *testing.T) {
	for _, dark := range []bool{false, true} {
		source, streaming := "Stable.\n\n", false
		o := Options{Reveal: &Reveal{Fade: 700 * time.Millisecond, Blur: 8, Rise: .35}}
		var st *viewState
		tt := ui.NewTester(func(c *ui.Context) {
			var e ui.Element
			if streaming {
				e = Stream(c, source, &o)
			} else {
				e = View(c, source, &o)
			}
			st = *ui.Local(e, stateKey{}, newState)
		}, 600, 300)
		tt.SetDark(dark)
		streaming = true
		source += "New **words** 中文."
		tt.Frame()
		tt.Advance(120 * time.Millisecond)
		found := false
		for _, pc := range st.paras {
			for _, piece := range pc.p.pieces {
				for _, span := range piece.spans {
					if span.Motion != nil {
						for _, pose := range span.Motion.Glyphs {
							if pose.Opacity > 0 && pose.Opacity < 1 && pose.OffsetY > 0 && pose.Blur > 0 {
								found = true
							}
						}
					}
				}
			}
		}
		if !found {
			t.Fatal("text had no blurred, rising native glyphs")
		}
		streaming = false
		tt.Frame()
		tt.Advance(time.Second)
		if st.reveal.fading() {
			t.Fatal("reveal did not finish")
		}
		settled := append([]byte(nil), tt.Image().Pix...)
		o.Reveal = &Reveal{Fade: -1}
		tt.Frame()
		if !bytes.Equal(settled, tt.Image().Pix) {
			t.Fatal("settled effect differs from ordinary native rendering")
		}
	}
}
