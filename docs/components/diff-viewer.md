# Diff Viewer

`diffviewer.DiffViewer` adds the shared code palettes and compact frame to MyGo
`editor.DiffView`. The native engine owns split/unified alignment, intraline
highlighting, context expansion, scrolling, selection, find, go-to-line, new-side
editing and undo. The public API is the `diffviewer` package.

Example imports for this page:

```go
import (
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/diffviewer"
	"github.com/mira-lake/mila-ui/ui/prop"
)
```

```go
// Initialize once for this document and window.
comparison := editor.DiffState{
	Old:            editor.NewBuffer(oldSource),
	New:            editor.NewBuffer(newSource),
	KeepScrollbars: true,
}
comparison.Old.SetLanguage(editor.LanguageNamed("go"))
comparison.New.SetLanguage(editor.LanguageNamed("go"))

diffviewer.DiffViewer(&comparison, diffviewer.Options{
	Title: prop.Str("config.go"), OldTitle: prop.Str("base"), NewTitle: prop.Str("working"),
	Height: 340, Controls: true, CopyNew: true,
	Style: codeblock.CodeStyleMila, ColorMode: codeblock.CodeColorAuto,
})
```

Keep one non-nil `editor.DiffState` per mounted comparison and window. Use
`ui.DynamicOn` with the state pointer to switch comparisons. Only views of
the same document should share a buffer. Load text or call `SetPatch`
when the host receives a new snapshot. The returned element is the viewer
frame. Use `comparison.Focus()` to focus the native diff.

Edits through either buffer update the viewer directly. Replacing a buffer
resets the viewport and line selection. For changes to buffer
pointers, annotations or other native fields, bind `Revision` to a
`uint64` signal getter and increment it after each change. `Editable` (`prop.Bool`) binds
editing permission. With `Layout` (`func() editor.DiffLayout`), the toolbar proposes a layout through
`OnLayoutChange` and the host publishes the accepted value. Otherwise the
toolbar sets `comparison.Layout` before notifying the host.

The toolbar navigates changes, switches layout, wraps, shows line numbers,
expands/collapses context, toggles native find/go-to-line and optionally copies
New. It reads the actual native panel state, including panels opened by keyboard
shortcuts on either side. Enter activates the focused toolbar button inside
native lists. Escape from a focused field or button in a default tool panel
closes that panel and returns focus to its editor side.
Find counts omit folded lines until Replace All expands the context and replaces matches in the new text within the search scope.
The close button follows the previous and next match buttons.
An open find bar follows changes to New's editing permission and closes the
replacement row on return to read-only mode. Only a growing find strip can
adjust scrolling to keep a previously visible match in view. Empty comparisons
leave room for find and go-to-line controls, using the configured viewport
height as a minimum when both buffers are empty and `FitContent` is enabled.
Hidden owners keep native find state without displaying the controls.
Configure custom native part renderers on the state before mounting. The
viewer tracks panel visibility and delegates rendering to supplied callbacks.
The comparison titles form a single caption; they do not pretend the draggable
split is fixed at 50%.

`Height` bounds the viewport (default 340). Native `FitContent` instead measures
the full supplied text while clipping custom gutter overlay draws to the visible viewport bounds.
Set `Options.Frameless` to suppress the outer card border and corner radius when embedding diffs inside a continuous multi-file stream or inline preview.
Set `Options.ShowScopeContext` to include the nearest enclosing function or type heading in collapsed-context separators. Reduced motion (`theme.WithReducedMotion`, `motion.Adopt`, or the system preference) snaps toolbar and viewer transitions. Native rendering virtualizes visible rows; initial diff
computation and full-text copy still scale with the supplied text. Statistics are
cached by both buffer identities, buffer versions, effective native editability,
and whitespace mode. While
`Comparing()` is true, a visible status bar shows a pending state and toolbar
(`Controls`) hunk navigation disables until comparison completes, then triggers
a refresh automatically. The six palettes listed by `codeblock.CodeStyles()` and local color
modes reuse [CodeBlock](code-block.md); the entire frame, native panels and
popups share that local appearance. Unmounting restores an explicit host
`DiffState.Theme` if the viewer still owns the slot. When the initial theme
was nil, the resolved palette remains available on the state.

`DiffState.NoBackground` is honored verbatim across all appearances (including
OLED pure black); the viewer does not override it automatically. When
`!NoBackground` and `!NoLineNumbers` (and comparison is complete with hunks
present), added and deleted row tints extend continuously across the line-number
gutter in both split and unified layouts. Selected lines, flagged warnings,
and two-sided connector changes retain their native gutter colors. Tints
respect soft-wrapped rows and annotations. Native change bars or classic `+`/`-` signs,
colored line numbers, intraline highlights and text selection still apply.

In split view, gutter marks on either side reserve the same space in both
panes, even with line numbers hidden. Intraline highlights follow the
editor's pairing when a change has more lines on one side. With
`DiffState.Connectors`, the active outline follows each pane's changed
rows independently and hunk actions follow the New pane. Only the Old half
of a collapsed connector separator offers expansion controls. A line-zero
annotation on an empty side appears once, below the comparison if the
native pane has no row for it.

## Editing and hunk actions

`Options.Editable` controls typing in New in both layouts. When nil, it
preserves `comparison.Editable`. Changes refresh the comparison statistics
and the visible status bar. In split mode, `comparison.EditableOriginal`
independently enables typing in Old, even when New is read-only. In unified
mode Old is always read-only. Native undo/redo commands remain available
through `comparison.Run`.
`HunkActions` is a separate explicit opt-in for memory mutations: Revert places
Old lines back in New; Keep adopts New lines into Old. Enabling hunk actions
authorizes those mutations even if typing is disabled. Neither operation saves
a file, stages Git changes, confirms persistence or establishes an authoritative
saved baseline. File saves use the existing `FileDocument` (`ui/codeeditor`) contract.
A shared [CodeEditor](code-editor.md) can use `comparison.New` as its Buffer;
views retain independent caret/scroll state and share text/undo.

Use `RenderHunkActions` with a `func(bar ui.Element, a *editor.DiffHunkActions)`
callback for host actions. Copy `a.Hunk`, original document
identity and both buffer versions when building the bar. Freeze those values
in an action request; deliver receipts to the original owner and reject stale
versions. Never retain native parts (`a`, find/go-to-line parts or elements), a
Context, or a callback capturing them for delayed work. The gallery simulates
review receipts and never executes Git.

## Selection and annotations

`LineSelection` and `OnLineSelection` report `DiffLineRange`: side plus zero-based
inclusive Start/End. Hunk ranges are zero-based with exclusive ends. Keep these
contracts distinct. Read `SelectedLines()` in `OnLineSelection` to distinguish
a cleared selection from the first line of the old version.

In the gallery, click the gutter + in split view. In unified view, click a
single line number and use the comment button beside the file name. The
native unified hover button targets the new pane, so the example disables
`OnGutterButton` there via `OnLayoutChange` and checks the selected side and
line again on activation. An unchanged row uses the side reported by the
editor. The draft heading shows the version and one-based line number.
Drafts survive Esc and page changes in this session until dismissed.

Supply `Annotations` with stable keys, side, line and height; `RenderAnnotation`
composes existing controls. Comment drafts belong to the original document and
comment ID. Persisting, relocating after source edits, permissions, revisions and
submit receipts are host responsibilities. The gallery's local draft example is
read-only comparison text and does not imply a comment service.

## Supplied patches and non-text input

Parse a host snapshot once with `editor.ParsePatch`. Check errors, binary/mode-only
changes and file count before calling `SetPatch` on an independently retained
state. Partial patches preserve original coordinates/section headers; omitted
lines are unknown, not a complete reconstructed file. Both native buffers are
normalized editor text. `CopyNew` copies New, including edits, with normalized
LF. For partial patches it covers the supplied segments only. The overlay
uses the largest line number in patch headers seen so far. A later hunk
that needs more digits can widen the overlay when its header first appears. The toolbar shows
“New text copied” after the clipboard accepts the write. “Copy failed” allows an
immediate retry. The two-second result belongs to the current New buffer and
edit version. The native Copy menu item exports the selection in the active pane.

Retain the original raw patch separately for exact byte copy using an `Actions`
header slot and the clipboard service. Binary, malformed, unreadable and
metadata-only changes need their own honest host presentation. When both `Old`
and `New` buffers are empty (and not currently comparing), the viewer renders a
centered pass-through empty-state prompt overlay inside the viewport; an empty
text diff is not an error state. Repository observations, original scope/file identity
and complete/partial patch authority already belong to the caller's repository
model; this lower-level component does not replace it.

## Isolated read-only previews

`diffviewer.ReadOnlyPreview` mounts an isolated read-only comparison over a
caller-retained `*editor.DiffState` without mutating it. It mirrors `Old`,
`New`, `SplitPercent`, `Layout`, `Inline`, `Indicators`, `ContextLines`,
`ExpansionLines`, `ExpandUnchanged`, `NoBackground`, `NoLineNumbers`, `Wrap`,
`FitContent`, `ScrollPastEnd`, `KeepScrollbars`, `NoScrollbars`, `Font`,
`LineHeight`, `TabSize`, `Annotations`, and unwrapped native part renderers
(`RenderAnnotation`, `RenderSeparator`, `RenderFindBar`, `RenderGoToLine`).
Editing, hunk actions, custom key bindings, line selection, and gutter
callbacks are suppressed, and other `editor.DiffState` fields (such as
`SideMin`, `Connectors`, `IgnoreWhitespace`, `NoCaretFind`, and
`BracketColors`) are not mirrored. Hooks installed by a simultaneously mounted
`DiffViewer` on the same source state are unwrapped before mirroring.

```go
diffviewer.ReadOnlyPreview(&comparison, diffviewer.PreviewOptions{
	Height:    200,
	Style:     codeblock.CodeStyleMila,
	ColorMode: codeblock.CodeColorAuto,
})
```

`PreviewOptions` exposes only the read-only preview controls (`Height`,
defaulting to 220 DIP; `Style`, `ColorMode`, `Theme`, `Frameless`,
`ShowScopeContext`, and `Revision`). Advancing `Revision` rebinds visible
native part renderers (`RenderSeparator`, `RenderFindBar`, `RenderGoToLine`) in
place while preserving split divider position and open find or go-to-line bars
unless mirrored buffers or display fields changed.

## Discoverable forms

`DiffViewer-01` through `16` cover split, unified, intraline, context, wrapping,
editing, memory hunk actions, line selection, annotation drafts, host review
intents, shared editing, palettes, partial patches, added/deleted files,
equal/empty text and a 10,000-line fixture. Each uses the same public package,
independent mounted state and matching usage. The host review and unavailable
patch choices explicitly simulate results. There is no three-way merge, real
Git/file/comment service or patch generation in this component.

For line-count readouts without mounting a diff, see
[Change statistics](diff-statistics.md). For end-of-turn multi-file change
summary cards, see [Turn changes](turn-changes.md) (`x/turnchanges`).

`DiffViewer-07` is 变更块还原与采用 / Diff Hunk Actions. `DiffViewer-10` is 变更块审核请求 / Diff Hunk Review Requests; its host intent contract is unchanged.

[Implementation](../../ui/diffviewer)
