package imageviewer_test

import (
	"image"
	"image/color"
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/imageviewer"
)

func upgradeBitmap(w int) *ui.Bitmap {
	img := image.NewRGBA(image.Rect(0, 0, w, w*5/8))
	for y := 0; y < img.Rect.Dy(); y++ {
		for x := 0; x < w; x++ {
			img.SetRGBA(x, y, color.RGBA{R: 255, A: 255})
		}
	}
	return ui.NewBitmap(img)
}

// Measure actual rendered image pixels as well as resolved state after layout.
// Red interiors distinguish the image from its border, shadow, and modal chrome.
func checkUpgradeWidth(t *testing.T, tt *ui.Tester, s *imageviewer.State, sourceW int, want float32) {
	t.Helper()
	if got := float32(sourceW) * s.EffectiveScale(); math.Abs(float64(got-want)) > 0.01 {
		t.Fatalf("laid-out DIP width=%g want=%g", got, want)
	}
	pixels := tt.Image()
	count := 0
	for y := pixels.Bounds().Dy()/2 - 30; y < pixels.Bounds().Dy()/2+70; y++ {
		span := 0
		for x := 0; x < pixels.Bounds().Dx(); x++ {
			p := pixels.RGBAAt(x, y)
			if p.R > 150 && p.G < 40 && p.B < 40 {
				span++
			}
		}
		count = max(count, span)
	}
	if math.Abs(float64(float32(count)-want)) > 5 {
		t.Fatalf("painted DIP width=%d want=%g", count, want)
	}
}

func TestResolutionUpgradePreservesLaidOutWidth(t *testing.T) {
	for _, tc := range []struct {
		name        string
		width, outs int
		fitted      bool
	}{
		{"tiny-actual", 40, 0, false}, {"ordinary-actual", 400, 0, false}, {"manual-below-floor", 400, 5, false}, {"fit", 400, 0, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, reduce := range []bool{true, false} {
				t.Run(map[bool]string{true: "reduced", false: "animated"}[reduce], func(t *testing.T) {
					var s imageviewer.State
					origin := imageviewer.Origin{Window: "window", Source: "figure", Item: "one"}
					req := s.Open(imageviewer.Item{Origin: origin, Image: upgradeBitmap(tc.width)})
					tt := ui.NewTester(func(c *ui.Context) { imageviewer.Viewer(c, &s, imageviewer.Options{ReduceMotion: reduce}) }, 1000, 720)
					tt.SetLocale("en")
					tt.Advance(time.Second)
					if !tc.fitted {
						s.ActualSize()
						tt.Frame()
					}
					for i := 0; i < tc.outs; i++ {
						s.ZoomOut()
						tt.Frame()
					}
					tt.Advance(time.Second)
					want := float32(tc.width) * s.EffectiveScale()
					checkUpgradeWidth(t, tt, &s, tc.width, want)
					for _, w := range []int{1600, 2400} {
						if !s.Apply(req, imageviewer.Item{Origin: origin, Image: upgradeBitmap(w)}) {
							t.Fatal("live upgrade rejected")
						}
						tt.Frame()
						expected := want
						if tc.fitted {
							expected = min(float32(w), float32(952), float32(632)*8/5)
						}
						// Check the first replacement frame as well as settled geometry. In fit
						// mode a new target legitimately animates; manual replacement stays put.
						if !tc.fitted {
							checkUpgradeWidth(t, tt, &s, w, expected)
						}
						tt.Advance(250 * time.Millisecond)
						checkUpgradeWidth(t, tt, &s, w, expected)
					}
					if !tc.fitted {
						tt.SetSize(1100, 800)
						tt.Frame()
						checkUpgradeWidth(t, tt, &s, 2400, want)
						before := s.EffectiveScale()
						tt.Pinch(550, 420, 0.8)
						wantOut := min(before, max(float32(0.1), before*0.8))
						if got := s.EffectiveScale(); math.Abs(float64(got-wantOut)) > 1e-6 {
							t.Fatalf("pinch out reached scale %g, want %g", got, wantOut)
						}
						before = s.EffectiveScale()
						tt.Pinch(550, 420, 1.1)
						if want := before * 1.1; math.Abs(float64(s.EffectiveScale()-want)) > 1e-6 {
							t.Fatalf("small pinch below manual floor jumped: got %g want %g", s.EffectiveScale(), want)
						}
						before = s.EffectiveScale()
						s.ZoomOut()
						tt.Frame()
						if got := s.EffectiveScale(); got > before {
							t.Fatalf("ZoomOut reversed: %g -> %g", before, got)
						}
						before = s.EffectiveScale()
						s.ZoomIn()
						tt.Frame()
						if got := s.EffectiveScale(); got <= before {
							t.Fatalf("ZoomIn failed: %g -> %g", before, got)
						}
						// Return to the normal manual interval, then verify both manual limits.
						for range 40 {
							s.ZoomIn()
							tt.Frame()
						}
						if got := s.EffectiveScale(); got != 8 {
							t.Fatalf("manual ceiling=%g", got)
						}
						for range 40 {
							s.ZoomOut()
							tt.Frame()
						}
						if got := s.EffectiveScale(); math.Abs(float64(got-0.1)) > 1e-6 {
							t.Fatalf("manual floor=%g", got)
						}
						s.ActualSize()
						tt.Frame()
						if s.EffectiveScale() != 1 {
							t.Fatal("ActualSize failed after upgrade")
						}
						tt.Press(550, 420)
						tt.Move(900, 600)
						tt.Release(900, 600)
						x, y := s.Pan()
						if x == 0 && y == 0 {
							t.Fatal("upgraded image did not pan")
						}
						if math.Abs(float64(x)) > 674 || math.Abs(float64(y)) > 394 {
							t.Fatalf("illegal pan %g,%g", x, y)
						}
						if !s.Apply(req, imageviewer.Item{Origin: origin, Image: upgradeBitmap(3200)}) {
							t.Fatal("panned upgrade rejected")
						}
						tt.Frame()
						if px, py := s.Pan(); math.Abs(float64(px-x)) > 0.01 || math.Abs(float64(py-y)) > 0.01 {
							t.Fatalf("upgrade moved legal pan: %g,%g -> %g,%g", x, y, px, py)
						}
						tt.SetSize(2500, 1800)
						tt.Frame()
						if px, py := s.Pan(); px != 0 || py != 0 {
							t.Fatalf("resize retained invalid pan %g,%g", px, py)
						}
						tt.SetSize(1100, 800)
						tt.Frame()
						s.Fit()
						tt.Frame()
						tt.Advance(time.Second)
						if !s.IsFitted() {
							t.Fatal("Fit failed after upgrade")
						}
						checkUpgradeWidth(t, tt, &s, 3200, 1052)
					}
					s.Invalidate(origin)
					if s.Apply(req, imageviewer.Item{Origin: origin, Image: upgradeBitmap(40)}) {
						t.Fatal("invalidated upgrade accepted")
					}
					s.Open(imageviewer.Item{Origin: origin, Image: upgradeBitmap(40)})
					tt.Frame()
					tt.Advance(time.Second)
					checkUpgradeWidth(t, tt, &s, 40, 40)
					if s.Apply(req, imageviewer.Item{Origin: origin, Image: upgradeBitmap(400)}) {
						t.Fatal("reopened viewer accepted stale upgrade")
					}
				})
			}
		})
	}
}

func TestZoomBeforeResolutionUpgradeLayout(t *testing.T) {
	for _, tc := range []struct {
		name   string
		actual bool
		zoom   func(*imageviewer.State, *ui.Tester)
		want   float32
	}{
		{
			name:   "pinch",
			actual: true,
			zoom:   func(_ *imageviewer.State, tt *ui.Tester) { tt.Pinch(400, 320, 1.1) },
			want:   44,
		},
		{
			name:   "wheel",
			actual: true,
			zoom:   func(_ *imageviewer.State, tt *ui.Tester) { tt.Wheel(400, 320, 0, -120) },
			want:   48,
		},
		{
			name: "fit step",
			zoom: func(s *imageviewer.State, tt *ui.Tester) { s.ZoomIn(); tt.Frame() },
			want: (800 - 48) * 1.5,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var s imageviewer.State
			req := s.Open(imageviewer.Item{Image: solidBitmap(40, 25)})
			tt := ui.NewTester(func(c *ui.Context) {
				imageviewer.Viewer(c, &s, imageviewer.Options{ReduceMotion: true})
			}, 800, 600)
			if tc.actual {
				s.ActualSize()
				tt.Frame()
			}
			if !s.Apply(req, imageviewer.Item{Image: solidBitmap(1600, 1000)}) {
				t.Fatal("live upgrade rejected")
			}
			tc.zoom(&s, tt)
			if got := 1600 * s.EffectiveScale(); math.Abs(float64(got-tc.want)) > 0.01 {
				t.Fatalf("zoom before upgrade layout produced %g DIPs, want %g", got, tc.want)
			}
		})
	}
}
