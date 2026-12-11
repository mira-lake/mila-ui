package slider

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/slidercore"
)

type reasoningSelection struct {
	selected *string
	levels   []ReasoningLevel
	index    int
	onChange func(string)
}

func bindReasoningSelection(selected *string, levels []ReasoningLevel, onChange func(string)) reasoningSelection {
	index := slidercore.FindReasoningIndex(len(levels), func(i int) string { return levels[i].ID }, *selected)
	return reasoningSelection{selected: selected, levels: levels, index: index, onChange: onChange}
}

func (s reasoningSelection) selectID(id string) {
	if *s.selected == id {
		return
	}
	*s.selected = id
	if s.onChange != nil {
		s.onChange(id)
	}
}

func (s reasoningSelection) fraction() float32 {
	return slidercore.ReasoningSelectionFraction(s.index, len(s.levels))
}

type reasoningControlSource struct {
	selected *string
	levelKey string
}

func reasoningLevelSignature(levels []ReasoningLevel) string {
	var buf [128]byte
	return string(slidercore.AppendReasoningSignature(buf[:0], len(levels), func(i int) string { return levels[i].ID }))
}

func (s reasoningSelection) track(c *ui.Context, root ui.Element, label string, disabled bool, inset float32) ui.Element {
	numeric := ui.Local(root, "reasoning-position", func() float64 { return 0 })
	*numeric = float64(max(0, s.index))
	// A drag follows the binding and ordered stop IDs across label edits.
	keySliderControl(c, root, reasoningControlSource{
		selected: s.selected,
		levelKey: reasoningLevelSignature(s.levels),
	}, disabled)
	last := len(s.levels) - 1
	interactive := !disabled && (last > 0 || s.index < 0)
	e := ui.SliderBase(c, numeric, 0, float64(max(1, last))).
		FillWidth().MinWidth(2*inset + 16).Height(ReasoningBarControlHeight).PaddingX(inset).
		Step(1).Label(label).Disabled(!interactive).FocusRing(false)
	if interactive {
		e.Cursor(ui.CursorPointer)
	}

	// Listen even while the ID is valid: the host can replace it before the
	// input frame. A key at position zero can then select the first stop
	// without moving the native slider.
	stepKey := ui.Local(e, "reasoning-step-key", func() bool { return false })
	root.ObserveInput(func(ev ui.InputEvent) {
		if isSliderStepKey(ev) {
			*stepKey = true
		}
	})
	index := slidercore.ReasoningClampIndex(*numeric, len(s.levels))
	id := s.levels[index].ID
	if s.index < 0 && !e.IsDisabled() {
		if (e.Clicked() || *stepKey && e.Focused()) && id != *s.selected {
			e.SetChanged()
		}
	}
	*stepKey = false
	return e.OnChange(func() { s.selectID(id) })
}
