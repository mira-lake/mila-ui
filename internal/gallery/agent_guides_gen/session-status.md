---
packages: ["ui/status"]
---

# Session Status (`ui/status`)

Standardized session status dot (`SessionStatusDot`), orthogonal queue-pause indicator, program/runtime tags, and worktree/worker micro-badges for session rows and headers.

## Use / Do Not Use

- Use `status.SessionStatusDot` with `status.SessionTone` (`SessionRunning`, `SessionWaiting`, `SessionAgents`, `SessionUnread`, `SessionIdle`, `SessionHibernated`, `SessionOffline`, `SessionUnknown`, `SessionError`; `SessionInterrupting` is deprecated and kept only for compatibility) for consistent session state presentation.
- Use `status.SessionProgramTag`, `status.SessionRuntimeTag`, `status.SessionShellBadge`, `status.SessionWorkerBadge`, `status.SessionRunningBadge`, and `status.SessionWorktreeBadge` for standardized sidebar and header metadata pills.
- Do not infer unread acknowledgement from row selection, hover, or animation; unread state (`Unread`, `status.SessionHasUnread`) is an explicit host fact.
- Do not use `ui/status` session dots for general service uptime timelines; use `status.Bar` / `ui/machineview` (`components/machine-view.md`).

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/status`.
- Primary dot & label calls: `status.SessionStatusDot(c, o)`, `status.SessionStatusText(c, tone)`, `status.SessionHasUnread(tone, unread)`, `status.SessionUnreadColor(t)`, `status.SessionUnreadColorForTokens(tok)`, `status.SessionUnreadInk(t, sat)`, `status.SessionUnreadInkForTokens(tok, sat)`.
- Tags & badges: `status.SessionProgramTag(c, program, unread)`, `status.SessionRuntimeTag(c, rtOpts)`, `status.SessionRuntimeText(kind, profile)`, `status.SessionShellBadge`, `status.SessionWorkerBadge`, `status.SessionRunningBadge`, `status.SessionWorktreeBadge`.
- Options & enums: `status.SessionStatusOptions`, `status.SessionTone`, `status.SessionDotSemantics` (`SessionDotFull`, `SessionDotFocused`), `status.SessionDotSaturation` (`SessionDotStandard`, `SessionDotSoft`, `SessionDotMonochrome`), `status.SessionRuntimeOptions`, `status.SessionRuntimeKind`.
- Forms: `SessionStatus-01..SessionStatus-02` (ten-tone session status dot reference with orthogonal `QueuePaused` indicator and semantics/saturation modes; runtime-kind tags and worktree/worker micro-badges).

## State, Identity & Host Ownership

- Key animated `status.SessionStatusDot` instances (`SessionRunning`, `SessionInterrupting`, `SessionUnknown`) with `c.Key(...)` when row order can change.
- Session status widgets in `ui/status` are stateless presentational views with no public `Close()` method owned by this guide; host owns observed `SessionTone`, `Unread`, `QueuePaused`, and runtime/worker counts.

## Key Contracts & Pitfalls

- Set `SessionStatusOptions.ReservePauseSlot: true` in vertical lists so toggling `QueuePaused` keeps a fixed `28x14` DIP footprint and avoids shifting adjacent text.
- `SessionInterrupting` is deprecated for new callers (keep running/waiting/idle/error states explicit); empty or unrecognized `SessionTone` values render as `status.SessionUnknown` (spinning or static reduced-motion arc), and `SessionOffline` denotes confirmed released/not-started sessions rather than connection loss.
- An idle tone with `Unread: true` displays the green unread dot, while active tones (`SessionRunning`, `SessionWaiting`, `SessionInterrupting`, `SessionAgents`, `SessionHibernated`, `SessionOffline`, `SessionError`, `SessionUnknown`) retain their primary dot while `SessionProgramTag` stays green.
- `SessionDotFocused` quiets resting idle/hibernated/offline marks visually while keeping exact accessible labels and tooltips intact; `ReduceMotion` renders static glyphs for animated tones.

## Related & Next Hop

- Hierarchical project, worktree, and session rows: [project-navigation.md](project-navigation.md)
- Semantic status colors and theme tokens: [theme-and-tokens.md](../theme-and-tokens.md)
