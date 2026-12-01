//go:build !mila_enhanced

package motion_test

import (
	"bytes"
	"testing"
	"time"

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

func TestTruncatedShimmerFallbackSwitchPaintsBaseFrame(t *testing.T) {
	blank := ui.NewTester(func(c *ui.Context) {
		ui.Row(c).Fill().Background(ui.RGB(0, 0, 0))
	}, 180, 60)
	emptyPix := bytes.Clone(blank.Image().Pix)

	active := false
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Row(c).Fill().Background(ui.RGB(0, 0, 0)).Padding(12).Children(func() {
			c.Key("fallback")
			motion.TextShimmer(c, "Thinking carefully about this", motion.TextShimmerOptions{
				Active:         active,
				BaseColor:      ui.RGB(220, 220, 220),
				HighlightColor: ui.RGB(255, 255, 255),
				FontSize:       14,
				SingleLine:     true,
			}).Width(55)
		})
	}, 180, 60)
	pausedPix := bytes.Clone(tt.Image().Pix)
	if bytes.Equal(emptyPix, pausedPix) {
		t.Fatal("expected visible paused text")
	}

	// The transition frame that detects official-SDK truncation fallback must
	// still paint base ink rather than flashing blank before native text takes over.
	active = true
	tt.Frame()
	if bytes.Equal(emptyPix, tt.Image().Pix) {
		t.Fatal("fallback switch dropped text for a blank frame")
	}

	tt.Advance(20 * time.Millisecond)
	if !bytes.Equal(pausedPix, tt.Image().Pix) {
		t.Fatal("settled fallback frame diverged from paused native text")
	}
}
