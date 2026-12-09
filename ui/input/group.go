package input

import (
	"math/big"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	buttonpkg "github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// InputSegment is one independently edited member of a compact input group.
// Width <= 0 shares remaining space. Supply stable IDs and retained value/Handle.
type InputSegment struct {
	ID      string
	Value   *string
	Options Options
	Width   float32
	Handle  *ui.Handle
}

// InputGroup joins fields without mixing their values, labels or editing state.
// This is for independent fields (area code/phone), not OTP or segmented choice.
func InputGroup(c *ui.Context, label string, segments []InputSegment) ui.Element {
	root := ui.Row(c).FillWidth().MinWidth(0).Gap(0).Role(ui.RoleGroup).Label(label)
	root.Children(func() {
		for i, segment := range segments {
			c.Key(segment.ID)
			cell := ui.Column(c).MinWidth(0)
			if segment.Width > 0 {
				cell.Width(segment.Width).Shrink(0)
			} else {
				cell.Grow(1)
			}
			cell.Children(func() {
				frame, input := inputControl(c, segment.Value, segment.Options, nil, nil)
				if segment.Handle != nil {
					input.Bind(segment.Handle)
				}
				r := theme.TokensOf(c).Radius.Control
				a, b, d, e := float32(0), float32(0), float32(0), float32(0)
				first, last := i == 0, i == len(segments)-1
				if c.Direction() == ui.RightToLeft {
					first, last = last, first
				}
				if first {
					a, e = r, r
				}
				if last {
					b, d = r, r
				}
				frame.Radius(a, b, d, e)
				if i > 0 {
					frame.BorderStartWidth(0)
				}
			})
		}
	})
	return root
}

// ActionInputOptions combines an editor with one real host-owned action.
// Busy disables repeated submission, not editing. OnSubmit receives current text
// at activation; it must own the actual request and subsequent outcome.
type ActionInputOptions struct {
	Input          Options
	Action         string
	Icon           *ui.SVG
	IconOnly, Busy bool
	Progress       bool
	Variant        buttonpkg.Variant
	OnSubmit       func(string)
}

// ActionInput routes Enter and the attached button to the same explicit action.
// It preserves the draft and never clears or submits from rendering/OnChange.
func ActionInput(c *ui.Context, value *string, o ActionInputOptions) ui.Element {
	var frame ui.Element
	submit := func() {
		if !frame.IsDisabled() && !o.Busy && o.OnSubmit != nil {
			o.OnSubmit(*value)
		}
	}
	frame, input := inputControl(c, value, o.Input, nil, func() {
		c.Key("action")
		ctrlRadius := theme.TokensOf(c).Radius.Control
		inner := theme.NestedRadius(ctrlRadius, theme.BorderWidthBase)
		style := buttonpkg.Style{Size: o.Input.Size, Variant: o.Variant, Busy: o.Busy, Disabled: o.Input.Disabled || o.OnSubmit == nil, IconOnly: o.IconOnly}
		button := buttonpkg.Button(c, o.Action, buttonpkg.Options{Style: style, Icon: o.Icon, Progress: o.Progress}).Height(o.Input.Size.Height()-2).
			Radius(0, inner, inner, 0).Border(0, ui.Transparent).
			Scale(1, 1) // Keep the joined edge fixed without freezing busy progress.
		if c.Direction() == ui.RightToLeft {
			button.Radius(inner, 0, 0, inner)
		}
		if o.IconOnly {
			button.Size(o.Input.Size.Height()-8, o.Input.Size.Height()-8).Margin(3).
				Radius(theme.NestedRadius(ctrlRadius, 2))
		}
		button.OnClick(submit)
	})
	if o.Input.ReadOnly && !frame.IsDisabled() && !o.Busy && o.OnSubmit != nil {
		// The read-only native editor leaves Enter to scoped shortcuts.
		input.OnShortcut(0, ui.KeyEnter, submit)
	}
	bindActionEnter(frame, input, submit)
	return input
}

func submitKey(key ui.Key, mods ui.Modifiers) bool {
	// Both Enter and Shift+Enter submit a native single-line editor.
	return key == ui.KeyEnter && mods&^ui.Shift == 0
}

func bindActionEnter(frame, editor ui.Element, submit func()) {
	pending := ui.Local(editor, "action-input-preedit-submit", func() bool { return false })
	suppress := overlay.TakePreeditSubmit(pending)
	// A caller may replace both input hooks on the returned editor. Keep
	// the surface fallback on its frame for any native submit it leaves.
	keys := overlay.TrackPreeditOn(editor, frame, func(ev ui.InputEvent, marked bool) {
		if ev.Kind == ui.InputKeyDown && submitKey(ev.Key, ev.Mods) {
			// The native notice coalesces. With caller-owned key routing,
			// use the last submit-capable key's observed composition state.
			*pending = marked
		}
	})
	editor.OnTextKey(func(k ui.TextKey) bool {
		if !submitKey(k.Key, k.Mods) {
			return false
		}
		// This handler lets only ordinary Enter reach the native submit.
		// A later candidate key cannot cancel an earlier native notice.
		*pending = false
		return keys.Composing(k)
	}).OnSubmit(func() {
		if !suppress {
			submit()
		}
	})
}

// SelectInputOptions configures the independent choice preceding an editor.
type SelectInputOptions struct {
	Input       Options
	SelectLabel string
}

// SelectInput keeps the selection and typed value separate; choosing an option
// never clears, replaces or submits the text. Native Select owns its popup/keys.
func SelectInput(c *ui.Context, selected *string, choices []string, value *string, o SelectInputOptions) ui.Element {
	_, input := inputControl(c, value, o.Input, func() {
		c.Key("choice")
		tok := theme.TokensOf(c)
		choice := ui.Select(c, selected, choices).Label(o.SelectLabel).Width(104).MinWidth(0).Shrink(0).Height(o.Input.Size.Height()-2).
			Background(ui.Transparent).Radius(0).Border(0, ui.Transparent).BorderEndWidth(1).
			FocusRing(false).Disabled(o.Input.Disabled || o.Input.ReadOnly).DimDisabled(false)
		ink, edge := tok.Text.Primary, tok.Border.Control
		if choice.IsDisabled() {
			ink, edge = tok.Disabled.Text, tok.Disabled.Border
		}
		choice.TextColor(ink).BorderColor(edge)
	}, nil)
	return input
}

// DecimalInputOptions configures the pinned native exact-decimal stepper.
// Min/Max may be empty. Step defaults to 1 and must be a positive decimal.
type DecimalInputOptions struct {
	Label, Min, Max, Step string
	Disabled              bool
}

// DecimalInput uses an exact-decimal editor with shared vector minus/plus
// stepper icons. Its contract retains invalid typed text separately, formats
// valid text on blur, and restores the last value after an empty edit loses
// focus. Validation reasons display below the stepper, and explicit stepping
// from an invalid draft starts from the last accepted value.
func DecimalInput(c *ui.Context, value *string, o DecimalInputOptions) ui.Element {
	step := o.Step
	if step == "" {
		step = "1"
	}
	t := c.Theme()
	tok := theme.TokensOf(c)
	inner := *t
	inner.Danger = tok.Status.Danger.Text
	if value == nil {
		value = new(string)
	}
	var field ui.Element
	// A private form lets the empty label collapse horizontally and keeps it
	// out of the label alignment of any enclosing host form.
	ui.Form(c, func() {
		var faultMsg string
		innerField := ui.Field(c, "", func() {
			ui.Themed(c, &inner).AlignSelf(ui.Start).MinWidth(0).Shrink(1).Children(func() {
				field = ui.Row(c).AlignSelf(ui.Start).MinWidth(0).Shrink(1).
					Height(buttonpkg.Medium.Height()).Padding(3, 4).Gap(4).
					AlignItems(ui.Center).Label(o.Label).Disabled(o.Disabled).DimDisabled(false)
				disabled := field.IsDisabled()
				if disabled {
					tok.ApplyDisabled(field)
				} else {
					tok.ApplyControl(field)
				}
				field.Radius(tok.Radius.Control)

				st := ui.Local(field, "mila-decimal-state", func() numberInputState { return numberInputState{} })
				if st.syncLimits(o.Min, o.Max, step) || *value != st.shown {
					st.adoptHost(*value)
				}
				applyValid := func(v *big.Int, keepDraft string) {
					clamped := st.clamp(v)
					s := formatExactDecimal(clamped, st.scale)
					if s != *value {
						*value = s
						field.SetChanged()
					}
					st.adoptHost(*value)
					if keepDraft != "" {
						st.draft = keepDraft
					}
				}
				stepBy := func(sign int64) {
					if disabled {
						return
					}
					v := new(big.Int)
					if st.v != nil {
						v.Set(st.v)
					}
					delta := new(big.Int).Mul(st.unit, big.NewInt(sign))
					v.Add(v, delta)
					applyValid(v, "")
				}

				ink := tok.Text.Primary
				if disabled {
					ink = tok.Disabled.Text
				}
				btnSide := max(float32(22), buttonpkg.Medium.Height()-10)
				btnRadius := theme.NestedRadius(tok.Radius.Control, 2)

				field.Children(func() {
					c.Key("decimal-editor")
					ed := ui.TextInputBase(c, &st.draft).
						Width(t.Space(20)).Shrink(1).MinWidth(0).Height(buttonpkg.Medium.Height()-8).
						Padding(0, 6).FontSize(tok.Typography.Body).FontFeatures("tnum").
						Label(o.Label).TextColor(ink).PlaceholderColor(tok.Text.Muted).
						Invalid(st.fault != numberFine).Disabled(disabled).DimDisabled(false).
						FocusRing(false)
					if !disabled {
						keys := overlay.TrackPreedit(ed)
						if ed.Changed() {
							trimmed := strings.TrimSpace(st.draft)
							if trimmed == "" {
								st.fault = numberFine
							} else {
								v, f := parseExactDecimal(trimmed, st.scale)
								if f == numberFine {
									f = st.rangeFault(v)
								}
								if f == numberFine {
									applyValid(v, st.draft)
								} else {
									st.fault = f
								}
							}
						}
						if keys.Shortcut(ed, 0, ui.KeyUp) {
							stepBy(1)
						}
						if keys.Shortcut(ed, 0, ui.KeyDown) {
							stepBy(-1)
						}
						if !ed.Focused() && st.fault == numberFine && st.draft != st.canonical() {
							st.draft = st.canonical()
							ed.SetChanged()
						}
					}

					stepper := func(key, label string, icon *ui.SVG, direction int64) {
						limited := st.atLimit(direction)
						if limited {
							key += "-disabled"
						}
						c.Key(key)
						btn := buttonpkg.IconButton(c, label, icon, buttonpkg.Style{
							Variant:  buttonpkg.Quiet,
							Size:     buttonpkg.Medium,
							Disabled: disabled || limited,
						}).Size(btnSide, btnSide).Radius(btnRadius).Border(0, ui.Transparent)
						if !disabled && !limited && btn.Clicked() {
							stepBy(direction)
						}
					}
					stepper("decrease", i18n.Text(c, "numberInputDecrease", nil), icons.Minus(), -1)
					stepper("increase", i18n.Text(c, "numberInputIncrease", nil), icons.Plus(), 1)
					if st.nowFinite && (st.min == nil || st.minFinite) && (st.max == nil || st.maxFinite) && (st.min != nil || st.max != nil) {
						ed.Range(st.minF, st.maxF, st.nowF)
					}
					ed.Invalid(st.fault != numberFine)
				})
				if !disabled && field.FocusWithin() {
					tok.ApplyFocusRing(field.ZIndex(1), st.fault != numberFine)
				}
				if st.fault != numberFine {
					faultMsg = st.faultMessage(c)
				}
			})
		}).Gap(0).MinWidth(0)
		if faultMsg != "" {
			innerField.Error(faultMsg)
		}
	}).MinWidth(0).AlignSelf(ui.Start)
	return field
}
