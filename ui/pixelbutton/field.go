package pixelbutton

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
	motion  Motion
	cells   []pixelCell
	cols    int
	rows    int
	pitchX  float32
	pitchY  float32
	offsetX float32
	offsetY float32
	w, h    float32
	radius  float32
	base    s.Color
	lit     s.Color

	inited         bool
	last           time.Time
	prevRange      [4]int
	pointerOver    bool
	hovering       bool
	px, py         float32
	pointerPressed bool
	busy           bool
	still          bool

	ripples       [4]pixelRipple
	rippleCount   int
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
			f.hovering, f.pointerPressed, f.foldActive, f.rippleCount = false, false, false, 0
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
		f.foldActive, f.rippleCount = false, 0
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
	} else {
		f.hovering = f.pointerOver
	}
}

func (f *pixelField) addRipple(now time.Time, x, y, strength float32) {
	if f.w <= 0 || f.h <= 0 {
		return
	}
	if f.rippleCount >= len(f.ripples) {
		copy(f.ripples[:], f.ripples[1:])
		f.rippleCount = len(f.ripples) - 1
	}
	f.ripples[f.rippleCount] = pixelRipple{x: x, y: y, start: now, strength: strength}
	f.rippleCount++
}

func spanIdx(lo, hi, off, pitch float32, limit int) (int, int) {
	a := max(0, int(math.Floor(float64((lo-off-pixelCellSize)/pitch))))
	b := min(limit, int(math.Ceil(float64((hi-off)/pitch))))
	return a, b
}

func (f *pixelField) visibleRange(r, clip ui.Rect) (col0, col1, row0, row1 int) {
	if f.cols <= 0 || f.rows <= 0 {
		return 0, 0, 0, 0
	}
	x0, x1 := max(r.X, clip.X)-r.X, min(r.X+r.W, clip.X+clip.W)-r.X
	y0, y1 := max(r.Y, clip.Y)-r.Y, min(r.Y+r.H, clip.Y+clip.H)-r.Y
	if x1 <= x0 || y1 <= y0 {
		return 0, 0, 0, 0
	}
	col0, col1 = spanIdx(x0, x1, f.offsetX, f.pitchX, f.cols)
	row0, row1 = spanIdx(y0, y1, f.offsetY, f.pitchY, f.rows)
	return col0, col1, row0, row1
}

func (f *pixelField) clearExitedLit(prev, next [4]int) {
	if prev[1] <= prev[0] || prev[3] <= prev[2] {
		return
	}
	for row := prev[2]; row < prev[3]; row++ {
		baseIdx := row * f.cols
		rowOutside := row < next[2] || row >= next[3]
		for col := prev[0]; col < prev[1]; col++ {
			if rowOutside || col < next[0] || col >= next[1] {
				f.cells[baseIdx+col].lit = 0
			}
		}
	}
}

func (f *pixelField) paint(p *ui.Painter, r ui.Rect, disabled bool, pace motion.FramePace) {
	f.ensureSize(r)
	col0, col1, row0, row1 := f.visibleRange(r, p.Visible())
	if col0 >= col1 || row0 >= row1 {
		f.clearExitedLit(f.prevRange, [4]int{})
		f.prevRange = [4]int{}
		f.cancelSleepTimer()
		return
	}
	now := p.Now()
	if f.still || disabled {
		f.cancelSleepTimer()
		f.last = now
		f.draw(p, r, col0, col1, row0, row1)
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

	// Clear stale glow only on cells that left the visible range so cells
	// remaining in view keep decaying smoothly during scrolls.
	vr := [4]int{col0, col1, row0, row1}
	if f.prevRange != vr {
		f.clearExitedLit(f.prevRange, vr)
		f.prevRange = vr
	}

	decay := float32(math.Exp(-float64(dt) / pixelDecay.Seconds()))
	for row := row0; row < row1; row++ {
		for col := col0; col < col1; col++ {
			cell := &f.cells[row*f.cols+col]
			if cell.lit *= decay; cell.lit < .004 {
				cell.lit = 0
			}
		}
	}

	f.animate(now, norm, col0, col1, row0, row1)
	anyLit := f.draw(p, r, col0, col1, row0, row1)
	// A busy field with nothing left to fade sleeps until its next pass, so a
	// minutes-long host action paints nothing between passes. Use a cancelable
	// wakeup handle so stopping, hiding, disabling, or unmounting cancels it
	// immediately instead of leaving an uncancelable RepaintAfter timer behind.
	if f.busy && !f.foldActive && f.rippleCount == 0 && !anyLit {
		if delay := f.foldNext.Sub(now); delay > 0 {
			if f.scheduleSleep != nil && (f.cancelSleep == nil || f.foldNext.Before(f.sleepAt)) {
				f.scheduleSleep(delay)
			}
			return
		}
		f.cancelSleepTimer()
		motion.RequestFrame(p, pace)
		return
	}
	f.cancelSleepTimer()
	if f.busy || f.hovering || f.rippleCount > 0 || anyLit {
		motion.RequestFrame(p, pace)
	}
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
	f.cols, f.rows, f.rippleCount, f.foldActive, f.prevRange = cols, rows, 0, false, [4]int{}
	if cols <= 0 || rows <= 0 {
		return
	}
	f.pitchX = max(pixelPitch, f.w/float32(cols))
	f.pitchY = max(pixelPitch, f.h/float32(rows))
	f.offsetX = (f.w - float32(cols)*f.pitchX + f.pitchX - pixelPitch) / 2
	f.offsetY = (f.h - float32(rows)*f.pitchY + f.pitchY - pixelPitch) / 2
	for row := range rows {
		for col := range cols {
			f.cells = append(f.cells, pixelCell{
				x:     f.offsetX + float32(col)*f.pitchX,
				y:     f.offsetY + float32(row)*f.pitchY,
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

func (f *pixelField) animate(now time.Time, norm float32, col0, col1, row0, row1 int) {
	if f.hovering && !f.busy {
		f.animateHover(norm, col0, col1, row0, row1)
	}
	if f.rippleCount > 0 {
		f.animateRipples(now, norm, col0, col1, row0, row1)
	}
	if f.busy {
		f.animateFold(now, norm, col0, col1, row0, row1)
		if f.foldActive && col1 > col0 && row1 > row0 && rand.Float32() < .008*norm {
			cell := &f.cells[(row0+rand.IntN(row1-row0))*f.cols+col0+rand.IntN(col1-col0)]
			cell.lit = max(cell.lit, cell.level)
		}
	}
}

func (f *pixelField) animateHover(norm float32, col0, col1, row0, row1 int) {
	c0, c1 := spanIdx(f.px-pixelHoverRange, f.px+pixelHoverRange, f.offsetX, f.pitchX, f.cols)
	r0, r1 := spanIdx(f.py-pixelHoverRange, f.py+pixelHoverRange, f.offsetY, f.pitchY, f.rows)
	for row := max(row0, r0); row < min(row1, r1); row++ {
		for col := max(col0, c0); col < min(col1, c1); col++ {
			cell := &f.cells[row*f.cols+col]
			near := 1 - float32(math.Hypot(float64(cell.x+pixelCellSize/2-f.px), float64(cell.y+pixelCellSize/2-f.py)))/pixelHoverRange
			if near > 0 && rand.Float32() < float32(math.Pow(float64(near), 1.7))*.032*norm {
				cell.lit = max(cell.lit, cell.level*(.55+.45*near))
			}
		}
	}
}

func (f *pixelField) animateRipples(now time.Time, norm float32, col0, col1, row0, row1 int) {
	diag := float32(math.Hypot(float64(f.w), float64(f.h)))
	live := 0
	for i := range f.rippleCount {
		ripple := f.ripples[i]
		age := now.Sub(ripple.start)
		if age < 0 || age > pixelRippleLife {
			continue
		}
		progress := float32(age) / float32(pixelRippleLife)
		radius := progress * diag * .95
		chance := min(1, .55*norm*ripple.strength)
		for row := row0; row < row1; row++ {
			for col := col0; col < col1; col++ {
				cell := &f.cells[row*f.cols+col]
				dx := float32(math.Abs(float64(cell.x + pixelCellSize/2 - ripple.x)))
				dy := float32(math.Abs(float64(cell.y + pixelCellSize/2 - ripple.y)))
				var distance float32
				switch f.motion {
				case Thread:
					if dy > pixelPitch*0.75 {
						continue
					}
					distance = dx
				case Diamond:
					distance = dx + dy
				case Stars:
					if cell.level < .22 || dx+dy > pixelHoverRange {
						continue
					}
					distance = (dx + dy) * diag / pixelHoverRange
				default:
					distance = float32(math.Hypot(float64(dx), float64(dy)))
				}
				if math.Abs(float64(distance-radius)) <= float64(pixelRippleBand) && rand.Float32() < chance {
					cell.lit = max(cell.lit, cell.level*(.9-.4*progress))
				}
			}
		}
		f.ripples[live] = ripple
		live++
	}
	f.rippleCount = live
}

// animateFold brings two narrow fronts from the outer edges to the center.
// Random pauses separate the cycles, so a long host action does not become a
// metronome.
func (f *pixelField) animateFold(now time.Time, norm float32, col0, col1, row0, row1 int) {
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
	for _, front := range fronts {
		lo, hi := front-pixelFoldTail, front+pixelFoldBand
		if front > half {
			lo, hi = front-pixelFoldBand, front+pixelFoldTail
		}
		c0, c1 := spanIdx(lo, hi, f.offsetX, f.pitchX, f.cols)
		c0, c1 = max(col0, c0), min(col1, c1)
		for row := row0; row < row1; row++ {
			for col := c0; col < c1; col++ {
				cell := &f.cells[row*f.cols+col]
				distance := cell.x + pixelCellSize/2 - front
				if front > half {
					distance = -distance
				}
				if distance >= pixelFoldBand || distance <= -pixelFoldTail {
					continue
				}
				weight := float32(1)
				if distance < 0 {
					weight = 1 + distance/pixelFoldTail
				}
				if rand.Float32() < chance*weight {
					cell.lit = max(cell.lit, cell.level*weight)
				}
			}
		}
	}
}

func (f *pixelField) draw(p *ui.Painter, r ui.Rect, col0, col1, row0, row1 int) bool {
	radius := min(f.radius, min(f.w, f.h)/2)
	anyLit := false
	p.Clip(r, radius, func() {
		for row := row0; row < row1; row++ {
			for col := col0; col < col1; col++ {
				cell := &f.cells[row*f.cols+col]
				colVal := f.base.Alpha(cell.base)
				if cell.lit > 0 {
					anyLit = true
					colVal = f.lit.Alpha(min(cell.base+cell.lit, pixelMaxAlpha))
				}
				p.Fill(ui.Rect{
					X: r.X + cell.x, Y: r.Y + cell.y,
					W: pixelCellSize, H: pixelCellSize,
				}, colVal, 0)
			}
		}
	})
	return anyLit
}
