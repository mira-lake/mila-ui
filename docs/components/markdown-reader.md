# Markdown Reader and streaming

`Reader` composes MyGo's native Markdown stream, selection,
parser/layout caches and `CodeBlockView.Body`. The host owns the source,
transport and completion status.

Example imports for this page:

```go
import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/markdown"
	"github.com/mira-lake/mila-ui/ui/prop"
)
```

```go
var reader markdown.State
reader.Native.OnLink = openOriginalDocumentLink
markdown.Reader(&reader, source, markdown.ReaderOptions{
	Title: prop.Str("README.md"), Height: 340, Controls: true, CopySource: true,
	Style: codeblock.CodeStyleMila, ColorMode: codeblock.CodeColorAuto,
	Streaming: func() bool { return !done.Get() },
	Paused:    func() bool { return !active.Get() },
})
ui.Show(func() bool { return done.Get() && reader.Revealed() }, showDeliveredMetadata)
```

In this view, `source` is a `*ui.Signal[string]` holding the complete text so
far. `done` and `active` are boolean signals. The host supplies a link handler
`func(string) bool` and a metadata view `func()`. Return `true` when the host
handles or blocks a link. Return `false` to let MyGo scroll to an anchor or
open a safe URL. A recognized file link calls `FileLinks.OnOpen` and skips
both the host handler and default navigation. A fixed document can pass a plain
string and leave streaming off.

An asynchronous source can be a `*ui.Async[string]` or a getter that reads it.
The first document to arrive updates heading tracking and table layout and
clears copy feedback for the previous source.

The returned element is the reader frame. `reader.View()` tracks the mounted
native Markdown view and returns nil when unmounted. Use `reader.Revealed()`
inside a binding to follow reveal progress. Keep one zero-value `markdown.State`
per mounted document and window. Do not copy it after use. Call `Reset()` when
clearing or detaching it. To share selection across messages, set `Native.ShareSelection`
and provide a native `Selectable` parent. When that `Selectable` parent is a
`ui.List` using `FollowEnd()`, latch a pause on any non-empty `SelectedTexts()`
while streaming and call `HoldPlace()` before layout while still at the end,
visible, and growing. Once growth moves past the end, native `FollowEnd()` holds
the position even if the selection clears, and calling `ScrollToEnd()` or letting
the user scroll back to the end resumes following without re-pausing on the prior
selection.

A positive `Height` bounds the vertical viewport. Use `reader.Scroll()` to
access its retained scroll state. With zero height the reader flows in its
parent, which suits message-list rows. Keep the same reader mounted while
a message grows. Native Markdown caches parsing and text layout. A bounded
viewport still lays out the full document. Split very long content into
sections or messages at the host layer.

## Typography and code appearance

The reader uses `Typography.ReadingFont` and `Typography.ReadingSize` from the
theme. The standard reading size is 16 DIP. The default line height is
`theme.LineHeightReading` (1.7). Headings use weight 600 and the last level
is muted. Set `BodySize` to scale headings, code and block spacing together
without changing the window font. The native renderer accepts fractional DIPs.

| Reading role | Compact example (`BodySize: 14`) | Standard theme (16 DIP) |
| --- | --- | --- |
| H1–H6 | 28 / 22 / 18 / 16 / 14 / 14 | 32 / 25.1 / 20.6 / 18.3 / 16 / 16 |
| Paragraph spacing | 12 | 13.7 |
| Heading space before / after | 24 / 8 | 27.4 / 9.1 |
| Tight list spacing / indent | 4 / 24 | 4.6 / 27.4 |
| Code font / block padding | 13 / 12 | 14.9 / 13.7 |

The 16 DIP column is shown rounded to one decimal for documentation only. Prose
keeps 1.7 line height and code 1.5 at either scale. Compact UI titles, labels and
metadata retain their separate roles in the [design foundation](foundation.md#typography-and-control-scale).

Automatic color mode leaves the reader's background transparent, so prose and
adjacent messages share the host's reading surface. Explicit light/dark modes
paint their scoped background. The host owns outer padding and reading width;
the gallery uses a centered document surface up to 760 DIP wide, 20 DIP inner
padding and an explicit 16 DIP body. Short examples flow naturally; long
documents and streaming replies keep bounded viewports. The compact filename
toolbar is secondary to the document, with 16 DIP separation before its body.

`Style` selects the same six code palettes (Mila, Classic, Catppuccin, GitHub, Tokyo Night and Dracula) listed by `codeblock.CodeStyles()` as
[CodeBlock](code-block.md), [CodeEditor](code-editor.md) and
[DiffViewer](diff-viewer.md). It styles fences, while prose retains its reading
palette. `ColorMode` scopes light/dark to this reader. `Theme` optionally supplies
an immutable native theme snapshot; its zero fields use native defaults. Unless
the supplied `Theme.TableMaxColumn` (`ReaderOptions.Theme`) is positive,
`Reader` automatically tightens `TableMaxColumn` to fit the available
reading width (after subtracting active `FocusRail` and scrollbar gutters), which
reduces overflow where the columns fit at the readable minimum (7 em).
A positive `TableMaxColumn` sets the caller's cap. When only column widths
change during streaming, a mounted view can keep its layout until the stream
ends. The reader then checks whether the table needs a new layout.
Replace custom theme or token snapshots when changing them. The component
owns `reader.Native.Theme`. Set visual overrides through the options.

Native `CodeBlockView.Body` preserves continuous selection through prose, lists,
tables and code. Each code block retains the original parser's language token
cache and chunks. Unknown languages remain plain. Set `Native.WrapCode`
before mounting, then use
`SetWrapCode` or the toolbar toggle to switch between wrapping and local
horizontal scrolling.

`CopyCode` enables **Copy code** on the default fence once it closes. It
copies the parser's code lines, including their final LF. The button uses
the window locale and shows “Copied” after a successful clipboard write or
“Copy failed” on refusal. You can retry immediately. A pointer click keeps
focus in place. A focused button accepts Enter and Space. Turning `CopyCode`
off and on starts with a fresh button.

`ReadingMarkdown()` returns native options with default reading typography,
a monospace code face and no fence copy button. It works outside a window.
Use it for native selection and host callbacks without the composed reader's
toolbar or viewport.

## Source, rendered copy and hiding

To prevent stack overflow on pathological nesting, the reader applies a
linear ceiling of 32,768 nestable inline delimiters (`*`, `_`, `~`, and `![`,
including characters inside inline code spans). When the full document is
within that ceiling, source goes straight to the native parser unchanged and
streaming updates keep progressive word-by-word reveal. When the full document
exceeds 32,768 delimiters, that update appears at once so intermediate
streaming prefixes cannot turn incomplete non-paragraph blocks or table
headers into unchecked paragraphs, and any paragraph, heading, or table cell
above 32,768 delimiters renders verbatim as plain text while neighboring
blocks stay formatted. Switching back to a document within the ceiling
immediately restores progressive reveal. Code fences and ordinary text length
do not trigger verbatim fallback on their own.

The reader joins some CJK soft breaks. `CopySource` copies the exact supplied
string, including CRLF, tabs and trailing spaces. The source button
shows success only after a clipboard receipt. A refused write shows “Copy failed”
and can be retried immediately. Feedback lasts two seconds for the current
source and reader. Native Ctrl/Cmd+C copies the rendered selection. The native
Copy as Markdown action derives Markdown from the displayed selection or
document. Use `CopySource` for byte-exact export.

Append text and signal completion on the same mounted reader to preserve
native selection. Keep separate scroll states for rendered and source modes.
The gallery uses `RawBlock` for raw text. Rendered selection positions do
not map directly to raw syntax, so select again after switching modes.
Its mode action says “View source” in rendered mode and “View rendered” in
source mode, so the label describes the available transition.

## Long replies in a scrolling transcript

For a headerless, inline reader, keep a zero-value `markdown.FlowLayout`
with each message and pass it through `ReaderOptions.Flow`. Use
a nil reader state, `HideHeader: true` and zero `Height`. The layout keeps
section heights when the row leaves the viewport. When a live reply
returns, existing text appears immediately and the next updates resume
the stream animation. The host retains the source and scroll position.

The reader groups long, mixed documents at top-level block boundaries.
It builds nearby sections and keeps the ends available for selection.
Dragging a selection across sections keeps the selected range mounted.
Opening the text context menu or invoking Select All can mount every section.
To copy all the Markdown directly, clear the selection and use Copy as Markdown.
A single large table, list or code fence stays together.

Documents with link definitions, footnotes or links to headings keep a
single view. If an append introduces a document-wide reference during
selection, the last section keeps receiving text. The reader switches
to a single view and resolves the reference when the selection clears.

A retained `State`, a bounded viewport, a visible header,
`Find`, `TrackHeadings`, `FocusRail` or a custom `Theme` also keeps the
single view and its document-wide controls.

## Streaming and visibility

`Streaming` reports that more bytes may arrive. Publish accumulated snapshots
to the original message's signal on the UI thread. For background work,
capture `ui.Current()` before starting the worker and use its `Post` method
to apply updates after checking the message is still current. On completion,
set `done` to true. The final fade can continue after delivery. Conversely,
`reader.Revealed()` can be true between bursts while the stream is still open.

New prose fades in over 700 ms by default. Adaptive pacing catches up with
large bursts. Code fences keep their native block fade and syntax highlighting.
Completed documents first opened for reading appear immediately. Configure
`Native.Reveal` to change the unit, catch-up time and fade duration. A negative
`Fade` disables fading. The reader uses a copy of the configuration.
When paused, hidden by the window or running with reduced motion, the reader
shows available text immediately while preserving incomplete streaming syntax.
Pausing the presentation leaves the transport running. Gallery token timers
are finite and pause while the form is inactive.

## Callbacks and transparent fallbacks

Host `Native.OnLink`, `LinkMenu`, `Anchor`, `AnchorBlock`, `Resolve`, image,
HTML, code, math and other native callbacks remain available. Call `reader.Refresh()`
after changing native configuration on a mounted reader. The default fence
face is installed only when `Native.CodeBlock` is nil. Never retain code-block
parts or elements in background work. Normal native links follow the
SDK's policy; applications supply their own original-document action policy.

A nil `LoadImage` loads no image/network data and displays the image description.
HTML blocks and math remain text/TeX without an explicit renderer. The `mermaid`
fence remains source unless a host renderer is supplied. This component adds no
formula/diagram engine, shell execution, automatic source formatter or file I/O.
The existing `FormatJSON` contract remains separate.

## Gallery and shared usage code

`MarkdownReader-01`–`14` cover typography, inline text, lists/tasks, quotes/alerts,
tables, links/anchors, code, wrapping, palettes/density, source mode, fallbacks,
long-document navigation, document find, and the reading focus margin rail. `MarkdownReader-15`–`18` cover finite simulated append,
incomplete syntax, selection during append and message selection/following.
Each animated detail form owns its timer only while its catalog page is
active, and starting it again resets the finite source before the next append.

The shared gallery usage frame also uses this public reader with a native code
Body hook for Go syntax. It caches one safe fence wrapper for the current snippet;
its existing complete-source clipboard action and whole-block folding still use
the original snippet. Highlighting does not automatically reindent source or add
language formatting actions. Native rendered selection may normalize code line
endings; original snippet export remains the exact supplied string.

## Reading focus margin rail

Set `ReaderOptions.FocusRail` to draw a quiet vertical indicator in the
leading margin that tracks the active top-level reading block as the viewport
scrolls. Its zero value is false, keeping existing layout, margins and block
hooks unchanged.

When enabled, the reader reserves a narrow leading gutter (flipped in RTL
layouts) and measures each top-level block's committed vertical span, skipping thematic breaks and footnote definitions, through the
native block hook chain while preserving `TrackHeadings` and any caller-owned
`Native.Block` callback. Scrolling to the top locks the first block; scrolling
to the bottom locks the last block; in between, the indicator tracks the block
crossing the upper reading anchor line and holds its position across inter-block
margins to avoid flicker. Transitions animate both vertical position and height
and clip strictly to the viewport bounds.

Reduced motion (`theme.WithReducedMotion`, `motion.Adopt`, or the system
`ReduceMotion` preference), `Paused`, or hidden window state snaps the
indicator immediately with zero idle animation frames. Use `State.FocusRailBlock`
and `State.FocusRailRange` to inspect the active block or rendered span in
content coordinates without retaining any `Element` or `Context`. Switching
source resets previous block geometry cleanly. `MarkdownReader-14` defaults to
conversation mode using the standalone `FocusRail` spanning multiple replies
alongside untracked tool rows and user messages, and includes a mode switcher for
single-document `ReaderOptions.FocusRail` across mixed headings,
paragraphs, lists, quotes, tables and code fences. For standalone `FocusRail`,
retain one `FocusRailState` for the shared viewport, enable the rail, call
`FocusRailScope.Track` in vertical flow order with a stable sibling key for each
reply or reading block, and inspect tracked geometry through
`FocusRailState.ActiveBlock()` and `FocusRailState.Range()`. Build tool and
status rows outside Track to skip them. A positive Height creates a bounded
scroll viewport; zero flows in the parent. Read the measured range in a reactive
binding to follow committed layout. Call `FocusRailState.Reset()` to stop animation loops and clear tracked markers.

## Measured heading navigation

Enable `TrackHeadings` to connect the reader to a
[table of contents](table-of-contents.md). In a reactive binding,
`reader.Headings()` provides a detached snapshot
of committed layout and updates when measurements change. The snapshot can be
empty after a source change. A host block renderer that handles a heading or
replaces its container omits that heading from the outline. The remaining
headings keep revision and source-offset identities. Parser extensions
determine their labels. Labels omit inline formatting tags and use the displayed
number for a resolved footnote.

`reader.ScrollToHeading(id, offset)` requires a bounded viewport and a current
heading ID. The offset is measured in DIPs below the viewport top. Negative
offsets clamp to zero.

## Find in document

Enable `ReaderOptions.Find` on a complete document.
Streaming, paused, hidden or disabled readers do not enable find.
Keep the reader mounted when updating the same document's source. A disabled
reader retains its find button. Streaming and pause changes leave custom
header actions mounted. If find closes automatically while another control
has focus, that control keeps focus.

`Controls` enables the header’s code-wrap toggle. `Find` independently enables search on supported documents. `HideHeader` hides both header buttons while the scoped find shortcut remains available.

The header button or scoped Ctrl/Cmd+F opens a compact query bar and focuses it.
Literal, case-sensitive, non-overlapping matches include headings, prose,
lists, table cells, link labels and code. Inline emphasis and link boundaries
do not break a visible word. Search skips Markdown delimiters, link destinations,
block-level HTML comments, invisible inline anchors and blocks handled by `Native.Block`.
Inline HTML comments appear verbatim and are searchable. Search includes inline image
descriptions and the text of HTML and math fallback blocks. Matches stay
within one block or table cell.

The status is `current/total`, with `0/0` for an empty query or no results.
Enter and Shift+Enter move forward and backward, as do the arrow buttons.
Navigation wraps at either end. During IME composition, the search field
ignores these key combinations and Escape. A single result stays selected.
The current match uses the brand highlight. Other matches use blue.
Code and table matches use outlines when an opaque fill would cover the text.
With a positive `Height` and a mounted viewport, the reader
scrolls to a new match. A repeated jump to the same match can leave manual
scrolling intact. At zero height the reader leaves parent scrolling to the host.
Resizing or changing font size updates the highlight geometry. Escape or close
removes decorations and returns focus to the reading surface without replacing
it or editing source.
Original native selection, copy, links and heading anchors remain available.

Use `SetFindOpen` and `SetFindQuery` to control search. Bind to `FindCurrent()`
and `FindCount()` for the result position and count. Search covers the full
document. In a bounded reader, a new match takes precedence over a pending
heading jump. The reader reveals the match after layout, including matches
in horizontally scrolled code. Search follows the unwrapped lines of a
display math block. If a formula or table extends beyond the viewport,
its highlight can shift after you scroll that block horizontally.

`MarkdownReader-13` shows a long guide with seven occurrences of “压缩”, including
formatted text, a link, a table and code. Its style, color mode and body-size
controls operate on the same retained reader.

When a stream completes, the final reveal may still be finishing. Search
follows the text available to the reader as the reveal advances.

`MarkdownReader-10` is 预览与源码 / Markdown Preview and Source; `MarkdownReader-11` is 媒体与备用显示 / Markdown Media and Fallbacks.

[Implementation](../../ui/markdown)
