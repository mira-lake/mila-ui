---
packages: ["x/session"]
---

# Session Status (`x/session`)

Experimental standardized session status dot (`session.StatusDot`), orthogonal queue-pause indicator, program/runtime tags, and worktree/worker micro-badges for session rows and headers.

## Use / Do Not Use

- Use `session.StatusDot` with `session.Tone` (`session.Running`, `session.Waiting`, `session.Agents`, `session.Unread`, `session.Idle`, `session.Hibernated`, `session.Offline`, `session.Unknown`, `session.Error`; `session.Interrupting` is deprecated and kept only for compatibility) for consistent session state presentation.
- Use `session.ProgramTag`, `session.RuntimeTag`, `session.ShellBadge`, `session.WorkerBadge`, `session.RunningBadge`, and `session.WorktreeBadge` for standardized sidebar and header metadata pills.
- Do not infer unread acknowledgement from row selection, hover, or animation; unread state (`Unread`, `session.HasUnread`) is an explicit host fact.
- Do not use `x/session` dots for general service uptime timelines; use `statusbar.Bar` / `x/machineview` ([machine-view.md](machine-view.md)).

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/x/session` (experimental `x/*` package).
- Primary dot & label calls: `session.StatusDot(tone, o)` (`tone func() session.Tone`), `session.StatusText(tone)`, `session.HasUnread(tone, unread)`, `session.UnreadColor(tok)`, `session.UnreadInk(tok, sat)` (passing `nil` for `tok *theme.Tokens` falls back to active window scoped tokens, or Light defaults outside a window).
- Tags & badges: `session.ProgramTag(program, unread)` (generic over `ui.StringValue` and `ui.BoolValue`), `session.RuntimeTag(kind, o)` (`kind func() session.RuntimeKind`), `session.RuntimeText(kind, profile)`, `session.ShellBadge(count, o)`, `session.WorkerBadge(count, o)`, `session.RunningBadge(count, o)` (each generic over `prop.IntValue`, accepting a static `int` or a `func() int` getter such as a signal or memo getter), and `session.WorktreeBadge(branch, o)` (generic over `ui.StringValue`).
- Options, enums & hover card: `session.StatusOptions`, `session.Tone`, `session.DotSemantics` (`session.DotFull`, `session.DotMinimal`), `session.DotSaturation` (`session.DotStandard`, `session.DotSoft`, `session.DotMonochrome`), `session.RuntimeOptions`, `session.RuntimeKind` (`session.RuntimeAgent`, `session.RuntimeCLI`, `session.RuntimeExec`, `session.RuntimeShell`), `session.WorkerBadgeOptions`, `session.WorkerBadgeTone` (`session.WorkerActive`, `session.WorkerFamily`), `session.RunningBadgeOptions`, `session.ShellBadgeOptions`, `session.WorktreeOptions`, `session.CollabHoverCard(readData)` (`session.CollabHoverData`), plus shared collaboration enums `session.CollabRelation` (`CollabRelationParent`, `CollabRelationCurrent`, `CollabRelationSibling`, `CollabRelationChildSession`, `CollabRelationSubagent`), `session.CollabSubscription` (`CollabSubscriptionSubscribed`, `CollabSubscriptionUnwatched`), `session.CollabDeliveryMode` (`CollabDeliveryQueued`, `CollabDeliveryImmediate`), and `session.CollabOrigin` (`CollabOriginFresh`, `CollabOriginFork`, `CollabOriginCrossModelFork`).
- `SessionStatus-01` shows nine session marks, the independent `QueuePaused` indicator and the display and saturation options. `SessionStatus-02` shows runtime tags and worktree and worker badges.

## State, Identity & Host Ownership

- Key animated `session.StatusDot` rows in dynamic lists (via `ui.For` key or `.Key(...)` on the returned element) when row order can change.
- Reactive updates run without remounting via positional getters (`tone`, `kind`, `prop.IntValue` `count`, `ui.StringValue`, `ui.BoolValue`) and dynamic `prop.Text` / `prop.Bool` / getter option fields (`Unread`, `QueuePaused`, `Label`, `Profile`, `Tone`, `Tint`); control reduced motion via `theme.WithReducedMotion`.
- Session status widgets in `x/session` are stateless presentational views with no public `Close()` method; host owns observed `session.Tone`, `Unread`, `QueuePaused`, and runtime/worker counts.

## Key Contracts & Pitfalls

- Set `StatusOptions.ReservePauseSlot: true` in vertical lists so toggling `QueuePaused` keeps a fixed `28x14` DIP footprint and avoids shifting adjacent text.
- `session.Interrupting` is deprecated for new callers (keep running/waiting/idle/error states explicit); empty or unrecognized `session.Tone` values render as `session.Unknown` (spinning or static reduced-motion arc), and `session.Offline` denotes confirmed released/not-started sessions rather than connection loss.
- In full mode, an idle tone with `Unread` evaluating true displays the green unread dot, while active tones (`Running`, `Waiting`, `Interrupting`, `Agents`, `Hibernated`, `Offline`, `Error`, `Unknown`) retain their primary dot while `session.ProgramTag` stays green.
- Static non-positive `count` on `WorkerBadge`/`RunningBadge`/`ShellBadge` or a `nil` `kind` getter on `RuntimeTag` returns a zero `ui.Element{}`; pass a `func() int` getter (such as a signal or memo getter) or a non-nil `kind` getter when the badge should appear and hide dynamically.
- `session.DotMinimal` keeps a fixed slot for activity, attention, errors and reconnecting. Resting rows are blank. Pair the dot with an independent unread cue such as `session.ProgramTag`.
- Accessible labels and tooltips keep the exact state. `theme.WithReducedMotion` and system reduced motion make animated marks static. `StatusDot` repaints when an asynchronous tone getter first resolves, including when motion is paused.

## Related & Next Hop

- Hierarchical project, worktree, and session rows: [project-navigation.md](project-navigation.md)
- Semantic status colors and theme tokens: [theme-and-tokens.md](../theme-and-tokens.md)
