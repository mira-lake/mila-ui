package icons

import (
	"math"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/motion"
)

const (
	// morphDefaultSize matches the standard 16-DIP icon slot while keeping the
	// underlying vector grid at 24x24 units.
	morphDefaultSize = float32(16)
	// morphDefaultDuration uses a deliberate 300ms two-state geometric transition
	// paired with cubic-bezier(0.645, 0.045, 0.355, 1) for readable mid-flight reversal.
	morphDefaultDuration = 300 * time.Millisecond
	morphMinStep         = morphDefaultDuration / 300
)

var morphEase = ui.CubicBezier(0.645, 0.045, 0.355, 1)

// MorphOptions configures a two-state geometric morphing icon rendered by Morph.
// Its zero value is safe: 16 DIP square slot, 2-unit stroke on the 24x24 grid,
// active theme text color, 300ms smooth cubic-bezier transition, and decorative
// accessibility hiding so the enclosing control owns actions and labels.
type MorphOptions struct {
	// Size sets the square slot width and height in DIPs (defaults to 16 when
	// non-positive or non-finite).
	Size float32
	// StrokeWidth sets the stroke thickness in 24x24 viewBox units (defaults
	// to 2 when non-positive or non-finite).
	StrokeWidth float32
	// Color optionally supplies the foreground stroke and fill color. Nil or a
	// zero color inherits the painter's active theme Text color.
	Color func() s.Color
	// CheckColor optionally overrides the contrasting checkmark cutout stroke
	// color for MorphCheck. Nil or a zero color chooses the highest-contrast
	// visible color among the active theme's Background, Text, and Surface
	// against the resolved fill, falling back to light/dark contrast defaults
	// when no theme is active or all candidates are transparent.
	CheckColor func() s.Color
	// Duration overrides the full 0-to-1 morph transition duration (defaults
	// to 300ms when non-positive). Mid-flight reversals within <= 1e-4 progress
	// distance snap immediately; larger reversals scale proportionally to the
	// remaining distance with a floor of 1ms (or Duration itself if shorter).
	Duration time.Duration
}

type morphMotionState struct {
	timer         *paintutil.RepaintTimer
	variant       MorphVariant
	active        bool
	from          float32
	to            float32
	startAt       time.Time
	lastAt        time.Time
	dur           time.Duration
	animating     bool
	disabled      bool
	explicitColor s.Color
	checkColor    s.Color
}

func (st *morphMotionState) snap(target float32) {
	st.timer.Cancel()
	st.from = target
	st.to = target
	st.startAt = time.Time{}
	st.lastAt = time.Time{}
	st.dur = 0
	st.animating = false
}

func (st *morphMotionState) sampleTime(now time.Time) time.Time {
	if !st.lastAt.IsZero() && now.Before(st.lastAt) {
		return st.lastAt
	}
	st.lastAt = now
	return now
}

func (st *morphMotionState) sample(now time.Time) (float32, bool) {
	if !st.animating || st.dur <= 0 {
		return st.to, true
	}
	at := st.sampleTime(now)
	elapsed := at.Sub(st.startAt)
	if elapsed <= 0 {
		return st.from, false
	}
	if elapsed >= st.dur {
		return st.to, true
	}
	u := float32(float64(elapsed) / float64(st.dur))
	return lerp32(st.from, st.to, morphEase(clamp01(u))), false
}

func morphTarget(active bool) float32 {
	if active {
		return 1
	}
	return 0
}

func morphSlotSize(size float32) float32 {
	if !finiteFloat32(size) || size <= 0 {
		return morphDefaultSize
	}
	return size
}

func morphDuration(d time.Duration) time.Duration {
	if d > 0 {
		return d
	}
	return morphDefaultDuration
}

func scaledMorphDuration(full time.Duration, dist float32) time.Duration {
	if full <= 0 || !finiteFloat32(dist) || dist <= 0 {
		return 0
	}
	if dist >= 1 {
		return full
	}
	scaled := time.Duration(math.Round(float64(full) * float64(dist)))
	minStep := min(full, morphMinStep)
	if minStep < 1 {
		minStep = 1
	}
	if scaled < minStep {
		scaled = minStep
	}
	return scaled
}

func resolveMorphInk(p *ui.Painter, explicit s.Color) s.Color {
	t := p.Theme()
	if explicit.IsSet() {
		if t != nil {
			return t.Resolve(explicit)
		}
		return explicit
	}
	if t != nil {
		return t.Resolve(t.Text)
	}
	return s.Color{}
}

func packMorphState(active, reduced, inView, winHidden, winActive bool) uint64 {
	var bits uint64
	if active {
		bits |= 1 << 0
	}
	if reduced {
		bits |= 1 << 1
	}
	if inView {
		bits |= 1 << 2
	}
	if winHidden {
		bits |= 1 << 3
	}
	if winActive {
		bits |= 1 << 4
	}
	return bits
}

func readMorphColor(fn func() s.Color) s.Color {
	if fn == nil {
		return s.Color{}
	}
	return fn()
}

// MorphVariantByName trims leading and trailing whitespace and matches a
// case-insensitive canonical name (sidebar, list, grid, compact, menu, search,
// play, or check). Unknown names return (0, false).
func MorphVariantByName(name string) (MorphVariant, bool) {
	k := strings.TrimSpace(strings.ToLower(name))
	for i, n := range morphVariantNames {
		if n == k {
			return MorphVariant(i), true
		}
	}
	return 0, false
}

// PaintMorph draws variant at normalized progress in [0, 1] (0 = inactive,
// 1 = active) inside r using foreground color c and the default 2-unit stroke
// on the 24x24 grid. Finite progress values outside [0, 1] clamp to [0, 1],
// while non-finite progress falls back to 0. Non-square rects fit the icon
// uniformly into the largest centered square (min(r.W, r.H)). For MorphCheck,
// the checkmark picks the highest-contrast visible color among p.Theme()'s
// Background, Text, and Surface against c, falling back to light/dark defaults
// when p.Theme() is nil or transparent. Unknown variants, nil painters,
// non-finite or non-positive rects, and transparent colors are safe no-ops.
func PaintMorph(p *ui.Painter, r ui.Rect, variant MorphVariant, progress float32, c s.Color) {
	paintMorphRecipe(p, r, variant, progress, c, s.Color{}, morphStrokeWidth)
}

// Morph renders a purely decorative two-state geometric morphing icon driven
// by active. Rapid active flips reverse seamlessly from the current
// interpolated progress without jumping back to an endpoint, painting without
// view rebuilds or layout passes during animation frames.
//
// An invalid variant is a safe no-op that returns an empty sized
// AccessHidden(true) box without drawing or animating. Motion settles
// immediately under scoped or system reduced-motion settings, c.Instant(),
// hidden or inactive windows, offscreen clipping, or disabled ancestors, and
// schedules zero frames once at rest. Actions, focus, and accessible names
// belong to the enclosing host control.
func Morph[B ui.BoolValue](variant MorphVariant, active B, o MorphOptions) ui.Element {
	read, _, initial := readers.Bool(active)
	return mountMorph(variant, read, initial, o, func(p *ui.Painter) bool { return p.ReduceMotion() })
}

func mountMorph(variant MorphVariant, readActive func() bool, initActive bool, o MorphOptions, paintReduced func(*ui.Painter) bool) ui.Element {
	c := ui.Current()
	size := morphSlotSize(o.Size)
	box := ui.Box().Style(s.Width(size), s.Height(size), s.NoShrink(true)).AccessHidden(true)
	if !variant.Valid() {
		return box
	}

	reduced := motion.Reduced(false)
	pace := motion.PaceOf(motion.CadenceInteractive)
	inView := box.InView(ui.InViewOptions{})
	winHidden := c.WindowHidden()
	winActive := c.WindowActive()
	fullDur := morphDuration(o.Duration)
	strokeW := o.StrokeWidth

	st := &morphMotionState{
		timer:   paintutil.NewRepaintTimer(box),
		variant: variant,
		active:  initActive,
	}
	readers.Untrack(func() {
		st.explicitColor = readMorphColor(o.Color)
		st.checkColor = readMorphColor(o.CheckColor)
	})
	st.snap(morphTarget(initActive))

	alive := true
	ui.OnCleanup(func() { alive = false })

	var auxVer uint64
	var lastPace motion.FramePace
	var lastColor, lastCheck s.Color
	var paceInit, colorInit, watchReady bool
	var paceChanged bool

	readers.WatchUint64(func() uint64 {
		p := pace.Get()
		if !paceInit || p != lastPace {
			if paceInit {
				paceChanged = true
				auxVer++
			}
			lastPace = p
			paceInit = true
		}
		if o.Color != nil || o.CheckColor != nil {
			col := readMorphColor(o.Color)
			chk := readMorphColor(o.CheckColor)
			if !colorInit || col != lastColor || chk != lastCheck {
				if colorInit {
					auxVer++
				}
				lastColor = col
				lastCheck = chk
				colorInit = true
			}
		}
		return (auxVer << 8) | packMorphState(
			readActive(),
			reduced.Get(),
			inView.Get(),
			winHidden.Get(),
			winActive.Get(),
		)
	}, func(next, _ uint64) {
		if !alive {
			return
		}
		needRepaint := watchReady && st.animating && paceChanged
		paceChanged = false
		watchReady = true

		if colorInit && (lastColor != st.explicitColor || lastCheck != st.checkColor) {
			st.explicitColor = lastColor
			st.checkColor = lastCheck
			needRepaint = true
		}

		active := next&(1<<0) != 0
		red := next&(1<<1) != 0
		iv := next&(1<<2) != 0
		hid := next&(1<<3) != 0
		winAct := next&(1<<4) != 0

		target := morphTarget(active)
		instant := !iv || red || c.Instant() || hid || !winAct || st.disabled
		if instant {
			if st.animating || active != st.active {
				st.active = active
				st.snap(target)
				needRepaint = true
			}
			// InView changes after paint. The next visible frame already
			// paints the settled pose when the box comes back into view.
			if needRepaint && iv {
				box.Repaint()
			}
			return
		}

		if active != st.active {
			now := c.Now()
			cur, _ := st.sample(now)
			at := st.sampleTime(now)
			st.active = active
			dist := abs32(target - cur)
			if dist <= 1e-4 {
				st.snap(target)
			} else {
				st.from = cur
				st.to = target
				st.startAt = at
				st.lastAt = at
				st.dur = scaledMorphDuration(fullDur, dist)
				st.animating = true
			}
			box.Repaint()
			return
		}

		if needRepaint {
			box.Repaint()
		}
	})

	return box.Draw(func(p *ui.Painter, r ui.Rect) {
		disabled := p.Disabled()
		st.disabled = disabled
		ink := resolveMorphInk(p, st.explicitColor)
		if !st.animating {
			paintMorphRecipe(p, r, st.variant, st.to, ink, st.checkColor, strokeW)
			return
		}

		clip := p.Visible()
		if !paintutil.VisibleOverlap(r, clip) {
			st.snap(st.to)
			return
		}
		if disabled || paintReduced(p) || reduced.Peek() || c.Instant() || !paintutil.PaintActive(c, r, clip) {
			st.snap(st.to)
			paintMorphRecipe(p, r, st.variant, st.to, ink, st.checkColor, strokeW)
			return
		}

		progress, done := st.sample(p.Now())
		if done {
			st.snap(st.to)
			progress = st.to
		} else {
			st.timer.Request(p, motion.BoundedFrameDelay(pace.Peek().EffectiveFPS(p.Accelerated()), 0))
		}
		paintMorphRecipe(p, r, st.variant, progress, ink, st.checkColor, strokeW)
	})
}
