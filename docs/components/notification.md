# Window notifications

`notification.State`, `NotificationViewport`, and `NotificationViewportWithOptions`
present transient events in one window-level stack. They use MyGo's
`ui.ToastViewportBase` and `ui.ToastParts` for the overlay, stable identity,
focus, accessibility announcements, action buttons, close buttons and scoped
Escape. Page-local validation stays beside its field.

Keep one state per window and mount its viewport once in the root, outside
conditional page bodies. Call state methods on the UI thread and keep the
same state object after first use. Do not copy it. When `StateFunc` switches
the viewport to another state, it dismisses the previous state's notices and
clears its focus tracking.

Use these imports for the button example.

```go
import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/notification"
)
```

```go
// In the window root view, after setting the theme:
var notices notification.State
notification.NotificationViewport(&notices)

ui.Button("Show export result").OnClick(func() {
	notices.Show(notification.Options{
		ID:           "export-42",
		Title:        "Export ready",
		Description:  "The session archive is ready to view.",
		Tone:         notification.NotificationSuccess,
		Duration:     8 * time.Second,
		ShowProgress: true,
	})
})
```

For an asynchronous export, call `exportReady` once when the work finishes.
`Window.Update` runs `Show` on the owning window's UI thread. The mounted
viewport displays the notice directly.

```go
package notices

import (
	"github.com/egoist/mygo"
	"github.com/mira-lake/mila-ui/ui/notification"
)

type windowModel struct {
	notices notification.State
}

func (m *windowModel) exportReady(win *mygo.Window) {
	win.Update(func() {
		m.notices.Show(notification.Options{Title: "Export ready"})
	})
}

func (m *windowModel) View() {
	notification.NotificationViewport(&m.notices)
}
```

## Collapsible stack presentation

To mount a collapsible corner stack, replace the viewport call in the button
example with the following call. Bind `StackFunc` or `PlacementFunc` to switch
modes or corners while keeping the same viewport, notices and clocks.

```go
notification.NotificationViewportWithOptions(&notices, notification.NotificationViewportOptions{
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
  panel material, `NotificationViewportOptions.ReduceMotion`, and the system preference `ui.Current().Preferences().ReduceMotion` all work identically in both stack modes.

## Countdown and pause

`Duration == 0` uses 4.5 seconds, or 8 seconds when `Action` is supplied. A negative
duration stays until dismissed. `ShowProgress` paints the **remaining display
time**, not operation progress. Hovering the notification area pauses ordinary
notices together; leaving resumes their remaining time. `NoPauseOnHover: true`
keeps a notice counting while hovered (even while the collapsible stack is
hovered open). Keyboard focus in the stack always pauses all its countdowns so
action and close buttons remain reachable. Hiding the window also pauses
every countdown. `Tab` reaches the native controls and `Escape` closes the
focused notice. Opening a notice leaves focus in place.

Timers wake at deadlines. Progress indicators repaint and stack transitions
animate without rebuilding the view. Reduced motion snaps geometry into
place and updates countdown indicators in one-second steps. Persistent and
closed notices stop requesting frames once transitions settle. Keep the
viewport mounted across navigation so notices can expire after the page
that created them disappears.

## Updates, actions and capacity

Reusing a nonempty `ID` replaces the same notice in place and restarts its time.
Replacement preserves the stack slot and skips the replaced notice's
`OnClose`. If the ID is empty, the state generates one. `Show` returns the
ID. Use an ID unique to the operation and window.

An optional `Action` labels a native button. Activating it dismisses the
notice and runs `OnClose` before calling `OnAction` on the UI thread.
A new notice shown with the same ID in `OnAction` stays open. The host
handles navigation, undo and other work. For asynchronous actions, dispatch
the intent and report the later result separately.

A state retains up to three notices. A fourth dismisses the oldest.
`OnClose` runs for manual close, action dismissal, expiry and capacity
eviction. It reports a change in presentation. The host handles task
cancellation, acknowledgment and delivery tracking separately.

`notices.Dismiss(id)` dismisses one active notice and ignores empty or
unknown IDs. `notices.DismissAll()` dismisses the original stack. Notices
opened or replaced by a dismissal callback survive.

The viewport uses a 16 DIP window margin, a neutral floating surface, optional
semantic icon, wrapped title and description, and optional one-action row. The
title reserves room for the close button. The description can wrap across the
wider space below it. In very narrow cards the close button and optional icon
sit above the text so the title and description use the full content width.
The stack scrolls at small heights and shrinks with the window width. Notices
from `ui.Current().Toast` and `ui.Current().AddToast` share its appearance
and retain their native lifetime policy. Keep toast IDs local to the window
and mount only one viewport. It displays the newest three across both
sources, so native toasts can temporarily hide older Mila notices.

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
