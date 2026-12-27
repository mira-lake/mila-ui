# Session Canvas (`x/sessioncanvas`)

`github.com/mira-lake/mila-ui/x/sessioncanvas` provides the session reading canvas, virtualized transcript canvas, inline streaming reply, launch dissolve canvas, floating dual-mode companion pane with built-in cards, environment footer, and cache policy control. Packages under `x/*` are experimental, are not covered by the stable `ui/*` v1 compatibility commitment, and may change as domain patterns evolve.

## Core components

- **`sessioncanvas.Canvas` & `sessioncanvas.ListCanvas`**: mechanism-agnostic primary session canvas hosting a full-width scrollable reading track (or `Options.FullBleed` custom viewport), an aligned `Options.BottomDock`, an auto-hiding top-left `Options.LeftRail`, a jump-to-latest button (`Options.LatestLabel`), and an integrated top-right dual-mode `CompanionPane`. `ListCanvas` replaces `Body` with a virtual variable-height transcript keyed by stable integer row IDs; `State` exposes `ScrollToRow`, `ScrollToRowEnd`, `FollowLatest`, `AtEnd`, `ScrollBounds`, `DismissTransient`, and `Refresh`. `Options.ExpandBody` widens only the reading track while keeping `BottomDock` centered within `MaxWidth` (`DefaultMaxWidth`).
- **`sessioncanvas.Reply`**: full-width inline Markdown response built on `speechbubble.Bubble` and `markdown.Reader` with `ReplyOptions.Streaming`, `ReplyOptions.CodeStyle`, `ReplyOptions.Metadata`, `ReplyOptions.FileLinks`, and `ReplyOptions.Flow`. Pass `nil` for a row-local reader with one `*markdown.FlowLayout` per reply, or retain a `*markdown.State` per reply and call `Reset()` on retirement.
- Place **`sessioncanvas.TranslationToggle`** beside `CachePolicyControl` in `CompanionOptions.LeadingActions`. The switch uses the `button.Compact` size (24 DIP). Bind `View` and `OnChange` to the session default. Each reply can override that default through `ReplyOptions.TranslationView` and `OnTranslationViewChange`. Supply `TranslatedSource` and `TranslationReady` to enable switching once streaming ends. The reply toggle is pressed when the translation is visible. Set `HideTranslationAction: true` to provide a separate turn footer toggle.
- **`sessioncanvas.LaunchCanvas`**: full-bleed `backdrop.Hexagon` behind a centered launch stack (`Header`, `Title`, `ContextBar`, `Composer`, `Notice`, `Footer`) supporting `LaunchModeChat` and `LaunchModeCLI`. When `LaunchCanvasOptions.Active` transitions from `false` to `true`, `SessionView` mounts immediately at fill bounds while the launch surface dissolves upward and unmounts cleanly, invoking `OnTransitionEnd` once (or settling immediately under reduced motion).
- **`sessioncanvas.CompanionPane` & cards**: floating top-right capsule bar (`LeadingActions`, layers toggle, settings button) paired with a docked card stack at wide widths (`CompanionDefaultDockMinWidth`) and an anchored overlay popover when narrow or globally disabled (`CompanionPrefs.GlobalDisabled`). Built-in cards include `EnvironmentCard`, `CompanionCollabCard` (using `WorkerItem` and shared `session.CollabRelation`, `session.CollabSubscription`, `session.CollabDeliveryMode`, `session.CollabOrigin` enums), and `CompanionPlanCard` (using `todo.Item`).
- **`sessioncanvas.EnvFooter`, `sessioncanvas.EnvRestoreButton`, & `sessioncanvas.CachePolicyControl`**: quiet single-line execution environment bar (`Node`, `Project`, `Branch`, optional `OnHide` paired with `EnvRestoreButton`) and a compact split toggle for `CachePolicyOff`, `CachePolicyAutoCompact`, and `CachePolicyKeepWarm`.

## Ownership and lifecycle

Retain one `State`, `CompanionState`, `CachePolicyState`, or `LaunchState` per mounted session and window. None of these types declare a public `Close()` method:

- Call `DismissTransient()` on `State`, `CompanionState`, and `CachePolicyState` when switching sessions or hiding the canvas.
- Call `LaunchState.Reset()` to clear transition progress and re-arm a launch cycle; unmounting `LaunchCanvas` also resets its state.
- Call `Refresh()` on the UI thread after direct mutations to retained state fields.
- Zero-value `CompanionPrefs` marshals to `{}`; bind `CompanionOptions.Prefs` and `CompanionOptions.OnPrefsChange` for persistence.

## Public controls composed

| Responsibility | Controls | Guide |
| --- | --- | --- |
| Inline response & markdown | `speechbubble.Bubble`, `markdown.Reader` | [Speech bubble](speech-bubble.md), [Markdown reader](markdown-reader.md) |
| Launch backdrop | `backdrop.Hexagon` | [Backdrop](backdrop.md) |
| Companion cards & plan | `card.ExpandableCard`, `descriptions.Descriptions`, `progressring.Ring`, `todo.List` | [Expandable card](expandable-card.md), [Descriptions](descriptions.md), [Progress ring](progress-ring.md), [Todo](todo.md) |
| Session status & hover details | `session.StatusDot`, `session.RuntimeTag`, `hovercard.HoverCard`, `reorderlist.List`, `surface.PopoverWith` | [Session status](session-status.md), [Hover card](hover-card.md), [Reorderable list](reorderable-list.md), [Surface](surface.md) |

## Implementation

- Public package: [x/sessioncanvas](../../x/sessioncanvas/doc.go) (`doc.go`, `canvas.go`, `list.go`, `reply.go`, `env_footer.go`, `launch_canvas.go`, `companion.go`, `companion_cards.go`, `companion_config.go`, `cache_policy.go`, `translation_toggle.go`)
- Black-box tests: [tests/x/sessioncanvas](../../tests/x/sessioncanvas/session_canvas_test.go)
- Standalone examples: [examples/sessioncanvas](../../examples/sessioncanvas/sessioncanvas.go)
