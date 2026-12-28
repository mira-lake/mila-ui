package reordercore

import (
	"time"

	"github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"
)

// PoseKind selects how a row's vertical offset should be applied for a frame.
type PoseKind uint8

// PoseKind values.
const (
	_ PoseKind = iota
	PoseTranslate
	PoseAnimate
)

// SpringKind identifies which spring curve drives an animated row pose.
type SpringKind uint8

// SpringKind values.
const (
	SpringNeighbor SpringKind = iota
	SpringSettle
	SpringDecline
)

// SettleSpringFor returns the spring curve and initial release velocity for a
// settling row pose.
func SettleSpringFor(sp SettlePose) (SpringKind, float32) {
	if sp.Declined {
		return SpringDecline, 0
	}
	if sp.Primary {
		return SpringSettle, kernelbase.FiniteOrZero32(sp.Velocity)
	}
	return SpringNeighbor, 0
}

// RowPose describes the engine-independent visual transform, spring, z-order,
// and state flags for one row in a single frame.
type RowPose struct {
	Kind       PoseKind
	Spring     SpringKind
	OffsetY    float32
	Velocity   float32
	ZIndex     int
	Lifted     bool
	Pressed    bool
	Disallowed bool
	DropGlow   bool
}

// LandingWell describes the recessed drop-target rectangle rendered beneath a
// lifted row during an active pointer drag preview.
type LandingWell struct {
	Visible    bool
	Rect       Rect
	Disallowed bool
}

// PoseFrame holds all computed row poses and frame-level scheduling intents
// returned by PlanRowPoses. When ReducedShortCircuit is true (reduced motion
// with no active visual drag), Poses is empty to avoid allocating or scanning N
// rows and PressedIdx reports the sole row (if >= 0) requiring press elevation.
type PoseFrame struct {
	Poses               []RowPose
	VisualActive        bool
	ReducedShortCircuit bool
	ActiveIdx           int
	TargetIdx           int
	PressedIdx          int
	LandingWell         LandingWell
	NeedInvalidate      bool
	DropGlowWait        time.Duration
}

// PlanRowPoses computes per-row transforms, spring settling transitions,
// pressed/lifted elevation flags, landing-well geometry, and drop-glow timers
// into dst (reusing dst's backing capacity for 0 allocs/op on steady-state
// frames). Settled rows clear themselves automatically so idle frames never
// spin, and reduced-motion idle frames short-circuit before allocating or
// zeroing N row poses.
func PlanRowPoses(
	d *DragState,
	dst []RowPose,
	items ItemList,
	visualActive bool,
	activeIdx, targetIdx int,
	slots []RowSlot,
	gap float32,
	reduced bool,
	now time.Time,
) PoseFrame {
	frame := PoseFrame{
		Poses:      dst[:0],
		ActiveIdx:  -1,
		TargetIdx:  -1,
		PressedIdx: -1,
	}
	if d == nil || items == nil {
		return frame
	}
	n := items.Len()
	if n == 0 {
		return frame
	}

	activeVisual := visualActive && activeIdx >= 0 && activeIdx < n && targetIdx >= 0 && targetIdx < n && len(slots) == n
	if !activeVisual && reduced {
		if d.DropGlowID != "" {
			d.DropGlowID = ""
			d.DropGlowUntil = time.Time{}
		}
		if d.PressID != "" && !d.Canceled && !d.Lifted {
			if idx := ItemIndexByID(items, d.PressID); idx >= 0 && idx < n {
				frame.PressedIdx = idx
			}
		}
		d.ClearSettles()
		frame.ReducedShortCircuit = true
		return frame
	}

	if cap(dst) < n {
		dst = make([]RowPose, n)
	} else {
		dst = dst[:n]
	}
	frame.Poses = dst

	gap = kernelbase.FiniteOrZero32(gap)
	if activeVisual {
		visY := d.DragVisualY
		if p := d.previewCommit(n); p != nil {
			visY = p.VisualY
		}
		dragOffsetY := kernelbase.FiniteOrZero32(visY - slots[activeIdx].Y)
		dst[activeIdx] = RowPose{
			Kind:       PoseTranslate,
			OffsetY:    dragOffsetY,
			ZIndex:     20,
			Lifted:     true,
			Disallowed: d.DisallowedTarget,
		}

		activeH := kernelbase.NonNegFinite32(slots[activeIdx].H)
		step := kernelbase.FiniteOrZero32(activeH + gap)
		for i := range n {
			if i == activeIdx {
				continue
			}
			shift := kernelbase.NeighborShift(i, activeIdx, targetIdx, step, false)
			if reduced {
				if shift != 0 {
					dst[i] = RowPose{Kind: PoseTranslate, OffsetY: shift}
				} else {
					dst[i] = RowPose{}
				}
			} else {
				dst[i] = RowPose{
					Kind:    PoseAnimate,
					Spring:  SpringNeighbor,
					OffsetY: shift,
				}
			}
		}

		frame.VisualActive = true
		frame.ActiveIdx = activeIdx
		frame.TargetIdx = targetIdx
		frame.LandingWell = LandingWell{
			Visible: true,
			Rect: Rect{
				X: kernelbase.FiniteOrZero32(slots[activeIdx].X),
				Y: SlotLandingY(slots, activeIdx, targetIdx),
				W: kernelbase.NonNegFinite32(slots[activeIdx].W),
				H: activeH,
			},
			Disallowed: d.DisallowedTarget,
		}
		return frame
	}

	// Tactile press elevation while handle is held prior to crossing DragThreshold.
	pressIdx := -1
	if d.PressID != "" && !d.Canceled && !d.Lifted {
		pressIdx = ItemIndexByID(items, d.PressID)
	}

	dropGlowIdx := -1
	if d.DropGlowID != "" {
		if now.Before(d.DropGlowUntil) {
			dropGlowIdx = ItemIndexByID(items, d.DropGlowID)
			if dropGlowIdx >= 0 {
				frame.DropGlowWait = d.DropGlowUntil.Sub(now)
			} else {
				d.DropGlowID = ""
				d.DropGlowUntil = time.Time{}
			}
		} else {
			d.DropGlowID = ""
			d.DropGlowUntil = time.Time{}
		}
	}

	returnSpring := SpringNeighbor
	if d.SettleDeclined {
		returnSpring = SpringDecline
	}

	needInvalidate := false
	for i := range n {
		id := items.ItemMeta(i).ID
		if i == pressIdx {
			p := RowPose{Pressed: true, ZIndex: 10}
			if sp, ok := d.Settles[id]; ok {
				p.Kind = PoseTranslate
				p.OffsetY = kernelbase.FiniteOrZero32(sp.Residual)
			}
			dst[i] = p
			continue
		}
		dropGlow := i == dropGlowIdx
		if sp, ok := d.Settles[id]; ok {
			spring, vel := SettleSpringFor(sp)
			z := 0
			if sp.Primary {
				z = 8
			}
			if sp.NeedBreak {
				dst[i] = RowPose{
					Kind:     PoseTranslate,
					OffsetY:  kernelbase.FiniteOrZero32(sp.Residual),
					ZIndex:   z,
					DropGlow: dropGlow,
				}
				sp.NeedBreak = false
				d.Settles[id] = sp
				needInvalidate = true
				continue
			}
			if !sp.Seeded {
				dst[i] = RowPose{
					Kind:     PoseAnimate,
					Spring:   spring,
					OffsetY:  kernelbase.FiniteOrZero32(sp.Residual),
					Velocity: vel,
					ZIndex:   z,
					DropGlow: dropGlow,
				}
				sp.Seeded = true
				d.Settles[id] = sp
				needInvalidate = true
				continue
			}
			delete(d.Settles, id)
			d.finishEmptySettles()
			dst[i] = RowPose{
				Kind:     PoseAnimate,
				Spring:   spring,
				OffsetY:  0,
				Velocity: vel,
				DropGlow: dropGlow,
			}
			continue
		}
		if d.SkipNeighborPose {
			dst[i] = RowPose{DropGlow: dropGlow}
			continue
		}
		dst[i] = RowPose{
			Kind:     PoseAnimate,
			Spring:   returnSpring,
			OffsetY:  0,
			DropGlow: dropGlow,
		}
	}
	d.finishEmptySettles()
	frame.NeedInvalidate = needInvalidate
	d.SkipNeighborPose = false
	return frame
}

// ShowFlatTopDivider reports whether flat-surface row index should draw its
// top hairline separator given previous header presence, selection state, and
// active drag preview endpoints.
func ShowFlatTopDivider(index int, prevIsHeader, selected, visActive bool, visFrom, visTo int) bool {
	return index > 0 && !prevIsHeader && !selected && (!visActive || (index != visFrom && index != visTo))
}
