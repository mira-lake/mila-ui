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
	}, 260, 60)
	emptyPix := bytes.Clone(blank.Image().Pix)

	active := false
	width := float32(55)
	builds := 0
	captureAfterBuild := 0
	var transitionPix []byte
	var tt *ui.Tester
	tt = ui.NewTester(func(c *ui.Context) {
		builds++
		if captureAfterBuild > 0 && builds > captureAfterBuild && transitionPix == nil && tt != nil {
			// Capture the rendered output of the transition frame before the
			// invalidated rebuild paints the settled frame over it.
			transitionPix = bytes.Clone(tt.Image().Pix)
		}
		ui.Row(c).Fill().Background(ui.RGB(0, 0, 0)).Padding(12).Children(func() {
			c.Key("fallback")
			motion.TextShimmer(c, "Thinking carefully about this", motion.TextShimmerOptions{
				Active:         active,
				BaseColor:      ui.RGB(220, 220, 220),
				HighlightColor: ui.RGB(255, 255, 255),
				FontSize:       14,
				SingleLine:     true,
			}).Width(width)
		})
	}, 260, 60)
	pausedPix := bytes.Clone(tt.Image().Pix)
	if bytes.Equal(emptyPix, pausedPix) {
		t.Fatal("expected visible paused text")
	}

	// Switching Active on while single-line text overflows must preserve native
	// ellipsized text pixel-for-pixel on the transition frame (and without any
	// blank flash or dropped ellipsis).
	buildsBefore := builds
	captureAfterBuild = buildsBefore + 1
	transitionPix = nil
	active = true
	tt.Frame()
	if transitionPix != nil {
		if !bytes.Equal(pausedPix, transitionPix) {
			t.Fatal("overflow transition frame diverged from paused native ellipsized text")
		}
	} else if builds != buildsBefore+1 {
		t.Fatalf("expected single-frame native probe or captured transition, got %d builds", builds-buildsBefore)
	}
	if !bytes.Equal(pausedPix, tt.Image().Pix) {
		t.Fatal("active truncated frame diverged from paused native ellipsized text")
	}
	if tt.FramePending() {
		t.Fatal("truncated official-SDK shimmer unexpectedly scheduled animation frames")
	}

	// Widening past text width transitions cleanly through the probe frame
	// (which paints visible native text, not blank) into active shimmer.
	width = 240
	buildsBefore = builds
	captureAfterBuild = buildsBefore + 1
	transitionPix = nil
	tt.Frame()
	if transitionPix == nil {
		t.Fatal("expected probe-to-active invalidation rebuild when widening")
	}
	if bytes.Equal(emptyPix, transitionPix) {
		t.Fatal("widening transition frame flashed blank")
	}
	if !tt.FramePending() {
		t.Fatal("widened single-line shimmer did not become active")
	}

	// Shrinking an already-active shimmer back into overflow triggers an
	// invalidated fallback rebuild; its transition frame must stay non-blank
	// before settling back to exact native ellipsized text.
	width = 55
	buildsBefore = builds
	captureAfterBuild = buildsBefore + 1
	transitionPix = nil
	tt.Frame()
	if transitionPix == nil {
		t.Fatal("expected fallback invalidation rebuild when shrinking active shimmer into overflow")
	}
	if bytes.Equal(emptyPix, transitionPix) {
		t.Fatal("shrinking active shimmer into overflow flashed blank on transition frame")
	}
	tt.Advance(20 * time.Millisecond)
	if !bytes.Equal(pausedPix, tt.Image().Pix) {
		t.Fatal("settled fallback frame after shrink diverged from paused native ellipsized text")
	}
}
