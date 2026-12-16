# Switches and immediate settings

`Switch` supports clicking, dragging and pressing Space. It uses MyGo
`SwitchBase` for native activation, focus and `RoleSwitch` semantics.
Pass a writable `*ui.Signal[bool]` to enable edits; a nil signal displays an
unavailable, non-focusable Off switch. Attach `OnChange` to the returned element
to observe the updated value. The switch already writes the signal.

The host supplies localized labels in `messages`. Use these imports for
the window view examples.

```go
import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/toggle"
)
```

```go
enabled := ui.NewSignal(false)
toggle.Switch(enabled, toggle.SwitchOptions{
	Label: prop.Str(messages.Notifications),
})
```

The base track without adornments is 44 × 24 DIP and sits in a 36 DIP high
input target. Track text and beside-thumb icons widen the track to fit their
measured content. The thumb moves with native animation and logical start/end
placement, including RTL. Reduced motion (`theme.WithReducedMotion`,
`motion.Adopt`, or the system reduced-motion setting) snaps thumb movement
immediately. No animation changes a value, saves a setting or claims success.

## Useful faces

Gallery entries 121–127 enumerate basic, color, fixed icon, changing icon,
text, text + icon and descriptive forms. They share the same face and input.
`OnColor` / `OffColor` default to theme colors. Custom colors become opaque;
track text uses contrasting black/white. `OnIcon` / `OffIcon` normally sit in the
thumb; `TrackIcon` moves them beside it. `OnText` / `OffText` are caller-localized
decoration. Width reserves the longer text and icon in both states, so switching
does not shift surrounding layout. Accessible `Label` names the setting rather
than repeating decoration. `Busy` presents an unavailable switch element that
locks input and shows progress in the thumb; reduced motion uses a static
loader glyph. `Locked` locks input, sets assistive disabled state, removes the
switch from Tab order, and paints the track in its disabled palette without
showing progress or dimming surrounding row text. Chain `.Disabled(...)` on the
returned element for native disabling.

`SwitchRow` puts wrapping `Title`, `Description` and `Error` at the start and the
track at the end. The whole row is one native input and one Tab stop. Description
and error are associated with that input. `Icon` adds an optional leading
decoration for scanning a settings list; it stays hidden from assistive
technology and is never a second input or focus stop. `Card` adds a shared border
and selected surface. `Warning` highlights the card border in the warning status
mark when `Card` is enabled without dimming the row copy. Error implies invalid,
uses explicit text as well as color, and remains host-owned. Narrow descriptions
grow vertically. Gallery entries 121–130 show the basic faces, card and error
forms, plus the leading-icon setting row in entry 124 (entry 128 composes
`SwitchRow` via `settings.AutoSaveSwitch`; see [Settings Primitives](settings.md)).
A switch is appropriate for an immediate setting; use a checkbox for selections
submitted later as a form. This row uses the same `enabled` signal and a
host-owned boolean signal named `readOnly`.

```go
toggle.SwitchRow(enabled, toggle.SwitchRowOptions{
	Icon:        icons.Bell,
	Title:       prop.Str(messages.Notifications),
	Description: prop.Str(messages.NotificationsHelp),
	Card:        true,
}).Disabled(readOnly)
```

For async preference persistence with saving, retry, and unknown-receipt
reconciliation, use `settings.AutoSaveSwitch` in [Settings Primitives](settings.md).

[Implementation](../../ui/toggle)
