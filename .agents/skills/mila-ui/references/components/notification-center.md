---
packages: ["ui/notificationcenter"]
---

# Notification Center (`ui/notificationcenter`)

Anchored inbox popover triggered by an animated bell button with rolling unread count badge, `All` / `Unread` filtering, grouped expandable notifications, and intent-driven read/dismiss actions.

## Use / Do Not Use

- Use `notificationcenter.Center` for persistent user-reviewable inbox history (up to `notificationcenter.MaxItems` = 200 items) with unread counts, grouped records, expandable details, and explicit read/dismiss intents.
- Use `ui/notification` (`components/notification.md`) for transient window-level toast popups; the two packages are independent.
- Do not use `ui/notificationcenter` as an unbounded virtualized feed; `State.SetItems` returns an error above `notificationcenter.MaxItems`.
- Do not mutate `State` items inside row click callbacks without updating host truth first; emit changes via `Options.OnIntent` and push validated snapshots back via `State.SetItems`.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/notificationcenter`.
- Primary call: `notificationcenter.Center(c, &state, o)` with `notificationcenter.State`, `notificationcenter.Options`, `notificationcenter.Item`, `notificationcenter.Intent`, `notificationcenter.Labels`, `notificationcenter.Tone`, and constant `notificationcenter.MaxItems`.
- State methods: `State.SetItems(items)` and `State.UnreadCount()`.
- Forms: `NotificationCenter-01` (animated bell trigger with rolling badge, `All`/`Unread` segmented filter, grouped expandable rows, floating row action pill, and Clear read footer).

## State, Identity & Host Ownership

- Key `notificationcenter.Center` with `c.Key(...)` and retain one `notificationcenter.State` per window/instance (zero value is ready; `State.Open` and `State.UnreadOnly` can also be observed/driven by host).
- Supply unique, non-empty `Item.ID` values so disclosure expansion survives snapshot updates and reordering; call `State.SetItems` on the UI thread when host records change.
- No public `Close()` method exists on `ui/notificationcenter`; closing the panel, disabling, or unmounting tears down transient row transitions automatically.
- Host owns record persistence, timestamp formatting, unread mutations (`Options.OnIntent`), and navigation (`Options.OnAction`).

## Key Contracts & Pitfalls

- `State.SetItems` validates and copies the snapshot atomically; invalid or oversized (`> 200`) inputs return an error and keep the prior snapshot intact.
- Activating Mark read/unread, Dismiss, or Clear read emits `notificationcenter.Intent` without mutating `State` locally; counts update only when the host supplies a new snapshot via `State.SetItems`.
- Expanding a row or calling `Options.OnAction` (View) never marks an item read automatically.
- Increasing unread counts between `State.SetItems` calls rings the vector bell briefly while initial mounts, hover, and unread decreases stay quiet; `Options.ReduceMotion` skips bell and row motion cleanly.

## Related & Next Hop

- Transient toast alerts: [notification.md](notification.md)
- Overlay anchoring and Escape focus return: [patterns-overlays.md](../patterns-overlays.md)
