# Session status standard

Find **AI Agents & Sessions → Session Status → SessionStatus-01** for the ten-tone
reference with orthogonal queue-pause presentation, and **SessionStatus-02**
for compact runtime-kind tags and navigation micro-badges. Application
observations remain host-owned.

Example imports for this page:

```go
import (
    "github.com/egoist/mygo/ui"
    "github.com/mira-lake/mila-ui/ui/status"
)
```

```go
// Program identity, unread and queue pause are independent of execution.
status.SessionProgramTag(c, "Codex", hasUnread)
status.SessionStatusDot(c, status.SessionStatusOptions{
    Tone:             observedTone,
    Unread:           hasUnread,
    QueuePaused:      queuePaused,
    ReservePauseSlot: true,
})
ui.Text(c, status.SessionStatusText(c, observedTone))
```

| Supplied tone | Visual meaning |
| --- | --- |
| `SessionRunning` | Blue, gently breathing: executing |
| `SessionWaiting` | Steady amber: a question/approval needs attention; execution may continue |
| `SessionInterrupting` | Breathing amber ring/core: interruption awaiting confirmation |
| `SessionAgents` | Purple: main session idle with known running subtasks |
| `SessionUnread` | Green: idle with unread replies |
| `SessionIdle` | Gray: idle, round finished or interrupted |
| `SessionHibernated` | Dashed neutral ring: idle and hibernated, resumable on open |
| `SessionOffline` | Solid hollow neutral ring: confirmed released or not started |
| `SessionError` | Red: a known execution error |
| `SessionUnknown` | Neutral spinning arc (static open arc under reduced motion): reconnecting or execution status awaiting confirmation |

The original `SessionOffline` value remains compatible; it represents a
confirmed released or not-started session rather than an unverified connection
loss. `SessionHibernated` represents an idle hibernated session that can resume
when opened. Empty or unrecognized tones display `SessionUnknown`. A known idle
tone with `Unread: true` uses the green dot; active, waiting, interrupting,
subtask, hibernated, released, error and unknown marks retain their primary
meaning while the program tag can independently stay green. `SessionUnread` is
also accepted as the earlier explicit idle/unread observation.

`QueuePaused` is orthogonal to every primary tone and renders two amber
vertical pause bars beside the primary mark without obscuring it. When
`QueuePaused` or `ReservePauseSlot` is true, `SessionStatusDot` uses a fixed
28×14 DIP slot with the primary mark locked at horizontal center so toggling
`QueuePaused` causes zero horizontal shift across a list. Without either flag,
the slot stays 12×14 DIP.

`SessionStatusOptions.Semantics` (`SessionDotFull` default vs
`SessionDotFocused`) and `SessionStatusOptions.Saturation`
(`SessionDotStandard` default, `SessionDotSoft`, `SessionDotMonochrome`) tune
status-dot visual density independently of pill badge tinting. `SessionDotFocused`
keeps active, attention, unread, error, and reconnecting signals distinct while
quieting idle, hibernated and offline marks while preserving their accessible
labels. The offline mark keeps its hollow outline.
`SessionUnreadInk(theme, saturation)` and `SessionUnreadInkForTokens(tok, saturation)` match leading unread accents to the
chosen dot saturation mode (alongside `SessionUnreadColor` and `SessionUnreadColorForTokens`).

`SessionProgramTag` is neutral unless the host explicitly supplies unread. Neutral
does not assert an unavailable read receipt. `SessionStatusOptions.Label` can
provide the host's exact description; the default is localized and automatically
retains unread and queue-paused suffixes in the accessible name and tooltip.
Text and shape support the colors, including a static amber ring/core for
interrupt-pending and a static open arc for unknown under reduced motion.

The host supplies the actual program identity, never a title-derived guess.
Selecting a conversation does not clear unread. A product acknowledges reading
only after the newest content is actually read; a rendered row, hover,
selection or elapsed animation is not a receipt.

Motion for running, interrupt-pending and unknown marks is paint-only,
requesting 30 fps with no timer, polling, goroutine or per-frame view rebuild.
Hidden and offscreen marks schedule no animation. Both
`SessionStatusOptions.ReduceMotion` and native system preferences disable
movement. Motion never advances execution or confirms an outcome.

## Runtime kinds and navigation badges

Find **AI Agents & Sessions → Session Status → SessionStatus-02** for compact 18-DIP
navigation badges that pair with `SessionStatusDot` and `SessionProgramTag`:

```go
status.SessionWorktreeBadge(c, status.SessionWorktreeOptions{Branch: "feat/session-nav"})
status.SessionRuntimeTag(c, status.SessionRuntimeOptions{Kind: status.RuntimeAgent})
status.SessionRuntimeTag(c, status.SessionRuntimeOptions{Kind: status.RuntimeShell, Profile: "zsh"})
status.SessionWorkerBadge(c, status.SessionWorkerBadgeOptions{Count: 3, Tone: status.SessionWorkerActive})
status.SessionWorkerBadge(c, status.SessionWorkerBadgeOptions{Count: 12, Tone: status.SessionWorkerFamily})
status.SessionRunningBadge(c, status.SessionRunningBadgeOptions{Count: 4})
status.SessionShellBadge(c, status.SessionShellBadgeOptions{Count: 2})
```

- `SessionRuntimeTag` renders uniform 18-DIP chips for `RuntimeAgent` (`Agent`),
  `RuntimeCLI` (`CLI`), `RuntimeExec` (`Exec`) and `RuntimeShell` (the
  host-supplied short profile name such as `zsh`, `pwsh`, `cmd` or `bash`,
  falling back to `Shell`). Display text uses universal English terminology
  across locales. Empty or unrecognized kinds return a zero `ui.Element`.
- `SessionWorkerBadge` distinguishes `SessionWorkerActive` (purple dot and
  active unsettled worker count) from `SessionWorkerFamily` (neutral network
  icon and cumulative family total).
- `SessionRunningBadge` renders an 18-DIP-tall badge with a blue dot and
  running-session count for a collapsed worktree or group row.
- `SessionShellBadge` renders an 18-DIP-tall neutral badge with a terminal glyph
  and a count of active short-lived shells.
- `SessionWorktreeBadge` renders an 18×18 DIP icon-only micro-badge with zero
  visible text and a localized accessible name and tooltip that optionally
  includes `Branch`.

All three count badges return a zero `ui.Element` for non-positive counts.
Counts above `Max` display `<Max>+` (by default, `99+`). The accessible name and
tooltip report the exact count by default. A custom `Label` replaces both.

The `Tint` option on runtime, worker and running-session badges inherits the current appearance’s default tint (40% by default). Use `theme.TintPercent(0)` for neutral or `theme.TintPercent(100)` for full color.

The ten tones and navigation badges describe compact conversation navigation.
Detailed tasks, requests, native Working indicators and authoritative outcomes
retain their own components and facts. No application session protocol or
backend collector is included in this standard.

See [Status Indicator](status-indicator.md) for single-task progress, [Activity Indicator](particle-orb.md) for ongoing activity visuals, and [Working](working-state.md) for work phases and readings, which remain separate from this session lifecycle standard.

[Implementation](../../ui/status)
