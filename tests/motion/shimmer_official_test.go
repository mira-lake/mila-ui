//go:build !mila_enhanced

package motion_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/motion"
)

func TestTruncatedShimmerResizeKeepsNativeText(t *testing.T) {
	width := float32(54)
	builds := 0
	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		motion.TextShimmer(c, "Text that remains truncated", motion.TextShimmerOptions{Active: true, SingleLine: true}).Width(width)
	}, 240, 70)
	before := builds
	width = 65
	tt.Frame()
	if builds != before+1 {
		t.Fatalf("resizing truncated text built %d frames", builds-before)
	}
}
