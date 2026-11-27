package button_test

import (
	"bytes"
	"syscall/js"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func TestButtonPhaseAcrossEpoch(t *testing.T) {
	for _, kind := range []string{"outline", "summary glyph"} {
		for name, at := range map[string]time.Time{"pre-epoch": time.Unix(-1, 0), "zero": {}} {
			t.Run(kind+"/"+name, func(t *testing.T) {
				view := func(c *ui.Context) {
					c.SetTheme(theme.Theme(true))
					style := button.Style{IconOnly: true, Busy: true}
					if kind == "outline" {
						button.LoadingButton(c, "Load", button.Options{Style: style})
					} else {
						button.PixelButton(c, "Load", button.PixelButtonOptions{Style: style, SummaryGlyph: true})
					}
				}
				// 546 seconds is an integer number of both 2.1s and 2.6s cycles.
				positive := time.Unix(1092+at.Unix()%546, 0)
				before := buttonTesterAt(t, view, at)
				after := buttonTesterAt(t, view, positive)
				ink := theme.TokensFor(theme.Theme(true)).Text.Primary
				sample := func(tt *ui.Tester) []byte {
					img := tt.Image()
					if kind == "outline" {
						return img.Pix
					}
					// Only the solid glyph ink can reach this color. The random
					// pixel field beneath it remains translucent.
					mask := make([]byte, 0, len(img.Pix)/4)
					for i := 0; i < len(img.Pix); i += 4 {
						var on byte
						if img.Pix[i] == ink.R && img.Pix[i+1] == ink.G && img.Pix[i+2] == ink.B {
							on = 1
						}
						mask = append(mask, on)
					}
					return mask
				}
				var initial []byte
				var moved bool
				for _, delta := range []time.Duration{0, 350 * time.Millisecond, 700 * time.Millisecond, 700 * time.Millisecond} {
					for _, tt := range []*ui.Tester{before, after} {
						tt.Advance(delta)
						tt.Frame()
					}
					got, want := sample(before), sample(after)
					if !bytes.Equal(got, want) {
						t.Fatalf("render differs at equivalent phases %v and %v", before.Now(), after.Now())
					}
					if initial == nil {
						initial = bytes.Clone(got)
					} else if !bytes.Equal(initial, got) {
						moved = true
					}
				}
				if !moved {
					t.Fatal("marker stayed still for all sampled phases")
				}
			})
		}
	}
}

func buttonTesterAt(t *testing.T, view func(*ui.Context), at time.Time) *ui.Tester {
	t.Helper()
	// Tester takes the host date at construction and owns its clock thereafter.
	date := js.Global().Get("Date")
	proto := date.Get("prototype")
	getTime := proto.Get("getTime")
	proto.Set("getTime", getTime.Call("bind", date.New(at.UnixMilli())))
	defer proto.Set("getTime", getTime)
	tt := ui.NewTester(view, 44, 44)
	if !tt.Now().Equal(at) {
		t.Fatalf("tester clock = %v, want %v", tt.Now(), at)
	}
	tt.SetScale(3)
	return tt
}
