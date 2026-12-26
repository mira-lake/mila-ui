package imageviewer_test

import (
	"image"
	"image/color"
	"math"
	"runtime"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/imageviewer"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func alternatingRedBlackStripes(w, h int) *ui.Bitmap {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		row := y * img.Stride
		for x := range w {
			off := row + x*4
			if x%2 == 1 {
				img.Pix[off] = 255
			}
			img.Pix[off+3] = 255
		}
	}
	return ui.NewBitmap(img)
}

func redBoundingBox(img *image.RGBA) (minX, minY, maxX, maxY int, found bool) {
	b := img.Bounds()
	minX, minY = b.Max.X, b.Max.Y
	maxX, maxY = b.Min.X-1, b.Min.Y-1
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			p := img.RGBAAt(x, y)
			if p.R > 180 && p.G < 60 && p.B < 60 {
				if x < minX {
					minX = x
				}
				if x > maxX {
					maxX = x
				}
				if y < minY {
					minY = y
				}
				if y > maxY {
					maxY = y
				}
				found = true
			}
		}
	}
	return minX, minY, maxX, maxY, found
}

func TestLargeBitmapActualSizePreservesPixelDetail(t *testing.T) {
	for _, tc := range []struct {
		name string
		w, h int
	}{
		{"small-400x200", 400, 200},
		{"large-3200x200", 3200, 200},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var state imageviewer.State
			state.Open(imageviewer.Item{
				Origin: imageviewer.Origin{Window: "w", Source: "detail", Item: tc.name},
				Image:  alternatingRedBlackStripes(tc.w, tc.h),
			})
			h := testkit.New(t, func() {
				imageviewer.Viewer(&state, imageviewer.Options{})
			}, testkit.WithSize(800, 600), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
			h.Frame()

			state.ActualSize()
			h.Frame()

			pixels := h.Image()
			cy := 64 + (600-64-24)/2
			var reds [12]uint8
			lowCount, highCount := 0, 0
			for i := range reds {
				r := pixels.RGBAAt(394+i, cy).R
				reds[i] = r
				if r < 40 {
					lowCount++
				} else if r > 215 {
					highCount++
				}
			}
			if lowCount < 5 || highCount < 5 {
				t.Fatalf("%s at 1:1 lost 1px vertical stripe detail: center R=%v", tc.name, reds)
			}
		})
	}
}

func TestImageContentMatchesFullSizeWithoutBorderClipAndTinyVisible(t *testing.T) {
	red := color.RGBA{R: 255, G: 0, B: 0, A: 255}
	cases := []struct {
		name             string
		w, h             int
		wantActualW      int
		wantActualH      int
		wantEightXMinW   int
		wantEightXMinH   int
		wantVisibleAtFit bool
	}{
		{"40x25", 40, 25, 40, 25, 318, 198, true},
		{"8x8", 8, 8, 8, 8, 64, 64, true},
		{"1x1", 1, 1, 1, 1, 8, 8, true},
		{"1x1200", 1, 1200, 1, 600, 8, 600, true},
		{"4x1200", 4, 1200, 4, 600, 32, 600, true},
		{"10x12000", 10, 12000, 10, 600, 80, 600, true},
		{"12000x10", 12000, 10, 800, 10, 800, 80, true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var state imageviewer.State
			state.Open(imageviewer.Item{
				Origin: imageviewer.Origin{Window: "w", Source: "bounds", Item: tc.name},
				Image:  uniformBitmap(tc.w, tc.h, red),
			})
			h := testkit.New(t, func() {
				imageviewer.Viewer(&state, imageviewer.Options{})
			}, testkit.WithSize(800, 600), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
			h.Frame()

			if tc.wantVisibleAtFit {
				if _, _, _, _, ok := redBoundingBox(h.Image()); !ok {
					t.Fatalf("%s invisible at Fit", tc.name)
				}
			}

			state.ActualSize()
			h.Frame()
			minX, minY, maxX, maxY, ok := redBoundingBox(h.Image())
			if !ok {
				t.Fatalf("%s invisible at 1:1", tc.name)
			}
			gotW, gotH := maxX-minX+1, maxY-minY+1
			if math.Abs(float64(gotW-tc.wantActualW)) > 1 || math.Abs(float64(gotH-tc.wantActualH)) > 1 {
				t.Fatalf("%s at 1:1 painted red box = %dx%d, want %dx%d", tc.name, gotW, gotH, tc.wantActualW, tc.wantActualH)
			}

			// Step up to 8x magnification.
			for range 12 {
				state.ZoomIn()
			}
			h.Frame()
			if state.EffectiveScale() != 8 {
				t.Fatalf("%s did not reach 8x: got %v", tc.name, state.EffectiveScale())
			}
			minX, minY, maxX, maxY, ok = redBoundingBox(h.Image())
			if !ok {
				t.Fatalf("%s invisible at 8x", tc.name)
			}
			gotW, gotH = maxX-minX+1, maxY-minY+1
			if gotW < tc.wantEightXMinW || gotH < tc.wantEightXMinH {
				t.Fatalf("%s at 8x painted red box = %dx%d, want at least %dx%d", tc.name, gotW, gotH, tc.wantEightXMinW, tc.wantEightXMinH)
			}
		})
	}
}

func TestHighDPIAndWideSVGRendersWithoutVanishing(t *testing.T) {
	svg := ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="5000" height="160" viewBox="0 0 5000 160"><rect width="5000" height="160" fill="#e61919"/></svg>`))

	for _, tc := range []struct {
		name     string
		winW     float32
		winH     float32
		scale    float32
		test1to1 bool
	}{
		{"2560x240-scale1", 2560, 240, 1, true},
		{"2560x240-scale2", 2560, 240, 2, true},
		{"4300x256-scale1", 4300, 256, 1, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var state imageviewer.State
			state.Open(imageviewer.Item{
				Origin: imageviewer.Origin{Window: "w", Source: "svg", Item: tc.name},
				Image:  svg,
			})
			h := testkit.New(t, func() {
				imageviewer.Viewer(&state, imageviewer.Options{})
			}, testkit.WithSize(tc.winW, tc.winH), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
			h.SetScale(tc.scale)
			h.Frame()

			minX, minY, maxX, maxY, ok := redBoundingBox(h.Image())
			if !ok || maxX-minX+1 < int(tc.winW*tc.scale*0.8) {
				t.Fatalf("%s Fit SVG vanished or truncated: ok=%v box=(%d,%d)-(%d,%d)", tc.name, ok, minX, minY, maxX, maxY)
			}
			if tc.test1to1 {
				state.ActualSize()
				h.Frame()
				minX, minY, maxX, maxY, ok = redBoundingBox(h.Image())
				if !ok || maxX-minX+1 < int(tc.winW*tc.scale*0.8) {
					t.Fatalf("%s 1:1 SVG vanished or truncated: ok=%v box=(%d,%d)-(%d,%d)", tc.name, ok, minX, minY, maxX, maxY)
				}
			}
		})
	}
}

func TestLargeBitmapActualSizeFirstFrameSkipsDownsample(t *testing.T) {
	bmp := alternatingRedBlackStripes(3200, 1600)
	var state imageviewer.State
	state.Open(imageviewer.Item{
		Origin: imageviewer.Origin{Window: "w", Source: "large-actual", Item: "img"},
		Image:  bmp,
	})
	state.ActualSize()

	h := testkit.New(t, func() {
		imageviewer.Viewer(&state, imageviewer.Options{})
	}, testkit.WithSize(800, 600), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
	h.Advance(time.Millisecond)

	pixels := h.Image()
	cy := 64 + (600-64-24)/2
	low, high := 0, 0
	for i := range 12 {
		r := pixels.RGBAAt(394+i, cy).R
		if r < 40 {
			low++
		} else if r > 215 {
			high++
		}
	}
	if low < 5 || high < 5 {
		t.Fatalf("large bitmap opened directly at 1:1 lost stripe detail: low=%d high=%d", low, high)
	}
}

func BenchmarkLargeBitmapFirstFrame(b *testing.B) {
	for _, tc := range []struct {
		name   string
		w, h   int
		actual bool
	}{
		{"600x400-fit", 600, 400, false},
		{"3000x2000-fit", 3000, 2000, false},
		{"3000x2000-actual", 3000, 2000, true},
		{"6000x4000-fit", 6000, 4000, false},
		{"6000x4000-actual", 6000, 4000, true},
	} {
		b.Run(tc.name, func(b *testing.B) {
			src := image.NewRGBA(image.Rect(0, 0, tc.w, tc.h))
			for i := 0; i < len(src.Pix); i += 4 {
				src.Pix[i] = 180
				src.Pix[i+1] = 80
				src.Pix[i+2] = 60
				src.Pix[i+3] = 255
			}
			var state imageviewer.State
			origin := imageviewer.Origin{Window: "w", Source: "bench", Item: tc.name}
			req := state.Open(imageviewer.Item{Origin: origin, Loading: true})
			if tc.actual {
				state.ActualSize()
			}
			h := testkit.New(b, func() {
				imageviewer.Viewer(&state, imageviewer.Options{})
			}, testkit.WithSize(800, 600), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
			h.Frame()

			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				b.StopTimer()
				bmp := ui.NewBitmap(src)
				b.StartTimer()
				state.Apply(req, imageviewer.Item{Origin: origin, Image: bmp})
				h.Frame()
				_ = h.Image()
			}
		})
	}
}

func TestLargeSVGContinuousPinchAvoidsRepeatedRasterization(t *testing.T) {
	svg := ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="1500" height="1500" viewBox="0 0 1500 1500"><rect width="1500" height="1500" fill="#182030"/><circle cx="750" cy="750" r="680" fill="#e62020"/></svg>`))
	var state imageviewer.State
	state.Open(imageviewer.Item{
		Origin: imageviewer.Origin{Window: "w", Source: "svg-pinch", Item: "circle"},
		Image:  svg,
	})
	h := testkit.New(t, func() {
		imageviewer.Viewer(&state, imageviewer.Options{})
	}, testkit.WithSize(800, 600), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
	h.SetScale(2)
	h.Frame()

	state.ActualSize()
	h.Frame()
	_ = h.Image()

	var before, after runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&before)

	center := pt(400, 320)
	for range 6 {
		h.Pinch(center, 1.02)
		h.Frame()
	}

	runtime.ReadMemStats(&after)
	allocMiB := float64(after.TotalAlloc-before.TotalAlloc) / (1024 * 1024)
	t.Logf("6x Pinch(1.02) on 1500x1500 SVG @2x TotalAlloc=%.3f MiB", allocMiB)
	if allocMiB > 4 {
		t.Fatalf("continuous SVG pinch re-rasterized repeatedly: TotalAlloc=%.3f MiB (limit 4 MiB)", allocMiB)
	}
	if _, _, _, _, ok := redBoundingBox(h.Image()); !ok {
		t.Fatal("SVG lost visible content during continuous pinch")
	}

	// After gesture settles, viewer must refine cleanly and stop requesting frames.
	h.Advance(300 * time.Millisecond)
	if h.FrameRequested() {
		t.Fatal("SVG viewer still requesting frames after pinch settled")
	}
	if _, _, _, _, ok := redBoundingBox(h.Image()); !ok {
		t.Fatal("settled SVG lost visible content after continuous pinch")
	}
}

func BenchmarkLargeSVGContinuousPinch(b *testing.B) {
	svg := ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="1500" height="1500" viewBox="0 0 1500 1500"><rect width="1500" height="1500" fill="#182030"/><circle cx="750" cy="750" r="680" fill="#e62020"/></svg>`))
	var state imageviewer.State
	state.Open(imageviewer.Item{
		Origin: imageviewer.Origin{Window: "w", Source: "svg-bench", Item: "circle"},
		Image:  svg,
	})
	h := testkit.New(b, func() {
		imageviewer.Viewer(&state, imageviewer.Options{})
	}, testkit.WithSize(800, 600), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
	h.SetScale(2)
	h.Frame()
	state.ActualSize()
	h.Frame()

	center := pt(400, 320)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		state.ActualSize()
		h.Frame()
		for range 6 {
			h.Pinch(center, 1.02)
			h.Frame()
		}
	}
}

func TestBitmapInPlaceUpdateRefreshesDownsampledView(t *testing.T) {
	solidRGBA := func(w, h int, c color.RGBA) *image.RGBA {
		img := image.NewRGBA(image.Rect(0, 0, w, h))
		for i := 0; i < len(img.Pix); i += 4 {
			img.Pix[i] = c.R
			img.Pix[i+1] = c.G
			img.Pix[i+2] = c.B
			img.Pix[i+3] = c.A
		}
		return img
	}
	red := color.RGBA{R: 240, G: 20, B: 20, A: 255}
	blue := color.RGBA{R: 20, G: 40, B: 240, A: 255}
	green := color.RGBA{R: 20, G: 220, B: 40, A: 255}

	bmp := ui.NewBitmap(solidRGBA(1800, 400, red))
	origin := imageviewer.Origin{Window: "w", Source: "inplace", Item: "bmp"}
	var state imageviewer.State
	req := state.Open(imageviewer.Item{Origin: origin, Image: bmp})

	h := testkit.New(t, func() {
		imageviewer.Viewer(&state, imageviewer.Options{})
	}, testkit.WithSize(800, 600), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
	h.Frame()

	cy := 64 + (600-64-24)/2
	p0 := h.Image().RGBAAt(400, cy)
	if p0.R < 200 || p0.B > 60 {
		t.Fatalf("expected initial red center pixel, got %+v", p0)
	}

	// Update pixels in-place on the same Bitmap while displayed downsampled at Fit.
	bmp.Update(solidRGBA(1800, 400, blue))
	if !h.FrameRequested() {
		t.Fatal("Bitmap.Update did not request a repaint frame for mounted viewer")
	}
	h.Frame()
	p1 := h.Image().RGBAAt(400, cy)
	if p1.B < 200 || p1.R > 60 {
		t.Fatalf("Bitmap.Update in downsampled Fit view kept stale pixels: got %+v, want blue", p1)
	}

	// Explicit Apply with the same Bitmap pointer after another in-place Update must also refresh.
	bmp.Update(solidRGBA(1800, 400, green))
	state.Apply(req, imageviewer.Item{Origin: origin, Image: bmp})
	h.Frame()
	p2 := h.Image().RGBAAt(400, cy)
	if p2.G < 180 || p2.B > 60 {
		t.Fatalf("Apply with same updated Bitmap pointer kept stale pixels: got %+v, want green", p2)
	}
}

func TestSliverSVGPreservesExactHeightWhenRasterCapped(t *testing.T) {
	for _, tc := range []struct {
		name  string
		svg   string
		wantH int
	}{
		{"40000x14", `<svg xmlns="http://www.w3.org/2000/svg" width="40000" height="14" viewBox="0 0 40000 14"><rect width="40000" height="14" fill="#e61919"/></svg>`, 14},
		{"40000x23", `<svg xmlns="http://www.w3.org/2000/svg" width="40000" height="23" viewBox="0 0 40000 23"><rect width="40000" height="23" fill="#e61919"/></svg>`, 23},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var state imageviewer.State
			state.Open(imageviewer.Item{
				Origin: imageviewer.Origin{Window: "w", Source: "svg-sliver", Item: tc.name},
				Image:  ui.MustParseSVG([]byte(tc.svg)),
			})
			h := testkit.New(t, func() {
				imageviewer.Viewer(&state, imageviewer.Options{})
			}, testkit.WithSize(800, 600), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
			h.Frame()

			state.ActualSize()
			h.Frame()
			_, minY, _, maxY, ok := redBoundingBox(h.Image())
			if !ok {
				t.Fatalf("%s SVG vanished at 1:1", tc.name)
			}
			gotH := maxY - minY + 1
			if math.Abs(float64(gotH-tc.wantH)) > 1 {
				t.Fatalf("%s SVG at 1:1 painted height = %d px, want %d px", tc.name, gotH, tc.wantH)
			}
		})
	}
}

func TestSliverImageVisiblePixelClickKeepsViewerOpen(t *testing.T) {
	red := color.RGBA{R: 255, G: 0, B: 0, A: 255}
	for _, tc := range []struct {
		name  string
		winW  float32
		scale float32
	}{
		{"even-800-1x", 800, 1},
		{"odd-801-1x", 801, 1},
		{"even-800-2x", 800, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var state imageviewer.State
			state.Open(imageviewer.Item{
				Origin: imageviewer.Origin{Window: "w", Source: "sliver-hit", Item: tc.name},
				Image:  uniformBitmap(1, 12000, red),
			})
			h := testkit.New(t, func() {
				imageviewer.Viewer(&state, imageviewer.Options{})
			}, testkit.WithSize(tc.winW, 600), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
			h.SetScale(tc.scale)
			h.Frame()

			minX, minY, maxX, maxY, ok := redBoundingBox(h.Image())
			if !ok {
				t.Fatalf("%s sliver invisible at Fit", tc.name)
			}
			clickX := (float32(minX+maxX)*0.5 + 0.5) / tc.scale
			clickY := (float32(minY+maxY)*0.5 + 0.5) / tc.scale
			h.ClickAt(pt(clickX, clickY))
			if !state.IsOpen() {
				t.Fatalf("%s clicking visible red sliver pixel at (%.2f, %.2f) [px %d..%d, %d..%d] closed viewer",
					tc.name, clickX, clickY, minX, maxX, minY, maxY)
			}
		})
	}
}

func TestLargeSVGImmediateCloseAfterPinchSkipsReRasterization(t *testing.T) {
	svg := ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="1500" height="1500" viewBox="0 0 1500 1500"><rect width="1500" height="1500" fill="#182030"/><circle cx="750" cy="750" r="680" fill="#e62020"/></svg>`))
	var state imageviewer.State
	state.Open(imageviewer.Item{
		Origin: imageviewer.Origin{Window: "w", Source: "svg-exit", Item: "circle"},
		Image:  svg,
	})
	h := testkit.New(t, func() {
		imageviewer.Viewer(&state, imageviewer.Options{})
	}, testkit.WithSize(800, 600), testkit.WithMode(theme.AppearanceDark))
	h.SetScale(2)
	h.Advance(time.Second)

	state.ActualSize()
	h.Advance(time.Second)

	center := pt(400, 320)
	for range 6 {
		h.Pinch(center, 1.02)
		h.Frame()
	}

	// Dismiss immediately while the SVG settle timer is still pending so exit
	// animation runs without triggering a full-resolution re-rasterization.
	var before, after runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&before)

	state.Dismiss()
	h.Advance(350 * time.Millisecond)

	runtime.ReadMemStats(&after)
	allocMiB := float64(after.TotalAlloc-before.TotalAlloc) / (1024 * 1024)
	t.Logf("immediate close after 6x SVG pinch TotalAlloc=%.3f MiB", allocMiB)
	if allocMiB > 4 {
		t.Fatalf("closing after continuous SVG pinch triggered re-rasterization: TotalAlloc=%.3f MiB (limit 4 MiB)", allocMiB)
	}
}

func BenchmarkLargeSVGPinchThenExit(b *testing.B) {
	svg := ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="1500" height="1500" viewBox="0 0 1500 1500"><rect width="1500" height="1500" fill="#182030"/><circle cx="750" cy="750" r="680" fill="#e62020"/></svg>`))
	origin := imageviewer.Origin{Window: "w", Source: "svg-exit-bench", Item: "circle"}
	var state imageviewer.State
	h := testkit.New(b, func() {
		imageviewer.Viewer(&state, imageviewer.Options{})
	}, testkit.WithSize(800, 600), testkit.WithMode(theme.AppearanceDark))
	h.SetScale(2)

	center := pt(400, 320)
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		b.StopTimer()
		state.Open(imageviewer.Item{Origin: origin, Image: svg})
		h.Advance(time.Second)
		state.ActualSize()
		h.Advance(time.Second)
		for range 6 {
			h.Pinch(center, 1.02)
			h.Frame()
		}
		b.StartTimer()
		state.Dismiss()
		h.Advance(350 * time.Millisecond)
	}
}

func TestLargeSVGCrossTierAndReversePinchBudget(t *testing.T) {
	svg := ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="1500" height="1500" viewBox="0 0 1500 1500"><rect width="1500" height="1500" fill="#182030"/><circle cx="750" cy="750" r="680" fill="#e62020"/></svg>`))
	var state imageviewer.State
	state.Open(imageviewer.Item{
		Origin: imageviewer.Origin{Window: "w", Source: "svg-cross-tier", Item: "circle"},
		Image:  svg,
	})
	h := testkit.New(t, func() {
		imageviewer.Viewer(&state, imageviewer.Options{})
	}, testkit.WithSize(800, 600), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
	h.SetScale(2)
	h.Frame()

	// Fit on 800x600@2x has major axis 1024px. Step up across 2049px and reverse
	// slightly to 2046px then back to 2049px; should only allocate one 2048px tier
	// (~16-32 MiB) instead of jumping to 4094px (~206 MiB) and re-rasterizing back.
	center := pt(400, 320)
	var before, after runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&before)

	for _, f := range []float32{1.94, 1.036, 0.994, 1.006} {
		h.Pinch(center, f)
		h.Frame()
	}

	runtime.ReadMemStats(&after)
	allocMiB := float64(after.TotalAlloc-before.TotalAlloc) / (1024 * 1024)
	t.Logf("SVG cross-tier 1024->2049->2046->2049 TotalAlloc=%.2f MiB", allocMiB)
	if allocMiB > 64 {
		t.Fatalf("SVG tier crossing over-allocated (skipped nearest tier or thrashed on reverse): TotalAlloc=%.2f MiB (limit 64 MiB)", allocMiB)
	}
}

func TestLargeSVGFixedScalePanDoesNotReRasterize(t *testing.T) {
	svg := ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="1500" height="1501" viewBox="0 0 1500 1501"><rect width="1500" height="1501" fill="#182030"/><circle cx="750" cy="750" r="680" fill="#e62020"/></svg>`))
	var state imageviewer.State
	state.Open(imageviewer.Item{
		Origin: imageviewer.Origin{Window: "w", Source: "svg-pan", Item: "odd-h"},
		Image:  svg,
	})
	h := testkit.New(t, func() {
		imageviewer.Viewer(&state, imageviewer.Options{})
	}, testkit.WithSize(800, 600), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
	h.SetScale(1.5)
	h.Frame()

	state.ActualSize()
	h.Frame()
	state.ZoomIn() // 150% -> 2250 x 2251.5 DIP -> 3375 x 3377.25 dev px
	h.Frame()

	center := pt(400, 320)
	var before, after runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&before)

	_, py0 := state.Pan()
	for _, dy := range []float32{1, -1, 1, -1} {
		h.SendScroll(center, ui.ScrollEvent{Precise: true, Phase: ui.ScrollMoved, DX: 0, DY: dy})
		h.Frame()
	}
	h.SendScroll(center, ui.ScrollEvent{Precise: true, Phase: ui.ScrollMoved, DX: 0, DY: 1})
	h.Frame()
	_, py1 := state.Pan()
	if py1 == py0 {
		t.Fatalf("expected vertical pan to move, stayed at %v (scale=%v)", py1, state.EffectiveScale())
	}

	runtime.ReadMemStats(&after)
	allocMiB := float64(after.TotalAlloc-before.TotalAlloc) / (1024 * 1024)
	t.Logf("fixed-scale 1500x1501 SVG @1.5x vertical pan TotalAlloc=%.3f MiB", allocMiB)
	if allocMiB > 4 {
		t.Fatalf("fixed-scale SVG panning triggered re-rasterization: TotalAlloc=%.3f MiB (limit 4 MiB)", allocMiB)
	}
}

func TestBitmapInPlaceResizeUpdatesGeometryAndPreservesUpgradeScale(t *testing.T) {
	solidRGBA := func(w, h int, c color.RGBA) *image.RGBA {
		img := image.NewRGBA(image.Rect(0, 0, w, h))
		for i := 0; i < len(img.Pix); i += 4 {
			img.Pix[i] = c.R
			img.Pix[i+1] = c.G
			img.Pix[i+2] = c.B
			img.Pix[i+3] = c.A
		}
		return img
	}
	red := color.RGBA{R: 240, G: 20, B: 20, A: 255}
	blue := color.RGBA{R: 20, G: 40, B: 240, A: 255}

	blueBoundingBox := func(img *image.RGBA) (minX, minY, maxX, maxY int, found bool) {
		b := img.Bounds()
		minX, minY = b.Max.X, b.Max.Y
		maxX, maxY = b.Min.X-1, b.Min.Y-1
		for y := b.Min.Y; y < b.Max.Y; y++ {
			for x := b.Min.X; x < b.Max.X; x++ {
				p := img.RGBAAt(x, y)
				if p.B > 180 && p.R < 60 && p.G < 80 {
					if x < minX {
						minX = x
					}
					if x > maxX {
						maxX = x
					}
					if y < minY {
						minY = y
					}
					if y > maxY {
						maxY = y
					}
					found = true
				}
			}
		}
		return minX, minY, maxX, maxY, found
	}

	t.Run("resize-without-apply", func(t *testing.T) {
		bmp := ui.NewBitmap(solidRGBA(600, 100, red))
		var state imageviewer.State
		state.Open(imageviewer.Item{
			Origin: imageviewer.Origin{Window: "w", Source: "resize", Item: "bmp"},
			Image:  bmp,
		})
		h := testkit.New(t, func() {
			imageviewer.Viewer(&state, imageviewer.Options{})
		}, testkit.WithSize(800, 600), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
		h.Frame()

		bmp.Update(solidRGBA(100, 400, blue))
		for range 4 {
			if !h.FrameRequested() {
				break
			}
			h.Frame()
		}

		minX, minY, maxX, maxY, ok := blueBoundingBox(h.Image())
		if !ok {
			t.Fatal("in-place resized blue bitmap not visible")
		}
		gotW, gotH := maxX-minX+1, maxY-minY+1
		if math.Abs(float64(gotW-100)) > 2 || math.Abs(float64(gotH-400)) > 2 {
			t.Fatalf("in-place resized bitmap rendered at %dx%d, want 100x400 (old 600x100 geometry stale)", gotW, gotH)
		}
		if h.FrameRequested() {
			t.Fatal("viewer kept requesting frames after in-place resize settled")
		}
	})

	t.Run("same-pointer-highres-upgrade", func(t *testing.T) {
		bmp := ui.NewBitmap(solidRGBA(800, 400, red))
		origin := imageviewer.Origin{Window: "w", Source: "upgrade-inplace", Item: "bmp"}
		var state imageviewer.State
		req := state.Open(imageviewer.Item{Origin: origin, Image: bmp})
		h := testkit.New(t, func() {
			imageviewer.Viewer(&state, imageviewer.Options{})
		}, testkit.WithSize(800, 600), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
		h.Frame()

		state.ActualSize() // 800 DIP wide at 1.0x
		h.Frame()

		// Mutate the same Bitmap to 2x resolution and submit via Apply.
		bmp.Update(solidRGBA(1600, 800, red))
		if !state.Apply(req, imageviewer.Item{Origin: origin, Image: bmp}) {
			t.Fatal("Apply with upgraded same-pointer bitmap failed")
		}
		h.Frame()
		if math.Abs(float64(state.EffectiveScale()-0.5)) > 1e-3 {
			t.Fatalf("same-pointer 2x upgrade failed to preserve DIP span: scale=%.4f, want 0.5000", state.EffectiveScale())
		}

		// Calling Apply again after layout must not double-adjust the scale.
		if !state.Apply(req, imageviewer.Item{Origin: origin, Image: bmp}) {
			t.Fatal("second Apply failed")
		}
		h.Frame()
		if math.Abs(float64(state.EffectiveScale()-0.5)) > 1e-3 {
			t.Fatalf("repeated Apply double-adjusted scale: got %.4f, want 0.5000", state.EffectiveScale())
		}
	})
}

func TestBitmapInPlaceResizeBeforeLayoutDoesNotDoubleScaleCommands(t *testing.T) {
	solidRGBA := func(w, h int, c color.RGBA) *image.RGBA {
		img := image.NewRGBA(image.Rect(0, 0, w, h))
		for i := 0; i < len(img.Pix); i += 4 {
			img.Pix[i] = c.R
			img.Pix[i+1] = c.G
			img.Pix[i+2] = c.B
			img.Pix[i+3] = c.A
		}
		return img
	}
	red := color.RGBA{R: 240, G: 20, B: 20, A: 255}
	center := pt(400, 320)

	for _, tc := range []struct {
		name      string
		run       func(h *testkit.Harness, state *imageviewer.State, req imageviewer.Request, origin imageviewer.Origin, bmp *ui.Bitmap)
		wantScale float64
	}{
		{
			name: "update-then-actual",
			run: func(h *testkit.Harness, state *imageviewer.State, _ imageviewer.Request, _ imageviewer.Origin, bmp *ui.Bitmap) {
				bmp.Update(solidRGBA(1600, 800, red))
				state.ActualSize()
				h.Frame()
			},
			wantScale: 1.0,
		},
		{
			name: "update-actual-apply",
			run: func(h *testkit.Harness, state *imageviewer.State, req imageviewer.Request, origin imageviewer.Origin, bmp *ui.Bitmap) {
				bmp.Update(solidRGBA(1600, 800, red))
				state.ActualSize()
				state.Apply(req, imageviewer.Item{Origin: origin, Image: bmp})
				h.Frame()
			},
			wantScale: 1.0,
		},
		{
			name: "update-then-pinch",
			run: func(h *testkit.Harness, _ *imageviewer.State, _ imageviewer.Request, _ imageviewer.Origin, bmp *ui.Bitmap) {
				bmp.Update(solidRGBA(1600, 800, red))
				h.Pinch(center, 1.2)
				h.Frame()
			},
			wantScale: 0.564,
		},
		{
			name: "update-apply-then-pinch",
			run: func(h *testkit.Harness, state *imageviewer.State, req imageviewer.Request, origin imageviewer.Origin, bmp *ui.Bitmap) {
				bmp.Update(solidRGBA(1600, 800, red))
				state.Apply(req, imageviewer.Item{Origin: origin, Image: bmp})
				h.Pinch(center, 1.2)
				h.Frame()
			},
			wantScale: 0.564,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			bmp := ui.NewBitmap(solidRGBA(800, 400, red))
			origin := imageviewer.Origin{Window: "w", Source: "pre-layout-resize", Item: tc.name}
			var state imageviewer.State
			req := state.Open(imageviewer.Item{Origin: origin, Image: bmp})
			h := testkit.New(t, func() {
				imageviewer.Viewer(&state, imageviewer.Options{})
			}, testkit.WithSize(800, 600), testkit.WithMode(theme.AppearanceDark), testkit.WithReduceMotion(true))
			h.Frame()

			tc.run(h, &state, req, origin, bmp)
			if math.Abs(float64(state.EffectiveScale())-tc.wantScale) > 1e-3 {
				t.Fatalf("%s: EffectiveScale = %.4f, want %.4f", tc.name, state.EffectiveScale(), tc.wantScale)
			}
		})
	}
}
