package progressring

import (
	"fmt"
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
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

// Options configures a discrete-or-continuous progress ring. Total is the
// caller-supplied step count (<= 0 draws an empty track; 1 draws an unbroken
// ring; 2..MaxSegments draws evenly spaced arc segments; > MaxSegments degrades
// smoothly to a continuous progress arc). Completed and InProgress are clamped
// to Total. Center optionally displays short text (such as the completed count)
// inside rings at least 22 DIP wide. Color defaults to the theme accent.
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
	initialized              bool
	lastTotal, lastCompleted int
}

// Ring renders a compact progress ring with smooth value transitions and zero
// idle frame overhead. Segments light clockwise starting from twelve o'clock.
// When Total exceeds MaxSegments (default 8, or 6 below 22 DIP), the ring
// switches automatically to a continuous arc so notches never collapse into dots.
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

	t := c.Theme()
	accent := o.Color
	if accent.A == 0 {
		accent = t.Accent
		if t.Dark {
			accent = t.Accent.Mix(t.Focus, .38)
		}
	}
	accent = accent.Alpha(1)
	track := t.Text.Alpha(.12)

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
	reduced := o.ReduceMotion || c.Preferences().ReduceMotion
	down := state.initialized && completed < state.lastCompleted

	segmented := total >= 2 && total <= maxSegments
	var segLevels []float32
	var doneFrac, activeFrac float32
	if segmented {
		segLevels = make([]float32, total)
		animateSeg := state.initialized && !reduced && state.lastTotal == total
		for i := range total {
			target := float32(0)
			if i < completed {
				target = 1
			} else if i < completed+inProgress {
				target = .42
			}
			key := fmt.Sprintf("seg-%d", i)
			if animateSeg {
				segLevels[i] = box.AnimateTo(key, target, ui.Animation{Duration: 180 * time.Millisecond})
			} else {
				box.Jump(key, target)
				segLevels[i] = target
			}
		}
	} else {
		var doneTarget, activeTarget float32
		if total > 0 {
			doneTarget = float32(completed) / float32(total)
			activeTarget = float32(completed+inProgress) / float32(total)
		}
		if state.initialized && !reduced {
			doneFrac = box.AnimateTo("done-frac", doneTarget, ui.Animation{Duration: 200 * time.Millisecond})
			activeFrac = box.AnimateTo("active-frac", activeTarget, ui.Animation{Duration: 200 * time.Millisecond})
		} else {
			box.Jump("done-frac", doneTarget)
			box.Jump("active-frac", activeTarget)
			doneFrac, activeFrac = doneTarget, activeTarget
		}
	}

	state.initialized, state.lastTotal, state.lastCompleted = true, total, completed

	box.Draw(func(p *ui.Painter, r ui.Rect) {
		side := min(r.W, r.H)
		if side <= 0 {
			return
		}
		cx, cy := r.X+r.W/2, r.Y+r.H/2
		radius := (side - stroke) / 2
		if radius <= 0 {
			return
		}
		circle := ui.Rect{X: cx - radius, Y: cy - radius, W: radius * 2, H: radius * 2}

		if segmented {
			step := 2 * math.Pi / float64(total)
			gapDIP := stroke + max(2.2, side*.09)
			gapAngle := min(float64(gapDIP)/float64(radius), step*.42)
			for i, level := range segLevels {
				start := -math.Pi/2 + float64(i)*step + gapAngle/2
				end := -math.Pi/2 + float64(i+1)*step - gapAngle/2
				color := track
				if level > 0 {
					color = track.Mix(accent, level)
				}
				paintArc(p, cx, cy, radius, stroke, start, end, color)
			}
			return
		}

		if total == 1 {
			level := max(doneFrac, (activeFrac-doneFrac)*.42)
			color := track
			if level > 0 {
				color = track.Mix(accent, level)
			}
			p.Stroke(circle, color, circle.W/2, stroke)
			return
		}

		p.Stroke(circle, track, circle.W/2, stroke)
		if activeFrac > doneFrac {
			end := -math.Pi/2 + 2*math.Pi*float64(min(activeFrac, 1))
			paintArc(p, cx, cy, radius, stroke, -math.Pi/2, end, accent.Alpha(.38))
		}
		if doneFrac > 0 {
			end := -math.Pi/2 + 2*math.Pi*float64(min(doneFrac, 1))
			if doneFrac >= .999 {
				p.Stroke(circle, accent, circle.W/2, stroke)
			} else {
				paintArc(p, cx, cy, radius, stroke, -math.Pi/2, end, accent)
			}
		}
	})

	if o.Center != "" && diameter >= 22 {
		fontSize := max(10, min(16, diameter*.41))
		textColor := t.Text
		box.Children(func() {
			txt := ui.Text(c, o.Center).FontSize(fontSize).FontWeight(600).FontFeatures("tnum").
				TextColor(textColor).SingleLine().AccessHidden(true)
			if !reduced {
				txt.ContentTransition(ui.ContentTransition{Numeric: true, Down: down})
			}
		})
	}
	return box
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
