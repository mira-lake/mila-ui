package imageviewer_test

import (
	"image"
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/imageviewer"
)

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
	// All subtests run sequentially. Keep the source pixels fixed while
	// allowing the renderer to reuse the bitmap's downsampled levels.
	bitmaps := make(map[int]*ui.Bitmap)
	upgradeBitmap := func(w int) *ui.Bitmap {
		if b := bitmaps[w]; b != nil {
			return b
		}
		img := image.NewRGBA(image.Rect(0, 0, w, w*5/8))
		n := copy(img.Pix, []byte{255, 0, 0, 255})
		for n < len(img.Pix) {
			n += copy(img.Pix[n:], img.Pix[:n])
		}
		b := ui.NewBitmap(img)
		bitmaps[w] = b
		return b
	}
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
					advance := func(d time.Duration) {
						if !reduce {
							tt.SetScale(0.25)
						}
						tt.Advance(d)
						if !reduce {
							tt.SetScale(1)
						}
					}
					advance(time.Second)
					if !tc.fitted {
						s.ActualSize()
						tt.Frame()
					}
					for i := 0; i < tc.outs; i++ {
						s.ZoomOut()
						tt.Frame()
					}
					advance(time.Second)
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
						advance(250 * time.Millisecond)
						checkUpgradeWidth(t, tt, &s, w, expected)
					}
					if !tc.fitted {
						tt.SetSize(1100, 800)
						tt.Frame()
						checkUpgradeWidth(t, tt, &s, 2400, want)
						// The zoom and pan checks below use DIPs. Restore full
						// raster resolution before checking painted width again.
						tt.SetScale(0.25)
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
						for i := 0; i < 40 && s.EffectiveScale() != 8; i++ {
							s.ZoomIn()
							tt.Frame()
						}
						if got := s.EffectiveScale(); got != 8 {
							t.Fatalf("manual ceiling=%g", got)
						}
						s.ZoomIn()
						tt.Frame()
						if got := s.EffectiveScale(); got != 8 {
							t.Fatalf("manual ceiling moved after another step: %g", got)
						}
						for i := 0; i < 40 && s.EffectiveScale() != 0.1; i++ {
							s.ZoomOut()
							tt.Frame()
						}
						if got := s.EffectiveScale(); math.Abs(float64(got-0.1)) > 1e-6 {
							t.Fatalf("manual floor=%g", got)
						}
						s.ZoomOut()
						tt.Frame()
						if got := s.EffectiveScale(); got != 0.1 {
							t.Fatalf("manual floor moved after another step: %g", got)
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
						tt.SetScale(1)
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
					advance(time.Second)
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

func TestDoubleClickUsesUpdatedFitBeforeLayout(t *testing.T) {
	var s imageviewer.State
	req := s.Open(imageviewer.Item{Image: solidBitmap(40, 25)})
	tt := ui.NewTester(func(c *ui.Context) {
		imageviewer.Viewer(c, &s, imageviewer.Options{ReduceMotion: true})
	}, 800, 600)
	tt.ClickAt(400, 320)
	tt.Advance(40 * time.Millisecond)
	if !s.Apply(req, imageviewer.Item{Image: solidBitmap(1600, 1000)}) {
		t.Fatal("image upgrade rejected")
	}
	tt.ClickAt(400, 320)
	if s.IsFitted() || s.EffectiveScale() != 1 {
		t.Fatalf("double click on the upgraded image: fitted=%v scale=%v, want 1:1", s.IsFitted(), s.EffectiveScale())
	}
}

func TestPanShortcutUsesUpdatedBounds(t *testing.T) {
	var s imageviewer.State
	req := s.Open(imageviewer.Item{Image: solidBitmap(1000, 250)})
	s.ActualSize() // The displayed image can pan horizontally.
	var afterViewer func()
	tt := ui.NewTester(func(c *ui.Context) {
		imageviewer.Viewer(c, &s, imageviewer.Options{ReduceMotion: true})
		if afterViewer != nil {
			afterViewer()
			afterViewer = nil
		}
	}, 800, 600)
	afterViewer = func() {
		if !s.Apply(req, imageviewer.Item{Image: solidBitmap(1500, 1200)}) {
			t.Fatal("image upgrade rejected")
		}
	}
	tt.Key(0, ui.KeyDown)
	if x, y := s.Pan(); x != 0 || y != -48 {
		t.Fatalf("pan on the updated image = (%v, %v), want (0, -48)", x, y)
	}
}

func TestPanClampingUsesLiveImageSizeAfterApply(t *testing.T) {
	// Stage in 800x600 without footer: stageW = 800 - 48 = 752, stageH = 600 - 64 - 24 = 512.
	for _, method := range []string{"drag", "scroll"} {
		t.Run("grow-vertical-"+method, func(t *testing.T) {
			var s imageviewer.State
			req := s.Open(imageviewer.Item{Image: solidBitmap(400, 250)})
			tt := ui.NewTester(func(c *ui.Context) {
				imageviewer.Viewer(c, &s, imageviewer.Options{ReduceMotion: true})
			}, 800, 600)
			// ActualSize (400x250) + ZoomIn (600x375) leaves targetH=375 <= stageH=512
			// so vertical pan is disallowed before Apply.
			s.ActualSize()
			tt.Frame()
			s.ZoomIn()
			tt.Frame()

			// Apply a taller image before next layout: scale becomes 1.5 * (400/600) = 1.0,
			// so live span is 600x1000 -> live vertical pan limit = (1000 - 512) / 2 = 244.
			if !s.Apply(req, imageviewer.Item{Image: solidBitmap(600, 1000)}) {
				t.Fatal("live Apply rejected")
			}
			if method == "drag" {
				tt.Press(400, 320)
				tt.Move(400, 420)
				tt.Release(400, 420)
			} else {
				tt.Scroll(400, 320, 0, -100)
			}
			_, py := s.Pan()
			if math.Abs(float64(py-100)) > 1 {
				t.Fatalf("pan before replacement layout used stale height: got panY=%g, want 100", py)
			}
		})

		t.Run("shrink-vertical-"+method, func(t *testing.T) {
			var s imageviewer.State
			req := s.Open(imageviewer.Item{Image: solidBitmap(1600, 1000)})
			tt := ui.NewTester(func(c *ui.Context) {
				imageviewer.Viewer(c, &s, imageviewer.Options{ReduceMotion: true})
			}, 800, 600)
			s.ActualSize()
			tt.Frame()

			// Before Apply, targetH=1000 (> 512). Apply a shorter 1600x400 image before layout:
			// live span is 1600x400 -> live vertical pan limit is 0!
			if !s.Apply(req, imageviewer.Item{Image: solidBitmap(1600, 400)}) {
				t.Fatal("live Apply rejected")
			}
			if method == "drag" {
				tt.Press(400, 320)
				tt.Move(480, 440)
				tt.Release(480, 440)
			} else {
				tt.Scroll(400, 320, -80, -120)
			}
			px, py := s.Pan()
			if math.Abs(float64(px-80)) > 1 {
				t.Fatalf("expected horizontal pan to remain legal: got panX=%g, want 80", px)
			}
			if py != 0 {
				t.Fatalf("vertical pan before replacement layout escaped live height bounds: got panY=%g, want 0", py)
			}
		})
	}
}

func TestRequestRejectsAnotherViewer(t *testing.T) {
	var first, second imageviewer.State
	item := imageviewer.Item{Origin: imageviewer.Origin{Item: "shared"}}
	foreign := first.Open(item)
	own := second.Open(item)
	item.Caption = "updated"
	if second.Apply(foreign, item) || second.Current().Caption != "" || !second.Apply(own, item) {
		t.Fatal("request crossed viewer ownership")
	}
}
