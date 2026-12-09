---
packages: ["ui/notification"]
---

# Notification (`ui/notification`)

Window-level transient toast notification stack built on native `ToastViewportBase` and `ToastBase`, supporting expanded or collapsible corner stacks, semantic tones, single follow-up actions, same-ID replacement, and pauseable countdown bars.

## Use / Do Not Use

- Use `notification.NotificationViewport` (or `notification.NotificationViewportWithOptions`) once at the window root with a window-retained `notification.State` to present transient notices via `State.Show`.
- Use `notification.NotificationStackCollapsible` when older notices should tuck cleanly behind the newest card until hovered or keyboard-focused.
- Do not use `ui/notification` for persistent inbox history (`components/notification-center.md`) or inline form field validation (`components/input.md`).
- Do not call `State.Show` directly from background goroutines or inside conditional page subtrees; enqueue results and drain them once in the window root via `Window.Update`.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/notification`.
- Viewport calls: `notification.NotificationViewport(c, &state)` and `notification.NotificationViewportWithOptions(c, &state, opts)`.
- Imperative API: `State.Show(c, o)`, `State.Dismiss(c, id)`, `State.DismissAll(c)`.
- Types & enums: `notification.State`, `notification.Options`, `notification.NotificationViewportOptions`, `notification.NotificationInsets`, `notification.Tone` (`notification.NotificationPlain`), `notification.NotificationStackExpanded`, `notification.NotificationStackCollapsible`, `notification.Placement` (`notification.NotificationTopEnd`, `notification.NotificationBottomEnd`).
- Forms: `Notification-01..Notification-07` (basic toast, tones, follow-up action, same-ID replacement, expanded stack eviction and clear-all, countdown progress with hover pause policy, collapsible corner stack).

## State, Identity & Host Ownership

- Retain one `notification.State` per window and mount its viewport once at the window root; never copy `State` after first use.
- Rebinding `NotificationViewport` to a different `*notification.State` automatically calls `DismissAll` on the previous state and clears focus tracking.
- No public `Close()` method exists on `ui/notification`; use `State.Dismiss` or `State.DismissAll` for explicit dismissal.
- Host owns async job receipts, queuing pending notices via `Window.Update`, and `Options.OnAction` / `Options.OnClose` side effects.

## Key Contracts & Pitfalls

- `Options.Duration == 0` defaults to 4.5s (or 8s when `Options.Action` is non-empty); negative durations remain open until dismissed.
- Reusing a non-empty `Options.ID` replaces the existing notice in place and restarts its countdown without firing `Options.OnClose`.
- Hovering pauses countdowns unless `Options.NoPauseOnHover` is set; keyboard focus inside the stack always pauses expiry.
- `Options.ShowProgress` visualizes remaining display time only, never task progress; use `NotificationViewportOptions.Margin` (`notification.NotificationInsets`) to clear fixed top/bottom toolbars, and `NotificationViewportOptions.ReduceMotion` to snap stack/toast transitions alongside system reduced motion.

## Related & Next Hop

- Persistent notification inbox: [notification-center.md](notification-center.md)
- Overlay layering and focus handoff: [patterns-overlays.md](../patterns-overlays.md)
