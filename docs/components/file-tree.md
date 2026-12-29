# File tree

`FileTree` uses a native `ui.TreeBase` to build rows in the viewport and handle
keyboard navigation, typeahead, focus, selection and scrolling. Keep one
`filetree.State` per tree in each window. The host owns filesystem and Git
operations.

```go
import (
	"github.com/mira-lake/mila-ui/ui/filetree"
	"github.com/mira-lake/mila-ui/ui/prop"
)
```

Initialize the tree once with stable host IDs and literal original paths.

```go
tree := filetree.State{
	Ref: filetree.FileRef{
		Server: "local", Session: "project", Root: "/work",
		Source: "disk", Window: "window-1",
	},
	Nodes: []*filetree.FileNode{
		{ID: "src", Name: "src", Path: "/work/src", Directory: true},
		{ID: "readme", Name: "README.md", Path: "/work/README.md"},
	},
}
```

Mount the tree inside the view. Update runtime view flags such as active file,
compact folders, auto-reveal, sort order, and refresh status through the
`filetree.State` setters (`SetActive`, `SetCompact`, `SetAutoReveal`, `SetSort`,
`SetRefreshing`), and provide a `requestOriginalRefresh(filetree.FileRef)`
callback.

```go
tree.SetCompact(true)
tree.SetAutoReveal(true)
tree.SetSort(filetree.FileTreeSortName)
filetree.FileTree(&tree, filetree.Options{
	Label:     prop.Str("Project"),
	Height:    352,
	Multiple:  true,
	Search:    true,
	Density:   filetree.FileTreeDensityCompact,
	OnRefresh: requestOriginalRefresh,
	OnActivate: func(item filetree.Item, permanent bool) {
		// Preview on selection. Enter or double-click requests a permanent open.
	},
	Read: func(token filetree.FileTreeRead) {
		// Load token.Item.Ref.Path in the host, then call
		// tree.Apply(token, loadedChildren, errorText) on the owning UI thread.
	},
	OnAction: func(request filetree.FileTreeActionRequest) {
		// Keep the frozen request with this original tree/window. After a
		// confirmed operation publish its snapshot, then ResolveAction.
	},
})
```

## Data, identity and snapshots

A `filetree.Item` freezes the original `FileRef` and host node ID. A node's `Ref`
optionally supplies a different source; its `Path` remains the literal path.
The effective source, ID and path must be unique in a tree. Labels, extensions,
translations and compact folder names are never identities or permission facts.
Mutate tree state on the owning UI thread. Supply an acyclic tree of non-nil
nodes. Projection skips nil entries and repeated pointers and stops at depth
256, counting roots as depth 1. An empty `ID` or distinct nodes with the same
`(source, ID, path)` cause a panic during indexing.

`Replace` publishes a new root snapshot, preserving expansion and loaded
subtrees only for matching original IDs, sources and literal paths. `Apply`
does the same for a directory read. Update `Ref` and call `Replace` together
when switching sources. A switch clears the retained cursor and starts with
the new source's snapshot. A directory supplied with `Loaded=true` and
`Partial=false` is authoritative, including an empty children list. It ends
that directory's pending read and rejects its late result. Unloaded or partial nodes
retain pending attempts; unloaded descendants of a complete directory can still
finish their own reads. Move a directory in place and call `Invalidate` to
release the pending attempt for its previous path. Pass the original token to
`Apply`. Begin an explicit new refresh after publishing complete children.

Use `Invalidate` after changing names, status, permissions or children in
place. Use `Replace` for new roots. Assigning `Nodes` alone does not notify
a mounted tree. Use `SetQuery` and `SetSelected` to publish changes to those
fields. Read `QueryValue()`, `SelectedValue()` or `Selection()` inside a
binding to follow changes.

Wrap `filetree.FileTree` in `ui.DynamicOn` when switching between separate
`*filetree.State` owners. A nil state displays an isolated empty tree. Keep
pending reads and actions with the state that issued them, even when another
state is on screen.

`Loaded`, `Loading`, `Partial` and `Error` distinguish complete empty, unread,
pending, incomplete and failed directories. A failed read retains old children;
retry uses a new token. Cancellation, a changed source/path, or an older read
attempt rejects the old result. Dispatch reads on expansion. The host
owns visibility cancellation and file watchers.
`Subscription` cancels pending reads unless visible, connected and unpaused.
`Begin` requires the actual non-nil directory node in the current tree and
returns a zero attempt otherwise. Complete empty directories have no disclosure
arrow. Unread, incomplete and failed directories still offer expansion or retry.

## Selection, filtering and compact folders

Arrow clicks toggle expansion without choosing a file. The disclosure arrow
rotates in place and can reverse mid-turn. Reduced motion and explicit reveals
without a highlight apply the new direction immediately. By default
(`FolderClick: FileTreeFolderClickToggle`), a plain primary click (or `Enter`)
on an expandable directory row selects it and toggles expansion while leaving
modifier multi-selection (`Ctrl`/`Cmd`/`Shift`), drag-and-drop, context menus,
trailing controls, inline rename, and `↑`/`↓` keyboard navigation untouched.
Set `FolderClick: FileTreeFolderClickSelectOnly` to restrict directory
disclosure to the arrow and keyboard `←`/`→` commands.

Use the arrow keys, Home, End or typeahead to navigate. Enter or double-click
activates files. `Multiple` enables Ctrl/Command and Shift selection.
`OnSelection` and `Selection()` provide detached original items in source order.
`Selected` and `SelectedValue()` track the keyboard cursor. It can move without
changing the selected items. Use `Selection()` for multi-select actions. Use
`Reveal(filetree.Item)` to disambiguate sources and paths. Selecting a file
with the pointer or keyboard calls `OnActivate(item, false)` for preview.
Native submission calls `OnActivate(item, true)` to commit or pin. Both paths
use `OnOpen` when `OnActivate` is absent.

Snapshot reorders keep the cursor on its original item. Removing that item
clears the cursor without choosing a neighboring row or discarding other choices;
an original pending operation and its name draft remain pending.
A filter that hides the cursor clears it and retains the hidden choice.
The host's `Active` document is independent of that cursor. The toolbar can
reveal it; `AutoReveal` follows changes and waits for host-loaded data when
necessary. A manual collapse remains closed until the active document changes
or following is enabled again. Following a visible search result keeps its
filter. These viewing commands do not open a second document.

For explicit cross-pane reveals, leave `AutoReveal` off and call
`tree.LocateActive(true)` (or `tree.Locate(item, true)`) on the owning UI
thread. The reveal preserves `Query` and triggers no remote reads. Loaded
collapsed ancestors expand when `Query` is empty, visible filtered items open
their outline parents, and the target row scrolls into view without overwriting
`Selected` or stealing focus. Passing `highlight: true` plays a one-shot 520 ms
soft reveal sweep across the revealed row. This paint-only animation skips
absent or filtered targets and inactive or hidden windows. Reduced motion and
disabled states suppress it. Chain `.Disabled(...)` on the returned root
element (or a disabled ancestor) to disable the tree’s contents, blocking
interaction, hover quick actions and reveal motion.

`Search` exposes `Query`, matching only loaded names/paths and revealing matching
ancestry. Filter expansion does not overwrite saved normal expansion. `Reveal`
clears `Query`, opens loaded ancestors, updates the cursor and selection, and
scrolls to the item. It returns false for unloaded items. The host loads missing
chains before revealing again.
`Sort: FileTreeSortName` displays directories first, then case-insensitive
natural names (numeric runs compare by magnitude). The default
`FileTreeSortHost` retains caller order. Sorting never mutates host nodes or
the source order returned by `Selection`. `HideIgnored` and `HideDotFiles`
filter only the projection; no files are deleted or reread. `Reveal` returns
false for a target or ancestor excluded by those filters.

`Compact` merges already-loaded, complete single-child directory chains. The
row targets the last directory's original item, and refresh can split the row
again. Loading, error or status-bearing intermediate directories are not hidden
inside a chain. No I/O is triggered merely to compact a row.
If a collapsed compact chain splits, its cursor moves to the visible ancestor. A confirmed rename/move snapshot follows
unique stable source/IDs to their new paths; frozen read/action tokens keep the
original paths. Ambiguous IDs never retarget an operation or a draft.

## Appearance and host facts

When a containing surface already supplies the heading and actions, set
`HideHeader: true` to omit the built-in toolbar. The outline keeps its label,
native keyboard commands, row context menus and optional search. Compose
`filetree.State.CollapseAll` in the host's toolbar when needed.

`FitContent: true` sizes the tree to the native outline's content, including
expansion and filtering, up to `Height` (340 DIP when omitted). Above that cap
the outline keeps its native scrolling and viewport rendering. Set
`FillHeight: true` (when `FitContent` is false) to replace the fixed `Height`
with a flexible fill layout so the virtualized native outline fills its parent
pane edge-to-edge. Set `Frameless: true` to omit the outer border and corner
radius while preserving `Clip` for seamless embedding inside host panels and
drawers. The default remains a fixed-height framed tree with its toolbar.

Rows use 24px compact geometry by default, or 32px with
`Density: FileTreeDensityComfortable`. Editing and search-result paths may
increase a row's height. Native selection keeps its full row and uses a quiet
fill; the keyboard cursor has a distinct focus outline. Ancestor guides align
to the 12px indentation and emphasize the active document's directory.
`HideGuides` removes them. Expanded folders use an open-folder glyph.

### File type icons

The gallery’s file type reference shows closed, open and ignored folders
and representative files with a `0%`–`100%` `theme.Tint` concentration slider (5% steps, default `40%`,
matching `theme.DefaultTintPercent`). File icons match the base name of a
filename or path case insensitively, with support for both slash styles. Exact
names such as `go.mod`, `go.sum`, `go.work`, `.gitignore`, `.gitattributes`,
`Dockerfile` and `Makefile` take precedence over extensions.

| Type | Supported suffixes | Mark |
| --- | --- | --- |
| Go | `.go` | Go |
| Shell | `.sh`, `.bash`, `.zsh`, `.fish`, `.ps1` | Terminal |
| SQL | `.sql` | Database |
| Dockerfile | `.dockerfile` | Container |
| Lockfile | `.lock` | Lock |
| Python | `.py`, `.pyi` | Py |
| Rust | `.rs` | Rs |
| JavaScript | `.js`, `.mjs`, `.cjs`, `.jsx` | JS |
| TypeScript | `.ts`, `.mts`, `.cts`, `.tsx` | TS |
| JSON | `.json`, `.jsonc`, `.json5` | Braces |
| Markdown | `.md`, `.mdx`, `.markdown` | M↓ |
| Markup | `.html`, `.htm`, `.xml`, `.vue`, `.svelte` | Code file |
| Stylesheet | `.css`, `.scss`, `.sass`, `.less` | # |
| Configuration | `.yaml`, `.yml`, `.toml`, `.ini`, `.env` | Sliders |
| Image | `.png`, `.jpg`, `.jpeg`, `.gif`, `.webp`, `.svg`, `.ico` | Image file |
| Archive | `.zip`, `.gz`, `.tar`, `.7z` | Archive file |
| Plain text | `.txt`, `.log` | Text file |

Unknown types use the generic file glyph, and plain-text/unknown files remain
neutral across all tint concentrations. `FileNode.Icon` overrides the default.
`Options.IconTint` scales semantic icon saturation from `0%` neutral monochrome
to `100%` vivid semantic tint (`theme.TintPercent` / `theme.TintAmount`), with
the zero value inheriting the appearance default (40% when unset). Ignored nodes remain monochrome. Consumers can call
`icons.DrawFileType(name, size, tint)` and
`icons.DrawFolder(open, size, tint)` from
`github.com/mira-lake/mila-ui/ui/icons`. Closed folders render the clean
single-outline `Folder()` silhouette without an interior bar; expanded folders
render a tilted wide-opening outline for clear open/closed contrast at 14–16
DIP sizes. [Path Picker](path-picker.md), [Search Results](search-results.md)
and [Composer](composer.md) share these renderers.

Name/path search paints matching runs without changing original Unicode text
or paths.

Set `Modified` for an unsaved edit. For a saved change, set `ContainsChanges`
on the file and its ancestor directories. The file participates in the
changed-only filter and each directory shows a change dot. Supply `Status`,
`StatusLabel` and `StatusTone` for the file's status letter, description and
color. `Ignored` mutes the name and `LinkTarget` supplies the link destination.
Accessible row labels keep the name first, followed by these facts.
Trailing status letters use plain
12px colored text without a filled badge. Dots, locks, links, status letters and
retry/loading glyphs share centered 24px trailing slots, aligned with the
toolbar's last action and its 8px edge inset. No status is inferred from icon color.

`HoverTrailing` optionally builds per-row quick actions revealed on pointer
hover, keyboard focus on the current row, or focus inside the overlay. Use
`State.IsDirectory(item)` inside the callback to differentiate directories from
files. Return `true` when content was rendered so `Modified` and `Status`
accessories fade in place (while keeping link, loading, retry, and read-only
indicators visible), or `false` (for example on directories) to leave all
accessories intact. Pointer clicks or drags starting on `HoverTrailing` stay
isolated from row selection and tree drag-and-drop; `Tab` reaches the overlay
from the focused outline and `Shift+Tab` / `Escape` return focus cleanly.
`HoverTrailing` is automatically omitted on docked rename rows, inline rename
targets, disabled trees, and active drag gestures. If an ancestor can disable
the tree between press and release without a frame in between, recheck the
host’s permission in the quick action handler before acting.

`Trailing` optionally builds host-supplied metadata or independent controls for
each original `filetree.Item`, after the built-in accessories. It runs when the
row mounts. Bind changing metadata to signals inside the supplied controls.
Selection and sibling updates preserve these controls. Wrap the tree in
`ui.DynamicOn` to swap trailing builders across mounts. `TrailingWidth`
reserves the same width for every row (76 DIP when omitted), so folders and files
can share an aligned count/statistics column. A compact chain passes its last
directory's original item. Keep each control’s pointer and keyboard actions
independent of file activation and selection. File submission, F2 and Shift+F10 require focus on the tree
itself. While a child control has focus, unhandled tree commands cannot act on
the cursor. Keep important facts in `StatusLabel` so the accessible row label
includes them.
Guides, disclosure marks, row insets and focus outlines follow the native writing
direction.

The header offers new-file/folder actions for the selected directory or a
file's parent, falling back to the active file's parent when nothing is chosen.
It also offers refresh, reveal, collapse-all and the same object menu.
`OnRefresh` receives the original root `FileRef` with literal `CWD`/root path;
the host publishes its snapshot and controls `Refreshing`. Busy refresh blocks
the button and F5 without claiming a successful read. Refresh preserves
expansion/selection through the normal snapshot APIs.

## Object actions and results

Rows have a shared context menu; the header offers the same commands for the
keyboard cursor. Right-click does not choose a different file. When
`Options.OnOpenInTab` is provided, file rows prepend an `Open in tab` entry at
the top of the menu (omitted for directories). The `Copy`
submenu copies the item's Absolute Path, Relative Path (formatted against
`Options.RootPath` when provided, falling back to the literal path), or File
Name to the native clipboard. F2 starts a name draft when
structural actions are enabled. Shift+F10 opens the cursor's object menu.
Rename selects the filename stem, leaving its extension; dotfiles and folders
select their complete name. Rename uses an inline native input; creation
uses a retained input identifying its original directory. Escape/Cancel drops
only an unsent draft. Enter/Confirm sends the same frozen request.
When a draft's row is filtered, collapsed or removed, its original path and
editor remain available in a draft row at the top of the tree. The native
input stays mounted and keeps its selection and undo history. Creation uses
a separate stable directory draft above the tree. An unavailable target cannot submit,
and its unsent draft can still be cancelled.

`OnAction` receives creation, rename, deletion and movement intents. Availability
respects component/node read-only state, missing callbacks and pending results;
creation actions (`FileTreeNewFile` and `FileTreeNewDirectory`, including
`State.Request` and draft confirmation rechecks) also require the target to
remain a writable directory. The host owns detailed eligibility, confirmations and authoritative changes;
the component never claims a delete, move or save happened by emitting intent.
Rejecting a name preserves its draft. A request outstanding during a selection
change keeps its original target; duplicate submission is blocked.

Publish host changes with `Replace` or `Invalidate` before calling
`ResolveAction(request, "")` for confirmed success. A confirmed failure passes
its explanation instead, preserving the name for correction/retry. A stale or
modified request is rejected. For unknown outcomes leave the request pending
and reconcile that original operation; do not manufacture a failure or resend.

With `OnAction`, native list dragging can move original selected objects to a
directory. Selected descendants of selected parents are removed from the
request. The component rejects files as targets, cycles, same-parent no-ops,
read-only objects and different sources. `CanMove` adds host restrictions; it
must be a fast, side-effect-free check. Allowed/rejected targets show distinct
outlines. The tree requests an in-window move. The host performs the write.
An allowed closed target expands after 600ms of hover, requesting at most one
pending directory read. Leaving/cancelling the drag stops that hover intent.
Linked directories are not move destinations. Drop/menu/focus outlines are
painted without changing row geometry.

Set `AllowExternalDrag: prop.True` to allow dragging files, multi-selections, or
directories out of the tree to external drop targets such as
[`Composer`](composer.md) even when `ReadOnly` is true or `OnAction` is nil;
intra-tree moves still require `OnAction != nil && !ReadOnly`.

`Status`/`StatusLabel`, `ReadOnly` and optional `Icon` are host-supplied facts.
Automatic extension icons describe file types only. They infer no Git state.

## Performance and examples

Snapshot changes rebuild the index of loaded nodes. Search and display filters
update the projection. The native tree still traverses expanded branches when
its rows change, even though it mounts only the viewport rows. Hidden trees
keep local state. When discarding a tree, cancel pending reads and host work.
There is no shared unbounded query or history cache.

The File Tree module starts with the file type icon reference, followed by
basic, multiple-selection, lazy/error, search/reveal, status, action,
compact-directory, 5,000-file and explorer-detail examples. The interactive
trees consume this same public component. The action and read examples use
an in-memory host.

## Complete application

Refresh toggles the modified indicator on `README.md` by publishing a new
in-memory snapshot. Selecting a file logs a preview. Enter logs a permanent
open. The close handler cancels outstanding tree reads. A host with background
workers must also cancel those workers.

```go
package main

import (
	"log"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/filetree"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func main() {
	mygo.App.WhenReady(func() {
		tree := &filetree.State{
			Ref: filetree.FileRef{Server: "local", Session: "demo", Root: "/workspace", Source: "memory", Window: "main"},
		}
		modified := false
		publish := func() {
			tree.Replace([]*filetree.FileNode{
				{ID: "readme", Name: "README.md", Path: "/workspace/README.md", Modified: modified},
				{ID: "main", Name: "main.go", Path: "/workspace/main.go"},
			})
		}
		publish()
		view := func() {
			filetree.FileTree(tree, filetree.Options{
				Label: prop.Str("Project"), Height: 352, Search: true,
				OnRefresh: func(filetree.FileRef) {
					modified = !modified
					publish()
				},
				OnActivate: func(item filetree.Item, permanent bool) {
					if permanent {
						log.Printf("Pin %s", item.Ref.Path)
					} else {
						log.Printf("Preview %s", item.Ref.Path)
					}
				},
			})
		}
		window := mygo.NewWindow(mygo.WindowOptions{
			Title: "File tree", Width: 520, Height: 480,
			Content: ui.View(view),
		})
		window.OnClosed(tree.CancelReads)
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```

[Implementation](../../ui/filetree)
