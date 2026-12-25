package imageviewer_test

import (
	"image"
	"image/color"
	"math"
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
