package progressring

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Preset diameters in device-independent pixels.
const (
	// Small is a 20-DIP progress ring without a center numeral.
	Small float32 = 20
	// Medium is a 24-DIP progress ring.
	Medium float32 = 24
	// Large is the default 28-DIP progress ring suited for card headers.
	Large float32 = 28
	// XLarge is a 36-DIP progress ring.
	XLarge float32 = 36
)

const defaultMaxSegments = 8

const (
	segmentDuration    = 180 * time.Millisecond
	arcDuration        = 200 * time.Millisecond
	breathPeriod       = 1500 * time.Millisecond
	activeLevel        = .42
	customActivePeak   = .76
	customActiveTrough = .52
)

var centerAnimation = ui.Animation{Duration: arcDuration}

// Options configures a discrete-or-continuous progress ring. Total is the
// caller-supplied step count (<= 0 draws an empty track; 1 draws an unbroken
// ring; larger totals draw up to MaxSegments evenly spaced arcs if the
// diameter and stroke allow visible gaps). Completed clamps to [0, Total] and
// InProgress to the remaining slots after completion. Size defaults to Large
// and positive finite sizes clamp to 16–64 DIP. StrokeWidth defaults to a
// proportional width and is capped at one quarter of the diameter. Center
// optionally displays short text (such as the completed count) inside rings at
// least 22 DIP wide. Label names the accessible indicator. Color overrides the
// theme's completed arc and tints the active arc toward the same color.
type Options struct {
	Total, Completed, InProgress int
	MaxSegments                  int
	Size, StrokeWidth            float32
	Center                       string
	Label                        string
	Color                        ui.Color
	ReduceMotion                 bool
}

type ringState struct {
	lastSegmentCount  int
	lastDone, lastEnd float32
	lastCompleted     int
	lastCenter        string
	centerDown        bool
	lastWave          float32
}

type segmentKey int

// Ring renders a compact monochrome progress ring with smooth value
// transitions. In-progress arcs breathe gently only while visible in an active
// window; completed, empty, inactive, offscreen, hidden and reduced-motion
// rings schedule no idle frames. Segments light clockwise starting from twelve
// o'clock. MaxSegments defaults to 8, or 6 below 22 DIP. The ring switches to a
// continuous arc when the count or stroke leaves too little space for gaps.
func Ring(c *ui.Context, o Options) ui.Element {
	diameter := o.Size
	if diameter <= 0 || math.IsNaN(float64(diameter)) || math.IsInf(float64(diameter), 0) {
		diameter = Large
	}
	diameter = min(max(diameter, 16), 64)

	stroke := o.StrokeWidth
	if stroke <= 0 || math.IsNaN(float64(stroke)) || math.IsInf(float64(stroke), 0) {
		stroke = max(2, min(4, diameter*.105))
	}
	stroke = min(stroke, diameter*.25)

	maxSegments := o.MaxSegments
	if maxSegments <= 0 {
		maxSegments = defaultMaxSegments
		if diameter < 22 {
			maxSegments = 6
		}
	}

	total := max(0, o.Total)
	completed := min(max(0, o.Completed), total)
	inProgress := min(max(0, o.InProgress), total-completed)

	tok := theme.TokensFor(c.Theme())
	track, active, activeDim, complete := tok.Progress.Track, tok.Progress.Active, tok.Progress.ActiveDim, tok.Progress.Complete
	if o.Color.A != 0 {
		complete = o.Color
		active = track.Mix(complete, customActivePeak)
		activeDim = track.Mix(complete, customActiveTrough)
	}

	label := o.Label
	if label == "" {
		label = i18n.Text(c, "progressRingLabel", nil)
	}
	box := ui.Box(c).Size(diameter, diameter).Shrink(0).Center().Label(label)
	if total > 0 {
		box.Role(ui.RoleMeter).Range(0, float64(total), float64(completed)).
			Value(i18n.Text(c, "progressRingCount", map[string]any{"done": completed, "total": total}))
	} else {
		box.Role(ui.RoleGroup).Value("0")
	}

	state := ui.Local(box, "ring-state", func() ringState { return ringState{} })
	reduced := o.ReduceMotion || c.Preferences().ReduceMotion || box.IsDisabled()
	breathing := !reduced && !c.WindowHidden() && c.WindowActive()
	if o.Center != state.lastCenter {
		state.lastCenter = o.Center
		state.centerDown = completed < state.lastCompleted
	}
	state.lastCompleted = completed

	gap := segmentGap(total, maxSegments, diameter, stroke)
	var doneTarget, endTarget float32
	if total > 0 {
		doneTarget = float32(float64(completed) / float64(total))
		endTarget = float32(float64(completed+inProgress) / float64(total))
	}
	var segLevels []float32
	var doneFrac, endFrac float32
	transitioning := false
	if gap > 0 {
		segLevels = make([]float32, total)
		animate := !reduced && state.lastSegmentCount == total
		for i := range total {
			target := float32(0)
			if i < completed {
				target = 1
			} else if i < completed+inProgress {
				target = activeLevel
			}
			key := segmentKey(i)
			if animate {
				segLevels[i] = box.AnimateTo(key, target, ui.Animation{Duration: segmentDuration})
			} else {
				segLevels[i] = box.Jump(key, target)
			}
			if segLevels[i] != target {
				transitioning = true
			}
		}
		state.lastSegmentCount = total
	} else {
		if reduced || total == 0 {
			doneFrac = box.Jump("done-frac", doneTarget)
			endFrac = box.Jump("end-frac", endTarget)
		} else {
			if state.lastSegmentCount > 0 {
				// Start from the last split ring's ratios. Its arc channels
				// may be absent or hold values from an earlier continuous ring.
				box.Jump("done-frac", state.lastDone)
				box.Jump("end-frac", state.lastEnd)
			}
			doneFrac = box.AnimateTo("done-frac", doneTarget, ui.Animation{Duration: arcDuration})
			endFrac = box.AnimateTo("end-frac", endTarget, ui.Animation{Duration: arcDuration})
			transitioning = doneFrac != doneTarget || endFrac != endTarget
		}
		state.lastSegmentCount = 0
	}
	state.lastDone, state.lastEnd = doneTarget, endTarget
	if reduced || (inProgress == 0 && !transitioning) {
		state.lastWave = 0
	}

	box.Draw(func(p *ui.Painter, r ui.Rect) {
		side := min(r.W, r.H)
		cx, cy := r.X+r.W/2, r.Y+r.H/2
		radius := (side - stroke) / 2
		if radius <= 0 {
			return
		}

		activePaint := active
		if breathing && inProgress > 0 {
			clip := p.Visible()
			// Schedule paint-only breathing only while the ring intersects the visible clip.
			if clip.W > 0 && clip.H > 0 &&
				r.X < clip.X+clip.W && r.X+r.W > clip.X &&
				r.Y < clip.Y+clip.H && r.Y+r.H > clip.Y {
				phase := float64(p.Now().UnixNano()%int64(breathPeriod)) / float64(breathPeriod)
				wave := float32((1 - math.Cos(phase*2*math.Pi)) / 2)
				state.lastWave = wave
				activePaint = active.Mix(activeDim, wave)
				p.AnimationFrameRate(30)
			}
		} else if !reduced && transitioning && state.lastWave > 0 {
			// Hold the last painted breathing shade while settling out of
			// InProgress so completion at the trough never flashes bright first.
			activePaint = active.Mix(activeDim, state.lastWave)
		}

		arcColor := func(level float32) ui.Color {
			if level <= activeLevel {
				return track.Mix(activePaint, level/activeLevel)
			}
			return activePaint.Mix(complete, (level-activeLevel)/(1-activeLevel))
		}

		if gap > 0 {
			step := 2 * math.Pi / float64(total)
			for i, level := range segLevels {
				start := -math.Pi/2 + float64(i)*step + gap/2
				end := -math.Pi/2 + float64(i+1)*step - gap/2
				paintArc(p, cx, cy, radius, stroke, start, end, arcColor(level))
			}
			return
		}

		// Stroke draws inside its bounds. Match the outside of the
		// centerline-stroked arcs, including at the last frame of a fill.
		circle := ui.Rect{X: cx - side/2, Y: cy - side/2, W: side, H: side}
		if total == 1 {
			level := doneFrac + max(0, endFrac-doneFrac)*activeLevel
			p.Stroke(circle, arcColor(level), side/2, stroke)
			return
		}

		p.Stroke(circle, track, side/2, stroke)
		const start = -math.Pi / 2
		doneAngle := start + 2*math.Pi*float64(doneFrac)
		if endFrac > doneFrac {
			endAngle := start + 2*math.Pi*float64(endFrac)
			paintArc(p, cx, cy, radius, stroke, doneAngle, endAngle, activePaint)
		}
		if doneFrac == 1 {
			p.Stroke(circle, complete, side/2, stroke)
		} else if doneFrac > 0 {
			paintArc(p, cx, cy, radius, stroke, start, doneAngle, complete)
		}
	})

	if o.Center != "" && diameter >= 22 {
		fontSize := max(10, min(16, diameter*.41))
		textColor := tok.Text.Primary
		box.Children(func() {
			txt := ui.Text(c, o.Center).FontSize(fontSize).FontWeight(600).FontFeatures("tnum").
				TextColor(textColor).SingleLine().AccessHidden(true)
			if !reduced {
				txt.ContentTransition(ui.ContentTransition{
					Numeric: true, Down: state.centerDown, Animation: &centerAnimation,
				})
			}
		})
	}
	return box
}

func segmentGap(total, maxSegments int, diameter, stroke float32) float64 {
	if total < 2 || total > maxSegments {
		return 0
	}
	radius := float64(diameter-stroke) / 2
	step := 2 * math.Pi / float64(total)
	gap := min(float64(stroke+max(2.2, diameter*.09))/radius, step*.42)
	// Round caps consume one stroke width of the chord between endpoints.
	const minClearance = .75
	if 2*radius*math.Sin(gap/2) < float64(stroke)+minClearance {
		return 0
	}
	return gap
}

func paintArc(p *ui.Painter, cx, cy, radius, stroke float32, startAngle, endAngle float64, color ui.Color) {
	span := endAngle - startAngle
	if span <= 0 {
		return
	}
	steps := max(3, int(math.Ceil(span/(2*math.Pi)*128)))
	var buf [129][2]float32
	if steps > len(buf)-1 {
		steps = len(buf) - 1
	}
	for i := 0; i <= steps; i++ {
		angle := startAngle + span*float64(i)/float64(steps)
		buf[i] = [2]float32{cx + radius*float32(math.Cos(angle)), cy + radius*float32(math.Sin(angle))}
	}
	p.StrokePolyline(buf[:steps+1], stroke, color)
}
