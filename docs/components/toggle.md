# Switches and immediate settings

`Switch` supports clicking, dragging and pressing Space. It uses MyGo
`SwitchBase` for native activation, focus and `RoleSwitch` semantics.
Pass a writable `*ui.Signal[bool]` to enable edits. A read-only
reader displays a disabled switch. Attach `OnChange` to the returned element
to observe the updated value. The switch already writes the signal.

The host supplies localized labels in `messages`. Use these imports for
the window view examples.

```go
import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/toggle"
)
```

```go
enabled := ui.NewSignal(false)
toggle.Switch(enabled, toggle.SwitchOptions{
	Label: messages.Notifications,
})
```

The base track without adornments is 44 × 24 DIP and sits in a 36 DIP high
input target. Track text and beside-thumb icons widen the track to fit their
measured content. The thumb moves with native animation and logical start/end
placement, including RTL. The system reduced-motion setting applies to every
switch. `ReduceMotion` can also disable motion for one instance.
No animation changes a value, saves a setting or claims success.

## Useful faces

Gallery entries 121–127 enumerate basic, color, fixed icon, changing icon,
text, text + icon and descriptive forms. They share the same face and input.
`OnColor` / `OffColor` default to theme colors. Custom colors become opaque;
track text uses contrasting black/white. `OnIcon` / `OffIcon` normally sit in the
thumb; `TrackIcon` moves them beside it. `OnText` / `OffText` are caller-localized
decoration. Width reserves the longer text and icon in both states, so switching
does not shift surrounding layout. Accessible `Label` names the setting rather
than repeating decoration. `Busy` presents an unavailable switch element that
locks input and shows progress in the thumb. Reduced motion uses a static
loader glyph. `Disabled` applies native disabling.

`SwitchRow` puts wrapping `Title`, `Description` and `Error` at the start and the
track at the end. The whole row is one native input and one Tab stop. Description
and error are associated with that input. `Icon` adds an optional leading
decoration for scanning a settings list; it stays hidden from assistive
technology and is never a second input or focus stop. `Card` adds a shared border
and selected surface. Error implies invalid, uses explicit text as well as
color, and remains host-owned. Narrow descriptions grow vertically. Gallery
entries 121–130 show the basic faces, card and error forms, plus the leading-icon
setting row in entry 124. A switch is appropriate for an immediate setting; use a
checkbox for selections submitted later as a form. This row uses the same
`enabled` signal and a host-owned boolean signal named `readOnly`.

```go
toggle.SwitchRow(enabled, toggle.SwitchRowOptions{
	Icon:        icons.Bell(),
	Title:       messages.Notifications,
	Description: messages.NotificationsHelp,
	Card:        true,
	Switch:      toggle.SwitchOptions{DisabledFunc: readOnly.Get},
})
```

## Automatic save and receipts

`AutoSaveSwitch` (entry 128) composes the same row with the existing
`PreferenceField[bool]` and `SaveFeedback`. Initialize a field once from the real
host snapshot, including its original target/window/scope/source, field ID,
`Known`, value and stored value. A field is owned by exactly that setting and
window; create a new field for a different owner. Never rebind one in-flight.

```go
toggle.AutoSaveSwitch(&model.Preference, toggle.AutoSaveSwitchOptions{
	FieldFunc: func() *status.PreferenceField[bool] {
		model.Revision.Get()
		return &model.Preference
	},
	Title:       messages.Notifications,
	Description: messages.NotificationsHelp,
	Card:        true,
	OnSave:      host.SavePreference,
	OnCheck:     host.CheckPreference,
})
```

Initialize `model.Revision` with `ui.NewSignal(0)` alongside the field.
Keep the original `status.PreferenceRequest` from `OnSave`. Deliver the
receipt on the original window’s UI thread via `Window.Update` or
`Context.Post`. Increment the revision after any external field mutation so
`FieldFunc` refreshes the mounted row, including after a late receipt.

```go
model.Preference.Receive(originalRequest, receipt.State, receipt.Detail, receipt.Applied)
model.Revision.Update(func(n int) int { return n + 1 })
```

Close the field when its owner is permanently disposed.

```go
model.Preference.Close()
```

The library dispatches `OnSave` once after an explicit toggle or retry. It never
performs persistence during rendering. Saving locks further toggles, shows
progress on the thumb and keeps the setting text readable. Failed writes retain
the attempted value and the previous stored value, with an outlined retry
button. A retry gets a new request ID. An unknown result locks further writes,
adds a warning edge to a card and shows an outlined check button when `OnCheck`
is available. Check reconciles the original request. Only
an accepted authoritative receipt yields confirmed status. Old-owner, superseded
request and closed-field receipts are rejected; an old version cannot certify a
newer draft. Unloaded values show an unknown message without a fabricated Off
switch. Read-only, disabled and missing save callback prevent writes.

The gallery host is an explicitly labeled in-memory simulation with a 700 ms
native frame-clock delay and selectable failure/unknown outcomes. It does not
write real preferences. Real persistence, loading, UI-thread delivery and truthful
receipts belong to the consuming host. Library-owned feedback/retry/check copy
is bilingual; titles and business detail remain host inputs.

When composing your own preference editor, use
`model.Preference.ReceiptDetail()` to render receipt details. It localizes
library context for an earlier write while retaining the original host detail.

[Implementation](../../ui/toggle)
