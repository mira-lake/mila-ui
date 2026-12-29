---
packages: ["x/sessioncanvas"]
---

# Session Canvas (`x/sessioncanvas`)

Experimental session reading canvases (`Canvas`, `ListCanvas`), inline streaming reply (`Reply`), launch dissolve canvas (`LaunchCanvas`), floating dual-mode companion pane (`CompanionPane`, `EnvironmentCard`, `CompanionCollabCard`, `CompanionPlanCard`), environment footer (`EnvFooter`, `EnvRestoreButton`), and cache policy split control (`CachePolicyControl`).

## Use / Do Not Use

- Use `sessioncanvas.Canvas` or `sessioncanvas.ListCanvas` with `sessioncanvas.Reply`, `sessioncanvas.CompanionPane`, `sessioncanvas.EnvFooter`, and `sessioncanvas.CachePolicyControl` for primary session workspaces.
- Use `sessioncanvas.LaunchCanvas` when transitioning from a resting `backdrop.Hexagon` launch stack into an active `SessionView`.
- Do not use `x/sessioncanvas` for inspector sidebar panels; use `x/threadpanel` ([thread-info.md](thread-info.md)), `x/filepanel` ([file-panel.md](file-panel.md)), or `x/changespanel` ([changes-panel.md](changes-panel.md)).

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/x/sessioncanvas` (experimental `x/*` package; pair with `x/session` for collaboration enums and `x/todo` for plan items).
- Canvases & replies: `sessioncanvas.Canvas(state, o)` (`State`, `Options` with `BodyPaddingX`/`BodyPaddingTop`/`BodyPaddingBottom` and `LeftRailTop`/`LeftRailLeft`/`LeftRailMinWidth`/`LeftRailClearance`, defaulting via `DefaultLeftRailTop`/`DefaultLeftRailLeft`/`DefaultLeftRailMinWidth`/`DefaultLeftRailClearance`), `sessioncanvas.ListCanvas(state, items, key, row, o)` (`State.ScrollToRow`, `State.ScrollToRowEnd`, `State.FollowLatest`, `State.AtEnd`, `State.ScrollBounds`, `State.DismissTransient`, `State.Refresh`), `sessioncanvas.Reply(state, source, o)` (`ReplyOptions` with `Streaming`, `CodeStyle`, `Metadata`, `FileLinks`, `Flow`, `TranslationLabels`).
- Translation: `sessioncanvas.TranslationToggle(o)` (`TranslationToggleOptions`, `TranslationToggleLabels`, `TranslationView`: `TranslationViewTranslated`, `TranslationViewOriginal`). Bind `TranslatedSource`, `TranslationReady`, `TranslationView`, and `OnTranslationViewChange` on `ReplyOptions` for post-stream translation; set `HideTranslationAction` for an external toggle.
- Companion & chrome: `sessioncanvas.CompanionPane(state, o)` (`CompanionState`, `CompanionPrefs`, `CompanionOptions` with `RightInset`/`TopInset`/`StackTop`/`BottomMargin`/`DockMinWidth`/`OverlayWidth` defaulting via `CompanionDefaultRightInset`/`CompanionDefaultTopInset`/`CompanionDefaultStackTop`/`CompanionDefaultBottomMargin`/`CompanionDefaultDockMinWidth`/`CompanionDefaultOverlayWidth`, `CompanionCard`, `CompanionLabels`, `CompanionMetrics`, `ResolveCompanionMetrics`, `CompanionDefaultWidth`), `sessioncanvas.EnvironmentCard(expanded, o)` (`EnvironmentCardOptions` with `ExtraItems`, `EnvironmentCardLabels`), `sessioncanvas.CompanionCollabCard(expanded, workers, o)` (`WorkerItem`, `CompanionCollabCardOptions`: header badge prefers active count, positive `TotalWorkers`, then deduplicated rows; nil `HoverScope` uses a card-local scope; nil `OnOpenPanel` hides drill-down; clicks try `WorkerItem.OnClick`, `OnClickWorker` when `ID != ""`, then `OnOpenPanel`), `sessioncanvas.CompanionPlanCard(expanded, items, o)`, `sessioncanvas.EnvFooter(o)` (`NodeIcon`/`ProjectIcon`/`BranchIcon`), `sessioncanvas.EnvRestoreButton(o)`, `sessioncanvas.CachePolicyControl(state, o)` (`CachePolicyOff`/`AutoCompact`/`KeepWarm`).
- Launch dissolve: `sessioncanvas.LaunchCanvas(state, o)` (`LaunchState`, `LaunchCanvasOptions` with `[4]float32` `DockPadding` defaulting to `theme.SpaceSection`, `LaunchModeChat`, `LaunchModeCLI`, `LaunchCanvasDefaultMaxWidth`).
- Forms: no standalone Gallery form; composed directly in session workspaces.

## State, Identity & Host Ownership

- Retain one `State`, `CompanionState`, or `CachePolicyState` per session/window; call `Refresh()` on the UI thread after direct edits to retained companion fields (`State.Scroll` binds at mount only; remount to replace). Retain one `LaunchState` per launch view.
- No public `Close()`. Call `DismissTransient()` on `State`, `CompanionState`, and `CachePolicyState` when switching sessions or hiding; call `LaunchState.Reset()` to re-arm.
- `CompanionPrefs.Normalize(cards)` keeps user choices (zero marshals to `{}`). Bind `CompanionOptions.Prefs` and `CompanionOptions.OnPrefsChange` for persistence; use `ui.ListValue` / `prop.Text` / `prop.Bool` / getters for live updates.

## Key Contracts & Pitfalls

- `ListCanvas` requires unique stable integer keys; `Options.ExpandBody` widens only the reading track while keeping `BottomDock` centered within `MaxWidth`, and `FullBleed` is ignored. Embedded `Canvas`/`ListCanvas` mount `CompanionPane` (and `CompanionOptions.LeadingActions`) only when `CompanionOptions.Cards` is non-empty; mount standalone `CompanionPane` when no cards exist.
- In `Reply`, pass `nil` reader state with one retained `*markdown.FlowLayout` per reply in virtual lists, or retain `*markdown.State` per reply and call `Reset()` on retirement.
- In `LaunchModeChat` and `LaunchModeCLI`, `LaunchCanvasOptions.Active` (`prop.Bool`) `false -> true` mounts `SessionView` at fill bounds while the launch overlay fades and unmounts; initial `true` skips `OnTransitionEnd`, and reduced motion settles immediately.
- `CompanionCollabCard` uses `session.CollabRelation`, `session.CollabSubscription`, `session.CollabDeliveryMode`, and `session.CollabOrigin` from `x/session` and matches `threadpanel.CollaborationPanel` hover metadata semantics.
- `EnvFooter` hides to zero layout footprint when `Node`, `Project`, and `Branch` are all empty; pair `OnHide` with `EnvRestoreButton` in the workspace header.

## Related & Next Hop

- Session status dots and shared collaboration enums: [session-status.md](session-status.md)
- Thread overview, Git, artifacts, and collaboration panels: [thread-info.md](thread-info.md)
- Workspace file browser and diff panels: [file-panel.md](file-panel.md), [changes-panel.md](changes-panel.md)
