---
packages: ["ui/notification"]
---

# Notification (`ui/notification`)

Window-level transient toast notification stack built on native `ToastViewportBase` and `ToastBase`, supporting expanded or collapsible corner stacks, semantic tones, single follow-up actions, same-ID replacement, and pauseable countdown bars.

## Use / Do Not Use

- Use `notification.NotificationViewport` once at the window root with a window-retained `notification.State` to present transient notices via `State.Show`.
- Use `notification.NotificationStackCollapsible` when older notices should tuck cleanly behind the newest card until hovered or keyboard-focused.
- Do not use `ui/notification` for persistent inbox history (`components/notification-center.md`) or inline form field validation (`components/input.md`).
- Do not call `State.Show` directly from background goroutines or inside conditional page subtrees; enqueue results and drain them once in the window root via `Window.Update`.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/notification`.
- Viewport call: `notification.NotificationViewport(&state, opts)` (pass zero `notification.NotificationViewportOptions{}` for default expanded top-end placement).
- Imperative API: `State.Show(n notification.Notice) string`, `State.Dismiss(id string)`, `State.DismissAll()`.
- Types & enums: `notification.State`, `notification.Notice`, `notification.NotificationViewportOptions` (`Stack`, `Placement`, `Margin`), `notification.NotificationInsets`, `notification.Tone` (`notification.NotificationPlain`, `notification.NotificationInfo`, `notification.NotificationSuccess`, `notification.NotificationWarning`, `notification.NotificationError`), `notification.NotificationStackMode` (`notification.NotificationStackExpanded`, `notification.NotificationStackCollapsible`), `notification.Placement` (`notification.NotificationTopEnd`, `notification.NotificationBottomEnd`). Configure reduced motion via `theme.WithReducedMotion` or `motion.Adopt`.
- Forms: `Notification-01..Notification-07` (basic toast, tones, follow-up action, same-ID replacement, expanded stack eviction and clear-all, countdown progress with hover pause policy, collapsible corner stack).

## State, Identity & Host Ownership

- Retain one `notification.State` per window and mount its viewport once at the window root; never copy `State` after first use.
- Wrapping `notification.NotificationViewport` in `ui.DynamicOn` to switch to a different `*notification.State` automatically dismisses the previous state's notices and clears focus tracking on unmount.
- No public `Close()` method exists on `ui/notification`; use `State.Dismiss(id)` or `State.DismissAll()` for explicit dismissal.
- Host owns async job receipts, queuing pending notices via `Window.Update`, and `Notice.OnAction` / `Notice.OnClose` side effects.

## Key Contracts & Pitfalls

- `Notice.Duration == 0` defaults to 4.5s (or 8s when `Notice.Action` is non-empty); negative durations remain open until dismissed.
- Reusing a non-empty `Notice.ID` replaces the existing notice in place and restarts its countdown without firing `Notice.OnClose`.
- Hovering pauses countdowns unless `Notice.NoPauseOnHover` is set; keyboard focus inside the stack and hidden windows always pause expiry.
- `Notice.ShowProgress` visualizes remaining display time only, never task progress; use `NotificationViewportOptions.Margin` (`notification.NotificationInsets`) to clear fixed top/bottom toolbars, and `theme.WithReducedMotion` or `motion.Adopt` to snap stack/toast transitions alongside system reduced motion.

## Related & Next Hop

- Persistent notification inbox: [notification-center.md](notification-center.md)
- Overlay layering and focus handoff: [patterns-overlays.md](../patterns-overlays.md)
