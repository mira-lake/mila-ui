# Checkbox cards

Use `ui/checkboxcard` for independent settings with descriptions, icons or
metadata. Several cards or no cards can be selected. Use
[RadioCards](radio-cards.md) for exclusive choices and [Checkbox](checkbox.md)
for compact choices, mixed states or select-all hierarchies.

```go
package preferences

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/checkboxcard"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
)

// Settings belongs to one window.
type Settings struct {
	Desktop, Email, Mobile *ui.Signal[bool]
}

func NewSettings(desktop, email, mobile bool) *Settings {
	return &Settings{
		Desktop: ui.NewSignal(desktop),
		Email:   ui.NewSignal(email),
		Mobile:  ui.NewSignal(mobile),
	}
}

func (s *Settings) View() {
	checkboxcard.CheckboxCards([]checkboxcard.Option{
		{
			ID: "desktop", Label: "Desktop notifications", Checked: s.Desktop,
			Description: "Receive messages that need attention while you work.",
			Icon:        icons.Monitor(),
		},
		{
			ID: "email", Label: "Email digest", Checked: s.Email,
			Description: "Collect unread updates for a focused review.",
			Meta:        "Once a day",
		},
		{
			ID: "mobile", Label: "Mobile push", Checked: s.Mobile,
			DisabledReason: "Connect a mobile device first",
		},
	}, checkboxcard.Options{Label: prop.Str("Notification channels")})
}
```

Call `NewSettings` once per window with the saved values. Each `Option.Checked`
accepts a `ui.Reader[bool]`. Pass a distinct `*ui.Signal[bool]` for each editable
choice. A read-only reader follows external updates but leaves the card disabled
and outside the Tab order. A nil binding is unchecked and disabled.

Use nonempty, sibling-unique IDs. Keep each ID and signal with its original
choice across sorting and translation. Labels may repeat. The group makes a
shallow copy of a static slice at mount. For a changing list, pass
`func() []checkboxcard.Option` or a `*ui.Signal`, `*ui.Memo` or `*ui.Async`
that supplies `[]checkboxcard.Option`.

Values remain with the host when choices are disabled or removed from the list.
Rendering never chooses defaults or clears values. Use `Option.Disabled` to
disable a card without a reason. A nonempty `DisabledReason` also disables
it and stays readable with a lock mark. Chain `.Disabled(...)` on the returned
group element (or an ancestor) to gate every card reactively without changing
any value.

`Options.OnChange(id, checked)` observes the updated native binding once per
explicit change. It receives the original ID. External refill and rendering do
not emit it. The returned element groups the cards for layout. Use the group
option for edit notifications and leave the native click handlers in place.

`Grid` is the default: equal flexible cards wrap at the actual parent width.
`MinCardWidth` defaults to a 160-DIP preferred basis and shrinks inside narrower
parents. `List` stacks full-width cards, placing metadata after the text. Labels,
long descriptions and metadata wrap. Grid metadata sits below the description.
Optional icons use the existing shared SVG vocabulary. Cards have the same
16-DIP padding, panel radius, typography and background emphasis as RadioCards.
No interactive content slot or nested action is provided.

Each editable card is one native `ui.CheckboxBase`, with the title as its accessible
name and description, metadata and disabled reason as its accessible description.
The square check is decorative, never a second control. Tab visits every enabled
card independently; Space or a pointer click toggles only that card. Arrow keys
do not select neighboring cards. A check glyph distinguishes selection from
color alone. The native focus outline has a 2-DIP offset from the selected edge.

Each card animates its own border and background over 180 ms. The check mark
animates in place. Interrupting a transition continues from the current value.
Reduced motion (`theme.WithReducedMotion`, `motion.Adopt`, or the system
preference) snaps transitions to the target. Hidden or removed cards stop
requesting frames.
RadioCards retain their existing single-selection motion.

The gallery exposes `CheckboxCards-01` (icons), `CheckboxCards-02` (metadata) and
`CheckboxCards-03` (vertical list with an unavailable channel), under **Selection & Date
→ Checkbox Cards**. Each starts with two enabled channels and shows the actual
selected channels, including an all-off result. Detail and preview states are
independent; usage follows layout, disabled, reduced-motion and ordering settings.

The Web SDK draws to a canvas. See [Web accessibility support](../architecture/publish-web.md#web-accessibility-support).

[Implementation](../../ui/checkboxcard)
