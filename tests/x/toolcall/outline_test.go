package toolcall_test

import (
	"fmt"
	"image"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/toolcall"
)

func runningHeader(t *testing.T, width float32, expanded, reduced bool, ms int64) *image.RGBA {
	t.Helper()
	// The first frame commits visibility. The next paints the activity at
	// the requested point in the orbit. Each tester frame advances 16 ms.
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12)).Children(func() {
			toolcall.ToolCall(ui.NewSignal(expanded), toolcall.Options{
				Name: prop.Str("Run"), Busy: prop.True,
				Detail: func() { ui.Text("Output").Style(s.Height(38)) },
			})
		})
	}, testkit.WithSize(width+24, 114), testkit.WithMode(theme.AppearanceDark),
		testkit.WithReduceMotion(reduced), testkit.WithNow(time.UnixMilli(ms-32)))
	h.Frame()
	r, ok := h.Find("Run")
	if !ok || r.W < width-4 || r.H < 24 {
		t.Fatalf("unexpected running header bounds %v", r)
	}
	return testkit.CropRGBA(h.Image(), r)
}

func TestToolCallOutlineContinuousTailAndShortPeak(t *testing.T) {
	for _, tc := range []struct {
		width float32
		ms    int64
	}{
		{156, 1800},
		{720, 2370},
		{1200, 2370},
	} {
		for _, expanded := range []bool{false, true} {
			t.Run(fmt.Sprintf("width=%v/open=%t", tc.width, expanded), func(t *testing.T) {
				img := runningHeader(t, tc.width, expanded, false, tc.ms)
				// On the dark surface the blue channel rises with the trail.
				// Check the actual blended stroke, including antialiasing.
				blue := func(x int) int { return int(img.RGBAAt(x, 0).B) }
				base, peak := blue(8), 8
				end := img.Bounds().Dx() - 8
				for x := 9; x < end; x++ {
					if blue(x) > blue(peak) {
						peak = x
					}
				}
				if blue(peak) < base+90 || peak < 60 || peak >= end-3 {
					t.Fatalf("missing isolated head: base=%d peak=%d at %d", base, blue(peak), peak)
				}
				rises, bright := 0, 0
				for x := 9; x < end; x++ {
					delta := blue(x) - blue(x-1)
					if x <= peak && delta < -1 || x > peak && delta > 1 {
						t.Fatalf("extra peak near x=%d: blue %d to %d, head at %d", x, blue(x-1), blue(x), peak)
					}
					if x < peak-8 && delta > 0 {
						rises++
					}
					if blue(x) >= blue(peak)-25 {
						bright++
					}
				}
				if rises < 30 || bright > 5 {
					t.Fatalf("tail has %d rising steps and %d pixels near the peak", rises, bright)
				}
			})
		}
	}
}

func TestToolCallOutlineFollowsTurnsAndSeam(t *testing.T) {
	for _, expanded := range []bool{false, true} {
		img := runningHeader(t, 720, expanded, false, 2495)
		w, h := img.Bounds().Dx(), img.Bounds().Dy()
		blue := func(x, y int) int { return int(img.RGBAAt(x, y).B) }
		base := blue(20, 0)
		corner := 0
		for y := range 7 {
			for x := w - 7; x < w; x++ {
				corner = max(corner, blue(x, y))
			}
		}
		if corner < base+60 || blue(w-17, 0) < base+30 || blue(w-17, h-1) != base {
			t.Fatalf("open=%t upper right turn missing or mirrored: peak=%d base=%d", expanded, corner, base)
		}

		// The same tail now travels right, down and back to the left.
		img = runningHeader(t, 720, expanded, false, 2675)
		prev := blue(20, 0)
		// Only the expanded header has a square lower corner. A folded
		// card turns before reaching the outermost pixel.
		if vertex := blue(w-1, h-1); (vertex > prev+25) != expanded {
			t.Fatalf("open=%t lower corner: blue=%d base=%d", expanded, vertex, prev)
		}
		for _, next := range []int{blue(w-17, 0), blue(w-1, 8), blue(w-1, h-9), blue(w-12, h-1), blue(w-25, h-1)} {
			if next <= prev {
				t.Fatalf("open=%t gradient reversed at the short side: %d to %d", expanded, prev, next)
			}
			prev = next
		}
		if blue(w-52, h-1) != blue(20, 0) {
			t.Fatalf("open=%t trail continued past the head", expanded)
		}

		img = runningHeader(t, 720, expanded, false, 12)
		if blue(7, 0) < blue(20, 0)+90 || blue(0, 10) < blue(20, 0)+30 || blue(w-1, 10) != blue(20, 0) {
			t.Fatalf("open=%t trail lost or mirrored across the start of the lap", expanded)
		}

		img = runningHeader(t, 720, expanded, true, 2370)
		for x := 8; x < w-8; x++ {
			if blue(x, 0) != blue(8, 0) {
				t.Fatalf("open=%t reduced motion left a highlight at %d", expanded, x)
			}
		}
	}
}
