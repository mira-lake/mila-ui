# Changes Panel (`x/changespanel`)

`github.com/mira-lake/mila-ui/x/changespanel` provides the caller-owned continuous multi-file diff review panel (`ChangesPanel-01`) and a standalone single-file diff tab view. Packages under `x/*` are experimental, are not covered by the stable `ui/*` v1 compatibility commitment, and may change as domain patterns evolve:

- **`ChangesPanel-01` — `changespanel.Panel`**: continuous multi-file diff stream with sticky 34-DIP file headers, collapsed-by-default single-line list (`IsExpanded`, `SetExpanded`, `ExpandAll`, `CollapseAll`), Unified diff layout by default at all widths (explicit `Split` selection via `···` menu, with temporary Unified fallback below 520 DIP without overwriting `Prefs.SplitMode`), separate collapsed noise group for generated/lock files and large-file placeholders, scope picker (`ScopeUncommitted`, `ScopeBranch`, `ScopeTurn`, `ScopeCommit`), revision-bound `Viewed` progress (`IsViewed`, `SetViewed`, `ReviewedCount`, displaying the localized reviewed label when top-bar width fits and compacting to `N/M` with full tooltip and accessible name when tight), a direct top-bar `Wrap lines` toggle synced with the `···` menu and `Prefs.WrapLines` (yielding to scope/navigation/options at ultra-narrow widths while remaining reachable in `···`), draggable wide file index (`Prefs.IndexWidth`, default 220 DIP, `[180, min(360, width-220)]`, double-click resets, switchable via `Prefs.IndexPosition` `IndexRight`/`IndexLeft`, `Group by folder` toggle, hidden below 620 DIP along with its toggle button), Hide-tests / Ignore-whitespace / Wrap options, optional sticky-header `↖` (`SquareArrowOutUpLeft`) tab promotion (`OnOpenFileInTab` / `OnOpenInWorkspace`), shared `Copy > Absolute Path / Relative Path / File Name` submenu using `Data.RootPath`, two annotation actions (1-click line/file `OnAttachToChat` plus inline gutter review notes via `OnAddNote` / `OnSendNoteNow` / `OnEditNote` / `OnDeleteNote` / `OnSendNotes`), and quick-jump (`Ctrl/Cmd+P`).
- **Standalone view — `changespanel.DiffView`**: single-file diff tab rendering a 36-DIP header with file icon, path, and `diffviewer.DiffStats` above a frameless `diffviewer.DiffViewer` that switches between Split and Unified layouts at `DiffViewOptions.SplitThreshold` (default 720 DIP).

## Adaptive layout

`Panel` always renders a continuous collapsed-by-default diff stream defaulting to Unified layout (explicit Split via `···` menu, temporarily Unified below 520 DIP), docks its resizable file index (`IndexRight`/`IndexLeft`) at `>= 620` DIP preserving `Prefs.IndexClosed` across resizes, and hides the index and its toggle button below `620` DIP (leaving the collapsed list and Quick Jump popover for navigation).

## Ownership and boundaries

Give each saved line note a stable, nonempty ID unique across all scopes and supply `OnEditNote(id, body)` to show the pencil. Look up the ID across all scopes because a programmatic switch can select another scope before the callback runs. Publish a new snapshot changing only `Body`. Keep `ID`, `Path`, `Line`, `EndLine`, `OldSide`, `Staged`, `Revision` and `Snippet` unchanged. The text remains selectable. Choose Done, press Escape or use Ctrl/Cmd+Enter to save and return focus to the pencil. The callback runs at most once per edit and preserves whitespace. Unchanged and blank edits keep the original without calling the host.

Starting another edit or draft, hiding or collapsing the file, switching scopes, or unmounting the panel saves the current edit. Send and Copy all notes include saved edits even while the host update is pending. Repeating the original body leaves the edit pending. To reject an edit, publish a different body or remove the note in one snapshot and restore it in the next. If the file changes or the note disappears during editing, copy the draft from the warning banner. Escape closes an empty new draft and leaves a nonempty draft in place. Choose Cancel to discard it.

The host owns Git operations, staging, reverts, review note persistence, and snapshot publishing. Pass a caller-owned `*ui.Signal[*Data]` or `*ui.Signal[*File]` with static `Options` or `DiffViewOptions` so filter inputs, inline review drafts, and scroll containers stay mounted across data, theme, and locale updates. Retain one zero-value `State` or `DiffViewState` per mounted instance and window, and call `Refresh()` on the UI thread after direct edits to retained fields. Neither `State` nor `DiffViewState` requires a `Close()` or `Reset()` call. Zero-value `Prefs` marshals to `{}` and commits splitter width changes once on release, double-click reset, or keyboard step.

## Public controls composed

| Responsibility | Controls | Guide |
| --- | --- | --- |
| Diff viewing and counts | `diffviewer.DiffViewer`, `diffviewer.DiffStats` | [Diff viewer](diff-viewer.md), [Diff statistics](diff-statistics.md) |
| Changed file hierarchy and flat jump list | `filetree.FileTree`, `list.List`, `input.SearchInput` | [File tree](file-tree.md), [Information lists](list.md), [Input](input.md) |
| Menus, popovers, review drafts, and actions | `menu.DropdownMenu`, `menu.ContextMenu`, `surface.PopoverWith`, `textarea.TextArea`, `button.Button`, `button.CopyButton`, `card.ExpandableCard` | [Menu](menu.md), [Surface](surface.md), [Text area](textarea.md), [Buttons](button.md), [Expandable card](expandable-card.md) |

## Implementation

- Public package: [x/changespanel](../../x/changespanel/doc.go) (`doc.go`, `types.go`, `prefs.go`, `panel.go`, `actions.go`, `index.go`, `notes.go`, `stream.go`, `diff_view.go`)
- Black-box tests: [tests/x/changespanel](../../tests/x/changespanel/changes_test.go)
- Gallery example: [internal/gallery/threadinfo_panels.go](../../internal/gallery/threadinfo_panels.go)
- Standalone examples: [examples/changespanel](../../examples/changespanel/changespanel.go)
