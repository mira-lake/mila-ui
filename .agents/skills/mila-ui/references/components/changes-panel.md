---
packages: ["x/changespanel"]
---

# Changes Panel (`x/changespanel`)

Experimental continuous multi-file diff review panel and standalone single-file diff tab view (`ChangesPanel-01`).

## Use / Do Not Use

- Review multi-file diffs across uncommitted, branch, turn, or commit scopes with staging, viewed tracking, inline review notes, and a resizable file index, or mount a promoted single-file diff tab.
- Use `x/turnchanges.Card` ([turn-changes.md](turn-changes.md)) for inline per-turn summaries inside a transcript, or `ui/diffviewer.DiffViewer` when the host supplies its own header and file list.
- Hosts own Git staging, reverts, review note storage, and snapshots.
- Never retain `*ui.Context` or `ui.Element` in callbacks or share state across windows.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/x/changespanel` (experimental `x/*` package, zero `x/*` dependencies).
- `changespanel.Panel(state, data, o)` (`ChangesPanel-01`): `*ui.Signal[*Data]`, `State` (`IsViewed`, `SetViewed`, `ReviewedCount`, `IsExpanded`, `SetExpanded`, `ExpandAll`, `CollapseAll`, `Refresh`), `Prefs` (`ListMode`, `HideTests`, `DisableNoiseGrouping`, `IgnoreWhitespace`, `WrapLines`, `SplitMode`, `IndexClosed`, `IndexWidth`, `IndexPosition`, `SeparateNoiseFiles`, `EffectiveSplitMode`, `EffectiveIndexPosition`, `Clone`), `IndexPosition` (`IndexRight`, `IndexLeft`), `DiffSplitPreference` (`DiffSplitUnified`, `DiffSplitSideBySide`), `Data` (`RootPath`, `Scope`, `ScopeOptions`, `Files`, `Notes`, `AllowStaging`), `Scope` (`ScopeUncommitted`, `ScopeBranch`, `ScopeTurn`, `ScopeCommit`), `File`, `FileKind` (`FileModified`, `FileAdded`, `FileDeleted`, `FileRenamed`, `FileBinary`), `SelectionRef`, `ReviewNote`, `Options` (`Label` `prop.Text`, `Expanded` `prop.Bool`, `Prefs`, `OnPrefsChange`, `OnToggleExpand`, `OnScopeChange`, `OnSelectFile`, `OnViewedChange`, `OnStageFile`, `OnUnstageFile`, `OnRevertFile`, `OnOpenInWorkspace`, `OnOpenFileInTab`, `OnOpenExternal`, `OnAttachToChat`, `OnAddNote`, `OnSendNoteNow`, `OnEditNote`, `OnDeleteNote`, `OnSendNotes`).
- `changespanel.DiffView(state, file, o)`: standalone diff tab taking `*ui.Signal[*File]`, `DiffViewState` (`Refresh`), `DiffViewOptions` (`ScopeKey`, `MissingPath` `prop.Text`, `SplitThreshold`).

## State, Identity & Host Ownership

- One zero-value `State` or `DiffViewState` per view and window. Nil panics. Key siblings.
- Publish immutable `*ui.Signal[*Data]` or `*ui.Signal[*File]` with static options. Call `Refresh()` on the UI thread after direct state edits.
- Neither `State` nor `DiffViewState` defines `Close()` or `Reset()`. Use `Element.Disabled`, `theme.WithReducedMotion`, or `motion.Adopt`.
- Zero-value `Prefs` marshals to `{}`. Bind `Prefs` and `OnPrefsChange`; the index splitter commits on release, double-click reset, or keyboard step.

## Key Contracts & Pitfalls

- `Panel` starts collapsed and unified. Set `Prefs.SplitMode` to `DiffSplitSideBySide` for split view (needs `>= 520` DIP stream width; falls back temporarily without overwriting `Prefs.SplitMode`).
- The docked file index appears at `>= 620` DIP, resizes within `[180, min(360, w-220)]`, and resets to `220` on double-click. Narrow panels keep the menu, quick-jump (`Cmd/Ctrl+P`), and shorten reviewed progress to `N/M`.
- Use stable IDs unique across scopes. In `changespanel.Options.OnEditNote`, look up the ID across scopes and publish a new snapshot changing only `Body`. Done, Escape, Ctrl/Cmd+Enter, starting another edit or draft, hiding or folding the file, switching scopes, unmounting, sending and copying all notes save a changed, nonblank body once. The scope may already have changed. Repeating the original body keeps the edit pending. To reject it, publish a different body or remove and restore the note in separate snapshots. Escape keeps a nonempty new draft and returns focus to the diff.
- Keep `changespanel.ReviewNote.Revision` and `changespanel.ReviewNote.Snippet` with each queued comment. The panel quotes up to 4096 UTF-8 bytes from the selected side. Missing fields are filled on send from the first matching snapshot when available. Changed content leaves the original note in the tray.
- `State.IsViewed` binds to `File.Revision` (`"*"` if empty). Populate `Data.RootPath` to enable full copy-path actions.
- `DiffView` switches between split and unified layouts at `DiffViewOptions.SplitThreshold` (default `720` DIP). Keep `DiffViewOptions.ScopeKey` distinct across scopes for the same path.

## Related & Next Hop

- [thread-info.md](thread-info.md), [diff-viewer.md](diff-viewer.md), [diff-stats.md](diff-stats.md), [file-tree.md](file-tree.md), [menu.md](menu.md), [textarea.md](textarea.md)
