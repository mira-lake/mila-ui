package slider

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	inputpkg "github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/theme"
	"math"
	"strconv"
	"strings"
)

// SliderInputOptions adds a native text editor to the slider. InputLabel names
// that distinct editing target. The editor is 80 DIP wide. This edits
// ordinary floating-point quantities, not exact decimal money or protocol data.
type SliderInputOptions struct {
	SliderOptions
	InputLabel string
}

type sliderInputState struct {
	text         string
	last         float64
	focused, bad bool
}

// SliderInput shares one host value between a slider and a labelled native input.
// Valid in-range edits apply immediately; with Step they must land on a stop.
// Incomplete/invalid text remains editable without changing the value. Enter or
// leaving the editor formats valid text and exposes invalid text's error. A new
// slider or external value replaces the editor draft. No action saves or sends.
// Hiding a retained composition preserves its draft without finishing the edit.
// Key the composition to retain its local draft and native editing identity.
func SliderInput(c *ui.Context, value *float64, min, max float64, o SliderInputOptions) ui.Element {
	root := ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceInline)
	state := ui.Local(root, "number-draft", func() sliderInputState {
		return sliderInputState{text: sliderNumber(*value), last: *value}
	})
	if state.last != *value {
		state.text, state.last, state.bad = sliderNumber(*value), *value, false
	}
	parse := func() (float64, bool) {
		v, err := strconv.ParseFloat(strings.TrimSpace(state.text), 64)
		if err != nil || math.IsNaN(v) || math.IsInf(v, 0) || v < min || v > max {
			return 0, false
		}
		if o.Step > 0 {
			steps := (v - min) / o.Step
			if math.Abs(steps-math.Round(steps)) > 1e-8 {
				return 0, false
			}
		}
		return v, true
	}
	apply := func(finish bool) {
		v, valid := parse()
		state.bad = finish && !valid
		if !valid || o.Disabled {
			return
		}
		changed := *value != v
		*value, state.last = v, v
		if finish {
			state.text = sliderNumber(v)
		}
		if changed && o.OnChange != nil {
			o.OnChange()
		}
	}
	var editor ui.Element
	root.Children(func() {
		ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Start).Gap(theme.SpaceControl).Children(func() {
			c.Key("slider")
			ui.Column(c).Grow(1).MinWidth(0).Children(func() {
				// Native input is applied during construction. Replace the old
				// draft before blur can adopt it over the slider's new value.
				if Slider(c, value, min, max, o.SliderOptions).Changed() {
					state.text, state.last, state.bad = sliderNumber(*value), *value, false
				}
			})
			c.Key("number")
			ui.Box(c).Width(80).Shrink(0).Children(func() {
				input := inputpkg.Input(c, &state.text, inputpkg.InputOptions{Label: o.InputLabel, Disabled: o.Disabled, Invalid: state.bad})
				input.OnChange(func() { apply(false) }).OnSubmit(func() { apply(true) })
				focused := input.Focused()
				// Hiding clears native focus and committed bounds, but is not
				// an editing gesture: keep the draft and undo when it returns.
				if state.focused && !focused && !input.IsDisabled() && input.LayoutBounds().W > 0 {
					apply(true)
				}
				state.focused = focused
				input.Invalid(state.bad)
				editor = input
			})
		})
		if state.bad {
			message := "sliderNumberInvalid"
			if o.Step > 0 {
				message = "sliderNumberStepInvalid"
			}
			errorText := ui.Text(c, i18n.Text(c, message, map[string]any{"min": sliderNumber(min), "max": sliderNumber(max), "step": sliderNumber(o.Step)})).
				FontSize(theme.FontCaption).TextColor(c.Theme().Danger).LineHeight(1.5)
			editor.ErrorMessage(errorText)
		}
	})
	return root
}

func sliderNumber(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) }
