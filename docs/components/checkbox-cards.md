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
)

// Settings belongs to one window. Initialize saved values outside View.
type Settings struct { Desktop, Email, Mobile bool }

func (s *Settings) View(c *ui.Context) {
    c.Key("channels")
    checkboxcard.CheckboxCards(c, []checkboxcard.Option{
        {ID: "desktop", Label: "Desktop notifications", Description: "Receive messages that need attention while you work.", Icon: icons.Monitor(), Checked: &s.Desktop},
        {ID: "email", Label: "Email digest", Description: "Collect unread updates for a focused review.", Meta: "Once a day", Checked: &s.Email},
        {ID: "mobile", Label: "Mobile push", Checked: &s.Mobile, DisabledReason: "Connect a mobile device first"},
    }, checkboxcard.Options{Label: "Notification channels"})
}
```

Each `Option.Checked` points directly to its persistent host bool. Keep values
and nonempty, sibling-unique original IDs stable across sorting and translation;
labels may repeat. Use separate values and group keys for independent instances
and separate window models. Removed options, disabled values and values outside
the current option list remain the host's data. Rendering never chooses defaults
or clears values. A nil binding is unchecked and disabled. Use `Option.Disabled`
to disable an option without a reason. A nonempty `DisabledReason` also disables
it and stays readable with a lock mark. `Options.Disabled` gates every card
without changing any value.

`Options.OnChange(id, checked)` observes the updated native binding once per
explicit change. It receives the original ID. External refill and rendering do
not emit it. Do not invert the bool again in an `OnClick`. The returned element
is a layout group; its `Changed` notice does not aggregate child edits.

`Grid` is the default: equal flexible cards wrap at the actual parent width.
`MinCardWidth` defaults to a 160-DIP preferred basis and shrinks inside narrower
parents. `List` stacks full-width cards, placing metadata after the text. Labels,
long descriptions and metadata wrap. Grid metadata sits below the description.
Optional icons use the existing shared SVG vocabulary. Cards have the same
16-DIP padding, panel radius, typography and background emphasis as RadioCards.
No interactive content slot or nested action is provided.

The whole card is one native `CheckboxBase`, with the title as its accessible
name and description, metadata and disabled reason as its accessible description.
The square check is decorative, never a second control. Tab visits every enabled
card independently; Space or a pointer click toggles only that card. Arrow keys
do not select neighboring cards. A check glyph distinguishes selection from
color alone. The native focus outline has a 2-DIP offset from the selected edge.

All feedback stays on its own card: border, background and check opacity use a
140 ms native easing transition. Cards never move or exchange a selection ring.
Interrupting a transition continues from the current value. `ReduceMotion` and
the system preference snap to the target. There are no timers, stored elements,
geometry transitions or shared match identities; hidden/removed cards stop
requesting frames. RadioCards retain their existing single-selection motion.

The gallery exposes `CheckboxCards-01` (icons), `CheckboxCards-02` (metadata) and
`CheckboxCards-03` (vertical list with an unavailable channel), under **Selection & Date
→ Checkbox Cards**. Each starts with two enabled channels and shows the actual
selected channels, including an all-off result. Detail and preview states are
independent; usage follows layout, disabled, reduced-motion and ordering settings.

The Web SDK draws to a canvas. See [Web accessibility support](../architecture/publish-web.md#web-accessibility-support).

[Implementation](../../ui/checkboxcard)
