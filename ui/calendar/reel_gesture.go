package calendar

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type reelColumnState struct {
	target           float32
	shown            float32
	flingVel         float32
	useFlingVel      bool
	forceJump        bool
	dragging         bool
	dragMoved        bool
	pressY           float32
	dragAccum        float32
	dragRaw          float32
	dragOriginTarget float32
	wheelAcc         float32
	wheelAt          time.Time
	typeBuf          []rune
	typeAt           time.Time
}

func (c *reelColumnState) retireInput() {
	c.flingVel = 0
	c.useFlingVel = false
	c.dragging = false
	c.dragMoved = false
	c.dragAccum = 0
	c.wheelAcc = 0
	c.clearTypeahead()
}

func (c *reelColumnState) halt() {
	c.retireInput()
	c.shown = c.target
	c.forceJump = true
}

var reelSnapSpring = ui.Animation{
	Spring: ui.SpringOptions{
		Duration:  theme.DurationSpring,
		Bounce:    0,
		Precision: 0.001,
	},
}

const reelDragThreshold = 2.5

func (d reelDrum) beginDrag(y float32) {
	s, col := d.state, d.col
	s.abortDrag(d.reelDomain)
	// A month or year drag can clamp the day drum as well.
	s.dragOriginDraft = s.draft
	for i := range s.cols {
		s.cols[i].dragOriginTarget = s.cols[i].target
	}
	col.dragging = true
	col.pressY = y
	col.dragMoved = false
	col.dragAccum = 0
	col.dragRaw = col.shown
	col.wheelAcc = 0
}

func (s *DateReelState) restoreDrag() bool {
	for i := range s.cols {
		if !s.cols[i].dragging {
			continue
		}
		s.cols[i].retireInput()
		for j := range s.cols {
			s.cols[j].target = s.cols[j].dragOriginTarget
		}
		s.draft = s.dragOriginDraft
		s.pendingSpeak = false
		return true
	}
	return false
}

func (s *DateReelState) abortDrag(p reelDomain) bool {
	if !s.restoreDrag() {
		return false
	}
	s.draft, _ = p.resolve(snapMomentToStep(s.draft, p.minuteStep))
	s.syncColumns(p, true)
	return true
}

func (d reelDrum) trackDrag(e ui.Element) {
	col := d.col
	_, dy, held := e.Dragged()
	if d.unavailable || d.options.ReadOnly {
		return
	}
	if e.PressCanceled() {
		if col.dragging {
			d.state.abortDrag(d.reelDomain)
		}
		col.wheelAcc = 0
		return
	}
	// Capture follows the native key. Only the owner of the down event
	// consumes its moves, including the last delta delivered after release.
	if !col.dragging {
		return
	}
	if held {
		if dy != 0 {
			col.dragAccum += float32(math.Abs(float64(dy)))
			col.dragMoved = col.dragMoved || col.dragAccum > reelDragThreshold
			col.dragRaw -= dy / d.rowH
			if col.dragMoved {
				d.applySlot(int(math.Round(float64(col.dragRaw))), false)
			}
		}
		return
	}
	col.dragging = false
	if col.dragMoved {
		d.finishDrag(e)
	}
}

func (d reelDrum) finishDrag(e ui.Element) {
	col := d.col
	_, vy, ended := e.DragEnded()
	target := col.dragRaw
	if ended && !d.reduced {
		v := max(-48, min(48, -vy/d.rowH))
		if math.Abs(float64(v)) > 1.2 {
			target = max(col.dragRaw-24, min(col.dragRaw+24, ui.Project(col.dragRaw, v)))
		}
		col.flingVel = v
		col.useFlingVel = math.Abs(float64(v)) > 0.5
	}
	d.applySlot(int(math.Round(float64(target))), true)
}

func (d reelDrum) release(ev ui.InputEvent) bool {
	col := d.col
	if ev.Canceled {
		col.wheelAcc = 0
		if col.dragging {
			d.state.abortDrag(d.reelDomain)
		}
		return false
	}
	if ev.Button != 0 || !col.dragging || d.unavailable || d.options.ReadOnly {
		return false
	}
	if col.dragMoved || math.Abs(float64(ev.Y-col.pressY)) > reelDragThreshold {
		return false
	}
	col.dragging = false
	return d.tapSlot(ev.Y - d.height/2)
}

func (d reelDrum) tapSlot(dy float32) bool {
	if float32(math.Abs(float64(dy))) < d.rowH*0.45 {
		return false
	}
	centerSlot := int(math.Floor(float64(d.col.shown) + 0.5))
	bestK := 0
	bestDist := float32(1e9)
	for k := -4; k <= 4; k++ {
		if k == 0 {
			continue
		}
		slot := centerSlot + k
		if !d.spec.cyclic && (slot < 0 || slot >= d.spec.count) {
			continue
		}
		delta := float32(slot) - d.col.shown
		theta := float64(delta) * reelPitchRad
		if math.Abs(theta) >= math.Pi/2-0.02 {
			continue
		}
		ySlot := d.radius * float32(math.Sin(theta))
		dist := float32(math.Abs(float64(dy - ySlot)))
		if dist < bestDist && dist <= d.rowH*0.85 {
			bestDist = dist
			bestK = k
		}
	}
	if bestK != 0 {
		d.applySlot(centerSlot+bestK, true)
		return true
	}

	return false
}

func (d reelDrum) scroll(ev ui.InputEvent) bool {
	col := d.col

	// Keep vertical wheel input within the reel, including in read-only mode.
	if ev.DY == 0 {
		return false
	}
	if d.options.ReadOnly {
		return true
	}
	if !ev.Precise {
		col.wheelAcc = 0
		steps := int(math.Round(float64(ev.DY) / 40.0))
		if steps == 0 {
			if ev.DY > 0 {
				steps = 1
			} else {
				steps = -1
			}
		}
		steps = max(-4, min(4, steps))
		d.step(steps)
		return true
	}
	if ev.Time.Sub(col.wheelAt) > 260*time.Millisecond || (col.wheelAcc != 0 && (ev.DY > 0) != (col.wheelAcc > 0)) {
		col.wheelAcc = 0
	}
	col.wheelAt = ev.Time
	col.wheelAcc += ev.DY
	threshold := d.rowH * 0.62
	steps := int(col.wheelAcc / threshold)
	if steps != 0 {
		col.wheelAcc -= float32(steps) * threshold
		d.step(steps)
	}
	return true
}

func (d reelDrum) position(elem ui.Element) bool {
	col := d.col

	var shown float32
	switch {
	case col.dragging && col.dragMoved && !col.forceJump:
		vis := col.dragRaw
		if d.reduced {
			vis = float32(nearestReelSlot(vis, d.indexFor(d.state.draft, d.spec.kind), d.spec))
		} else if !d.spec.cyclic {
			_, hi := columnBoundsRange(d.spec, d.state.draft)
			vis = ui.Rubberband(vis, 0, float32(hi), 2.1)
		}
		shown = elem.Jump("pos", vis)
	case d.reduced || col.forceJump:
		col.forceJump = false
		col.useFlingVel = false
		shown = elem.Jump("pos", col.target)
	default:
		anim := reelSnapSpring
		if col.useFlingVel {
			anim.Spring.Velocity = col.flingVel
			col.useFlingVel = false
		}
		shown = elem.AnimateTo("pos", col.target, anim)
		if d.spec.cyclic && elem.Settled("pos") && math.Abs(float64(shown-col.target)) < 0.002 {
			canonInt := modFloor(int(math.Round(float64(col.target))), d.spec.count)
			canon := float32(canonInt)
			if col.target != canon {
				col.target = canon
				shown = elem.Jump("pos", canon)
			}
		}
	}
	col.shown = shown

	return col.dragging || (!elem.Settled("pos") && math.Abs(float64(shown-col.target)) >= 0.002)
}
