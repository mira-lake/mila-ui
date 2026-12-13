package testkit

import (
	"bytes"
	"image"
	"image/color"
	"math"

	"github.com/egoist/mygo/ui"
)

// ToRGBA returns img as an *image.RGBA, converting it if necessary.
func ToRGBA(img image.Image) *image.RGBA {
	if img == nil {
		return nil
	}
	if rgba, ok := img.(*image.RGBA); ok {
		return rgba
	}
	b := img.Bounds()
	dst := image.NewRGBA(b)
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			dst.SetRGBA(x, y, color.RGBAModel.Convert(img.At(x, y)).(color.RGBA))
		}
	}
	return dst
}

// CloneRGBA returns an independent deep copy of src.
func CloneRGBA(src *image.RGBA) *image.RGBA {
	if src == nil {
		return nil
	}
	return &image.RGBA{
		Pix:    bytes.Clone(src.Pix),
		Stride: src.Stride,
		Rect:   src.Rect,
	}
}

// CropRGBA extracts a self-contained copy of the region r (in pixel
// coordinates) clipped to src.Bounds().
func CropRGBA(src *image.RGBA, r ui.Rect) *image.RGBA {
	if src == nil {
		return nil
	}
	clip := image.Rect(
		int(math.Floor(float64(r.X))),
		int(math.Floor(float64(r.Y))),
		int(math.Ceil(float64(r.X+r.W))),
		int(math.Ceil(float64(r.Y+r.H))),
	).Intersect(src.Bounds())
	dst := image.NewRGBA(image.Rect(0, 0, clip.Dx(), clip.Dy()))
	if clip.Empty() {
		return dst
	}
	rowBytes := clip.Dx() * 4
	for y := 0; y < clip.Dy(); y++ {
		srcOff := src.PixOffset(clip.Min.X, clip.Min.Y+y)
		dstOff := dst.PixOffset(0, y)
		copy(dst.Pix[dstOff:dstOff+rowBytes], src.Pix[srcOff:srcOff+rowBytes])
	}
	return dst
}

// SnapshotRGBA returns an independent copy of h's current rendered framebuffer.
func SnapshotRGBA(h *Harness) *image.RGBA {
	return h.SnapshotRGBA()
}

// SnapshotRGBA returns an independent copy of the harness's current rendered
// framebuffer so later frames cannot mutate the captured image.
func (h *Harness) SnapshotRGBA() *image.RGBA {
	return CloneRGBA(h.Image())
}

// ImagesEqual reports whether a and b have identical bounds and RGBA pixels.
func ImagesEqual(a, b image.Image) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	ra, rb := ToRGBA(a), ToRGBA(b)
	if ra.Bounds() != rb.Bounds() {
		return false
	}
	rect := ra.Bounds()
	rowBytes := rect.Dx() * 4
	if rowBytes == 0 || rect.Dy() == 0 {
		return true
	}
	if ra.Stride == rowBytes && rb.Stride == rowBytes && len(ra.Pix) == len(rb.Pix) {
		return bytes.Equal(ra.Pix, rb.Pix)
	}
	for y := rect.Min.Y; y < rect.Max.Y; y++ {
		aOff := ra.PixOffset(rect.Min.X, y)
		bOff := rb.PixOffset(rect.Min.X, y)
		if !bytes.Equal(ra.Pix[aOff:aOff+rowBytes], rb.Pix[bOff:bOff+rowBytes]) {
			return false
		}
	}
	return true
}

// DiffPixels returns the number of pixels that differ between a and b.
func DiffPixels(a, b image.Image) int {
	_, count := DiffBounds(a, b)
	return count
}

// DiffBounds returns the bounding rectangle and count of pixels that differ
// between a and b. When the images are equal, it returns an empty rectangle and
// zero count.
func DiffBounds(a, b image.Image) (image.Rectangle, int) {
	if a == nil && b == nil {
		return image.Rectangle{}, 0
	}
	if a == nil {
		rb := b.Bounds()
		return rb, rb.Dx() * rb.Dy()
	}
	if b == nil {
		ra := a.Bounds()
		return ra, ra.Dx() * ra.Dy()
	}
	ra, rb := ToRGBA(a), ToRGBA(b)
	union := ra.Bounds().Union(rb.Bounds())
	minX, minY := math.MaxInt, math.MaxInt
	maxX, maxY := math.MinInt, math.MinInt
	count := 0
	for y := union.Min.Y; y < union.Max.Y; y++ {
		for x := union.Min.X; x < union.Max.X; x++ {
			inA := image.Pt(x, y).In(ra.Bounds())
			inB := image.Pt(x, y).In(rb.Bounds())
			if inA != inB || (inA && ra.RGBAAt(x, y) != rb.RGBAAt(x, y)) {
				count++
				if x < minX {
					minX = x
				}
				if y < minY {
					minY = y
				}
				if x > maxX {
					maxX = x
				}
				if y > maxY {
					maxY = y
				}
			}
		}
	}
	if count == 0 {
		return image.Rectangle{}, 0
	}
	return image.Rect(minX, minY, maxX+1, maxY+1), count
}

// PaintedBounds returns the tight bounding rectangle of pixels in img whose
// color differs from bg by more than tol (Manhattan RGB distance, plus alpha
// delta when bg is transparent).
func PaintedBounds(img image.Image, bg color.RGBA, tol int) (image.Rectangle, bool) {
	rgba := ToRGBA(img)
	if rgba == nil {
		return image.Rectangle{}, false
	}
	b := rgba.Bounds()
	minX, minY := math.MaxInt, math.MaxInt
	maxX, maxY := math.MinInt, math.MinInt
	found := false
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			px := rgba.RGBAAt(x, y)
			painted := ColorDist(px, bg) > tol || (bg.A == 0 && int(px.A) > tol)
			if painted {
				found = true
				if x < minX {
					minX = x
				}
				if y < minY {
					minY = y
				}
				if x > maxX {
					maxX = x
				}
				if y > maxY {
					maxY = y
				}
			}
		}
	}
	if !found {
		return image.Rectangle{}, false
	}
	return image.Rect(minX, minY, maxX+1, maxY+1), true
}

// ColorDist returns the Manhattan RGB distance between a and b.
func ColorDist(a, b color.RGBA) int {
	return absUint8Diff(a.R, b.R) + absUint8Diff(a.G, b.G) + absUint8Diff(a.B, b.B)
}

// RGBANear reports whether every RGBA channel of a and b differs by at most tol.
func RGBANear(a, b color.RGBA, tol int) bool {
	return absUint8Diff(a.R, b.R) <= tol &&
		absUint8Diff(a.G, b.G) <= tol &&
		absUint8Diff(a.B, b.B) <= tol &&
		absUint8Diff(a.A, b.A) <= tol
}

func absUint8Diff(a, b uint8) int {
	if a > b {
		return int(a - b)
	}
	return int(b - a)
}
