package icons

import (
	"math"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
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
	// MorphCheck. Zero chooses the higher-contrast color between the active
	// theme's Background and Text against the resolved foreground color.
	CheckColor ui.Color
	// Duration overrides the full 0-to-1 morph transition duration (defaults
	// to 300ms when non-positive). Mid-flight reversals scale proportionally
	// to the remaining progress distance.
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
	dur         time.Duration
	animating   bool
}

func (s *morphMotionState) snap(target float32) {
	s.from = target
	s.to = target
	s.dur = 0
	s.animating = false
}

func (s *morphMotionState) sample(now time.Time) float32 {
	if !s.animating || s.dur <= 0 {
		return s.to
	}
	elapsed := now.Sub(s.startAt)
	if elapsed <= 0 {
		return s.from
	}
	if elapsed >= s.dur {
		return s.to
	}
	u := float32(float64(elapsed) / float64(s.dur))
	return lerp32(s.from, s.to, morphEase(clamp01(u)))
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
	if scaled < morphMinStep {
		scaled = morphMinStep
	}
	return scaled
}

// MorphVariantByName returns the built-in morph variant matching a
// case-insensitive canonical name (sidebar, list, grid, compact, menu, search,
// play, or check).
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
// on the 24x24 grid. Non-finite progress falls back to 0; unknown variants,
// nil painters, non-finite or non-positive rects, and transparent colors are
// safe no-ops.
func PaintMorph(p *ui.Painter, r ui.Rect, variant MorphVariant, progress float32, c ui.Color) {
	paintMorphRecipe(p, r, variant, progress, c, ui.Color{}, morphStrokeWidth)
}

// Morph renders a purely decorative two-state geometric morphing icon driven
// by active. Call c.Key(...) before Morph when the surrounding element order
// can change. Rapid active flips reverse seamlessly from the current
// interpolated progress without jumping back to an endpoint.
//
// Motion settles immediately under MorphOptions.ReduceMotion, system
// ReduceMotion, c.Instant(), hidden or inactive windows, offscreen clipping,
// or disabled ancestors (including late Disabled applied after Children), and
// schedules zero frames once at rest. Actions, focus, and accessible names
// belong to the enclosing host control.
func Morph(c *ui.Context, variant MorphVariant, active bool, o MorphOptions) ui.Element {
	size := morphSlotSize(o.Size)
	box := ui.Box(c).Size(size, size).Shrink(0).AccessHidden(true)
	if !variant.Valid() {
		return box
	}

	target := morphTarget(active)
	reduced := o.ReduceMotion || c.Preferences().ReduceMotion
	instant := reduced || c.Instant() || c.WindowHidden() || !c.WindowActive() || box.IsDisabled()
	fullDur := morphDuration(o.Duration)
	now := c.Now()

	st := ui.Local(box, morphStateKey{}, func() morphMotionState { return morphMotionState{} })
	if !st.initialized || st.variant != variant {
		st.initialized = true
		st.variant = variant
		st.active = active
		st.snap(target)
	} else if instant {
		st.active = active
		st.snap(target)
	} else if active != st.active {
		cur := st.sample(now)
		st.active = active
		dist := abs32(target - cur)
		if dist <= 1e-4 {
			st.snap(target)
		} else {
			st.from = cur
			st.to = target
			st.startAt = now
			st.dur = scaledMorphDuration(fullDur, dist)
			st.animating = true
		}
	} else if st.animating && now.Sub(st.startAt) >= st.dur {
		st.snap(st.to)
	}

	watch := paintutil.BindDisabledWatch(c, box)
	explicitColor := o.Color
	checkColor := o.CheckColor
	strokeW := o.StrokeWidth

	return box.Draw(func(p *ui.Painter, r ui.Rect) {
		clip := p.Visible()
		if !paintutil.VisibleOverlap(r, clip) {
			if st.animating && st.dur > 0 && p.Now().Sub(st.startAt) >= st.dur {
				st.snap(st.to)
			}
			return
		}

		ink := explicitColor
		if ink == (ui.Color{}) {
			if t := p.Theme(); t != nil {
				ink = t.Text
			}
		}

		disabled := watch.Disabled(c)
		if disabled || reduced || p.Preferences().ReduceMotion || !paintutil.PaintActive(c, r, clip) {
			if st.animating {
				st.snap(st.to)
			}
			paintMorphRecipe(p, r, variant, st.to, ink, checkColor, strokeW)
			return
		}

		progress := st.to
		if st.animating {
			pNow := p.Now()
			elapsed := pNow.Sub(st.startAt)
			if st.dur <= 0 || elapsed >= st.dur {
				st.snap(st.to)
				progress = st.to
			} else {
				progress = st.sample(pNow)
				p.AnimationFrame()
			}
		}
		paintMorphRecipe(p, r, variant, progress, ink, checkColor, strokeW)
	})
}
