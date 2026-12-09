# Window notifications

`notification.State`, `NotificationViewport`, and `NotificationViewportWithOptions`
present transient events in one window-level stack. They reuse native MyGo
`ToastViewportBase` and `ToastBase` for the overlay, stable identity, focus,
accessibility announcements, action buttons, close buttons and scoped Escape.
Page-local validation stays beside its field.

Keep one state per window and render its viewport exactly once in the root,
outside conditional page bodies. Use the UI thread; never copy the state after
first use or keep a `Context` in background work. Publish host results through
the window's existing update mechanism. Rebinding the viewport to another state calls `DismissAll` on the previous state and clears its focus tracking.

Example imports for this page:

```go
import (
    "time"

    "github.com/mira-lake/mila-ui/ui/notification"
)
```

```go
// Window model:
var notices notification.State

// Window root view, after setting the theme (expanded top-end default):
notification.NotificationViewport(c, &notices)

// From the matching button's OnClick, or a UI-thread host result:
notices.Show(c, notification.Options{
    ID:           "export-42",
    Title:        "Export ready",
    Description:  "The session archive is ready to view.",
    Tone:         notification.NotificationSuccess,
    Duration:     8 * time.Second,
    ShowProgress: true,
})
```

For asynchronous work, enqueue completed results on the window model in the owning window’s update callback. Drain once in the root view before building the viewport so subsequent frames do not repeat the notice.

```go
package notices

import (
    "github.com/egoist/mygo"
    "github.com/egoist/mygo/ui"
    "github.com/mira-lake/mila-ui/ui/notification"
)

type windowModel struct {
    pending []notification.Options
    notices notification.State
}

func (m *windowModel) exportReady(win *mygo.Window) {
    win.Update(func() {
        m.pending = append(m.pending, notification.Options{Title: "Export ready"})
    })
}

func (m *windowModel) View(c *ui.Context) {
    pending := m.pending
    m.pending = nil
    for _, notice := range pending {
        m.notices.Show(c, notice)
    }
    notification.NotificationViewport(c, &m.notices)
}
```

## Collapsible stack presentation

`NotificationViewportWithOptions` switches the same window-level viewport and
`notification.State` into a collapsible corner stack without introducing a second
queue, timer or overlay:

```go
notification.NotificationViewportWithOptions(c, &notices, notification.NotificationViewportOptions{
    Stack:     notification.NotificationStackCollapsible,
    Placement: notification.NotificationBottomEnd,
})
```

- **Presentation modes**: `NotificationStackExpanded` (default) renders all active
  cards in an always-open vertical column (`Notification-05`).
  `NotificationStackCollapsible` (`Notification-07`) keeps the newest notice at
  the front with full content and tucks up to two older notices behind it with
  peeking edges, subtle depth scaling and muted surface contrast.
- **Corner placement**: `NotificationTopEnd` (default) pins the newest card to
  the top trailing corner and fans older cards downward; `NotificationBottomEnd`
  pins the newest card to the bottom trailing corner and fans older cards upward.
- **Host clearance**: `Margin notification.NotificationInsets` adds each positive physical-edge value
  to the default 16 DIP card margin in either mode; zero or negative values add
  nothing. Available scroll width and height shrink by those offsets. For a
  top toolbar, use `Margin: notification.NotificationInsets{Top: 52}` with `NotificationTopEnd`.
- **Hover and keyboard expansion**: Moving the pointer onto the stack or moving
  keyboard focus (`Tab`) into its frontmost card fans all retained notices into
  full readable, operable cards. Inter-card spacing stays inside the shared
  scroll container so moving the pointer across gaps does not collapse or bounce
  the stack. Leaving with the pointer folds the stack back once keyboard focus
  is outside it.
- **Input and focus safety**: While folded, tucked back-card content is clipped,
  faded out and marked `IgnoreInput` / `AccessHidden`, so hidden buttons never
  intercept clicks or `Tab` stops. Dismissing a keyboard-focused Mila notice
  hands focus to an adjacent remaining Mila notice when it is visible. If a
  same-ID update removes the keyboard-focused action, focus moves to the
  updated notice's close button.
- **Compatibility across capabilities**: Status tones (`Notification-02`),
  single follow-up actions and wrapped copy (`Notification-03`), same-ID
  in-place replacement (`Notification-04`), bounded three-card eviction and
  clear-all (`Notification-05`), paint-only countdowns with independent hover
  policies (`Notification-06`), compact viewport scrolling, the active theme’s translucent
  panel material, `NotificationViewportOptions.ReduceMotion`, and the system preference `c.Preferences().ReduceMotion` all work identically in both stack modes.

## Countdown and pause

`Duration == 0` uses 4.5 seconds, or 8 seconds when `Action` is supplied. A negative
duration stays until dismissed. `ShowProgress` paints the **remaining display
time**, not operation progress. Hovering the notification area pauses ordinary
notices together; leaving resumes their remaining time. `NoPauseOnHover: true`
keeps a notice counting while hovered (even while the collapsible stack is
hovered open). Keyboard focus in the stack always pauses all its countdowns so
action/close controls remain reachable. `Tab` reaches these native controls;
`Escape` closes the focused notice. Opening does not take focus.

Clocks wake the view at deadlines and input changes. Progress redraws and stack
pose/layout transitions run in painting without per-frame view rebuilds; reduced
motion snaps geometry and updates countdown indicators in one-second steps.
Persistent/closed notices do not request animation frames once transitions
settle. Keep the viewport mounted across navigation so it owns expiry even after
a page is hidden.

## Updates, actions and capacity

Reusing a nonempty `ID` replaces the same notice in place and restarts its time.
Replacement preserves stack slot identity and does not call the replaced
`OnClose`. Empty IDs are generated by native MyGo; `Show` returns the ID. Use an
ID unique to the original operation and window.

An optional `Action` labels a native button. Its `OnAction` runs on the UI thread,
then native MyGo dismisses that ID. Do not replace that same ID from its action
callback, because the replacement would be dismissed too. The host owns actual
navigation, undo and other work. For actions needing to await a result, dispatch
the intent and report the later result separately.

At most three notices from a state are retained, oldest first. A fourth dismisses
the oldest; no hidden unbounded notification backlog is kept. `OnClose` runs for
manual close, action dismissal, expiry and capacity eviction. It is a presentation
callback, not acknowledgment, task cancellation or proof of delivery. `notices.Dismiss(c, id)` dismisses one active
notice. Empty and unknown IDs have no effect. `notices.DismissAll(c)` dismisses the
original stack. Notices opened or replaced by a dismissal callback survive.

The viewport uses a 16 DIP window margin, a neutral floating surface, optional
semantic icon, wrapped title and description, and optional one-action row. The
title reserves room for the close button. The description can wrap across the
wider space below it. In very narrow cards the close button and optional icon
sit above the text so the title and description use the full content width.
The stack scrolls at small heights and shrinks with the window width. Native
`c.Toast`/`AddToast` notices share its appearance and retain their native
lifetime policy. Reserve native toast IDs and the single viewport for one
window; do not mount competing notification states/viewports. The native
viewport displays the newest three across both sources, so native toasts can
temporarily hide older Mila notices.

## Gallery

- `Notification-01`: basic title and description (`notification-basic`).
- `Notification-02`: information/success/warning/error (`notification-status`).
- `Notification-03`: persistent notification with action (`notification-actions`).
- `Notification-04`: start/result update under one ID (`notification-update`).
- `Notification-05`: always-expanded bounded stack and explicit clear (`notification-stack`).
- `Notification-06`: countdown line with/without hover pause (`notification-progress`).
- `Notification-07`: collapsible layered corner stack with hover/focus fan-out, dismissal reflow, placement switch and in-place ID updates (`notification-collapsible`).

These components render in-app notifications. The host chooses whether to send a separate notification through its operating system.

[Implementation](../../ui/notification)
