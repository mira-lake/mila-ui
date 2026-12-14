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
- Primary dot & label calls: `status.SessionStatusDot(tone, o)` (`tone func() status.SessionTone`), `status.SessionStatusText(tone)`, `status.SessionStatusTextIn(c, tone)`, `status.SessionHasUnread(tone, unread)`, `status.SessionUnreadColor(t)`, `status.SessionUnreadColorForTokens(tok)`, `status.SessionUnreadInk(t, sat)`, `status.SessionUnreadInkForTokens(tok, sat)`.
- Tags & badges: `status.SessionProgramTag(program, unread)` (generic over `ui.StringValue` and `ui.BoolValue`), `status.SessionRuntimeTag(kind, o)` (`kind func() status.SessionRuntimeKind`), `status.SessionRuntimeText(kind, profile)`, `status.SessionShellBadge(count, o)`, `status.SessionWorkerBadge(count, o)`, `status.SessionRunningBadge(count, o)` (each generic over `prop.IntValue`, accepting a static `int` or a `func() int` getter such as a signal or memo getter), and `status.SessionWorktreeBadge(branch, o)` (generic over `ui.StringValue`).
- Options & enums: `status.SessionStatusOptions`, `status.SessionTone`, `status.SessionDotSemantics` (`SessionDotFull`, `SessionDotFocused`), `status.SessionDotSaturation` (`SessionDotStandard`, `SessionDotSoft`, `SessionDotMonochrome`), `status.SessionRuntimeOptions`, `status.SessionRuntimeKind` (`RuntimeAgent`, `RuntimeCLI`, `RuntimeExec`, `RuntimeShell`), `status.SessionWorkerBadgeOptions`, `status.SessionWorkerBadgeTone` (`SessionWorkerActive`, `SessionWorkerFamily`), `status.SessionRunningBadgeOptions`, `status.SessionShellBadgeOptions`, `status.SessionWorktreeOptions`.
- Forms: `SessionStatus-01..SessionStatus-02` (Session Status: ten-tone session status dot reference with orthogonal `QueuePaused` indicator and semantics/saturation modes; Session Runtime and Badges: runtime-kind tags and worktree/worker micro-badges).

## State, Identity & Host Ownership

- Key animated `status.SessionStatusDot` rows in dynamic lists (via `ui.For` key or `.Key(...)` on the returned element) when row order can change.
- Reactive updates run without remounting via positional getters (`tone`, `kind`, `prop.IntValue` `count`, `ui.StringValue`, `ui.BoolValue`) and dynamic `prop.Text` / `prop.Bool` / getter option fields (`Unread`, `QueuePaused`, `Label`, `Profile`, `Tone`, `Tint`); control reduced motion via `theme.WithReducedMotion`.
- Session status widgets in `ui/status` are stateless presentational views with no public `Close()` method owned by this guide; host owns observed `SessionTone`, `Unread`, `QueuePaused`, and runtime/worker counts.

## Key Contracts & Pitfalls

- Set `SessionStatusOptions.ReservePauseSlot: true` in vertical lists so toggling `QueuePaused` keeps a fixed `28x14` DIP footprint and avoids shifting adjacent text.
- `SessionInterrupting` is deprecated for new callers (keep running/waiting/idle/error states explicit); empty or unrecognized `SessionTone` values render as `status.SessionUnknown` (spinning or static reduced-motion arc), and `SessionOffline` denotes confirmed released/not-started sessions rather than connection loss.
- An idle tone with `Unread` evaluating true displays the green unread dot, while active tones (`SessionRunning`, `SessionWaiting`, `SessionInterrupting`, `SessionAgents`, `SessionHibernated`, `SessionOffline`, `SessionError`, `SessionUnknown`) retain their primary dot while `SessionProgramTag` stays green.
- Static non-positive `count` on `SessionWorkerBadge`/`SessionRunningBadge`/`SessionShellBadge` or a `nil` `kind` getter on `SessionRuntimeTag` returns a zero `ui.Element{}`; pass a `func() int` getter (such as a signal or memo getter) or a non-nil `kind` getter when the badge should appear and hide dynamically.
- `SessionDotFocused` quiets resting idle/hibernated/offline marks visually while keeping exact accessible labels and tooltips intact; `theme.WithReducedMotion` (alongside system reduced motion) renders static glyphs for animated tones.

## Related & Next Hop

- Hierarchical project, worktree, and session rows: [project-navigation.md](project-navigation.md)
- Semantic status colors and theme tokens: [theme-and-tokens.md](../theme-and-tokens.md)
