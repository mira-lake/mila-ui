# Diff Viewer

`diffviewer.DiffViewer` adds the shared code palettes and compact frame to MyGo v0.10.0
`editor.DiffView`. The native engine owns split/unified alignment, intraline
highlighting, context expansion, scrolling, selection, find, go-to-line, new-side
editing and undo. The public API is the `diffviewer` package.

Example imports for this page:

```go
import (
    "github.com/egoist/mygo/ui/editor"
    "github.com/mira-lake/mila-ui/ui/codeblock"
    "github.com/mira-lake/mila-ui/ui/diffviewer"
)
```

```go
// Model initialization, outside View:
comparison := editor.DiffState{
    Old: editor.NewBuffer(oldSource),
    New: editor.NewBuffer(newSource),
    KeepScrollbars: true,
}
comparison.Old.SetLanguage(editor.LanguageNamed("go"))
comparison.New.SetLanguage(editor.LanguageNamed("go"))

// In View, at a stable identity:
diffviewer.DiffViewer(c.Key("comparison"), &comparison, diffviewer.Options{
    Title: "config.go", OldTitle: "base", NewTitle: "working",
    Height: 340, Controls: true, CopyNew: true,
    Style: codeblock.CodeStyleMila, ColorMode: codeblock.CodeColorAuto,
})
```

Retain the state and buffers per original document/window. Mounted detail pages,
module stages and preview cards each need their own native view owner. Share a
Buffer only between views of the same document. Do not reset text or call
`SetPatch` on every render. The returned element is the native diff container,
not an editor input to bind/focus.

The toolbar navigates changes, switches layout, wraps, shows line numbers,
expands/collapses context, toggles native find/go-to-line and optionally copies
New. It reads the actual native panel state, including panels opened by keyboard
shortcuts on either side. Enter activates the focused toolbar button inside
native lists. Escape from a focused field or button in a default tool panel
closes that panel and returns focus to its editor side.
Default tool panels use an anchored native Overlay so
context separators cannot cover their fields or intercept clicks. Hidden owners
keep native find state without displaying a floating panel. Options and custom native part renderers stay available
on the original state. Default part renderers are installed only when absent.
The comparison titles form a single caption; they do not pretend the draggable
split is fixed at 50%.

`Height` bounds the viewport (default 340). Native `FitContent` instead measures
the full supplied text. Native rendering virtualizes visible rows; initial diff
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

Use `RenderHunkActions` for real host actions. Copy `a.Hunk`, original document
identity and both buffer versions during the current build. Freeze those values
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

## Discoverable forms

`DiffViewer-01` through `16` cover split, unified, intraline, context, wrapping,
editing, memory hunk actions, line selection, annotation drafts, host review
intents, shared editing, palettes, partial patches, added/deleted files,
equal/empty text and a 10,000-line fixture. Each uses the same public component,
independent mounted state and matching usage. The host review and unavailable
patch choices explicitly simulate results. There is no three-way merge, real
Git/file/comment service or patch generation in this component.

For line-count readouts without mounting a diff, see
[Change statistics](diff-statistics.md).

`DiffViewer-07` is 变更块还原与采用 / Diff Hunk Revert and Adopt. `DiffViewer-10` is 变更块审核请求 / Diff Hunk Review Requests; its host intent contract is unchanged.

[Implementation](../../ui/diffviewer)
