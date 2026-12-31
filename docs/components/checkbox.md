# Checkboxes

Use checkboxes for caller-owned independent selections. For operation progress
or completion supplied by a task, use [StatusIndicator](status-indicator.md).
For a button's pressed state, use [ToggleButton](button.md).

## Immediate preferences and form drafts

If turning on desktop notifications should take effect immediately, bind a
[switch](toggle.md) to the active preference. Its `OnChange` sees the updated
boolean. The application applies it and handles any save result.
See `Switch-01` in the gallery.

If someone can choose several notification channels and then **Save** or
**Cancel**, bind each checkbox to the form's draft. Save commits the draft and
Cancel discards it. Both controls support Tab to focus and Space to toggle.
Binding these checkboxes to the live settings would make Cancel ineffective.
Try the checkbox interaction in `Checkbox-01` in the gallery.

Create the form once when the settings open, using the last saved channels.
Keep the form on the window model. Its `Email` and `Desktop` signals hold
the draft. Save copies their current values into `Saved`. Cancel writes the
saved values back into the same signals so both checkboxes update in place.

```go
package preferences

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/prop"
)

type Channels struct{ Email, Desktop bool }

type Form struct {
	Saved          Channels
	Email, Desktop *ui.Signal[bool]
}

func NewForm(saved Channels) *Form {
	return &Form{
		Saved:   saved,
		Email:   ui.NewSignal(saved.Email),
		Desktop: ui.NewSignal(saved.Desktop),
	}
}

func (f *Form) View() {
	ui.Column().Style(s.Gap(8)).Children(func() {
		checkbox.Checkbox(f.Email, checkbox.Options{Label: prop.Str("Email notifications")})
		checkbox.Checkbox(f.Desktop, checkbox.Options{Label: prop.Str("Desktop notifications")})
		ui.Row().Style(s.Gap(8)).Children(func() {
			button.Button("Cancel", button.Options{
				Style: button.Style{Variant: button.Neutral},
			}).OnClick(func() {
				f.Email.Set(f.Saved.Email)
				f.Desktop.Set(f.Saved.Desktop)
			})
			button.Button("Save", button.Options{
				Style: button.Style{Variant: button.Primary},
			}).OnClick(func() {
				f.Saved = Channels{Email: f.Email.Peek(), Desktop: f.Desktop.Peek()}
			})
		})
	})
}
```

For persistent settings, let the host save the proposed channels and update
`Saved` on success. Keep the draft available for retry if the write fails.

For editable controls, pass `*ui.Signal[bool]` to `Checkbox` or `IconCheckbox`,
or `*ui.Signal[ui.CheckState]` to `TriState`. They style native
`ui.CheckboxBase` and `ui.CheckboxStateBase`, respectively. A nil signal
renders an unchecked, disabled control outside the Tab order. Within
`checkbox.Group`, each `Item.Checked` accepts `ui.Reader[bool]`, so read-only
boolean readers display live-synced disabled leaves outside the Tab order.

Click the label or mark to toggle an editable value. Tab focuses the control
and Space toggles it. `OnChange` takes `func()`. Read the updated signal
with `Peek()` without toggling it again.
Chaining `.Disabled(...)` preserves the current value and removes it from keyboard interaction;
`Invalid` exposes invalidity but performs no required-field validation.
Reduced motion (`theme.WithReducedMotion`, `motion.Adopt`, or the system
reduced-motion preference) snaps check transitions immediately.

The square mark is 18 DIPs inside a minimum 36-DIP target. Labels and optional
associated descriptions wrap. A zero `Color` uses the theme accent. Supplied
colors become opaque, with a black or white check chosen by contrast; a check
or mixed dash remains visible independently of the color.

## Icon selection

```go
favorite := ui.NewSignal(false)
checkbox.IconCheckbox(favorite, checkbox.IconCheckboxOptions{
	Label:       prop.Str("Favorite"),
	Icon:        icons.Heart,
	CheckedIcon: icons.HeartFilled,
})
```

Import `github.com/mira-lake/mila-ui/ui/icons` for the glyphs. The 36-DIP icon
control has checkbox semantics and a tooltip. Supply a meaningful localized
label and two read-only SVG resources. The filled heart and bookmark helpers
create their shared glyphs on first use.
Nil icons fall back to square/check shapes. Icons never execute an action.

## Select all and nested choices

```go
email := ui.NewSignal(true)
desktop := ui.NewSignal(false)
system := ui.NewSignal(true)
checkbox.Group([]checkbox.Item{
	{ID: "email", Label: prop.Str("Email"), Checked: email},
	{ID: "desktop", Label: prop.Str("Desktop"), Checked: desktop},
	{ID: "system", Label: prop.Str("System"), Checked: system, Disabled: prop.True},
}, checkbox.CheckboxGroupOptions{
	Label:    prop.Str("Select available channels"),
	Inline:   true,
	OnChange: func() { /* observe the updated signals */ },
})
```

Every item's ID must be nonempty and unique among siblings. Keep each leaf's
signal and ID together through sorting, translations and appearance changes.
Pass a function or `*ui.Signal` returning `[]checkbox.Item` as the first
argument to `Group` for a changing hierarchy or changing item
availability. A branch has `Children` and ignores `Checked`. Nested branches reuse
the same native controls, derived state and layout. `Inline` wraps immediate
choices horizontally; otherwise choices stack vertically with a 30-DIP indent.

Only enabled leaves bound to a nonnil `*ui.Signal[bool]` participate in
parent state and batch changes. A disabled branch disables all descendants.
Disabled values keep their visible state. When some eligible leaves are
selected, the parent shows a mixed state. Activating a mixed parent selects every
eligible leaf. When all are selected, the next activation clears them.
With no eligible leaves the parent is unchecked and disabled. Its state is
derived from the leaves. Disabling the whole group gates
input while retaining its current aggregate display.

`CheckboxGroupOptions.OnChange` runs once after a leaf change or parent batch.
The returned group handles layout. The host owns persistence. This finite
composition uses checkbox and group semantics. It has no folding, tree role,
arrow-key tree navigation or virtualization.

## Discoverable forms

The browser exposes ordinary, description, custom-color and icon checkboxes as
`Checkbox-01`–`04`. Select-all and nested compositions are `CheckboxGroup-01` and
`CheckboxGroup-02`. Each has independent caller state, below-preview settings and
matching usage.

## Checkbox marks in tables

`checkbox.Options.HideLabel` renders only the shared square mark in a compact
native target. `Label` remains the accessible name. The Table Gallery example
uses the compact mark in its header and rows. The TreeTable example uses it in
rows and keeps the visible label in the header.

For a derived header, keep a `*ui.Signal[ui.CheckState]` synchronized with the
row signals (including `ui.CheckMixed`) and pass it to `TriState`, observing
`OnChange` to apply batch edits to the rows. Leave the native click handler in
place when binding a writable check-state signal directly.

[Implementation](../../ui/checkbox)
