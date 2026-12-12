---
packages: ["ui/filetree"]
extended: true
---

# FileTree (`ui/filetree`)

Virtualized workspace file and directory tree (`FileTree`) with lazy directory loading, search and ancestor reveal, status/change indicators, inline rename/create drafts, and drag/move intents.

## Use / Do Not Use

- Use `filetree.FileTree` for project/repository file explorers with lazy directory reads (`Options.Read`), multi-selection (`Options.Multiple`), status tones, inline rename/create, and external or internal drag-and-drop.
- Use `filetree.RetainFileNodes(old, next)` or `State.Replace(nodes)` when refreshing directory snapshots so expansion and loaded subtrees survive updates.
- Do not use for flat key-value lists or multi-column hierarchical tables; use `ui/list` or `ui/treetable`.
- Do not normalize or synthesize filesystem paths inside `FileRef` or `FileNode`; keep paths literal to the host source and window incarnation.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/filetree`.
- Primary call: `filetree.FileTree(st, o)` returning `ui.Element` (passing `nil` or a `StateFunc` returning `nil` falls back to an isolated empty state), with `*filetree.State`, `filetree.Options` (including `StateFunc` and `*Func` reactive overrides for `Label`, `RootPath`, `Height`, `FitContent`, `Frameless`, `FillHeight`, `HideHeader`, `Disabled`, `ReduceMotion`, `Multiple`, `Compact`, `Search`, `ReadOnly`, `AllowExternalDrag`, `Active`, `AutoReveal`, `RevealSeq`, `RevealHighlight`, `Refreshing`, `Density`, `Sort`, `FolderClick`, `HideGuides`, `IconTint`, `HideIgnored`, `HideDotFiles`, `Trailing`, `TrailingWidth`, and `HoverTrailing`), `filetree.FileNode`, `filetree.FileRef`, `filetree.Item`, `filetree.FileTreeRead`, `filetree.FileTreeActionRequest`, and `filetree.FileSubscription`.
- Helpers & enums: `filetree.RetainFileNodes`, `filetree.NaturalCompareFiles`, `filetree.FileTreeAction` (`filetree.FileTreeNewFile`, `filetree.FileTreeNewDirectory`, `filetree.FileTreeRename`, `filetree.FileTreeDelete`, `filetree.FileTreeMove`), `filetree.FileTreeDensity` (`filetree.FileTreeDensityCompact`, `filetree.FileTreeDensityComfortable`), `filetree.FileTreeSort` (`filetree.FileTreeSortHost`, `filetree.FileTreeSortName`), `filetree.FileTreeFolderClick` (`filetree.FileTreeFolderClickToggle`, `filetree.FileTreeFolderClickSelectOnly`), and `filetree.FileTreeStatusTone` (`filetree.FileTreeStatusNormal`, `filetree.FileTreeStatusSuccess`, `filetree.FileTreeStatusWarning`, `filetree.FileTreeStatusDanger`).
- Forms: `FileTree-01..10` (file/folder icon standard, basic tree, multi-selection, lazy directory loading, search and reveal, file status/Git tones, file create/rename/delete/move actions, compact single-child folders, large virtualized tree, full explorer with trailing slots).

## State, Identity & Host Ownership

- Retain one `*filetree.State` per explorer and window; use `Options.StateFunc` (or `ui.DynamicOn`) to switch retained trees and chain `.Key(...)` on the returned `ui.Element` in lists. Mutate `State` only on the owning UI thread (`c.Post` or `Window.Update` for async directory reads and file ops).
- No public `Close()` method exists on `ui/filetree`; call `State.CancelReads` when unsubscribing or hiding a source, keeping loaded rows and expansion intact.
- The host owns filesystem I/O, Git/status flags (`FileNode.Ignored`, `Modified`, `ContainsChanges`), authorization (`Options.CanMove`), and applying confirmed tree mutations before calling `State.ResolveAction`.

## Key Contracts & Pitfalls

- Publish host changes via `State.Replace`, `State.Apply`, or `State.Invalidate` (when mutating names/status/children in place), and use `SetQuery`/`SetSelected` to update those fields; read `QueryValue()`, `SelectedValue()`, and `Selection()` inside reactive bindings rather than expecting `FileTree` to deep-hash nodes each frame.
- Lazy loading flow: `Options.Read` receives a `FileTreeRead` started by `State.Begin`; return children via `State.Apply(req, children, detail)` (failed refreshes retain previously loaded children). Set `FileNode.Partial: true` on incomplete directories so they remain distinguishable from empty loaded folders (`Loaded: true`).
- Write flow (`Options.OnAction`): `State.Request` rejects concurrent pending writes, requires a directory target for `FileTreeNewFile`/`FileTreeNewDirectory`, and returns detached `Item` slices; call `State.ResolveAction(req, detail)` only after publishing the authoritative snapshot (`detail == ""` confirms; non-empty `detail` retains the active name draft). Leave unknown outcomes pending for reconciliation.
- `Options.OnActivate(item, open)` separates single-click/selection preview (`open == false`) from `Enter`/double-click open (`open == true`); `Options.Trailing` (`func(Item)`) builds permanent per-row controls synchronously (default 76 DIP via `Options.TrailingWidth`; bind changing metadata to per-row signals or replace via `TrailingFunc`) without retaining `*ui.Context` or `ui.Element`. `Options.HoverTrailing(item) bool` reveals hover/keyboard quick actions (`Tab` enters, `Shift+Tab`/`Escape` return), isolated from selection and drag; use `State.IsDirectory(item)` and return `false` on directories to keep accessories intact (returning `true` fades `Modified`/`Status` while preserving link, loading, retry, and read-only icons; omitted on rename, disabled trees, and active drags).
- Advance `Options.RevealSeq` / `RevealSeqFunc` (`uint64`) to expand loaded collapsed ancestors (when `Query == ""`) and scroll `Active` into view without clearing `Query`, triggering remote reads, or changing `Selected`; pair with `Options.RevealHighlight: true` for a paint-only 520 ms soft reveal sweep (suppressed under `Options.ReduceMotion`, system reduced motion, `Options.Disabled`, hidden/inactive windows, or filtered-out targets). Setting `Options.Disabled` / `DisabledFunc` disables the tree root and suppresses interaction, hover trailing controls, and reveal motion.
- `Options.AllowExternalDrag: true` permits dragging items to external drop targets (such as `ui/composer`) even when `ReadOnly` is true or `OnAction` is nil (intra-tree moves still require `!ReadOnly && OnAction != nil`). Row and toolbar menus offer a `Copy` submenu (`Absolute Path`, `Relative Path`, `File Name`) formatted against optional `Options.RootPath` (literal fallback when empty), and prepend `Open in tab` on file rows when `Options.OnOpenInTab` is non-nil.

## Layout & Sizing

- `filetree.FileTree` defaults to 340 DIP height (`Options.Height`) with a framed border; set `Options.FitContent: true` to size up to `Options.Height`, `Options.FillHeight: true` (when `!FitContent`) to fill its parent pane height edge-to-edge, and `Options.Frameless: true` to omit the outer border and corner radius while preserving `Clip`.

## Related & Next Hop

- Collection and virtualized tree patterns: [patterns-data.md](../patterns-data.md)
- Code editors and file documents: [code-editor.md](code-editor.md)
