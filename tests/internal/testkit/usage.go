package testkit

import (
	"bytes"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"
)

// UsagePixel samples a meter pixel in premultiplied RGBA.
func UsagePixel(img image.Image, x, y float32) [4]uint32 {
	r, g, b, a := img.At(int(x), int(y)).RGBA()
	return [4]uint32{r, g, b, a}
}

// UsageImageBytes encodes a meter frame as PNG.
func UsageImageBytes(t *testing.T, img image.Image) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

// UsageEvidence records a meter frame when evidence collection is enabled.
func UsageEvidence(t *testing.T, name string, img image.Image) {
	t.Helper()
	if dir := os.Getenv("MILA_USAGE_MOTION_EVIDENCE"); dir != "" {
		if err := os.WriteFile(filepath.Join(dir, name+".png"), UsageImageBytes(t, img), 0600); err != nil {
			t.Fatal(err)
		}
	}
}

// HasPendingWork checks a raw tester for pending animation, frames, or timers.
func HasPendingWork(tt *ui.Tester) bool {
	return tt.FrameRequested() || tt.Timers() != 0 || tt.Animating()
}

// AssertDisjoint verifies that two hit targets do not overlap.
func AssertDisjoint(t *testing.T, a, b ui.Rect) {
	t.Helper()
	if a.X < b.X+b.W && b.X < a.X+a.W && a.Y < b.Y+b.H && b.Y < a.Y+a.H {
		t.Fatalf("expected disjoint hit rects for A and B, got A=%+v B=%+v", a, b)
	}
}

// RequireMeterIdle checks a raw tester after a meter transition.
func RequireMeterIdle(t *testing.T, tt *ui.Tester, phase string) {
	t.Helper()
	if HasPendingWork(tt) {
		t.Fatalf("%s: timers=%d requested=%t animating=%t", phase, tt.Timers(), tt.FrameRequested(), tt.Animating())
	}
}
