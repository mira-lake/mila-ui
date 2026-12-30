# Session status standard

`github.com/mira-lake/mila-ui/x/session` provides session status indicators,
runtime-kind tags, and navigation micro-badges. Packages under `x/*` are
experimental, are not covered by the stable `ui/*` v1 compatibility commitment,
and may change as domain patterns evolve. Find **AI Agents & Sessions → Session Status → Session-01** for the nine
session marks and separate queue pause indicator, and **Session-02**
for compact runtime-kind tags and navigation micro-badges. Application
observations remain host-owned.

Example imports for this page (`x/session` is an experimental `x/*` package):

```go
import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/session"
)
```

```go
observedTone := ui.NewSignal(session.Idle)
hasUnread := ui.NewSignal(false)
queuePaused := ui.NewSignal(false)

session.ProgramTag("Editor", hasUnread)
session.StatusDot(observedTone.Get, session.StatusOptions{
	Unread:           hasUnread.Get,
	QueuePaused:      queuePaused.Get,
	ReservePauseSlot: true,
})
ui.Text(func() string { return session.StatusText(observedTone.Get()) })
```

| Supplied tone | Default visual meaning |
| --- | --- |
| `session.Running` | Blue, gently breathing: executing |
| `session.Waiting` | Steady amber: a question/approval needs attention; execution may continue |
| `session.Interrupting` | Deprecated. Uses the running mark with a distinct interruption-pending description |
| `session.Agents` | Purple: main session idle with known running subagents |
| `session.Unread` | Green: idle with unread replies |
| `session.Idle` | Gray: idle, round finished or interrupted |
| `session.Hibernated` | Dashed neutral ring: idle and hibernated, resumable on open |
| `session.Offline` | Solid hollow neutral ring: confirmed released or not started |
| `session.Error` | Red: a known execution error |
| `session.Unknown` | Neutral spinning arc (static open arc under reduced motion): reconnecting or execution status awaiting confirmation |

Use `session.Offline` for a confirmed release or a session that has yet to
start. Use `session.Unknown` while the connection is unverified. `session.Hibernated` represents an idle hibernated session that can resume
when opened. Empty or unrecognized tones display `session.Unknown`. In full mode an idle
tone with `Unread` returning `true` (for example `Unread: prop.True` or `hasUnread.Get`) uses the green dot. Active, waiting, interrupting,
subagent, hibernated, released, error and unknown marks retain their primary
meaning while the program tag can independently stay green. `session.Unread` is
also accepted as the earlier explicit idle/unread observation.

`QueuePaused` is orthogonal to every primary tone and renders two amber
vertical pause bars beside the primary mark without obscuring it. When
`QueuePaused` or `ReservePauseSlot` is true, `session.StatusDot` uses a fixed
28×14 DIP slot with the primary mark centered. Set `ReservePauseSlot` on
every row to keep the marks aligned when `QueuePaused` changes. Without
either flag, the slot stays 12×14 DIP.

Use `session.StatusOptions.Semantics` to select `session.DotFull` (the default)
or `session.DotMinimal`. The existing name `session.DotFocused` is an alias for
`session.DotMinimal`. Both modes keep exact accessible labels and tooltips.
`session.StatusOptions.Saturation` controls dot color independently of pill
tinting and accepts `session.DotStandard` (the default), `session.DotSoft`
or `session.DotMonochrome`.

`session.DotMinimal` keeps the slot empty for idle, hibernated, released and
unstarted sessions. Pair it with `session.ProgramTag` or another independent
unread cue. A neutral dot indicates a running session or subagent, a ring
requests attention and a rounded square signals an error. Reconnecting arcs
and queue pause bars stay visible. Reduced motion holds the dot still.

`session.UnreadInk(tok, saturation)` matches leading unread accents to the
chosen dot saturation mode (alongside `session.UnreadColor(tok)`), falling back
to active window scoped tokens when `tok` is `nil`.

`session.ProgramTag` is neutral unless the host explicitly supplies unread. Neutral
does not assert an unavailable read receipt. `session.StatusOptions.Label` can
provide the host's exact description; the default is localized and automatically
retains unread and queue-paused suffixes in the accessible name and tooltip.
Keep `session.Running` until the executor confirms an interruption.
Reduced motion holds the running dot still and shows a static open arc for unknown.

The host supplies the actual program identity, never a title-derived guess.
Selecting a conversation does not clear unread. A product acknowledges reading
only after the newest content is actually read; a rendered row, hover,
selection or elapsed animation is not a receipt.

Motion for running, interrupt-pending and unknown marks is paint-only,
with frame requests governed by the motion policy.
Hidden and offscreen marks schedule no animation. Both
`theme.WithReducedMotion` and native system preferences disable
movement. Motion never advances execution or confirms an outcome.

## Runtime kinds and navigation badges

Find **AI Agents & Sessions → Session Status → Session-02** for compact 18-DIP
navigation badges that pair with `session.StatusDot` and `session.ProgramTag`:

```go
session.WorktreeBadge("feat/session-nav", session.WorktreeOptions{})
session.RuntimeTag(func() session.RuntimeKind { return session.RuntimeAgent }, session.RuntimeOptions{})
session.RuntimeTag(func() session.RuntimeKind { return session.RuntimeShell }, session.RuntimeOptions{Profile: prop.Str("zsh")})
session.WorkerBadge(3, session.WorkerBadgeOptions{Tone: func() session.WorkerBadgeTone { return session.WorkerActive }})
session.WorkerBadge(12, session.WorkerBadgeOptions{Tone: func() session.WorkerBadgeTone { return session.WorkerFamily }})
session.RunningBadge(4, session.RunningBadgeOptions{})
session.ShellBadge(2, session.ShellBadgeOptions{})
```

- `session.RuntimeTag` renders uniform 18-DIP chips for `session.RuntimeAgent` (`Agent`),
  `session.RuntimeCLI` (`CLI`), `session.RuntimeExec` (`Exec`) and `session.RuntimeShell` (the
  host-supplied short profile name such as `zsh`, `pwsh`, `cmd` or `bash`,
  falling back to `Shell`). Display text uses universal English terminology
  across locales. A nil `kind` getter returns a zero `ui.Element`; an empty or
  unrecognized dynamic kind hides the tag with zero layout footprint until recognized.
- `session.WorkerBadge` distinguishes `session.WorkerActive` (purple dot and
  active subagent count) from `session.WorkerFamily` (neutral network
  icon and cumulative total subagent count).
- `session.RunningBadge` renders an 18-DIP-tall badge with a blue dot and
  running-session count for a collapsed worktree or group row.
- `session.ShellBadge` renders an 18-DIP-tall neutral badge with a terminal glyph
  and a count of active short-lived shells.
- `session.WorktreeBadge` renders an 18×18 DIP icon-only micro-badge with zero
  visible text and a localized accessible name and tooltip that optionally
  includes `branch`.

All three count badges take `prop.IntValue` (`int | func() int`) and return a
zero `ui.Element` for non-positive static counts. Pass a `func() int` getter
(such as a signal's `Get`) to bind a changing count: the badge hides while the
count is non-positive and reappears when the count becomes positive.
Counts above `Max` display `<Max>+` (by default, `99+`). The accessible name and
tooltip report the exact count by default. A custom `Label` replaces both.

The `Tint` option (`func() theme.Tint`) on runtime, worker and running-session badges inherits the current appearance’s default tint (40% by default). Pass `func() theme.Tint { return theme.TintPercent(0) }` for neutral or `func() theme.Tint { return theme.TintPercent(100) }` for full color.

Session marks and badges support compact conversation navigation.
Detailed tasks, requests, native Working indicators and authoritative outcomes
retain their own components and facts. No application session protocol or
backend collector is included in this standard.

See [Status Indicator](status-indicator.md) for single-task progress, [Activity Indicator](particle-orb.md) for ongoing activity visuals, and [Working](working-state.md) for work phases and readings, which remain separate from this session lifecycle standard.

## Collaboration vocabulary and hover card

`x/session` also exports four shared collaboration metadata enums and the typed hover-card body consumed by both `x/threadpanel` and `x/sessioncanvas`:

- `session.CollabRelation`: `session.CollabRelationParent`, `session.CollabRelationCurrent`, `session.CollabRelationSibling`, `session.CollabRelationChildSession`, `session.CollabRelationSubagent`
- `session.CollabSubscription`: `session.CollabSubscriptionSubscribed`, `session.CollabSubscriptionUnwatched`
- `session.CollabDeliveryMode`: `session.CollabDeliveryQueued`, `session.CollabDeliveryImmediate`
- `session.CollabOrigin`: `session.CollabOriginFresh`, `session.CollabOriginFork`, `session.CollabOriginCrossModelFork`
- `session.CollabHoverCard` with `session.CollabHoverData`: shared collaboration hover-card body rendering a typed `session.StatusDot` or settled check icon alongside localized metadata fields

[Implementation](../../x/session)
