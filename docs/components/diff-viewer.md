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
Hidden owners keep native find state without displaying a floating panel.
Configure custom native part renderers on the state before mounting. The
viewer tracks panel visibility and delegates rendering to supplied callbacks.
The comparison titles form a single caption; they do not pretend the draggable
split is fixed at 50%.

`Height` bounds the viewport (default 340). Native `FitContent` instead measures
the full supplied text while clipping custom gutter overlay draws to the visible viewport bounds.
Set `Options.Frameless` to suppress the outer card border and corner radius when embedding diffs inside a continuous multi-file stream or inline preview.
Set `Options.ShowScopeContext` to include the nearest enclosing function or type heading in collapsed-context separators. Reduced motion (`theme.WithReducedMotion`, `motion.Adopt`, or the system preference) snaps toolbar and viewer transitions. Native rendering virtualizes visible rows; initial diff
computation and full-text copy still scale with the supplied text. Statistics are
cached by both buffer identities, buffer versions, and `Editable`; while
`Comparing()` is true, a visible status bar shows a pending state and toolbar
(`Controls`) hunk navigation disables until comparison completes, then triggers
a refresh automatically. The six palettes listed by `codeblock.CodeStyles()` and local color
modes reuse [CodeBlock](code-block.md); the entire frame, native panels and
popups share that local appearance.

`DiffState.NoBackground` is honored verbatim across all appearances (including
OLED pure black); the viewer does not override it automatically. When
`!NoBackground` and `!NoLineNumbers` (and comparison is complete with hunks
present), added and deleted row tints extend continuously across the line-number
gutter in both split and unified layouts (skipping selected lines and respecting
soft-wrapped rows and annotations). Native change bars or classic `+`/`-` signs,
colored line numbers, intraline highlights and text selection still apply.

## Editing and hunk actions

`Editable` permits typing into New, including in unified mode; toggling it
refreshes the cached comparison statistics and status bar (when shown) alongside
`Comparing()` transitions. Old stays
read-only. Native undo/redo commands remain available through `comparison.Run`.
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
contracts distinct. `OnGutterButton` reports the original line/range by value.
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
LF. For partial patches it covers the supplied segments only. The toolbar shows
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

## Turn changes summary card

`diffviewer.TurnChanges` renders a read-only turn-end file changes summary card
(`TurnChanges-01`) composed from `diffviewer.DiffStats`, optional embedded
`diffviewer.DiffViewer` previews, and `ui/theme` panel surfaces across Moon
Light, Moon Dark, and OLED Pure Black appearances.

```go
// Retain one disclosure state per turn and window.
var summaryState diffviewer.TurnChangesState
files := []diffviewer.FileChange{
	{
		ID: "turn_changes.go", Path: "ui/diffviewer/turn_changes.go",
		Kind:  diffviewer.FileAdded,
		Stats: diffviewer.DiffCounts{Added: 42, Deleted: 0, Status: diffviewer.StatsComplete},
		Diff:  &comparison,
	},
}

diffviewer.TurnChanges(&summaryState, files, diffviewer.TurnChangesOptions{
	VisibleLimit: 5,
	OnOpenDiff:   func(diffviewer.FileChange) {},
	OnOpenFile:   func(diffviewer.FileChange) {},
})
```

Pass a reactive list (`*ui.Signal[[]diffviewer.FileChange]` or `func() []diffviewer.FileChange`)
as the second argument for replacement snapshots and use stable file IDs to preserve
disclosure across reordering. Advance `Revision` (`func() uint64`) after replacing a
preview's buffers or changing its presentation. With `OnStateChange`, assign
the accepted proposal to the shared state and call `summaryState.Refresh()`.

- **Default collapsed state**: zero-value `TurnChangesState` starts collapsed as
  a single-line summary bar showing the file count and aggregated `+N −M`
  statistics. A `nil` state renders all files open without card-level collapse
  or overflow toggles (so entries are never hidden without a toggle).
- **Honest aggregate statistics**: when `Total` is `nil`, line counts sum with
  uint64 saturation across `StatsComplete` and `StatsPartial` entries; if any
  entry is `StatsPartial`, `StatsPending`, `StatsUncountable`, or
  `StatsUnknown`, or if the sum saturates `math.MaxUint64`, the combined header
  renders as `StatsPartial` (`≥`) rather than claiming complete coverage.
- **Caller order and folding**: files render in caller order (hosts may place
  the most recently updated files first). When `state` is non-nil,
  `VisibleLimit > 0` folds additional rows behind an inline show-more/show-less
  toggle.
- **Row layout, icons, and tint concentration**: each row shows a disclosure
  chevron slot, an optional file-type icon (`HideFileIcons` hides it;
  `IconTint: theme.TintPercent(0)` mutes it), bold filename, narrow-safe muted directory path,
  right-aligned tabular `DiffStats`, a fixed 18-DIP borderless single-letter
  status column (`A` for `FileAdded`, `D` for `FileDeleted`, `R` for
  `FileRenamed`, with hover tooltips carrying full localized semantics and
  previous path for renames; `FileModified` leaves the cell blank, and the
  column collapses to zero width when all visible rows are `FileModified` or
  `HideKindBadges` is set; `BadgeTint` scales semantic color concentration via
  `theme.Tint` defaulting to `40%`), and view-only trailing icon actions behind
  a subtle hairline divider.
- **Read-only inline preview and layered Escape**: clicking a row toggles its
  inline compact read-only `DiffViewer` (or custom `RenderPreview`) when
  supplied, with bottom view actions to open the source file or full diff. The
  built-in inline diff mirrors `FileChange.Diff.Old`/`New` and read-only display
  options into an isolated read-only state without mutating the caller's
  `DiffState` (suppressing editing, hunk actions, bindings, line selection, and
  gutter callbacks); callers providing a custom `RenderPreview` are responsible
  for keeping it read-only. When no inline preview is supplied, clicking the row
  falls back to `OnOpenDiff` (or `OnOpenFile`). Pressing `Escape` inside an open
  inline preview closes that preview and restores focus to its row; pressing
  `Escape` inside the list collapses the card and restores focus to the card
  header; externally removing or folding a focused row recovers focus to the
  overflow toggle or card header without stealing external focus.

## Discoverable forms

`DiffViewer-01` through `16` cover split, unified, intraline, context, wrapping,
editing, memory hunk actions, line selection, annotation drafts, host review
intents, shared editing, palettes, partial patches, added/deleted files,
equal/empty text and a 10,000-line fixture. `TurnChanges-01` demonstrates the
read-only turn changes summary card paired with a round metrics footer. Each
uses the same public package, independent mounted state and matching usage. The
host review and unavailable patch choices explicitly simulate results. There is
no three-way merge, real Git/file/comment service or patch generation in this
component.

For line-count readouts without mounting a diff, see
[Change statistics](diff-statistics.md).

`DiffViewer-07` is 变更块还原与采用 / Diff Hunk Revert and Adopt. `DiffViewer-10` is 变更块审核请求 / Diff Hunk Review Requests; its host intent contract is unchanged.

[Implementation](../../ui/diffviewer)
