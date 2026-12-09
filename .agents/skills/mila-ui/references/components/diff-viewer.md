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
- Primary calls: `diffviewer.DiffViewer(c, s, o)` with `diffviewer.Options`, plus `diffviewer.TurnChanges(c, state, files, o)` with `diffviewer.TurnChangesState`, `diffviewer.TurnChangesOptions`, `diffviewer.FileChange`, and `diffviewer.FileChangeKind` (`diffviewer.FileModified`, `diffviewer.FileAdded`, `diffviewer.FileDeleted`, `diffviewer.FileRenamed`).
- Forms: `DiffViewer-01..16` (split, unified, intraline highlights, collapsible context, soft wrap, editable diff, hunk revert/adopt, line selection, review annotations, hunk review requests, shared diff document, syntax themes, partial patch, added/deleted files, equal/empty diff, large virtualized diff).

## State, Identity & Host Ownership

- Key every `diffviewer.DiffViewer` with `c.Key(...)` per mounted surface and retain `*editor.DiffState` (and its `Old`/`New` `*editor.Buffer` values) outside rendering; never recreate buffers during `View`.
- Key every `diffviewer.TurnChanges` by stable turn identity and retain `*diffviewer.TurnChangesState` on the turn/window (a nil `TurnChangesState` renders all rows open with no collapse toggle).
- No public `Close()` method exists on `ui/diffviewer`; unmount cleanup runs automatically, while the host owns buffer lifecycles, file writes, patch export, and Git staging.
- Configure native diff callbacks (`RenderHunkActions`, `RenderAnnotation`, `Editable`, `Layout`) directly on `*editor.DiffState`; `DiffViewer` installs library find, go-to-line, and hunk action bars only when those callbacks are nil.

## Key Contracts & Pitfalls

- `DiffViewer` returns the native diff container `ui.Element`, which is not a focusable text input.
- `Options.CopyNew` exports the current `New` buffer with normalized LF line endings, not raw disk bytes or a unified patch; `Options.Actions` builds host toolbar controls synchronously in the header.
- When `Options.Theme` is nil, `DiffViewer` resolves appearance via `Options.Style`, `Options.ColorMode`, and `theme.DiffTokensFor` (honoring `HighContrastDiff` when active); supply an explicit `*editor.Theme` to override both syntax and diff inks.
- Calling `LineTop` or `SetScrollY` outside a build right after replacing `s.Old` or `s.New` can use the native default font until the next build applies `theme.TokensOf(c).Typography.MonoFont`.
- `Options.Frameless` omits the outer frame border and radius for seamless embedding in multi-file streams or inline previews; `Options.ShowScopeContext` appends the enclosing symbol heading to collapsed-context dividers; `Options.ReduceMotion` snaps viewer/toolbar motion alongside system reduced motion; `DiffStatsOptions.OmitZero` drops zero halves when only one side is nonzero ([diff-stats.md](diff-stats.md)).
- In `diffviewer.TurnChanges`, setting `TurnChangesOptions.VisibleLimit > 0` shows a show-more toggle only when `state` is non-nil; custom `TurnChangesOptions.RenderPreview` closures must stay read-only.

## Layout & Sizing

- `DiffViewer` fills its parent width and sizes the diff stage to `Options.Height` (340 DIP default) unless `s.FitContent` is enabled on `*editor.DiffState`.

## Related & Next Hop

- Standalone diff counts: [diff-stats.md](diff-stats.md)
- Code and diff workbench patterns: [patterns-code-and-ai.md](../patterns-code-and-ai.md)
