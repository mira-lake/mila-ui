# Notification center

`ui/notificationcenter` provides a bell, unread badge and compact anchored inbox
(`Center`), plus a standalone `BellButton` (`BellButtonOptions`) for the animated
bell and rolling badge without an inbox popover.
Discover it as `NotificationCenter-01` in the `notification-center` (`通知中心`) module.

## Ownership and use

Keep one `State` per mounted window instance. Call `SetItems` on the UI thread
when host data changes. Import `github.com/mira-lake/mila-ui/ui/notificationcenter`.
Call `newInbox` before mounting the view and handle any error. Inside the view,
call `inbox` with that state and the host's action handlers.

`SetItems` copies and validates each snapshot atomically. Stable, unique, nonempty IDs
preserve expansion through updates and reordering. Invalid snapshots leave the
previous data untouched. Read-only SVG resources remain host owned.

```go
func newInbox() (*notificationcenter.State, error) {
	center := notificationcenter.NewState()
	err := center.SetItems([]notificationcenter.Item{{
		ID: "export", Group: "Today", Tone: notificationcenter.Success,
		Title: "Export completed", Preview: "notes.pdf",
		Detail: "The document and attachment links are ready.",
		Time:   "2m", Action: "View file",
	}})
	return center, err
}

func inbox(center *notificationcenter.State, apply func(notificationcenter.Intent), navigate func(string)) {
	notificationcenter.Center(center, notificationcenter.Options{
		OnIntent: apply,
		OnAction: navigate,
	})
}
```

In `apply`, update only the IDs in the intent and call `center.SetItems` with
the complete accepted snapshot. In `navigate`, open the host object for the
given ID.

`Intent` contains one ID snapshot plus `Read` or `Remove`. Single-row and batch
requests do not mutate accepted facts. The host may reject or defer them;
counts and rows continue to reflect the last accepted snapshot. A later arrival
never joins an earlier batch. The single-row Dismiss action emits the same
`Remove` intent for its one ID, for either a read or unread message. Navigation
and expansion do not mark read.
Callbacks run at activation and receive stable IDs, not retained item models.
Nil callbacks disable the corresponding actions. `Open` and `UnreadOnly` are
presentation signals. For example, `center.UnreadOnly.Set(true)` switches to
unread items and `center.Open.Set(false)` closes the panel. Wrap the center in
`ui.DynamicOn` to switch state owners or label sets. `Labels` supplies localized
copy; empty labels follow the current locale.
`Summary` and `ReadCount` substitute `{count}` with the accepted unread/read totals. `Item.Tone` selects neutral, success,
warning or danger icon well tint and ink from the current theme. `Item.Group`
optionally names a section header (such as `"Today"` or `"Earlier"`): adjacent
visible items with the same non-empty group share one header, and groups with no
visible items in the active `Unread` projection are omitted automatically.
Formatted time comes from the host. `Options.Configure` (`func(ui.Element)`)
optionally customizes the popover panel element when it mounts (`nil` leaves
the default panel styling intact).

## Bounds, input and lifetime

The panel prefers 428 DIPs, contracts to window margins, and flips at the
trigger using native popup positioning. The fixed header and inset segmented
`All` / `Unread` switcher (with a decorative unread count badge inside `Unread`)
stay above the inner scrolling list; the read count and Clear read action stay
in its fixed footer, with the scroll viewport shrinking to fit the space left by the
header and footer. Collapsed titles and previews truncate across the full
row width; expanded titles wrap clear of the action strip, and details render
beneath an indented vertical rail without repeating the heading. Empty and
caught-up projections render a centered status well.

Actions are separate native buttons, never nested in the row disclosure. Desktop
hover or focus within a row reveals a floating three-icon pill immediately to
the left of the vertically centered timestamp: Mark read/unread, Dismiss and
View. Neither text nor time reflows when the floating pill appears. Tab reaches
the disclosure, then its enabled icon actions; focusing the row does not expand
it. Labels and tooltips describe each icon, including read-state changes. An
empty `Item.Action` disables View; `Labels.View` supplies its fallback name and
`Labels.Dismiss` names removal. Leaving the row with both pointer and keyboard
focus hides the strip from input and accessibility. No separate mobile layout or
touch-specific reveal logic is provided. Tab, Shift+Tab, Space and Enter use
native button semantics.
Escape dismisses this overlay and returns focus to the bell. Removal of a
focused row requests focus on the All view switch, and disabling a focused row
action during refresh returns focus to its row disclosure. Opening never means
reading. Activating a disclosure reveals its content within the panel's own
scroll container; a detail taller than the viewport starts at its heading and
remains internally scrollable. It does not scroll host pages. Disable,
hidden-window rendering and trigger unmount close presentation.

## Scale and motion

One center explicitly accepts at most 200 records. Oversize input returns an
error; nothing is silently truncated. This is a bounded eagerly rendered panel,
not a virtual list. Host data changes build the index and read projections once;
views do not parse details or refresh time labels. No goroutines, per-row timers,
network interception or persistent clock run in the component. The trigger renders
a two-part vector bell (body and clapper) pivoted near the top hanger: opening
tilts the bell to `-12` degrees, while strictly increasing accepted unread counts
trigger a finite damped swing (about 600 ms) with inertial clapper lag and smooth
coalescing across rapid arrivals. Pre-existing unread items on initial mount,
pointer hover, and unread decreases do not ring the bell; new arrivals while the
panel is open apply a restrained swing around the open tilt and settle back to
`-12` degrees. Direction-aware rolling unread numerals, `0` to non-zero scale-in,
incremental badge pop, finite zero-out dismissal and row layout transitions all
settle to zero pending frames. Details grow inside a clipped region; following
rows track that layout directly while data reordering uses a separate position
transition. The row action strip stays independent of disclosure state; collapsing
details does not remove the header actions. The unread count rolls on one opaque
clipped track; it does not crossfade into an empty badge. `theme.WithReducedMotion`, `motion.Adopt`, system
preferences, disabled ancestors, inactive or hidden windows and offscreen
clipping skip movement without replaying stale transitions when restored. Closing
removes the list and its transitions.

This is independent of [window notifications](notification.md): toast expiry and
capacity eviction do not create inbox history. Persistence, delivery, real
navigation and asynchronous request versioning remain with the application.
Web accessibility has the pinned SDK's [documented boundary](../architecture/publish-web.md#web-accessibility-support).

[Implementation](../../ui/notificationcenter)
