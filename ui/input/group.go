package input

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	buttonpkg "github.com/mira-lake/mila-ui/ui/button"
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
// Busy disables repeated submission, not editing. Submit receives current text
// at activation; it must own the actual request and subsequent outcome.
type ActionInputOptions struct {
	Input          Options
	Action         string
	Icon           *ui.SVG
	IconOnly, Busy bool
	Progress       bool
	Variant        buttonpkg.Variant
	Submit         func(string)
}

// ActionInput routes Enter and the attached button to the same explicit action.
// It preserves the draft and never clears or submits from rendering/OnChange.
func ActionInput(c *ui.Context, value *string, o ActionInputOptions) ui.Element {
	var frame ui.Element
	submit := func() {
		if !frame.IsDisabled() && !o.Busy && o.Submit != nil {
			o.Submit(*value)
		}
	}
	frame, input := inputControl(c, value, o.Input, nil, func() {
		c.Key("action")
		ctrlRadius := theme.TokensOf(c).Radius.Control
		inner := theme.NestedRadius(ctrlRadius, theme.BorderWidthBase)
		style := buttonpkg.Style{Size: o.Input.Size, Variant: o.Variant, Busy: o.Busy, Disabled: o.Input.Disabled || o.Submit == nil, IconOnly: o.IconOnly}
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
	if o.Input.ReadOnly && !frame.IsDisabled() && !o.Busy && o.Submit != nil {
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

// DecimalInput uses MyGo's exact-decimal editor and minus/plus controls.
// Its native contract retains invalid typed text separately, formats valid text
// on blur, and restores the last value after an empty edit loses focus.
// The native field displays the editor's validation reason below the stepper.
// Explicit stepping from an invalid draft starts from the last accepted value.
func DecimalInput(c *ui.Context, value *string, o DecimalInputOptions) ui.Element {
	step := o.Step
	if step == "" {
		step = "1"
	}
	t := c.Theme()
	tok := theme.TokensOf(c)
	inner := *t
	inner.Surface = tok.Surface.Inset
	inner.Border = ui.Transparent
	inner.Accent, inner.Focus = tok.Action.Primary, tok.Focus.Ring
	inner.Text, inner.TextMuted = tok.Text.Primary, tok.Text.Muted
	inner.Danger = tok.Status.Danger.Text
	inner.Radius = theme.NestedRadius(tok.Radius.Control, 4)
	var field ui.Element
	// A private form lets the empty label collapse horizontally and keeps it
	// out of the label alignment of any enclosing host form.
	ui.Form(c, func() {
		ui.Field(c, "", func() {
			ui.Themed(c, &inner).AlignSelf(ui.Start).MinWidth(0).Shrink(1).Children(func() {
				field = ui.DecimalInput(c, value, o.Min, o.Max, step).
					MinWidth(0).Shrink(1).Height(buttonpkg.Medium.Height()).Padding(4).Gap(4).
					Label(o.Label).Disabled(o.Disabled)
				if field.IsDisabled() {
					tok.ApplyDisabled(field)
				} else {
					tok.ApplyControl(field)
				}
				field.Radius(tok.Radius.Control)
			})
		}).Gap(0).MinWidth(0)
	}).MinWidth(0).AlignSelf(ui.Start)
	return field
}
