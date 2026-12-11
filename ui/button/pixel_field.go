package button

import (
	"math"
	"math/rand/v2"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/motion"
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
	pixelMaxCols    = 512
	pixelMaxRows    = 16
)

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
	summary bool
	motion  PixelMotion
	cells   []pixelCell
	w, h    float32
	radius  float32
	base    s.Color
	lit     s.Color

	inited         bool
	last           time.Time
	hovering       bool
	px, py         float32
	pointerPressed bool
	busy           bool
	still          bool

	ripples       []pixelRipple
	foldActive    bool
	foldStart     time.Time
	foldEnd       time.Time
	foldNext      time.Time
	sleepAt       time.Time
	cancelSleep   func()
	scheduleSleep func(time.Duration)
}

func (f *pixelField) cancelSleepTimer() {
	if f.cancelSleep != nil {
		f.cancelSleep()
		f.cancelSleep = nil
	}
	f.sleepAt = time.Time{}
}

// syncState reconciles busy and stillness transitions without touching layout.
func (f *pixelField) syncState(now time.Time, busy, still bool) {
	if !f.inited {
		f.inited = true
		f.busy, f.still = busy, still
		if busy && !still {
			f.foldNext = now
		}
		return
	}
	wasBusy, wasStill := f.busy, f.still
	f.busy, f.still = busy, still
	if still {
		f.cancelSleepTimer()
		if !wasStill {
			f.hovering, f.pointerPressed, f.foldActive = false, false, false
			f.ripples = f.ripples[:0]
			for i := range f.cells {
				f.cells[i].lit = 0
			}
		}
		return
	}
	if !busy {
		f.cancelSleepTimer()
	}
	if busy && (!wasBusy || wasStill) {
		f.foldActive = false
		f.foldNext = now
	}
	if f.summary && wasBusy && !busy {
		f.foldActive = false
		f.ripples = f.ripples[:0]
		for i := range f.cells {
			f.cells[i].lit = 0
		}
	}
	if !wasStill && busy != wasBusy && (!f.summary || busy) {
		strength := float32(.7)
		if busy {
			strength = .85
		}
		f.addRipple(now, f.w/2, f.h/2, strength)
	}
	if busy {
		f.hovering, f.pointerPressed = false, false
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

func (f *pixelField) paint(p *ui.Painter, r ui.Rect, disabled bool, pace motion.FramePace) {
	f.ensureSize(r)
	if len(f.cells) == 0 {
		return
	}
	now := p.Now()
	if f.still || disabled {
		f.cancelSleepTimer()
		f.last = now
		f.draw(p, r)
		return
	}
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
	f.animate(now, norm)
	f.draw(p, r)
	// A busy field with nothing left to fade sleeps until its next pass, so a
	// minutes-long host action paints nothing between passes. Use a cancelable
	// wakeup handle so stopping, hiding, disabling, or unmounting cancels it
	// immediately instead of leaving an uncancelable RepaintAfter timer behind.
	if f.sleeping() {
		if delay := f.foldNext.Sub(now); delay > 0 {
			if f.scheduleSleep != nil {
				if f.cancelSleep == nil || f.foldNext.Before(f.sleepAt) {
					f.scheduleSleep(delay)
				}
			}
			return
		}
		f.cancelSleepTimer()
		motion.RequestFrame(p, pace)
		return
	}
	f.cancelSleepTimer()
	if f.awake() {
		motion.RequestFrame(p, pace)
	}
}

// sleeping reports a busy field between passes: no fold is crossing, no ripple
// is alive and every cell has faded back to its rest texture.
func (f *pixelField) sleeping() bool {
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
	// Fluent size overrides can produce a large box even in a small scroll
	// viewport. Spread the capped grid across it while retaining the normal
	// 4-DIP pitch for standard buttons.
	cols := int(min(math.Ceil(float64(f.w)/float64(pixelPitch)), pixelMaxCols))
	rows := int(min(math.Ceil(float64(f.h)/float64(pixelPitch)), pixelMaxRows))
	f.ripples = f.ripples[:0]
	f.foldActive = false
	if cols <= 0 || rows <= 0 {
		return
	}
	pitchX := max(pixelPitch, f.w/float32(cols))
	pitchY := max(pixelPitch, f.h/float32(rows))
	offsetX := (f.w - float32(cols)*pitchX + pitchX - pixelPitch) / 2
	offsetY := (f.h - float32(rows)*pitchY + pitchY - pixelPitch) / 2
	for row := range rows {
		for col := range cols {
			f.cells = append(f.cells, pixelCell{
				x:     offsetX + float32(col)*pitchX,
				y:     offsetY + float32(row)*pitchY,
				base:  pixelBaseAlpha(),
				level: pixelSparkLevel(),
			})
		}
	}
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
		if f.foldActive && len(f.cells) > 0 && rand.Float32() < .008*norm {
			cell := &f.cells[rand.IntN(len(f.cells))]
			f.light(cell, cell.level)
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
			dx := float32(math.Abs(float64(cx - ripple.x)))
			dy := float32(math.Abs(float64(cy - ripple.y)))
			var distance float32
			switch f.motion {
			case PixelThread:
				if dy > pixelPitch*0.75 {
					continue
				}
				distance = dx
			case PixelDiamond:
				distance = dx + dy
			case PixelStars:
				if cell.level < .22 || dx+dy > pixelHoverRange {
					continue
				}
				distance = (dx + dy) * diag / pixelHoverRange
			default:
				distance = float32(math.Hypot(float64(dx), float64(dy)))
			}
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
		if f.summary {
			f.foldNext = now.Add(280 * time.Millisecond)
		} else {
			f.foldNext = now.Add(time.Duration((1200 + rand.Float32()*2200) * float32(time.Millisecond)))
		}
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
