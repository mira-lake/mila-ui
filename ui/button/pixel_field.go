package button

import (
	"math"
	"math/rand/v2"
	"time"

	"github.com/egoist/mygo/ui"
)

const (
	pixelPitch      = float32(4)
	pixelCellSize   = float32(3)
	pixelMaxAlpha   = float32(.36)
	pixelHoverRange = float32(32)
	pixelRippleLife = 720 * time.Millisecond
	pixelRippleBand = float32(5)
	pixelFoldBand   = float32(4.5)
	pixelFoldTail   = float32(9)
	pixelDecay      = 420 * time.Millisecond
)

type pixelFieldKey struct{}

type pixelCell struct {
	x, y  float32
	base  float32
	lit   float32
	level float32
}

type pixelRipple struct {
	x, y     float32
	start    time.Time
	strength float32
}

type pixelField struct {
	cells  []pixelCell
	w, h   float32
	radius float32
	base   ui.Color
	lit    ui.Color

	last           time.Time
	hovering       bool
	px, py         float32
	pointerPressed bool
	busy           bool
	reduced        bool
	disabled       bool

	ripples    []pixelRipple
	foldActive bool
	foldStart  time.Time
	foldEnd    time.Time
	foldNext   time.Time
}

// prepare records pointer and state edges during a build. Painting only reads
// the stored values, so a repaint never has to rebuild the view.
func (f *pixelField) prepare(c *ui.Context, b ui.Element, style ButtonStyle) {
	now := c.Now()
	reduced := style.ReduceMotion || c.Preferences().ReduceMotion
	if f.busy != style.Busy {
		f.busy = style.Busy
		if style.Busy {
			f.foldActive = false
			f.foldNext = now
			if !reduced {
				f.addRipple(now, f.w/2, f.h/2, .85)
			}
		} else if !reduced {
			f.addRipple(now, f.w/2, f.h/2, .7)
		}
	}
	f.reduced = reduced
	f.disabled = style.Disabled || (b.IsDisabled() && !style.Busy)
	if f.reduced || f.disabled {
		f.hovering = false
		f.pointerPressed = false
		return
	}
	x, y, over := b.PointerPosition()
	if over && !f.hovering && !f.busy {
		f.addRipple(now, x, y, .55)
	}
	f.hovering, f.px, f.py = over, x, y
	if b.PressedInside() {
		f.pointerPressed = true
		f.addRipple(now, x, y, 1)
	}
	if b.Clicked() && !f.pointerPressed {
		// Keyboard activation has no pointer origin; center the receipt.
		f.addRipple(now, f.w/2, f.h/2, 1)
	}
	if !b.Pressed() {
		f.pointerPressed = false
	}
}

func (f *pixelField) addRipple(now time.Time, x, y, strength float32) {
	if f.w <= 0 || f.h <= 0 {
		return
	}
	if len(f.ripples) >= 4 {
		f.ripples = f.ripples[1:]
	}
	f.ripples = append(f.ripples, pixelRipple{x: x, y: y, start: now, strength: strength})
}

func (f *pixelField) paint(p *ui.Painter, r ui.Rect) {
	if r.W <= 0 || r.H <= 0 {
		return
	}
	f.ensureSize(r)
	now := p.Now()
	dt := float32(0)
	if !f.last.IsZero() {
		dt = float32(now.Sub(f.last).Seconds())
	}
	f.last = now
	if dt < 0 || dt > .1 {
		dt = .1
	}
	norm := dt * 60

	decay := float32(math.Exp(-float64(dt) / pixelDecay.Seconds()))
	for i := range f.cells {
		f.cells[i].lit *= decay
		if f.cells[i].lit < .004 {
			f.cells[i].lit = 0
		}
	}
	if !f.reduced {
		f.animate(now, norm)
	} else {
		f.ripples = f.ripples[:0]
		for i := range f.cells {
			f.cells[i].lit = 0
		}
	}
	f.draw(p, r)
	if f.reduced {
		return
	}
	// A busy field with nothing left to fade sleeps until its next pass, so a
	// minutes-long host action paints nothing between passes.
	if f.sleeping(now) {
		if delay := f.foldNext.Sub(now); delay > 0 {
			p.After(delay)
			return
		}
		p.AnimationFrameRate(30)
		return
	}
	if f.awake() {
		p.AnimationFrameRate(30)
	}
}

// sleeping reports a busy field between passes: no fold is crossing, no ripple
// is alive and every cell has faded back to its rest texture.
func (f *pixelField) sleeping(now time.Time) bool {
	if !f.busy || f.foldActive || len(f.ripples) > 0 {
		return false
	}
	for i := range f.cells {
		if f.cells[i].lit > 0 {
			return false
		}
	}
	return true
}

func (f *pixelField) ensureSize(r ui.Rect) {
	if f.w == r.W && f.h == r.H {
		return
	}
	f.w, f.h = r.W, r.H
	f.cells = f.cells[:0]
	cols := int(math.Ceil(float64(f.w / pixelPitch)))
	rows := int(math.Ceil(float64(f.h / pixelPitch)))
	offsetX := (f.w - float32(cols)*pixelPitch) / 2
	offsetY := (f.h - float32(rows)*pixelPitch) / 2
	for row := range rows {
		for col := range cols {
			f.cells = append(f.cells, pixelCell{
				x:     offsetX + float32(col)*pixelPitch,
				y:     offsetY + float32(row)*pixelPitch,
				base:  pixelBaseAlpha(),
				level: pixelSparkLevel(),
			})
		}
	}
	f.ripples = f.ripples[:0]
	f.foldActive = false
}

func pixelBaseAlpha() float32 {
	switch roll := rand.Float32(); {
	case roll < .45:
		return .014
	case roll < .75:
		return .024
	case roll < .92:
		return .036
	default:
		return .05
	}
}

func pixelSparkLevel() float32 {
	switch roll := rand.Float32(); {
	case roll < .4:
		return .10
	case roll < .72:
		return .16
	case roll < .92:
		return .22
	default:
		return .28
	}
}

func (f *pixelField) animate(now time.Time, norm float32) {
	if f.hovering && !f.busy {
		f.animateHover(norm)
	}
	f.animateRipples(now, norm)
	if f.busy {
		f.animateFold(now, norm)
		if rand.Float32() < .008*norm {
			f.spark(rand.IntN(len(f.cells)), 1)
		}
	}
}

func (f *pixelField) animateHover(norm float32) {
	for i := range f.cells {
		cell := &f.cells[i]
		cx, cy := cell.x+pixelCellSize/2, cell.y+pixelCellSize/2
		near := 1 - float32(math.Hypot(float64(cx-f.px), float64(cy-f.py)))/pixelHoverRange
		if near <= 0 {
			continue
		}
		if rand.Float32() < float32(math.Pow(float64(near), 1.7))*.032*norm {
			f.light(cell, cell.level*(.55+.45*near))
		}
	}
}

func (f *pixelField) animateRipples(now time.Time, norm float32) {
	diag := float32(math.Hypot(float64(f.w), float64(f.h)))
	live := f.ripples[:0]
	for _, ripple := range f.ripples {
		age := now.Sub(ripple.start)
		if age < 0 || age > pixelRippleLife {
			continue
		}
		progress := float32(age) / float32(pixelRippleLife)
		radius := progress * diag * .95
		chance := min(1, .55*norm*ripple.strength)
		for i := range f.cells {
			cell := &f.cells[i]
			cx, cy := cell.x+pixelCellSize/2, cell.y+pixelCellSize/2
			distance := float32(math.Hypot(float64(cx-ripple.x), float64(cy-ripple.y)))
			if math.Abs(float64(distance-radius)) > float64(pixelRippleBand) {
				continue
			}
			if rand.Float32() < chance {
				f.light(cell, cell.level*(.9-.4*progress))
			}
		}
		live = append(live, ripple)
	}
	f.ripples = live
}

// animateFold brings two narrow fronts from the outer edges to the center.
// Random pauses separate the cycles, so a long host action does not become a
// metronome.
func (f *pixelField) animateFold(now time.Time, norm float32) {
	if !f.foldActive {
		if !now.Before(f.foldNext) {
			f.foldActive = true
			f.foldStart = now
			f.foldEnd = now.Add(time.Duration((1900 + rand.Float32()*1000) * float32(time.Millisecond)))
		}
		return
	}
	progress := float32(now.Sub(f.foldStart)) / float32(f.foldEnd.Sub(f.foldStart))
	if progress >= 1 {
		f.foldActive = false
		f.foldNext = now.Add(time.Duration((1200 + rand.Float32()*2200) * float32(time.Millisecond)))
		return
	}
	half := f.w / 2
	fronts := [2]float32{progress * half, f.w - progress*half}
	chance := min(1, .8*norm)
	for i := range f.cells {
		cell := &f.cells[i]
		cx := cell.x + pixelCellSize/2
		for _, front := range fronts {
			distance := cx - front
			if front > half {
				distance = front - cx
			}
			if distance >= pixelFoldBand || distance <= -pixelFoldTail {
				continue
			}
			weight := float32(1)
			if distance < 0 {
				weight = 1 + distance/pixelFoldTail
			}
			if rand.Float32() < chance*weight {
				f.light(cell, cell.level*weight)
			}
		}
	}
}

func (f *pixelField) spark(index int, scale float32) {
	if len(f.cells) == 0 {
		return
	}
	cell := &f.cells[index%len(f.cells)]
	f.light(cell, cell.level*scale)
}

func (f *pixelField) light(cell *pixelCell, value float32) {
	cell.lit = max(cell.lit, value)
}

func (f *pixelField) draw(p *ui.Painter, r ui.Rect) {
	radius := min(f.radius, min(f.w, f.h)/2)
	p.Clip(r, radius, func() {
		for i := range f.cells {
			cell := &f.cells[i]
			if cell.lit > 0 {
				p.Fill(ui.Rect{
					X: r.X + cell.x, Y: r.Y + cell.y,
					W: pixelCellSize, H: pixelCellSize,
				}, f.lit.Alpha(min(cell.base+cell.lit, pixelMaxAlpha)), 0)
				continue
			}
			p.Fill(ui.Rect{
				X: r.X + cell.x, Y: r.Y + cell.y,
				W: pixelCellSize, H: pixelCellSize,
			}, f.base.Alpha(cell.base), 0)
		}
	})
}

func (f *pixelField) awake() bool {
	if f.busy || f.hovering {
		return true
	}
	if len(f.ripples) > 0 {
		return true
	}
	for i := range f.cells {
		if f.cells[i].lit > 0 {
			return true
		}
	}
	return false
}
