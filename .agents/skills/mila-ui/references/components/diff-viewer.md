---
packages: ["ui/diffviewer"]
extended: true
---

# DiffViewer (`ui/diffviewer`)

Split and unified native diff viewer around a caller-retained `*editor.DiffState` with intraline highlights, collapsible context, hunk revert/adopt actions, line selection, and review annotations.

## Use / Do Not Use

- Use `diffviewer.DiffViewer` when comparing two text buffers (`Old` and `New`) in split or unified layouts, optionally editable, with find, go-to-line, hunk navigation, hunk actions, and inline annotations.
- Use `diffviewer.TurnChanges` with `*diffviewer.TurnChangesState` for compact end-of-turn multi-file change cards that expand inline read-only quick previews or call `TurnChangesOptions.OnOpenDiff` / `OnOpenFile`.
- Do not use for standalone `+N / -M` readouts without diff buffers; use `diffviewer.DiffStats` ([diff-stats.md](diff-stats.md)).
- Do not use for inline AI prose diffs or single-file editing; use `ui/textdiff` or `ui/codeeditor` ([code-editor.md](code-editor.md)).

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/diffviewer` (and `github.com/egoist/mygo/ui/editor` for `*editor.DiffState` and `*editor.Buffer`).
- Primary calls: `diffviewer.DiffViewer(d, o)` (`ui.Element`, panics if `d` is nil) with `diffviewer.Options`, plus `diffviewer.TurnChanges(state, files, o)` (`ui.Element`) with `diffviewer.TurnChangesState`, `diffviewer.TurnChangesOptions`, `diffviewer.FileChange`, and `diffviewer.FileChangeKind` (`diffviewer.FileModified`, `diffviewer.FileAdded`, `diffviewer.FileDeleted`, `diffviewer.FileRenamed`).
- Reactive `*Func` overrides in `diffviewer.Options`: non-nil `TitleFunc`, `OldTitleFunc`, `NewTitleFunc`, `HeightFunc`, `StyleFunc`, `ColorModeFunc`, `ThemeFunc`, `ControlsFunc`, `CopyNewFunc`, `HideHeaderFunc`, `HideStatusFunc`, `FramelessFunc`, `ShowScopeContextFunc`, `ReduceMotionFunc`, `DisabledFunc`, `EditableFunc`, `LayoutFunc` (paired with `OnLayoutChange`), and `RevisionFunc`.
- Forms: `DiffViewer-01..16` (split, unified, intraline highlights, collapsible context, soft wrap, editable diff, hunk revert/adopt, line selection, review annotations, hunk review requests, shared diff document, syntax themes, partial patch, added/deleted files, equal/empty diff, large virtualized diff).

## State, Identity & Host Ownership

- Retain one non-nil `*editor.DiffState` (and its `Old`/`New` `*editor.Buffer` values) per mounted comparison and window outside rendering; never recreate buffers during `View`. Switch `*editor.DiffState` instances with `ui.DynamicOn` keyed by the state pointer (and chain `.Key(...)` on the returned `ui.Element` in lists).
- Retain one `*diffviewer.TurnChangesState` per turn and window for `diffviewer.TurnChanges` (a nil `TurnChangesState` renders all rows open with no collapse toggle; see [turn-changes.md](turn-changes.md)).
- No public `Close()` method exists on `ui/diffviewer`; unmount cleanup runs automatically, while the host owns buffer lifecycles, file writes, patch export, and Git staging.
- Configure native diff callbacks (`RenderHunkActions`, `RenderAnnotation`, `Editable`, `Layout`) on `*editor.DiffState` before mounting; `DiffViewer` installs library find, go-to-line, and hunk action bars only when those callbacks are nil.

## Key Contracts & Pitfalls

- `DiffViewer` returns the enclosing viewer frame `ui.Element`, which is not a focusable text input; call `d.Focus()` on `*editor.DiffState` to focus the native diff.
- Ordinary edits through either `Buffer` are observed directly, while replacing buffer pointers, annotations, or native fields requires advancing `Options.RevisionFunc` after the change (replacing a buffer resets viewport and line selection). With `LayoutFunc`, the toolbar proposes changes to `OnLayoutChange` and reads back the host's decision; without it, the toolbar writes the native diff state’s `Layout` before notifying the host.
- `Options.CopyNew` exports the current `New` buffer with normalized LF line endings, not raw disk bytes or a unified patch; `Options.Actions` (`func()`) builds host toolbar controls synchronously in the header.
- When `Options.Theme` is nil, `DiffViewer` resolves appearance via `Options.Style`/`StyleFunc`, `Options.ColorMode`/`ColorModeFunc`, and `theme.DiffTokensFor` (honoring `HighContrastDiff` when active); supply an explicit `*editor.Theme` to override both syntax and diff inks.
- Calling `LineTop` or `SetScrollY` outside layout right after replacing `d.Old` or `d.New` can use the native default font until layout applies `theme.TokensOf().Typography.MonoFont`. `Options.Frameless` omits the outer frame border and radius for seamless embedding; `Options.ShowScopeContext` appends the enclosing symbol heading to collapsed-context dividers; `Options.ReduceMotion` snaps viewer/toolbar motion alongside system reduced motion; `DiffStatsOptions.OmitZero` drops zero halves when only one side is nonzero ([diff-stats.md](diff-stats.md)).
- In `diffviewer.TurnChanges`, setting `TurnChangesOptions.VisibleLimit > 0` shows a show-more toggle only when `state` is non-nil; `FilesFunc` supplies live snapshots, and custom `TurnChangesOptions.RenderPreview` (`func(FileChange)`) closures must stay read-only.

## Layout & Sizing

- `DiffViewer` fills its parent width and sizes the diff stage to `Options.Height` (340 DIP default) unless `s.FitContent` is enabled on `*editor.DiffState`.

## Related & Next Hop

- Standalone diff counts: [diff-stats.md](diff-stats.md)
- Code and diff workbench patterns: [patterns-code-and-ai.md](../patterns-code-and-ai.md)
