---
packages: ["ui/notificationcenter"]
---

# Notification Center (`ui/notificationcenter`)

Anchored inbox popover triggered by an animated bell button with rolling unread count badge, `All` / `Unread` filtering, grouped expandable notifications, and intent-driven read/dismiss actions.

## Use / Do Not Use

- Use `notificationcenter.Center` for persistent user-reviewable inbox history (up to `notificationcenter.MaxItems` = 200 items), or standalone `notificationcenter.BellButton` for the same animated vector bell and rolling numeric badge without mounting an inbox popover.
- Use `ui/notification` (`components/notification.md`) for transient window-level toast popups; the two packages are independent.
- Do not use `ui/notificationcenter` as an unbounded virtualized feed; `State.SetItems` returns an error above `notificationcenter.MaxItems`.
- Do not mutate `State` items inside row click callbacks without updating host truth first; emit changes via `Options.OnIntent` and push validated snapshots back via `State.SetItems`.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/notificationcenter`.
- Primary calls: `notificationcenter.Center(state, o)` (`notificationcenter.State`, `notificationcenter.Options`, `notificationcenter.Item`, `notificationcenter.Intent`, `notificationcenter.Labels`, `notificationcenter.Tone`, `notificationcenter.MaxItems`) and standalone `notificationcenter.BellButton(o)` (`notificationcenter.BellButtonOptions`).
- Reactive options & signals: `State` exposes `Open` and `UnreadOnly` (`*ui.Signal[bool]`, initialized via `notificationcenter.NewState()` or lazily on mount/`SetItems`); `Options` supports `StateFunc`, `LabelsFunc`, `DisabledFunc`, `ReduceMotionFunc`, and `BellButtonOptions` supports `CountFunc`, `LabelFunc`, `TooltipFunc`, `ActiveFunc`, `DisabledFunc`, `ReduceMotionFunc` overriding static fields when non-nil.
- State methods: `State.SetItems(items)` and `State.UnreadCount()`.
- Forms: `NotificationCenter-01` (animated bell trigger with rolling badge, `All`/`Unread` segmented filter, grouped expandable rows, floating row action pill, and Clear read footer).

## State, Identity & Host Ownership

- Retain one `*notificationcenter.State` per mounted window instance (passing nil `state` with no `StateFunc` renders nothing; use `StateFunc` to switch state sources on a mounted center). For `BellButton`, pass `Label`, `Tooltip`, and `OnClick` via `BellButtonOptions` so they bind directly to the inner trigger button; key dynamic lists with `ui.For`.
- Supply unique, non-empty `Item.ID` values so disclosure expansion survives snapshot updates and reordering; call `State.SetItems` on the UI thread when host records change.
- No public `Close()` method exists on `ui/notificationcenter`; closing the panel, disabling, window hiding, or unmounting tears down transient row transitions automatically.
- Host owns record persistence, timestamp formatting, unread mutations (`Options.OnIntent`), and navigation (`Options.OnAction`).

## Key Contracts & Pitfalls

- `State.SetItems` validates and copies the snapshot atomically; invalid or oversized (`> 200`) inputs return an error and keep the prior snapshot intact.
- Activating Mark read/unread, Dismiss, or Clear read emits `notificationcenter.Intent` without mutating `State` locally; counts update only when the host supplies a new snapshot via `State.SetItems`.
- Expanding a row or calling `Options.OnAction` (View) never marks an item read automatically.
- Increasing unread counts between `State.SetItems` calls rings the vector bell briefly while initial mounts, hover, and unread decreases stay quiet; `Options.ReduceMotion` skips bell and row motion cleanly.

## Related & Next Hop

- Transient toast alerts: [notification.md](notification.md)
- Overlay anchoring and Escape focus return: [patterns-overlays.md](../patterns-overlays.md)
