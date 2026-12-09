# Checkboxes

Use checkboxes for caller-owned independent selections. For operation progress
or completion supplied by a task, use [StatusIndicator](status-indicator.md).
For a button's pressed state, use [ToggleButton](button.md).

## Immediate preferences and form drafts

If turning on desktop notifications should take effect immediately, bind a
[switch](toggle.md) to the active preference. Its `OnChange` sees the updated
boolean. The application applies it and handles any save result.
[Try Switch-01](https://ui.withmila.dev/#components/Switch-01).

If someone can choose several notification channels and then **Save** or
**Cancel**, bind each checkbox to the form's draft. Save commits the draft and
Cancel discards it. Both controls support Tab to focus and Space to toggle.
Binding these checkboxes to the live settings would make Cancel ineffective.
[Try the checkbox interaction in Checkbox-01](https://ui.withmila.dev/#components/Checkbox-01).

Create the form once when the settings open, using the last saved channels.
Keep it on the window model across redraws. The two buttons below apply or
discard the edits in memory.

```go
package preferences

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
)

type Channels struct{ Email, Desktop bool }

type Form struct {
	Saved Channels
	Draft Channels
}

func NewForm(saved Channels) *Form {
	return &Form{Saved: saved, Draft: saved}
}

func (f *Form) View(c *ui.Context) {
	ui.Column(c).Gap(8).Children(func() {
		checkbox.Checkbox(c.Key("email"), &f.Draft.Email, checkbox.Options{Label: "Email notifications"})
		checkbox.Checkbox(c.Key("desktop"), &f.Draft.Desktop, checkbox.Options{Label: "Desktop notifications"})
		ui.Row(c).Gap(8).Children(func() {
			button.Button(c.Key("cancel"), "Cancel", button.Options{
				Style: button.Style{Variant: button.Neutral},
			}).OnClick(func() { f.Draft = f.Saved })
			button.Button(c.Key("save"), "Save", button.Options{
				Style: button.Style{Variant: button.Primary},
			}).OnClick(func() { f.Saved = f.Draft })
		})
	})
}
```

For persistent settings, let the host save the proposed channels and update
`Saved` on success. Keep the draft available for retry if the write fails.

`Checkbox` and `CheckboxState` style native `ui.CheckboxBase` and
`ui.CheckboxStateBase`. Clicking the label or mark toggles the value; Tab focuses
and Space toggles. `OnChange` observes the updated value. Do not invert it again.
`Disabled` preserves the current value and removes it from keyboard interaction;
`Invalid` exposes invalidity but performs no required-field validation.
`Options.ReduceMotion`, `IconCheckboxOptions.ReduceMotion`, and
`CheckboxGroupOptions.ReduceMotion` snap check transitions immediately alongside
the system reduced-motion preference.

The square mark is 18 DIPs inside a minimum 36-DIP target. Labels and optional
associated descriptions wrap. A zero `Color` uses the theme accent. Supplied
colors become opaque, with a black or white check chosen by contrast; a check
or mixed dash remains visible independently of the color.

## Icon selection

```go
c.Key("favorite")
checkbox.IconCheckbox(c, &favorite, checkbox.IconCheckboxOptions{
    Label: "Favorite", Icon: icons.Heart(), CheckedIcon: icons.HeartFilled(),
})
```

The 36-DIP icon control has checkbox semantics and a tooltip. Supply a meaningful
caller-localized label and two read-only SVG resources. Filled heart/bookmark
helpers are lazy, shared derivatives of the existing pinned Lucide paths.
Nil icons fall back to square/check shapes. Icons never execute an action.

## Select all and nested choices

```go
c.Key("channels")
checkbox.CheckboxGroup(c, checkbox.CheckboxGroupOptions{
    Label: "Select available channels", Inline: true,
    Items: []checkbox.Item{
        {ID: "email", Label: "Email", Checked: &settings.Email},
        {ID: "desktop", Label: "Desktop", Checked: &settings.Desktop},
        {ID: "system", Label: "System", Checked: &settings.System, Disabled: true},
    },
    OnChange: func() { /* observe the caller-owned values */ },
})
```

Every item's ID must be nonempty and unique among siblings. Values are retained
by the caller; keep IDs, pointers and the containing control identity stable
through sorting, translations and appearance changes. Each leaf should have its
own value. A branch has `Children` and ignores `Checked`. Nested branches reuse
the same native controls, derived state and layout. `Inline` wraps immediate
choices horizontally; otherwise choices stack vertically with a 30-DIP indent.

Only enabled leaves with nonnil values participate in parent state and batch
changes. A disabled branch disables all descendants. Disabled values keep their
real visible state. Some eligible leaves selected means mixed; activating a
mixed parent selects every eligible leaf. All selected means the next activation
clears them. No eligible leaves means an unchecked, disabled parent. No separate
stored parent state can drift from the values. Disabling the whole group gates
input while retaining its current aggregate display.

`OnChange` runs once for a leaf change or parent batch, after values update. The
returned group is a layout element; do not use its `Changed` notice. The host
owns persistence and real effects. This finite composition uses checkbox/group
semantics; it has no folding, tree role, arrow-key tree navigation or virtualization.

## Discoverable forms

The browser exposes ordinary, description, custom-color and icon checkboxes as
`Checkbox-01`–`04`. Select-all and nested compositions are `CheckboxGroup-01` and
`CheckboxGroup-02`. Each has independent caller state, below-preview settings and
matching usage. Legacy choices stay intact.

## Checkbox marks in tables

`checkbox.Options.HideLabel` renders only the shared square mark in a compact
native target. `Label` remains the accessible name. The Table Gallery example
uses the compact mark in its header and rows. The TreeTable example uses it in
rows and keeps the visible label in the header. A derived mixed value is still
written back from `OnClick`.

[Implementation](../../ui/checkbox)
