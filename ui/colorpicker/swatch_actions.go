package colorpicker

import (
	"slices"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/colorcore"
)

type swatchItemKey struct {
	color ui.Color
	ord   int
}

type swatchStripState struct {
	pending     swatchAction
	layoutReady bool
	drag        swatchDrag
	focus       *swatchFocus
}

// takeAction waits for the anchor watch to observe committed route visibility,
// then returns the command to the build that owns the current swatch slice.
func (s *swatchStripState) takeAction(c *ui.Context, layer ui.Element, canEdit func() bool) swatchAction {
	if s.pending.kind == swatchIdle {
		return swatchAction{}
	}
	if !canEdit() {
		s.pending = swatchAction{}
		return swatchAction{}
	}
	if s.layoutReady {
		action := s.pending
		s.pending = swatchAction{}
		return action
	}
	services := c.Services()
	layer.DrawOver(func(_ *ui.Painter, _ ui.Rect) {
		if !s.layoutReady {
			s.layoutReady = true
			services.Invalidate()
		}
	})
	return swatchAction{}
}

type swatchFocus struct {
	order []ui.Color // snapshot of the proposed caller-owned list
	index int        // -1 restores focus to the add button
	drag  bool
}

func (s *swatchStripState) takeFocus(swatches []ui.Color) *swatchFocus {
	f := s.focus
	s.focus = nil
	if f == nil || !slices.Equal(f.order, swatches) {
		return nil
	}
	if f.drag && s.drag.order != nil {
		// Crossing another occurrence can change the dragged color's ordinal.
		s.drag.source = swatchKeyAt(swatches, f.index)
		s.drag.lastTarget = s.drag.source
	}
	return f
}

func swatchKeyAt(swatches []ui.Color, index int) swatchItemKey {
	key := swatchItemKey{color: swatches[index]}
	for _, color := range swatches[:index] {
		if color == key.color {
			key.ord++
		}
	}
	return key
}

func (key swatchItemKey) index(swatches []ui.Color) int {
	for i, color := range swatches {
		if color == key.color {
			if key.ord == 0 {
				return i
			}
			key.ord--
		}
	}
	return -1
}

type swatchActionKind uint8

const (
	swatchIdle swatchActionKind = iota
	swatchSelect
	swatchAdd
	swatchRemove
	swatchMove
	swatchDrop
)

type swatchAction struct {
	kind           swatchActionKind
	source, target swatchItemKey
	step           int
}

func (a swatchAction) apply(state *State, color *ui.Color, o Options, limit int) *swatchFocus {
	swatches := o.Swatches
	if a.kind == swatchAdd {
		if o.OnSwatchesChange != nil && len(swatches) < limit {
			o.OnSwatchesChange(append(slices.Clone(swatches), *color))
		}
		return nil
	}
	src := a.source.index(swatches)
	if src < 0 {
		return nil
	}
	if a.kind == swatchSelect {
		hsv := colorcore.FromRGBA8WithFallback(toCoreRGBA(swatches[src]), state.hsv.H, state.hsv.S)
		state.applyHSV(hsv, color, o.OnChange)
		return nil
	}
	if o.OnSwatchesChange == nil {
		return nil
	}

	var next []ui.Color
	var dst int
	switch a.kind {
	case swatchRemove:
		next = slices.Delete(slices.Clone(swatches), src, src+1)
		dst = min(src, len(next)-1)
	case swatchMove, swatchDrop:
		dst = src + a.step
		if a.kind == swatchDrop {
			dst = a.target.index(swatches)
		}
		if dst < 0 || dst >= len(swatches) || dst == src {
			return nil
		}
		next = slices.Delete(slices.Clone(swatches), src, src+1)
		next = slices.Insert(next, dst, swatches[src])
	default:
		return nil
	}
	// Move focus only if the host adopts this proposal without further edits.
	focus := &swatchFocus{order: slices.Clone(next), index: dst, drag: a.kind == swatchDrop}
	o.OnSwatchesChange(next)
	return focus
}
