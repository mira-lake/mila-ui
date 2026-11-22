package slider

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	basicPixelPitch       float32 = 4
	basicPixelCellSize    float32 = 3
	basicPixelMaxCols             = 512
	basicPixelMaxRows             = 16
	basicPixelFadeIn              = 180 * time.Millisecond
	basicPixelFadeOut             = 220 * time.Millisecond
	basicPixelDecayActive         = 340 * time.Millisecond
	basicPixelDecayExit           = 150 * time.Millisecond
	basicPixelSurgeDur            = 460 * time.Millisecond
	basicPixelImpactDur           = 360 * time.Millisecond
	basicPixelSweepDur            = 1120 * time.Millisecond
	basicPixelEchoDur             = 260 * time.Millisecond
	basicPixelHoverRange  float32 = 28
)

type basicReasoningPixelKey struct{}

type basicPixelCell struct {
	x, y    float32
	base    float32
	level   float32
	lit     float32
	jitter  float32
	rowBias float32
}

// basicReasoningPixelField paints a Button-18-inspired neutral monochrome
// micro-pixel field when BasicReasoningSlider is maxed out (at the final stop).
// It stays completely idle and invisible below max, launches an accelerating
// entry surge with a handle lock-in burst when the user reaches max, and runs
// a velocity-shaped accelerating chevron pixel stream toward the maxed handle
// while parked at max.
type basicReasoningPixelField struct {
	cells     []basicPixelCell
	w, h      float32
	baseInk   ui.Color
	litInk    ui.Color
	intensity float32
	maxAlpha  float32

	initialized bool
	atMax       bool
	still       bool
	rtl         bool
	hovering    bool
	px, py      float32

	last        time.Time
	fade        float32
	exitStart   time.Time
	exitFade    float32
	surgeStart  time.Time
	impactStart time.Time
	impactFired bool
	cycleStart  time.Time
	cycleRest   time.Duration
	cycleIndex  uint32
	echoStart   time.Time
	echoCycle   uint32
}

func basicPixelPalette(tok theme.Tokens, disabled bool) (baseInk, litInk ui.Color, intensity, maxAlpha float32) {
	if disabled {
		return tok.Disabled.Icon, tok.Disabled.Icon, 0.45, 0.18
	}
	switch tok.Mode {
	case theme.AppearanceLight:
		return tok.Text.Secondary, tok.Text.Primary, 0.92, 0.34
	case theme.AppearanceBlack:
		return tok.Text.Secondary, tok.Text.Primary, 1.15, 0.48
	default:
		return tok.Text.Secondary, tok.Text.Primary, 1.02, 0.44
	}
}

func (f *basicReasoningPixelField) reset() {
	f.fade = 0
	f.exitStart = time.Time{}
	f.exitFade = 0
	f.surgeStart = time.Time{}
	f.impactStart = time.Time{}
	f.impactFired = false
	f.echoStart = time.Time{}
	f.hovering = false
	for i := range f.cells {
		f.cells[i].lit = 0
	}
}

// prepare updates host-owned state during element build so repainting only
// touches local field state.
func (f *basicReasoningPixelField) prepare(
	now time.Time,
	el ui.Element,
	tok theme.Tokens,
	hasSelection, atMax, still, disabled, rtl bool,
) {
	wasInit, wasMax, wasStill := f.initialized, f.atMax, f.still
	f.initialized = true
	f.atMax = atMax
	f.still = still
	f.rtl = rtl
	f.baseInk, f.litInk, f.intensity, f.maxAlpha = basicPixelPalette(tok, disabled)

	if !hasSelection {
		// Clearing the selection immediately drops all residual glow so a
		// later non-max selection can never flash stale pixels from an earlier
		// maxed state.
		f.reset()
		f.last = now
		return
	}

	if still {
		f.hovering = false
		f.surgeStart = time.Time{}
		f.impactStart = time.Time{}
		f.impactFired = false
		f.echoStart = time.Time{}
		f.exitStart = time.Time{}
		f.exitFade = 0
		if atMax {
			f.fade = 1
		} else {
			f.fade = 0
		}
		if !wasStill || !atMax {
			for i := range f.cells {
				f.cells[i].lit = 0
			}
		}
		return
	}

	if atMax {
		f.exitStart = time.Time{}
		f.exitFade = 0
		if !wasInit {
			// Initial mount already parked at max: enter the live stream
			// directly without a synthetic user-triggered surge.
			f.fade = 1
			f.cycleIndex = 1
			f.cycleStart = now.Add(-260 * time.Millisecond)
			f.cycleRest = basicPixelRestDuration(f.cycleIndex)
		} else if !wasMax || wasStill {
			// User reached max (or resumed from ReduceMotion / inactive window):
			// launch the accelerating entry surge immediately.
			f.surgeStart = now
			f.impactStart = time.Time{}
			f.impactFired = false
			f.echoStart = time.Time{}
			f.cycleIndex++
			f.cycleStart = now.Add(basicPixelSurgeDur - 40*time.Millisecond)
			f.cycleRest = basicPixelRestDuration(f.cycleIndex)
		} else if f.cycleStart.IsZero() {
			f.cycleIndex = 1
			f.cycleStart = now.Add(-260 * time.Millisecond)
			f.cycleRest = basicPixelRestDuration(f.cycleIndex)
		}
		px, py, over := el.PointerPosition()
		f.hovering, f.px, f.py = over, px, py
		return
	}

	// Below max: drive exit fade from wall-clock elapsed time so offscreen
	// culling or skipped paints still converge cleanly to zero.
	f.hovering = false
	f.surgeStart = time.Time{}
	f.impactStart = time.Time{}
	f.impactFired = false
	f.echoStart = time.Time{}
	if wasMax && f.fade > 0.004 {
		f.exitStart = now
		f.exitFade = f.fade
	}
	f.advanceExitFade(now)
}

func (f *basicReasoningPixelField) advanceExitFade(now time.Time) {
	if f.atMax {
		return
	}
	if f.exitStart.IsZero() {
		if f.fade > 0 {
			f.reset()
		}
		return
	}
	elapsed := now.Sub(f.exitStart)
	if elapsed >= basicPixelFadeOut {
		f.reset()
		return
	}
	if elapsed > 0 {
		frac := 1 - float32(elapsed)/float32(basicPixelFadeOut)
		f.fade = f.exitFade * frac
		if f.fade <= 0.004 {
			f.reset()
		}
	}
}

func (f *basicReasoningPixelField) shouldPaint() bool {
	return f.atMax || f.fade > 0.004
}

func (f *basicReasoningPixelField) awake() bool {
	if f.still {
		return false
	}
	return f.atMax || f.fade > 0.004
}

// paint advances and renders the neutral pixel field inside trackRect, clipped
// to fillRect (caller already clips to trackRect with trackRadius).
func (f *basicReasoningPixelField) paint(p *ui.Painter, trackRect, fillRect ui.Rect, controlTopY float32) {
	if !(trackRect.W > 0 && trackRect.H > 0 && fillRect.W > 0 && fillRect.H > 0) ||
		math.IsInf(float64(trackRect.W+trackRect.H), 0) {
		return
	}
	now := p.Now()
	if !f.atMax {
		f.advanceExitFade(now)
		if f.fade <= 0.004 {
			return
		}
	}
	// Cull against the actual filled region so exposing only the unfilled track
	// cannot keep a fading or hidden pixel field scheduling frames.
	vis := p.Visible()
	if max(vis.X, fillRect.X) >= min(vis.X+vis.W, fillRect.X+fillRect.W) ||
		max(vis.Y, fillRect.Y) >= min(vis.Y+vis.H, fillRect.Y+fillRect.H) {
		return
	}

	f.ensureSize(trackRect)

	if f.still {
		f.last = now
		if f.atMax {
			f.applyStillSnapshot()
			f.draw(p, trackRect, fillRect)
		}
		return
	}

	dt := float32(0)
	if !f.last.IsZero() {
		dt = float32(now.Sub(f.last).Seconds())
	}
	f.last = now
	if dt < 0 || dt > 0.1 {
		dt = 0.1
	}

	if f.atMax {
		if dt == 0 && f.fade == 0 {
			f.fade = 0.45
		} else {
			f.fade = min(1, f.fade+dt/float32(basicPixelFadeIn.Seconds()))
		}
	}

	decayTau := basicPixelDecayActive.Seconds()
	if !f.atMax {
		decayTau = basicPixelDecayExit.Seconds()
	}
	decay := float32(math.Exp(-float64(dt) / decayTau))
	for i := range f.cells {
		f.cells[i].lit *= decay
		if f.cells[i].lit < 0.004 {
			f.cells[i].lit = 0
		}
	}

	if f.atMax {
		norm := max(float32(0.5), dt*60)
		f.animate(now, norm, trackRect.Y-controlTopY)
	}

	if f.fade > 0.004 {
		f.draw(p, trackRect, fillRect)
	}
	if f.awake() {
		p.AnimationFrameRate(30)
	}
}

func (f *basicReasoningPixelField) ensureSize(r ui.Rect) {
	if f.w == r.W && f.h == r.H && len(f.cells) > 0 {
		return
	}
	f.w, f.h = r.W, r.H
	f.cells = f.cells[:0]
	cols := int(min(math.Ceil(float64(f.w)/float64(basicPixelPitch)), basicPixelMaxCols))
	rows := int(min(math.Ceil(float64(f.h)/float64(basicPixelPitch)), basicPixelMaxRows))
	if cols <= 0 || rows <= 0 {
		return
	}
	pitchX := max(basicPixelPitch, f.w/float32(cols))
	pitchY := max(basicPixelPitch, f.h/float32(rows))
	offsetX := (f.w - float32(cols)*pitchX + pitchX - basicPixelCellSize) / 2
	offsetY := (f.h - float32(rows)*pitchY + pitchY - basicPixelCellSize) / 2
	for row := range rows {
		ny := float32(0.5)
		if rows > 1 {
			ny = float32(row) / float32(rows-1)
		}
		rowBias := 1 - float32(math.Abs(float64(2*ny-1)))
		for col := range cols {
			f.cells = append(f.cells, basicPixelCell{
				x:       offsetX + float32(col)*pitchX,
				y:       offsetY + float32(row)*pitchY,
				base:    basicPixelBaseAlpha(uint32(row), uint32(col)),
				level:   basicPixelSparkLevel(uint32(row), uint32(col)),
				jitter:  basicPixelHash(uint32(row), uint32(col), 3),
				rowBias: rowBias,
			})
		}
	}
}

// applyStillSnapshot paints a calm frozen chevron accent near the maxed end for
// ReduceMotion / Disabled / inactive windows with zero scheduled frames.
func (f *basicReasoningPixelField) applyStillSnapshot() {
	if f.w <= 0 {
		return
	}
	const frozenU = float32(0.76)
	front := frozenU * f.w
	tail := float32(30)
	band := float32(5)
	for i := range f.cells {
		cell := &f.cells[i]
		dist := f.distFromStart(cell.x + basicPixelCellSize/2)
		chevronFront := front + cell.rowBias*11
		delta := dist - chevronFront
		var lit float32
		if delta <= band && delta >= -tail {
			var w float32
			if delta >= 0 {
				w = 1 - delta/band
			} else {
				w = 1 + delta/tail
			}
			w = w * w * (3 - 2*w)
			lit = cell.level * 0.58 * w * (0.65 + 0.35*cell.jitter)
		}
		endLift := max(0, (dist/f.w-0.55)/0.45)
		cell.lit = max(lit, cell.level*0.18*endLift*endLift)
	}
}

func (f *basicReasoningPixelField) animate(now time.Time, norm, trackOffsetY float32) {
	// 1. Overdrive Entry Surge: brisk quadratic acceleration into the maxed handle.
	if !f.surgeStart.IsZero() {
		age := now.Sub(f.surgeStart)
		if age >= 0 && age <= basicPixelSurgeDur {
			t := float32(age) / float32(basicPixelSurgeDur)
			u := t * t
			front := u * (f.w + 14)
			band := float32(6)
			tail := float32(16) + 32*u
			gain := float32(0.94) + 0.34*u
			f.igniteChevronFront(front, band, tail, 6+12*u, gain, f.cycleIndex*31+7)
			if t >= 0.84 && !f.impactFired {
				f.impactFired = true
				f.impactStart = now
			}
		} else if age > basicPixelSurgeDur {
			f.surgeStart = time.Time{}
			if !f.impactFired {
				f.impactFired = true
				f.impactStart = now
			}
		}
	}

	// 2. Impact Rebound Burst at the maxed handle right as the entry surge locks in.
	if !f.impactStart.IsZero() {
		age := now.Sub(f.impactStart)
		if age >= 0 && age <= basicPixelImpactDur {
			f.igniteHandleBurst(float32(age)/float32(basicPixelImpactDur), 38, 1.0)
		} else if age > basicPixelImpactDur {
			f.impactStart = time.Time{}
		}
	}

	// 3. Sustained Accelerating Pixel Stream: calm gather -> rapid whip toward max.
	if !f.cycleStart.IsZero() && !now.Before(f.cycleStart) {
		elapsed := now.Sub(f.cycleStart)
		total := basicPixelSweepDur + f.cycleRest
		if elapsed >= total {
			steps := uint32(elapsed / total)
			if steps == 0 {
				steps = 1
			}
			f.cycleIndex += steps
			f.cycleStart = now.Add(-(elapsed % total))
			f.cycleRest = basicPixelRestDuration(f.cycleIndex)
			elapsed = now.Sub(f.cycleStart)
		}
		if elapsed >= 0 && elapsed <= basicPixelSweepDur {
			t := float32(elapsed) / float32(basicPixelSweepDur)
			// Accelerating cubic-blend kinematics: calm start, sharp velocity whip at max.
			u := 0.10*t + 0.90*t*t*t
			front := u*(f.w+20) - 6
			band := float32(4.5) + 1.8*u
			tail := float32(10) + 38*u
			chevron := float32(6) + 13*u
			gain := float32(0.56) + 0.58*u
			f.igniteChevronFront(front, band, tail, chevron, gain, f.cycleIndex*17+3)
			if t >= 0.88 && f.echoCycle != f.cycleIndex {
				f.echoCycle = f.cycleIndex
				f.echoStart = now
			}
		}
	}

	// 3b. Subtle arrival micro-pulse at the maxed handle when each accelerating pass hits peak.
	if !f.echoStart.IsZero() {
		age := now.Sub(f.echoStart)
		if age >= 0 && age <= basicPixelEchoDur {
			f.igniteHandleBurst(float32(age)/float32(basicPixelEchoDur), 22, 0.62)
		} else if age > basicPixelEchoDur {
			f.echoStart = time.Time{}
		}
	}

	// 4. Subtle Charged High-Zone Shimmer near the maxed handle so the full-power
	//    end stays subtly alive even during the brief breath between sweeps.
	sec := float64(now.UnixNano()) / float64(time.Second)
	for i := range f.cells {
		cell := &f.cells[i]
		if cell.level < 0.28 {
			continue
		}
		normX := f.distFromStart(cell.x+basicPixelCellSize/2) / max(1, f.w)
		if normX < 0.64 {
			continue
		}
		pulse := float32(math.Sin(sec*3.4 + float64(cell.jitter)*2*math.Pi))
		if pulse > 0.90 {
			endWeight := (normX - 0.64) / 0.36
			peak := (pulse - 0.90) / 0.10
			f.light(cell, cell.level*0.52*endWeight*peak)
		}
	}

	// 5. Button-18 Tactile Pointer Wake while hovering over the maxed bar.
	if f.hovering {
		localY := f.py - trackOffsetY
		for i := range f.cells {
			cell := &f.cells[i]
			cx := cell.x + basicPixelCellSize/2
			cy := cell.y + basicPixelCellSize/2
			near := 1 - float32(math.Hypot(float64(cx-f.px), float64(cy-localY)))/basicPixelHoverRange
			if near <= 0 {
				continue
			}
			spark := near * near * (0.42 + 0.38*cell.jitter) * min(1, norm)
			f.light(cell, cell.level*spark)
		}
	}
}

func (f *basicReasoningPixelField) igniteHandleBurst(t, maxRadius, scale float32) {
	ease := 1 - (1-t)*(1-t)
	originX := f.w - basicReasoningTrackInset
	if f.rtl {
		originX = basicReasoningTrackInset
	}
	originY := f.h / 2
	radius := ease * maxRadius
	for i := range f.cells {
		cell := &f.cells[i]
		cx := cell.x + basicPixelCellSize/2
		cy := cell.y + basicPixelCellSize/2
		dist := float32(math.Abs(float64(cx-originX))) + float32(math.Abs(float64(cy-originY)))*1.25
		if float32(math.Abs(float64(dist-radius))) > 5.5 {
			continue
		}
		strength := scale * (1 - 0.55*t) * (0.72 + 0.28*cell.jitter)
		f.light(cell, cell.level*strength)
	}
}

func (f *basicReasoningPixelField) igniteChevronFront(front, band, tail, chevron, gain float32, cycleSalt uint32) {
	for i := range f.cells {
		cell := &f.cells[i]
		dist := f.distFromStart(cell.x + basicPixelCellSize/2)
		chevronFront := front + cell.rowBias*chevron
		delta := dist - chevronFront
		if delta > band || delta < -tail {
			continue
		}
		var w float32
		if delta >= 0 {
			w = 1 - delta/band
		} else {
			w = 1 + delta/tail
		}
		w = w * w * (3 - 2*w)
		// Deterministic per-cell + per-cycle grain preserves Button-18's crisp
		// individual-pixel shimmer instead of turning into a flat gradient band.
		grain := basicPixelHash(uint32(i), cycleSalt, 9)
		if grain > 0.18+0.78*w {
			continue
		}
		spark := cell.level * gain * w * (0.68 + 0.38*grain)
		f.light(cell, spark)
	}
}

func (f *basicReasoningPixelField) distFromStart(cx float32) float32 {
	if f.rtl {
		return f.w - cx
	}
	return cx
}

func (f *basicReasoningPixelField) light(cell *basicPixelCell, value float32) {
	if value > cell.lit {
		cell.lit = value
	}
}

func (f *basicReasoningPixelField) draw(p *ui.Painter, trackRect, fillRect ui.Rect) {
	fade := f.fade
	if fade <= 0.004 {
		return
	}
	litFade := fade
	if f.atMax && litFade < 0.45 {
		litFade = 0.45
	}
	p.Clip(fillRect, 0, func() {
		for i := range f.cells {
			cell := &f.cells[i]
			cellRect := ui.Rect{
				X: trackRect.X + cell.x,
				Y: trackRect.Y + cell.y,
				W: basicPixelCellSize,
				H: basicPixelCellSize,
			}
			if cell.lit > 0.004 {
				alpha := min((cell.base+cell.lit)*f.intensity, f.maxAlpha) * litFade
				if alpha > 0.004 {
					p.Fill(cellRect, f.litInk.Alpha(alpha), 0)
				}
				continue
			}
			alpha := min(cell.base*f.intensity, f.maxAlpha) * fade
			if alpha > 0.004 {
				p.Fill(cellRect, f.baseInk.Alpha(alpha), 0)
			}
		}
	})
}

func basicPixelRestDuration(cycle uint32) time.Duration {
	h := basicPixelHash(cycle, 17, 5)
	ms := 360 + int(h*180)
	return time.Duration(ms) * time.Millisecond
}

func basicPixelHash(a, b, c uint32) float32 {
	x := a*374761393 + b*668265263 + c*2147483647 + 0x9e3779b9
	x = (x ^ (x >> 13)) * 1274126177
	x ^= x >> 16
	return float32(x&0xffff) / 65536
}

func basicPixelBaseAlpha(row, col uint32) float32 {
	roll := basicPixelHash(row, col, 1)
	switch {
	case roll < 0.45:
		return 0.018
	case roll < 0.75:
		return 0.032
	case roll < 0.92:
		return 0.048
	default:
		return 0.066
	}
}

func basicPixelSparkLevel(row, col uint32) float32 {
	roll := basicPixelHash(row, col, 2)
	switch {
	case roll < 0.38:
		return 0.14
	case roll < 0.70:
		return 0.22
	case roll < 0.90:
		return 0.30
	default:
		return 0.38
	}
}
