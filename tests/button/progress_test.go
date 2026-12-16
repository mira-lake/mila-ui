package button_test

import (
	"bytes"
	"fmt"
	"image"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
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
	for _, mode := range []theme.AppearanceMode{theme.AppearanceLight, theme.AppearanceDark} {
		for _, kind := range []string{"text", "icon-text", "icon"} {
			t.Run(fmt.Sprintf("%v/%s", mode, kind), func(t *testing.T) {
				busy := ui.NewSignal(false)
				reduced := ui.NewSignal(false)
				shown := ui.NewSignal(true)
				calls := 0
				tt := testkit.New(t, func() {
					ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(20)).Children(func() {
						ui.Show(shown, func() {
							theme.WithReducedMotion(reduced, func() {
								o := button.Options{
									Style: button.Style{
										Variant:  button.Primary,
										Busy:     busy.Get,
										IconOnly: kind == "icon",
									},
								}
								if kind != "text" {
									o.Icon = icons.Download
								}
								button.LoadingButton("Submit", o).Style(s.AlignSelf(s.Start)).OnClick(func() { calls++ })
							})
						})
					})
				}, testkit.WithSize(400, 140), testkit.WithMode(mode))
				before := tt.MustFind("Submit")
				ink := buttonInkBounds(tt.Image(), before)
				idleContent := buttonInterior(tt.Image(), before)
				busy.Set(true)
				tt.Frame()
				after := tt.MustFind("Submit")
				busyInk := buttonInkBounds(tt.Image(), after)
				if before != after || ink.Empty() || busyInk.Empty() || absInt(ink.Min.X-busyInk.Min.X) > 1 || absInt(ink.Max.X-busyInk.Max.X) > 1 || absInt(ink.Min.Y-busyInk.Min.Y) > 1 || absInt(ink.Max.Y-busyInk.Max.Y) > 1 {
					t.Fatalf("mode=%v kind=%s: loading changed content or geometry %v -> %v", mode, kind, before, after)
				}
				if !bytes.Equal(idleContent, buttonInterior(tt.Image(), after)) {
					t.Fatalf("mode=%v kind=%s: busy dimmed the label or icon", mode, kind)
				}
				_ = tt.Click("Submit")
				if calls != 0 {
					t.Fatal("busy action activated")
				}
				tt.Advance(time.Second)
				frame := bytes.Clone(tt.Image().Pix)
				busyContent := buttonInterior(tt.Image(), after)
				tt.AssertBudget("outline animation paint-only", testkit.Budget{Made: testkit.Zero, Measured: testkit.Zero}, func() {
					tt.Advance(time.Second)
				})
				if bytes.Equal(frame, tt.Image().Pix) || !bytes.Equal(busyContent, buttonInterior(tt.Image(), after)) {
					t.Fatal("outline must animate through paint without altering interior content")
				}
				reduced.Set(true)
				tt.Frame()
				tt.Advance(time.Second)
				frame = bytes.Clone(tt.Image().Pix)
				tt.AssertBudget("outline reduced idle", testkit.Budget{Made: testkit.Zero, Measured: testkit.Zero}, func() {
					tt.Advance(time.Second)
				})
				if !bytes.Equal(frame, tt.Image().Pix) || testkit.MotionPending(tt) {
					t.Fatal("reduced motion did not settle")
				}
				shown.Set(false)
				tt.Frame()
				tt.Advance(time.Second)
				if testkit.MotionPending(tt) {
					t.Fatal("hidden outline still animates")
				}
			})
		}
	}
}

func absInt(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

func TestButtonProgressStopsPaint(t *testing.T) {
	for _, stop := range []string{"idle", "reduced", "unmount"} {
		t.Run(stop, func(t *testing.T) {
			busy := ui.NewSignal(true)
			shown := ui.NewSignal(true)
			tt := testkit.New(t, func() {
				motion.Adopt(motion.Policy{MaxFPS: 10})
				ui.Show(shown, func() {
					button.Button("Save", button.Options{Style: button.Style{Busy: busy.Get}, Progress: true})
				})
			})
			if delay, _ := tt.NextTimer(); delay != time.Second/10 || tt.Timers() != 1 {
				t.Fatalf("want one outline paint at 10 fps, got %d timers with delay %v", tt.Timers(), delay)
			}
			switch stop {
			case "idle":
				busy.Set(false)
			case "reduced":
				tt.SetReduceMotion(true)
			case "unmount":
				shown.Set(false)
			}
			tt.Frame()
			if n := tt.Timers(); n != 0 {
				t.Fatalf("stop left %d timers", n)
			}
		})
	}
}
