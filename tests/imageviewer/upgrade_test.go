package imageviewer_test

import (
	"image"
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/imageviewer"
)

// Measure actual rendered image pixels as well as resolved state after layout.
// Red interiors distinguish the image from its border, shadow, and modal chrome.
func checkUpgradeWidth(t *testing.T, h *testkit.Harness, st *imageviewer.State, sourceW int, want float32) {
	t.Helper()
	if got := float32(sourceW) * st.EffectiveScale(); math.Abs(float64(got-want)) > 0.01 {
		t.Fatalf("laid-out DIP width=%g want=%g", got, want)
	}
	pixels := h.Image()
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
					var st imageviewer.State
					origin := imageviewer.Origin{Window: "window", Source: "figure", Item: "one"}
					req := st.Open(imageviewer.Item{Origin: origin, Image: upgradeBitmap(tc.width)})
					h := testkit.New(t, func() {
						imageviewer.Viewer(&st, imageviewer.Options{})
					}, testkit.WithSize(1000, 720), testkit.WithReduceMotion(reduce))
					h.SetLocale("en")
					advance := func(d time.Duration) {
						if !reduce {
							h.SetScale(0.25)
						}
						h.Advance(d)
						if !reduce {
							h.SetScale(1)
						}
					}
					advance(time.Second)
					if !tc.fitted {
						st.ActualSize()
						h.Frame()
					}
					for i := 0; i < tc.outs; i++ {
						st.ZoomOut()
						h.Frame()
					}
					advance(time.Second)
					want := float32(tc.width) * st.EffectiveScale()
					checkUpgradeWidth(t, h, &st, tc.width, want)
					for _, w := range []int{1600, 2400} {
						if !st.Apply(req, imageviewer.Item{Origin: origin, Image: upgradeBitmap(w)}) {
							t.Fatal("live upgrade rejected")
						}
						h.Frame()
						expected := want
						if tc.fitted {
							expected = min(float32(w), float32(952), float32(632)*8/5)
						}
						// Check the first replacement frame as well as settled geometry. In fit
						// mode a new target legitimately animates; manual replacement stays put.
						if !tc.fitted {
							checkUpgradeWidth(t, h, &st, w, expected)
						}
						advance(250 * time.Millisecond)
						checkUpgradeWidth(t, h, &st, w, expected)
					}
					if !tc.fitted {
						h.Resize(1100, 800)
						h.Frame()
						checkUpgradeWidth(t, h, &st, 2400, want)
						// The zoom and pan checks below use DIPs. Restore full
						// raster resolution before checking painted width again.
						h.SetScale(0.25)
						before := st.EffectiveScale()
						h.Pinch(pt(550, 420), 0.8)
						wantOut := min(before, max(float32(0.1), before*0.8))
						if got := st.EffectiveScale(); math.Abs(float64(got-wantOut)) > 1e-6 {
							t.Fatalf("pinch out reached scale %g, want %g", got, wantOut)
						}
						before = st.EffectiveScale()
						h.Pinch(pt(550, 420), 1.1)
						if want := before * 1.1; math.Abs(float64(st.EffectiveScale()-want)) > 1e-6 {
							t.Fatalf("small pinch below manual floor jumped: got %g want %g", st.EffectiveScale(), want)
						}
						before = st.EffectiveScale()
						st.ZoomOut()
						h.Frame()
						if got := st.EffectiveScale(); got > before {
							t.Fatalf("ZoomOut reversed: %g -> %g", before, got)
						}
						before = st.EffectiveScale()
						st.ZoomIn()
						h.Frame()
						if got := st.EffectiveScale(); got <= before {
							t.Fatalf("ZoomIn failed: %g -> %g", before, got)
						}
						// Return to the normal manual interval, then verify both manual limits.
						for i := 0; i < 40 && st.EffectiveScale() != 8; i++ {
							st.ZoomIn()
							h.Frame()
						}
						if got := st.EffectiveScale(); got != 8 {
							t.Fatalf("manual ceiling=%g", got)
						}
						st.ZoomIn()
						h.Frame()
						if got := st.EffectiveScale(); got != 8 {
							t.Fatalf("manual ceiling moved after another step: %g", got)
						}
						for i := 0; i < 40 && st.EffectiveScale() != 0.1; i++ {
							st.ZoomOut()
							h.Frame()
						}
						if got := st.EffectiveScale(); math.Abs(float64(got-0.1)) > 1e-6 {
							t.Fatalf("manual floor=%g", got)
						}
						st.ZoomOut()
						h.Frame()
						if got := st.EffectiveScale(); got != 0.1 {
							t.Fatalf("manual floor moved after another step: %g", got)
						}
						st.ActualSize()
						h.Frame()
						if st.EffectiveScale() != 1 {
							t.Fatal("ActualSize failed after upgrade")
						}
						h.Press(pt(550, 420), 0)
						h.MoveTo(pt(900, 600))
						h.Release(pt(900, 600))
						x, y := st.Pan()
						if x == 0 && y == 0 {
							t.Fatal("upgraded image did not pan")
						}
						if math.Abs(float64(x)) > 674 || math.Abs(float64(y)) > 394 {
							t.Fatalf("illegal pan %g,%g", x, y)
						}
						if !st.Apply(req, imageviewer.Item{Origin: origin, Image: upgradeBitmap(3200)}) {
							t.Fatal("panned upgrade rejected")
						}
						h.Frame()
						if px, py := st.Pan(); math.Abs(float64(px-x)) > 0.01 || math.Abs(float64(py-y)) > 0.01 {
							t.Fatalf("upgrade moved legal pan: %g,%g -> %g,%g", x, y, px, py)
						}
						h.Resize(2500, 1800)
						h.Frame()
						if px, py := st.Pan(); px != 0 || py != 0 {
							t.Fatalf("resize retained invalid pan %g,%g", px, py)
						}
						h.Resize(1100, 800)
						h.Frame()
						st.Fit()
						h.Frame()
						h.Advance(time.Second)
						h.SetScale(1)
						if !st.IsFitted() {
							t.Fatal("Fit failed after upgrade")
						}
						checkUpgradeWidth(t, h, &st, 3200, 1052)
					}
					st.Invalidate(origin)
					if st.Apply(req, imageviewer.Item{Origin: origin, Image: upgradeBitmap(40)}) {
						t.Fatal("invalidated upgrade accepted")
					}
					st.Open(imageviewer.Item{Origin: origin, Image: upgradeBitmap(40)})
					h.Frame()
					advance(time.Second)
					checkUpgradeWidth(t, h, &st, 40, 40)
					if st.Apply(req, imageviewer.Item{Origin: origin, Image: upgradeBitmap(400)}) {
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
		zoom   func(*imageviewer.State, *testkit.Harness)
		want   float32
	}{
		{
			name:   "pinch",
			actual: true,
			zoom:   func(_ *imageviewer.State, h *testkit.Harness) { h.Pinch(pt(400, 320), 1.1) },
			want:   44,
		},
		{
			name:   "wheel",
			actual: true,
			zoom:   func(_ *imageviewer.State, h *testkit.Harness) { h.Wheel(pt(400, 320), 0, -120, false, 0) },
			want:   48,
		},
		{
			name: "fit step",
			zoom: func(st *imageviewer.State, h *testkit.Harness) { st.ZoomIn(); h.Frame() },
			want: (800 - 48) * 1.5,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var st imageviewer.State
			req := st.Open(imageviewer.Item{Image: solidBitmap(40, 25)})
			h := testkit.New(t, func() {
				imageviewer.Viewer(&st, imageviewer.Options{})
			}, testkit.WithSize(800, 600), testkit.WithReduceMotion(true))
			if tc.actual {
				st.ActualSize()
				h.Frame()
			}
			if !st.Apply(req, imageviewer.Item{Image: solidBitmap(1600, 1000)}) {
				t.Fatal("live upgrade rejected")
			}
			tc.zoom(&st, h)
			if got := 1600 * st.EffectiveScale(); math.Abs(float64(got-tc.want)) > 0.01 {
				t.Fatalf("zoom before upgrade layout produced %g DIPs, want %g", got, tc.want)
			}
		})
	}
}

func TestDoubleClickUsesUpdatedFitBeforeLayout(t *testing.T) {
	var st imageviewer.State
	req := st.Open(imageviewer.Item{Image: solidBitmap(40, 25)})
	h := testkit.New(t, func() {
		imageviewer.Viewer(&st, imageviewer.Options{})
	}, testkit.WithSize(800, 600), testkit.WithReduceMotion(true))
	h.ClickAt(pt(400, 320))
	h.Advance(40 * time.Millisecond)
	if !st.Apply(req, imageviewer.Item{Image: solidBitmap(1600, 1000)}) {
		t.Fatal("image upgrade rejected")
	}
	h.ClickCount(pt(400, 320), 2)
	if st.IsFitted() || st.EffectiveScale() != 1 {
		t.Fatalf("double click on the upgraded image: fitted=%v scale=%v, want 1:1", st.IsFitted(), st.EffectiveScale())
	}
}

func TestPanShortcutUsesUpdatedBounds(t *testing.T) {
	var st imageviewer.State
	req := st.Open(imageviewer.Item{Image: solidBitmap(1000, 250)})
	st.ActualSize() // The displayed image can pan horizontally.
	h := testkit.New(t, func() {
		imageviewer.Viewer(&st, imageviewer.Options{})
	}, testkit.WithSize(800, 600), testkit.WithReduceMotion(true))
	if !st.Apply(req, imageviewer.Item{Image: solidBitmap(1500, 1200)}) {
		t.Fatal("image upgrade rejected")
	}
	h.Key(0, ui.KeyDown)
	if x, y := st.Pan(); x != 0 || y != -48 {
		t.Fatalf("pan on the updated image = (%v, %v), want (0, -48)", x, y)
	}
}

func TestPanClampingUsesLiveImageSizeAfterApply(t *testing.T) {
	// Stage in 800x600 without footer: stageW = 800 - 48 = 752, stageH = 600 - 64 - 24 = 512.
	for _, method := range []string{"drag", "scroll"} {
		t.Run("grow-vertical-"+method, func(t *testing.T) {
			var st imageviewer.State
			req := st.Open(imageviewer.Item{Image: solidBitmap(400, 250)})
			h := testkit.New(t, func() {
				imageviewer.Viewer(&st, imageviewer.Options{})
			}, testkit.WithSize(800, 600), testkit.WithReduceMotion(true))
			// ActualSize (400x250) + ZoomIn (600x375) leaves targetH=375 <= stageH=512
			// so vertical pan is disallowed before Apply.
			st.ActualSize()
			h.Frame()
			st.ZoomIn()
			h.Frame()

			// Apply a taller image before next layout: scale becomes 1.5 * (400/600) = 1.0,
			// so live span is 600x1000 -> live vertical pan limit = (1000 - 512) / 2 = 244.
			if !st.Apply(req, imageviewer.Item{Image: solidBitmap(600, 1000)}) {
				t.Fatal("live Apply rejected")
			}
			if method == "drag" {
				h.Press(pt(400, 320), 0)
				h.MoveTo(pt(400, 420))
				h.Release(pt(400, 420))
			} else {
				h.Scroll(pt(400, 320), 0, -100)
			}
			_, py := st.Pan()
			if math.Abs(float64(py-100)) > 1 {
				t.Fatalf("pan before replacement layout used stale height: got panY=%g, want 100", py)
			}
		})

		t.Run("shrink-vertical-"+method, func(t *testing.T) {
			var st imageviewer.State
			req := st.Open(imageviewer.Item{Image: solidBitmap(1600, 1000)})
			h := testkit.New(t, func() {
				imageviewer.Viewer(&st, imageviewer.Options{})
			}, testkit.WithSize(800, 600), testkit.WithReduceMotion(true))
			st.ActualSize()
			h.Frame()

			// Before Apply, targetH=1000 (> 512). Apply a shorter 1600x400 image before layout:
			// live span is 1600x400 -> live vertical pan limit is 0!
			if !st.Apply(req, imageviewer.Item{Image: solidBitmap(1600, 400)}) {
				t.Fatal("live Apply rejected")
			}
			if method == "drag" {
				h.Press(pt(400, 320), 0)
				h.MoveTo(pt(480, 440))
				h.Release(pt(480, 440))
			} else {
				h.Scroll(pt(400, 320), -80, -120)
			}
			px, py := st.Pan()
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

func TestApplyFooterBeforeLayout(t *testing.T) {
	img := solidBitmap(1600, 1200)
	for _, tc := range []struct {
		name       string
		old, next  imageviewer.Item
		hidden     bool
		sameHeight bool
	}{
		{"title", imageviewer.Item{}, imageviewer.Item{Title: "title"}, false, false},
		{"two lines", imageviewer.Item{Title: "title"}, imageviewer.Item{Metadata: "info", Caption: "caption"}, false, false},
		{"hidden caption", imageviewer.Item{}, imageviewer.Item{Caption: "caption"}, true, true},
		{"loading", imageviewer.Item{}, imageviewer.Item{Loading: true}, true, false},
		{"error cleared", imageviewer.Item{Error: "error"}, imageviewer.Item{}, false, false},
		{"rename", imageviewer.Item{Title: "before"}, imageviewer.Item{Title: "after"}, false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tc.old.Image, tc.next.Image = img, img
			run := func(layoutFirst bool) float32 {
				var s imageviewer.State
				req := s.Open(tc.old)
				update := ui.NewSignal(false)
				h := testkit.New(t, func() {
					imageviewer.Viewer(&s, imageviewer.Options{HideCaption: tc.hidden})
					ui.Watch(update.Get, func(active, _ bool) {
						if !active {
							return
						}
						fit := s.EffectiveScale()
						if !s.Apply(req, tc.next) {
							t.Fatal("apply rejected")
						}
						if !layoutFirst {
							s.ZoomIn()
							if tc.sameHeight && s.EffectiveScale() != fit*1.5 {
								t.Fatalf("same-height update delayed zoom from %g", fit)
							}
						}
					})
				}, testkit.WithSize(800, 600), testkit.WithReduceMotion(true))
				h.Frame()
				update.Set(true)
				h.Frame()
				if layoutFirst {
					s.ZoomIn()
					h.Frame()
				}
				if s.IsFitted() {
					t.Fatal("zoom did not run")
				}
				return s.EffectiveScale()
			}
			if got, want := run(false), run(true); got != want {
				t.Fatalf("without layout %g, with layout %g", got, want)
			}
		})
	}
}

func TestApplyWithinOpeningUsesCallerOrder(t *testing.T) {
	var st imageviewer.State
	req := st.Open(imageviewer.Item{})
	for _, img := range []*ui.Bitmap{solidBitmap(400, 200), solidBitmap(100, 50)} {
		if !st.Apply(req, imageviewer.Item{Image: img}) || st.Current().Image != img {
			t.Fatal("replacement within current opening rejected")
		}
	}
}

func TestQueuedZoomCancelsBackdropAfterUpgrade(t *testing.T) {
	for _, key := range []ui.Key{ui.KeyEqual, ui.Key1} {
		var st imageviewer.State
		req := st.Open(imageviewer.Item{Image: solidBitmap(400, 100)})
		h := testkit.New(t, func() { imageviewer.Viewer(&st, imageviewer.Options{}) }, testkit.WithSize(800, 600), testkit.WithReduceMotion(true))
		start := pt(10, 120)
		h.Press(start, 0)
		if !st.Apply(req, imageviewer.Item{Image: solidBitmap(1600, 400)}) {
			t.Fatal("upgrade rejected")
		}
		h.Key(0, key)
		h.Release(start)
		h.Frame()
		if !st.IsOpen() || st.IsFitted() {
			t.Errorf("key %v: open=%v fitted=%v", key, st.IsOpen(), st.IsFitted())
		}
	}
}
