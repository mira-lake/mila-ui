package icons

import (
	"math"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/motion"
)

const (
	// morphDefaultSize matches Mila's standard 16-DIP icon slot while keeping
	// the underlying vector grid at 24x24 units.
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
	// Color sets the foreground stroke and fill color. Zero inherits the
	// painter's active theme Text color.
	Color ui.Color
	// CheckColor overrides the contrasting checkmark cutout stroke color for
	// MorphCheck. Zero chooses the highest-contrast visible color among the
	// active theme's Background, Text, and Surface against the resolved fill,
	// falling back to light/dark contrast defaults (ui.LightTheme().Background
	// vs ui.LightTheme().Text) when no theme is active or all candidates are
	// transparent.
	CheckColor ui.Color
	// Duration overrides the full 0-to-1 morph transition duration (defaults
	// to 300ms when non-positive). Mid-flight reversals within <= 1e-4 progress
	// distance snap immediately; larger reversals scale proportionally to the
	// remaining distance with a floor of 1ms (or Duration itself if shorter).
	Duration time.Duration
	// ReduceMotion disables animated interpolation for this instance,
	// converging with the system ReduceMotion preference and c.Instant().
	ReduceMotion bool
}

type morphStateKey struct{}

type morphMotionState struct {
	initialized bool
	variant     MorphVariant
	active      bool
	from        float32
	to          float32
	startAt     time.Time
	lastAt      time.Time
	dur         time.Duration
	animating   bool
}

func (s *morphMotionState) snap(target float32) {
	s.from = target
	s.to = target
	s.startAt = time.Time{}
	s.lastAt = time.Time{}
	s.dur = 0
	s.animating = false
}

func (s *morphMotionState) sampleTime(now time.Time) time.Time {
	if !s.lastAt.IsZero() && now.Before(s.lastAt) {
		return s.lastAt
	}
	s.lastAt = now
	return now
}

func (s *morphMotionState) sample(now time.Time) (float32, bool) {
	if !s.animating || s.dur <= 0 {
		return s.to, true
	}
	at := s.sampleTime(now)
	elapsed := at.Sub(s.startAt)
	if elapsed <= 0 {
		return s.from, false
	}
	if elapsed >= s.dur {
		return s.to, true
	}
	u := float32(float64(elapsed) / float64(s.dur))
	return lerp32(s.from, s.to, morphEase(clamp01(u))), false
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

func resolveMorphInk(p *ui.Painter, explicit ui.Color) ui.Color {
	if explicit != (ui.Color{}) {
		return explicit
	}
	if t := p.Theme(); t != nil {
		return t.Text
	}
	return ui.Color{}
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
func PaintMorph(p *ui.Painter, r ui.Rect, variant MorphVariant, progress float32, c ui.Color) {
	paintMorphRecipe(p, r, variant, progress, c, ui.Color{}, morphStrokeWidth)
}

// Morph renders a purely decorative two-state geometric morphing icon driven
// by active. Call c.Key(...) before Morph when the surrounding element order
// can change. Rapid active flips reverse seamlessly from the current
// interpolated progress without jumping back to an endpoint.
//
// An invalid variant is a safe no-op that clears local motion state and returns
// an empty sized AccessHidden(true) box without drawing or animating.
// Motion settles immediately under MorphOptions.ReduceMotion, system
// ReduceMotion, c.Instant(), hidden or inactive windows, offscreen clipping,
// or disabled ancestors (including late Disabled applied after Children), and
// schedules zero frames once at rest. Actions, focus, and accessible names
// belong to the enclosing host control.
func Morph(c *ui.Context, variant MorphVariant, active bool, o MorphOptions) ui.Element {
	size := morphSlotSize(o.Size)
	box := ui.Box(c).Size(size, size).Shrink(0).AccessHidden(true)
	st := ui.Local(box, morphStateKey{}, func() morphMotionState { return morphMotionState{} })
	if !variant.Valid() {
		*st = morphMotionState{}
		return box
	}

	target := morphTarget(active)
	inView := box.InView()
	pace := motion.PaceOf(c, motion.CadenceInteractive)
	reduced := motion.Reduced(c, o.ReduceMotion)
	instant := !inView || reduced || c.Instant() || c.WindowHidden() || !c.WindowActive() || box.IsDisabled()
	fullDur := morphDuration(o.Duration)
	now := c.Now()

	if !st.initialized || st.variant != variant {
		st.initialized = true
		st.variant = variant
		st.active = active
		st.snap(target)
	} else if instant {
		st.active = active
		st.snap(target)
	} else if active != st.active {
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
	} else if st.animating {
		if _, done := st.sample(now); done {
			st.snap(st.to)
		}
	}

	explicitColor := o.Color
	checkColor := o.CheckColor
	strokeW := o.StrokeWidth

	if !st.animating {
		settled := st.to
		return box.Draw(func(p *ui.Painter, r ui.Rect) {
			paintMorphRecipe(p, r, variant, settled, resolveMorphInk(p, explicitColor), checkColor, strokeW)
		})
	}

	watch := paintutil.BindDisabledWatch(c, box)
	return box.Draw(func(p *ui.Painter, r ui.Rect) {
		clip := p.Visible()
		if !paintutil.VisibleOverlap(r, clip) {
			st.snap(st.to)
			return
		}

		ink := resolveMorphInk(p, explicitColor)
		if watch.Disabled(c) || reduced || !paintutil.PaintActive(c, r, clip) {
			st.snap(st.to)
			paintMorphRecipe(p, r, variant, st.to, ink, checkColor, strokeW)
			return
		}

		progress, done := st.sample(p.Now())
		if done {
			st.snap(st.to)
			progress = st.to
		} else {
			motion.RequestFrame(p, pace)
		}
		paintMorphRecipe(p, r, variant, progress, ink, checkColor, strokeW)
	})
}
