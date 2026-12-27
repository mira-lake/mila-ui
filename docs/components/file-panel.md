# File Panel (`x/filepanel`)

`github.com/mira-lake/mila-ui/x/filepanel` provides the caller-owned workspace file browser and editor (`ThreadInfo-05`) plus a standalone single-file view for promoted workspace tabs. Packages under `x/*` are experimental, are not covered by the stable `ui/*` v1 compatibility commitment, and may change as domain patterns evolve:

- **`ThreadInfo-05` — `filepanel.Panel`**: responsive workspace file browser and editor with a 2-row 34-DIP full-width slim header: Row 1 hosts open multi-file tabs (`Data.OpenFiles`, defaulting to `[Document.Path]`, left-click activate, middle-click / `×` / `Cmd/Ctrl+W` close via `OnCloseFile` & `OnCloseFiles`, right-click menu with Close / Close Others / Close to Right / Close All / Open in Tab / `Copy >`, `⌄` overflow dropdown, and optional single-slot italic `PreviewTab` / `PreviewPath` mode — off by default) plus trailing `Collapse all` (shown only when tree is visible and non-empty), `FolderTree` toggle, and `···` options menu; Row 2 (hidden when `Document == nil` or while browsing the narrow full-pane tree) leads with `↖` (`SquareArrowOutUpLeft`) `Open in Tab`, file type icon + workspace-relative path shortened from leading directories to preserve the file name and extension when narrow (while the accessible name, hover tooltip, and single-click copy payload keep the full path resolved from `Data.RootPath` and `Document.Path`, invoking `OnCopyPath` after the clipboard write succeeds, with right-click `Copy >` + `Open in Tab`), and `{}` YAML `HoverCard` trigger, followed by active editor controls (`Markdown`: Undo/Redo, `T` floating format pill trigger, compact `Rich | Source` switch, dirty primary icon `Save`; `Code`: Undo/Redo, dirty `Save`; `SVG/HTML`: `Preview | Source`). Below the header sits the embedded viewer (`markdowneditor.MarkdownEditor` with `HideToolbar: true` and preserved top-right `.KeepFocus()` floating format pill, `codeeditor.CodeEditor`, `imageviewer.Thumbnail`/`imageviewer.Viewer`, optional HTML `RenderPreview`, and Loading/Error/TooLarge/Binary guardrail cards) and resizable directory tree (`Prefs.TreeWidth`, `[168, min(360, panelWidth-240)]`, double-click resets to `220`, `TreeRight`/`TreeLeft`, starting directly with search + `All`/`Changed (N)` + `filetree.FileTree` with `RootPath` forwarding and `ArrowUpLeft` hover promote). Closing the last file enters a calm empty placeholder and auto-opens the tree with search focus. Keyboard shortcuts cover `Cmd/Ctrl+P` search, `Cmd/Ctrl+Shift+Y` tree toggle, `Cmd/Ctrl+W` close active tab, `Cmd/Ctrl+Alt+C` copy absolute path, and `Cmd/Ctrl+Shift+Alt+C` copy relative path (`OnCopyPath`). Debounced `Prefs.AutoSave` (780 ms) flushes on switch, and `EditorPrefs` syncs live across `Code` and `Markdown.SourceState()`.
- **Standalone view — `filepanel.View`**: single-document editor and viewer sharing `Prefs` (`EditorPrefs`, `AutoSave`, `DisablePreview`), copy-path menu, YAML frontmatter hover card, and unified save pipeline with `Panel` for promoted workspace tabs.

## Adaptive layout

`Panel` renders its full-width 2-row 34-DIP header above a resizable 2-column split (`viewer + docked 220-DIP tree` on `TreeRight` or `TreeLeft`, draggable flush-seam splitter) at `>= 520` DIP, and swaps the body below Row 1 to a full-width inline tree when toggled (or when no file is open) below `520` DIP (`Escape` returns focus to the toggle button; wide docked preference is preserved across wide ↔ narrow resizes).

## Ownership and boundaries

Keep the last saved text in `Document.Content` and its version in `Revision`. To resume unsaved work, set `Document.Draft` to a pointer to an immutable string. A pointer to `""` restores an empty draft. A nil pointer loads the saved text. The editor reads the draft once on load. Clear only the draft that was saved.

Both editors call `OnSave(req filepanel.SaveRequest, complete func(revision string, err error))`. Write `req.Content` to `req.Path` against the base version `req.Revision`. Each state assigns increasing `req.ID` values, even across resets. Keep each completion with its own write and serialize writes to the same file.

Call the completion once on the UI thread, synchronously or via `Window.Update`. On success call `complete(newRevision, nil)` and publish the saved content and revision in order. Pass an empty revision if unchanged. Only the submitted snapshot becomes clean. Returning from the callback or publishing matching text alone leaves the write pending. A successful write supersedes earlier requests. Duplicate replies and replies after reset or a document switch are ignored.

A published snapshot that uniquely matches a pending write advances the draft's base to the published revision. The editor remembers the highest matching request ID. A successful completion still marks its own text saved, but its non-empty revision advances the base only if the request is newer than that ID. For example, once the host publishes the second write at revision 3, an earlier completion reporting revision 2 cannot move the next request back to 2.

Publish snapshots in write order. When overlapping requests contain identical text, return each new revision in write order. The editor keeps its previous base until a reply identifies the source of an ambiguous publication or rules out all but one candidate. For example, after submitting B, C, then B, publishing B alone cannot identify which B was written. If the first request confirms the published revision, the next success for C can advance the base. If the first request confirms a different version, the published B belongs to the last request. A canceled write cannot be the source. An empty success revision cannot distinguish identical writes.

When unrelated content arrives at a new revision, `Panel` reloads the document. A dirty `View` keeps the draft and pending writes and pauses auto-save. Its explicit saves still carry the draft's base revision, which may differ from the host's. Check this version before writing and reject conflicting writes with an error unless the user has resolved the conflict.

An earlier success can mark text saved while auto-save stays paused. Only a successful explicit save submitted during the conflict whose text still matches the draft ends the conflict. An empty success revision normally leaves the base unchanged. For a request made during the conflict it adopts the host's latest published revision. Resetting the state or changing documents discards pending requests and starts from the new document's revision.

For failure, cancellation or rejection, call `complete("", err)` with a non-nil error and report the problem in the host. Only that attempt is withdrawn. Auto-save pauses for the unchanged draft until the next edit, explicit retry or re-enabling auto-save. Leave `OnSave` nil to disable saving.

For multiple open files, keep the latest `Options.OnDraftChange` reader by path. Use it to populate `Document.Draft` on reopen. Release it on nil or close. Each edit and each acknowledged save of the active file reports the current draft. A nil reader means the text matches the saved version. If a save completes after the user undoes that edit, the earlier text becomes a draft again. Save acknowledgments never trigger `OnChange`. Leave `OnChange` unset to avoid copying the whole code buffer on each keystroke.

Before replacing a file, check `State.HasUnsavedChanges(path)` in the file panel and `ViewState.HasUnsavedChanges()` in each tab for that file. Both include edits and active input method composition. A tab binding follows its source editor even when the tab opens in preview. With `RetainOnUnmount`, the tab keeps its unsaved edits while hidden. The host owns drafts for other files.

Set `Document.HasSource` for HTML and text-backed images such as SVG so the source editor stays available after saving an empty file. Non-empty `Content` or an explicit `Draft` already indicates that source is available. Leave the flag unset for a preview-only image.

Set `ViewOptions.RetainOnUnmount` on `View` when a tab switch unmounts the document. The view releases transient UI resources while the state retains its draft, revision, undo history, cursor, selection, and reading position without overriding an explicit `Document.Reveal`. Call `ViewState.Reset()` when replacing the source or clearing the tab draft.

By default, changing `RootPath` starts a new document. If the same workspace can move to a new directory, give it a stable, unique `ViewOptions.ScopeKey`. A move then keeps edits and undo history, cancels any pending auto-save and uses the new directory for Copy Path. Give different workspaces different keys even when they share a directory. `Panel` emits `filepanel.DefaultSource` (`"filepanel"`) for `filetree.FileRef.Source` and `imageviewer.Origin.Source` when unset, and `View` defaults `ViewOptions.OriginSource` to `filepanel.DefaultViewSource` (`"filepanel-view"`) and `ViewOptions.OriginItem` to `doc.Path` when empty.

For live data, pass a caller-owned `*ui.Signal[*Data]` or `*ui.Signal[*Document]` and publish fresh snapshots while keeping `Options` or `ViewOptions` static so editors, search inputs, and scroll containers stay mounted across data, theme, and locale updates. Call `State.RevealActive(highlight)` to reveal the active file in the tree, and call `Refresh()` on the UI thread after direct edits to retained state fields. Use `State.Reset()` or `ViewState.Reset()` when clearing or detaching. Zero-value `Prefs` and `EditorPrefs` marshal to `{}`.

## Public controls composed

| Responsibility | Controls | Guide |
| --- | --- | --- |
| Workspace directory hierarchy | `filetree.FileTree` | [File tree](file-tree.md) |
| Document, code, and image viewing/editing | `markdowneditor.MarkdownEditor`, `codeeditor.CodeEditor`, `imageviewer.Thumbnail`, `imageviewer.Viewer` | [Markdown editor](markdown-editor.md), [Code editor](code-editor.md), [Image viewer](image-viewer.md) |
| Menus, hover details, and toolbar controls | `menu.DropdownMenu`, `hovercard.HoverCard`, `button.IconButton`, `segmented.Segmented`, `input.Input` | [Menu](menu.md), [Hover card](hover-card.md), [Buttons](button.md), [Segmented](segmented.md), [Input](input.md) |

## Implementation

- Public package: [x/filepanel](../../x/filepanel/doc.go) (`doc.go`, `types.go`, `prefs.go`, `panel.go`, `tabs.go`, `toolbar.go`, `tree.go`, `viewer.go`, `options.go`, `view.go`, `view_render.go`, `save.go`, `save_queue.go`, `ime.go`, `location.go`)
- Black-box tests: [tests/x/filepanel](../../tests/x/filepanel/files_test.go)
- Gallery example: [internal/gallery/threadinfo_files.go](../../internal/gallery/threadinfo_files.go)
- Standalone examples: [examples/filepanel](../../examples/filepanel/filepanel.go)
