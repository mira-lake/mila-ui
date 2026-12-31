---
packages: ["ui/diffviewer"]
extended: true
---

# DiffViewer (`ui/diffviewer`)

Split and unified native diff viewer and isolated read-only diff preview around a caller-retained `*editor.DiffState` with intraline highlights, collapsible context, hunk revert/adopt actions, line selection, and review annotations.

## Use / Do Not Use

- Use `diffviewer.DiffViewer` when comparing two text buffers (`Old` and `New`) in split or unified layouts, optionally editable, with find, go-to-line, hunk navigation, hunk actions, and inline annotations.
- Use `diffviewer.ReadOnlyPreview` with `diffviewer.PreviewOptions` to mount an isolated read-only mirror of a caller's `*editor.DiffState` (even when simultaneously mounted in a full `DiffViewer`) without mutating the source state.
- Use `turnchanges.Card` (`x/turnchanges`, [turn-changes.md](turn-changes.md)) for compact end-of-turn multi-file change summary cards.
- Do not use for standalone `+N / -M` readouts without diff buffers; use `diffviewer.DiffStats` ([diff-stats.md](diff-stats.md)).
- Do not use for inline AI prose diffs or single-file editing; use `ui/textdiff` or `ui/codeeditor` ([code-editor.md](code-editor.md)).

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/diffviewer` (and `github.com/egoist/mygo/ui/editor` for `*editor.DiffState` and `*editor.Buffer`, plus `github.com/mira-lake/mila-ui/ui/prop` for `prop.Text` and `prop.Bool`).
- Primary calls: `diffviewer.DiffViewer(d, o)` (`ui.Element`, panics if `d` is nil) with `diffviewer.Options`, plus `diffviewer.ReadOnlyPreview(d, o)` (`ui.Element`, panics if `d` is nil) with `diffviewer.PreviewOptions` (`Height`, `Style`, `ColorMode`, `Theme`, `Frameless`, `ShowScopeContext`, `Revision`).
- Reactive vs static channels in `diffviewer.Options`: reactive fields are `Title`, `OldTitle`, `NewTitle` (`prop.Text`, accepting `prop.Str` or `func() string`), `Editable` (`prop.Bool`, accepting `prop.True`/`prop.Flag` or `func() bool`), `Layout` (`func() editor.DiffLayout`, paired with `OnLayoutChange`), and `Revision` (`func() uint64`). Mount-time static fields are `Height`, `Style`, `ColorMode`, `Theme`, `Controls`, `CopyNew`, `HideHeader`, `HideStatus`, `Frameless`, `ShowScopeContext`, and `Actions` (wrap in `ui.DynamicOn` if they must change dynamically).
- Forms: `DiffViewer-01..16` (split, unified, intraline highlights, collapsible context, soft wrap, editable diff, hunk revert/adopt, line selection, review annotations, hunk review requests, shared diff document, syntax themes, partial patch, added/deleted files, equal/empty diff, large virtualized diff).

## State, Identity & Host Ownership

- Retain one non-nil `*editor.DiffState` (and its `Old`/`New` `*editor.Buffer` values) per mounted comparison and window outside rendering; never recreate buffers during `View`. Switch `*editor.DiffState` instances with `ui.DynamicOn` keyed by the state pointer (and chain `.Key(...)` on the returned `ui.Element` in lists).
- An explicit `Theme` on `*editor.DiffState` is restored on unmount unless replaced by the host. A state initially lacking a theme retains the resolved palette. No public `Close()` method exists on `ui/diffviewer`; unmount cleanup runs automatically, while the host owns buffer lifecycles, file writes, patch export, and Git staging.
- Configure native diff callbacks (`RenderHunkActions`, `RenderAnnotation`, `Editable`, `Layout`) on `*editor.DiffState` before mounting; `DiffViewer` installs library find, go-to-line, and hunk action bars only when those callbacks are nil.

## Key Contracts & Pitfalls

- `DiffViewer` returns the enclosing viewer frame `ui.Element`, which is not a focusable text input; call `Focus()` on `*editor.DiffState` to focus the native diff. Chain native `.Disabled(...)` on the returned `ui.Element` (or an ancestor) to disable viewer interaction.
- Ordinary edits through either `Buffer` are observed directly, while replacing buffer pointers, annotations, or native fields requires advancing `Options.Revision` after the change. Replacing either buffer clears the line selection and resets vertical scrolling in both layouts, even if the replacement happens between mounts. With `Options.Layout` set, the toolbar proposes changes to `OnLayoutChange` and reads back the host's decision; without it, the toolbar writes the native diff state's `Layout` before notifying the host.
- `ReadOnlyPreview` mirrors `Old`, `New`, `SplitPercent`, `Layout`, `Inline`, `Indicators`, `ContextLines`, `ExpansionLines`, `ExpandUnchanged`, `NoBackground`, `NoLineNumbers`, `Wrap`, `FitContent`, `ScrollPastEnd`, `KeepScrollbars`, `NoScrollbars`, `Font`, `LineHeight`, `TabSize`, `Annotations`, and unwrapped part renderers (`RenderAnnotation`, `RenderSeparator`, `RenderFindBar`, `RenderGoToLine`) without mutating `d`; mutation/selection hooks are suppressed and other `editor.DiffState` fields (`SideMin`, `Connectors`, `IgnoreWhitespace`, `NoCaretFind`, `BracketColors`) are not mirrored. Advancing `PreviewOptions.Revision` rebinds visible part renderers in place while preserving split position and open find/go-to-line bars unless mirrored buffers or fields changed.
- `Options.Editable` controls typing in New in both layouts and defaults to `editor.DiffState.Editable`. In split view, `editor.DiffState.EditableOriginal` independently enables typing in Old. Unified view keeps Old read-only. `HunkActions` separately authorizes buffer changes in either direction. `Options.CopyNew` exports the current `New` buffer with normalized LF line endings, not raw disk bytes or a unified patch; `Options.Actions` (`func()`) builds host toolbar controls synchronously in the header.
- When `Options.Theme` is nil, `DiffViewer` and `ReadOnlyPreview` resolve appearance via `Style`, `ColorMode`, and `theme.DiffTokensFor` (honoring `HighContrastDiff` when active); supply an explicit `*editor.Theme` to override both syntax and diff inks.
- Calling `LineTop` or `SetScrollY` outside layout right after replacing old or new buffers can use the native default font until layout applies `theme.TokensOf().Typography.MonoFont`. `Options.Frameless` omits the outer frame border and radius for seamless embedding; `Options.ShowScopeContext` appends the enclosing symbol heading to collapsed-context dividers; reduced motion is configured ambiently via `theme.WithReducedMotion` or `motion.Adopt`; `DiffStatsOptions.OmitZero` drops zero halves when only one side is nonzero ([diff-stats.md](diff-stats.md)).

## Layout & Sizing

- Find counts omit folded lines until Replace All expands the context and replaces matches in the new text within the search scope.
- `DiffViewer` fills its parent width and sizes the diff stage to `Options.Height` (340 DIP default; `ReadOnlyPreview` defaults to 220 DIP) unless `FitContent` is enabled on `*editor.DiffState`. Empty comparisons reserve the configured height for find and go-to-line panels. An open find bar follows New's editing permission. Its close button follows the match navigation buttons.
- In split view, `GutterMarks` reserve equal space on both sides and intraline highlights follow paired lines. With `Connectors`, each pane outlines its own changed rows and hunk actions follow the New pane. Collapsed rows have a single set of expansion controls. Native warning and connector colors take precedence over gutter tints. Empty-side line-zero notes render once.
- Partial patches reserve overlay space for the largest file coordinate seen in mounted hunk headers. A later header can increase this width.

## Related & Next Hop

- Standalone diff counts: [diff-stats.md](diff-stats.md)
- End-of-turn file change summaries: [turn-changes.md](turn-changes.md)
- Code and diff workbench patterns: [patterns-code-and-ai.md](../patterns-code-and-ai.md)
