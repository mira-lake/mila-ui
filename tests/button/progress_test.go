package button_test

import (
	"bytes"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
	"image"
	"testing"
	"time"
)

func buttonInterior(img *image.RGBA, r ui.Rect) []byte {
	var out []byte
	for y := int(r.Y) + 8; y < int(r.Y+r.H)-8; y++ {
		for x := int(r.X) + 8; x < int(r.X+r.W)-8; x++ {
			p := img.RGBAAt(x, y)
			out = append(out, p.R, p.G, p.B, p.A)
		}
	}
	return out
}

// buttonInkBounds finds the glyph footprint without including the outline.
func buttonInkBounds(img *image.RGBA, r ui.Rect) image.Rectangle {
	bg := img.RGBAAt(int(r.X)+8, int(r.Y)+8)
	base := int(bg.R) + int(bg.G) + int(bg.B)
	bounds := image.Rectangle{}
	for y := int(r.Y) + 8; y < int(r.Y+r.H)-8; y++ {
		for x := int(r.X) + 8; x < int(r.X+r.W)-8; x++ {
			p := img.RGBAAt(x, y)
			if int(p.R)+int(p.G)+int(p.B)-base > 50 {
				point := image.Rect(x, y, x+1, y+1)
				if bounds.Empty() {
					bounds = point
				} else {
					bounds = bounds.Union(point)
				}
			}
		}
	}
	return bounds
}

func TestOutlineLoadingKeepsContentAndPaintsWithoutRebuild(t *testing.T) {
	for _, dark := range []bool{false, true} {
		for _, kind := range []string{"text", "icon-text", "icon"} {
			busy, reduced, shown := false, false, true
			builds, calls := 0, 0
			tt := ui.NewTester(func(c *ui.Context) {
				builds++
				c.SetTheme(theme.Theme(dark))
				ui.Column(c).Fill().Padding(20).Children(func() {
					if !shown {
						return
					}
					c.Key("action")
					o := button.ButtonOptions{Style: button.ButtonStyle{Variant: button.Primary, Busy: busy, ReduceMotion: reduced}}
					if kind != "text" {
						o.Icon = icons.Download()
					}
					o.Style.IconOnly = kind == "icon"
					button.LoadingButton(c, "Submit", o).AlignSelf(ui.Start).OnClick(func() { calls++ })
				})
			}, 400, 140)
			before, _ := tt.Find("Submit")
			ink := buttonInkBounds(tt.Image(), before)
			idleContent := buttonInterior(tt.Image(), before)
			busy = true
			tt.Frame()
			after, _ := tt.Find("Submit")
			busyInk := buttonInkBounds(tt.Image(), after)
			if before != after || ink.Empty() || busyInk.Empty() || absInt(ink.Min.X-busyInk.Min.X) > 1 || absInt(ink.Max.X-busyInk.Max.X) > 1 || absInt(ink.Min.Y-busyInk.Min.Y) > 1 || absInt(ink.Max.Y-busyInk.Max.Y) > 1 {
				t.Fatalf("dark=%v kind=%s: loading changed content or geometry %v -> %v", dark, kind, before, after)
			}
			if !bytes.Equal(idleContent, buttonInterior(tt.Image(), after)) {
				t.Fatalf("dark=%v kind=%s: busy dimmed the label or icon", dark, kind)
			}
			_ = tt.Click("Submit")
			if calls != 0 {
				t.Fatal("busy action activated")
			}
			tt.Advance(time.Second)
			frame := bytes.Clone(tt.Image().Pix)
			busyContent := buttonInterior(tt.Image(), after)
			beforeBuilds := builds
			tt.Advance(time.Second)
			if bytes.Equal(frame, tt.Image().Pix) || builds != beforeBuilds || !bytes.Equal(busyContent, buttonInterior(tt.Image(), after)) {
				t.Fatal("outline must animate through paint without rebuilding")
			}
			reduced = true
			tt.Frame()
			tt.Advance(time.Second)
			frame = bytes.Clone(tt.Image().Pix)
			beforeBuilds = builds
			tt.Advance(time.Second)
			if !bytes.Equal(frame, tt.Image().Pix) || builds != beforeBuilds || tt.FramePending() {
				t.Fatal("reduced motion did not settle")
			}
			shown = false
			tt.Frame()
			tt.Advance(time.Second)
			if tt.FramePending() {
				t.Fatal("hidden outline still animates")
			}
		}
	}
}

func absInt(n int) int {
	if n < 0 {
		return -n
	}
	return n
}
