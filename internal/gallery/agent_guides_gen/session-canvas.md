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
- Canvases & replies: `sessioncanvas.Canvas(state, o)` (`State`, `Options` with `BodyPaddingX`/`BodyPaddingTop`/`BodyPaddingBottom` and `LeftRailTop`/`LeftRailLeft`/`LeftRailMinWidth`/`LeftRailClearance` defaulting to `DefaultLeftRail*` when `<= 0`), `sessioncanvas.ListCanvas(state, items, key, row, o)` (`State.ScrollToRow`, `State.ScrollToRowEnd`, `State.FollowLatest`, `State.AtEnd`, `State.ScrollBounds`, `State.DismissTransient`, `State.Refresh`), `sessioncanvas.Reply(state, source, o)` (`ReplyOptions` with `Streaming`, `CodeStyle`, `Metadata`, `FileLinks`, `Flow`, `TranslationLabels`).
- Translation: `sessioncanvas.TranslationToggle(o)` (`TranslationToggleOptions`, `TranslationToggleLabels`, `TranslationView`: `TranslationViewTranslated`, `TranslationViewOriginal`). Bind `TranslatedSource`, `TranslationReady`, `TranslationView`, and `OnTranslationViewChange` on `ReplyOptions` for post-stream translation. Set `HideTranslationAction` when providing an external toggle.
- Companion & chrome: `sessioncanvas.CompanionPane(state, o)` (`CompanionState`, `CompanionPrefs`, `CompanionOptions` with `RightInset`/`TopInset`/`StackTop`/`BottomMargin`/`DockMinWidth`/`OverlayWidth` defaulting to `CompanionDefault*` when `<= 0`, `CompanionCard`, `CompanionLabels`, `CompanionMetrics`, `ResolveCompanionMetrics`, `CompanionDefaultWidth`..`CompanionDefaultOverlayWidth`), `sessioncanvas.EnvironmentCard(expanded, o)` (`EnvironmentCardOptions` with `ExtraItems`, `EnvironmentCardLabels`), `sessioncanvas.CompanionCollabCard(expanded, workers, o)` (`WorkerItem`, `CompanionCollabCardOptions` with `TotalWorkers`, `HoverScope`, `OnOpenPanel`, `OnClickWorker`, `CompanionCollabCardLabels`), `sessioncanvas.CompanionPlanCard(expanded, items, o)` (`CompanionPlanCardOptions`, `CompanionPlanCardLabels`), `sessioncanvas.EnvFooter(o)` (`EnvFooterOptions` with `NodeIcon`/`ProjectIcon`/`BranchIcon` overrides), `sessioncanvas.EnvRestoreButton(o)` (`EnvRestoreOptions`), `sessioncanvas.CachePolicyControl(state, o)` (`CachePolicyState`, `CachePolicyOptions`, `CachePolicyLabels`, `CachePolicyMode`, `CachePolicyOff`, `CachePolicyAutoCompact`, `CachePolicyKeepWarm`).
- Launch dissolve: `sessioncanvas.LaunchCanvas(state, o)` (`LaunchState`, `LaunchCanvasOptions` with `[4]float32` `DockPadding`, `LaunchMode`, `LaunchModeChat`, `LaunchModeCLI`, `LaunchCanvasDefaultMaxWidth`).
- Forms: no standalone Gallery form; composed directly in session workspaces and launch views.

## State, Identity & Host Ownership

- Retain one `State`, `CompanionState`, or `CachePolicyState` per mounted session and window and call `Refresh()` on the UI thread after direct edits to retained fields; retain one `LaunchState` per launch view (it has no `Refresh`).
- No public `Close()`. Call `DismissTransient()` on `State`, `CompanionState`, and `CachePolicyState` when switching sessions or hiding the canvas, and call `LaunchState.Reset()` to re-arm a launch transition (unmounting `LaunchCanvas` also clears it).
- Zero-value `CompanionPrefs` marshals to `{}`; bind `CompanionOptions.Prefs` and `CompanionOptions.OnPrefsChange` for persistence, and pass `ui.ListValue` / `prop.Text` / `prop.Bool` / getter fields for live updates without rebuilding.

## Key Contracts & Pitfalls

- `ListCanvas` requires unique stable integer keys; `Options.ExpandBody` widens only the reading track while keeping `BottomDock` centered within `MaxWidth`, and `FullBleed` is ignored by `ListCanvas`.
- In `Reply`, pass `nil` reader state with one retained `*markdown.FlowLayout` per reply in virtual lists, or retain a `*markdown.State` per reply and call `Reset()` on retirement.
- In `LaunchModeChat` and `LaunchModeCLI`, `LaunchCanvasOptions.Active` (`prop.Bool`) `false -> true` mounts `SessionView` at fill bounds while the launch overlay fades upward and unmounts; initial `true` skips `OnTransitionEnd`, and reduced motion settles immediately.
- `CompanionCollabCard` uses `session.CollabRelation`, `session.CollabSubscription`, `session.CollabDeliveryMode`, and `session.CollabOrigin` from `x/session` and matches `threadpanel.CollaborationPanel` hover metadata semantics.
- `EnvFooter` hides to zero layout footprint when `Node`, `Project`, and `Branch` are all empty; pair `OnHide` with `EnvRestoreButton` in the workspace header.

## Related & Next Hop

- Session status dots and shared collaboration enums: [session-status.md](session-status.md)
- Thread overview, Git, artifacts, and collaboration panels: [thread-info.md](thread-info.md)
- Workspace file browser and diff panels: [file-panel.md](file-panel.md), [changes-panel.md](changes-panel.md)
