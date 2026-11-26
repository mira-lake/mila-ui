package slider

import (
	"math"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	inputpkg "github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// SliderInputOptions adds a native text editor to the slider. InputLabel names
// that distinct editing target. The editor is 80 DIP wide. This edits
// ordinary floating-point quantities, not exact decimal money or protocol data.
type SliderInputOptions struct {
	Options
	InputLabel string
}

type sliderInputState struct {
	source         *float64
	text           string
	last           float64
	focused        bool
	dirty          bool
	bad            bool
	sliderIntent   bool
	composingEnter bool
}

// SliderInput shares one host value between a slider and a labelled native input.
// Enter or leaving the editor applies and formats a valid numeric draft.
// Invalid drafts stay editable with an associated error and leave the value
// unchanged. Slider adjustments apply immediately and supersede the draft,
// as does an external value change.
// Hiding a retained composition preserves its draft without finishing the edit.
// Key the composition to retain its local draft and native editing identity.
func SliderInput(c *ui.Context, value *float64, min, max float64, o SliderInputOptions) ui.Element {
	root := ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceInline)
	state := ui.Local(root, "number-draft", func() sliderInputState {
		return sliderInputState{source: value, text: sliderNumber(*value), last: *value}
	})
	rebound := state.source != value
	if rebound || state.last != *value {
		state.source = value
		state.replace(*value)
	}
	commit := func() {
		if !state.dirty {
			return
		}
		v, valid := parseSliderNumber(state.text, min, max, o.Step)
		state.bad = !valid
		if !valid {
			return
		}
		changed := *value != v
		*value = v
		state.replace(v)
		if changed {
			// The slider and host readouts may have built before the editor.
			c.Invalidate()
			if o.OnChange != nil {
				o.OnChange()
			}
		}
	}
	var editor ui.Element
	root.Children(func() {
		ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Start).Gap(theme.SpaceControl).Children(func() {
			sliderAdjusted := false
			c.Key("slider")
			ui.Column(c).Grow(1).MinWidth(0).Children(func() {
				control := Slider(c, value, min, max, o.Options).ObserveInput(state.observeSlider)
				// Clear the draft before building the editor, including when a
				// press selects the current value or a key reaches a bound.
				sliderAdjusted = control.Changed() || (state.sliderIntent && !control.IsDisabled())
				if sliderAdjusted {
					state.replace(*value)
				}
				state.sliderIntent = false
			})
			c.Key("number")
			ui.Box(c).Width(80).Shrink(0).Children(func() {
				c.Key(value)
				input := inputpkg.Input(c, &state.text, inputpkg.Options{Label: o.InputLabel, Disabled: o.Disabled, Invalid: state.bad})
				if rebound && state.focused && !input.IsDisabled() && !c.WindowHidden() {
					input.Focus()
				}
				if input.Changed() {
					if sliderAdjusted {
						// Native blur may have published preedit text after the slider reset.
						state.replace(*value)
					} else {
						state.dirty, state.bad = true, false
					}
				}
				suppressSubmit := overlay.TakePreeditSubmit(&state.composingEnter)
				composing := input.Composing()
				input.OnTextKey(func(k ui.TextKey) bool {
					state.composingEnter = overlay.Preedit(composing).Enter(k)
					return false
				}).OnSubmit(func() {
					if !suppressSubmit {
						commit()
					}
				})
				// FocusWithin also tracks the editor while its window has
				// temporarily lost keyboard focus.
				focused := input.FocusWithin()
				// Hiding clears native focus and committed bounds, but is not
				// an editing gesture: keep the draft and undo when it returns.
				if state.focused && !focused && !input.IsDisabled() && !c.WindowHidden() && input.LayoutBounds().W > 0 {
					commit()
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
				FontSize(theme.FontCaption).TextColor(theme.TokensFor(c.Theme()).Status.Danger.Text).LineHeight(1.5)
			editor.ErrorMessage(errorText)
		}
	})
	return root
}

func (s *sliderInputState) observeSlider(e ui.InputEvent) {
	if e.Kind == ui.InputPointerDown && e.Button == 0 {
		s.sliderIntent = true
	}
	if e.Kind == ui.InputKeyDown && e.Mods == 0 {
		switch e.Key {
		case ui.KeyLeft, ui.KeyRight, ui.KeyUp, ui.KeyDown, ui.KeyHome, ui.KeyEnd, ui.KeyPageUp, ui.KeyPageDown:
			s.sliderIntent = true
		}
	}
}

func (s *sliderInputState) replace(v float64) {
	s.text, s.last, s.dirty, s.bad = sliderNumber(v), v, false, false
	s.composingEnter = false
}

func parseSliderNumber(text string, min, max, step float64) (float64, bool) {
	v, err := strconv.ParseFloat(strings.TrimSpace(text), 64)
	if err != nil || math.IsNaN(v) || v < min || v > max {
		return 0, false
	}
	if step > 0 {
		steps := (v - min) / step
		if math.Abs(steps-math.Round(steps)) > 1e-8 {
			return 0, false
		}
	}
	return v, true
}

func sliderNumber(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) }
