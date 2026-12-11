package slider

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/slidercore"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/motion"
)

type basicReasoningPixelKey struct{}

// basicReasoningPixelField binds slidercore.BasicPixelField to MyGo painting,
// visibility culling, and ambient frame pacing.
type basicReasoningPixelField struct {
	core      slidercore.BasicPixelField
	baseInk   ui.Color
	litInk    ui.Color
	intensity float32
	maxAlpha  float32
	disabled  bool // Sampled from the completed track.
}

func basicPixelPalette(light, flatResting bool, secondary, primary, disabledInk ui.Color, disabled bool) (baseInk, litInk ui.Color, intensity, maxAlpha float32) {
	if disabled {
		return disabledInk, disabledInk, 0.45, 0.18
	}
	switch {
	case light:
		return secondary, primary, 0.92, 0.34
	case flatResting:
		return secondary, primary, 1.15, 0.48
	default:
		return secondary, primary, 1.02, 0.44
	}
}

// prepare updates host-owned state during element build so repainting only
// touches local field state.
func (f *basicReasoningPixelField) prepare(
	now time.Time,
	el ui.Element,
	hasSelection, atMax, still, rtl bool,
) {
	var px, py float32
	var over bool
	if hasSelection && !still && atMax {
		px, py, over = el.PointerPosition()
	}
	f.core.Prepare(now, hasSelection, atMax, still, rtl, over, px, py, slidercore.BasicPixelPrepareOptions{})
}

func (f *basicReasoningPixelField) shouldPaint() bool {
	return f.core.ShouldPaint()
}

// paint advances and renders the neutral pixel field inside trackRect, clipped
// to fillRect (caller already clips to trackRect with trackRadius).
func (f *basicReasoningPixelField) paint(p *ui.Painter, trackRect, fillRect ui.Rect, controlTopY float32, paused bool, pace motion.FramePace) {
	coreTrack, coreFill := toCoreRect(trackRect), toCoreRect(fillRect)
	if !slidercore.ValidPixelRects(coreTrack, coreFill) {
		return
	}
	now := p.Now()
	if !f.core.AdvanceExitFade(now) {
		return
	}
	// Cull against the actual filled region so exposing only the unfilled track
	// cannot keep a fading or hidden pixel field scheduling frames.
	if !paintutil.VisibleOverlap(fillRect, p.Visible()) {
		return
	}
	res := f.core.Step(now, coreTrack, coreFill, controlTopY, paused)
	if res.Draw {
		f.draw(p, trackRect, fillRect, res.Fade, res.LitFade)
	}
	if res.RequestFrame {
		motion.RequestFrame(p, pace)
	}
}

func (f *basicReasoningPixelField) draw(p *ui.Painter, trackRect, fillRect ui.Rect, fade, litFade float32) {
	p.Clip(fillRect, 0, func() {
		for _, cell := range f.core.Cells() {
			alpha, lit := slidercore.BasicPixelCellAlpha(cell, f.intensity, f.maxAlpha, fade, litFade)
			if alpha <= 0.004 {
				continue
			}
			cellRect := ui.Rect{
				X: trackRect.X + cell.X,
				Y: trackRect.Y + cell.Y,
				W: slidercore.BasicPixelCellSize,
				H: slidercore.BasicPixelCellSize,
			}
			ink := f.baseInk
			if lit {
				ink = f.litInk
			}
			p.Fill(cellRect, ink.Alpha(alpha), 0)
		}
	})
}
