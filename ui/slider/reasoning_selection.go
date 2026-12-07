package slider

import (
	"math"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"
)

type reasoningSelection struct {
	selected *string
	levels   []ReasoningLevel
	index    int
	onChange func(string)
}

func bindReasoningSelection(selected *string, levels []ReasoningLevel, onChange func(string)) reasoningSelection {
	index := -1
	for i, level := range levels {
		if level.ID != "" && level.ID == *selected {
			index = i
			break
		}
	}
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
	if s.index < 0 {
		return 0
	}
	if len(s.levels) == 1 {
		return 1
	}
	return float32(s.index) / float32(len(s.levels)-1)
}

type reasoningControlSource struct {
	selected *string
	levelKey string
}

func reasoningLevelSignature(levels []ReasoningLevel) string {
	var b strings.Builder
	for _, level := range levels {
		// A byte count keeps boundaries distinct even when an ID contains NUL.
		b.WriteString(strconv.Itoa(len(level.ID)))
		b.WriteByte(':')
		b.WriteString(level.ID)
	}
	return b.String()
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
	index := max(0, min(int(math.Round(*numeric)), last))
	id := s.levels[index].ID
	if s.index < 0 && !e.IsDisabled() {
		if (e.Clicked() || *stepKey && e.Focused()) && id != *s.selected {
			e.SetChanged()
		}
	}
	*stepKey = false
	return e.OnChange(func() { s.selectID(id) })
}
