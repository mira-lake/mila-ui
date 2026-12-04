# Markdown Reader and streaming

`MarkdownReader` composes MyGo v0.10.0 `mygomarkdown.View`/`Stream`, native selection,
parser/layout caches and `CodeBlockView.Body`. It is a reader, not an editor or
transport. Keep source and authoritative completion with the host.

Example imports for this page (`markdown` is this library, `mygomarkdown` is the
native SDK package):

```go
import (
    mygomarkdown "github.com/egoist/mygo/ui/markdown"
    "github.com/mira-lake/mila-ui/ui/codeblock"
    "github.com/mira-lake/mila-ui/ui/markdown"
)
```

```go
// Outside View: retain one state per original document/window/mounted surface.
reader := markdown.State{}
reader.Native.OnLink = openOriginalDocumentLink
// In View, with the same key while this original document grows:
view := markdown.MarkdownReader(c.Key(documentID), &reader, source, markdown.MarkdownReaderOptions{
    Title: "README.md", Height: 340, Controls: true, CopySource: true,
    Style: codeblock.CodeStyleMila, ColorMode: codeblock.CodeColorAuto,
    Streaming: !message.Done, Paused: !active,
})
if message.Done && mygomarkdown.Revealed(view) {
    showDeliveredMetadata(c)
}
```

The returned element is the **current-build native Markdown view**, for native
`Revealed` and source/selection queries, not the surrounding frame or a value to
save in application state. Zero-value `markdown.State` works. Do not copy it after
use: `Native` contains an image cache. Catalog cards, retained details and module
stages each own their own state and handles. Intentional cross-message selection
uses `Native.ShareSelection` and a native `Selectable` parent.

`Height > 0` gives the original reader a bounded vertical viewport and retained
`Scroll`; zero flows in its parent, suitable for message-list rows. The host owns
window/document keys and deciding when an object is removed. Native Markdown
caches parsing and text layout; it still builds document block elements on each
frame. A bounded scroll is not long-history/document virtualization. Organize
very long content by sections or messages at the host layer.

## Typography and code appearance

The default uses the host's system/CJK font, 14 DIP body at
`theme.LineHeightReading` (1.7), headings with weight 600 and a muted last heading.
`BodySize` scales the heading, code and block-spacing ratios together; it does not
change the window font. The native renderer accepts fractional DIPs, so scaling
does not round each role independently or cap document headings at the surrounding
application's title size.

| Reading role | Compact default: body 14 | Gallery: body 16 (`theme.TokensOf(c).Typography.ReadingSize`) |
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
the supplied `Theme.TableMaxColumn` (`MarkdownReaderOptions.Theme`) is positive,
`MarkdownReader` automatically tightens `TableMaxColumn` to fit the available
reading width (after subtracting active `FocusRail` and scrollbar gutters), which
reduces horizontal overflow where the columns fit at the readable minimum (7 em);
setting a positive `TableMaxColumn` bypasses automatic tightening and honors the
caller's cap. Replace
custom theme/token snapshots when changing them. The component owns
`reader.Native.Theme`; set visual overrides through the options.

Native `CodeBlockView.Body` preserves continuous selection through prose, lists,
tables and code. Each code block retains the original parser's language token
cache and chunks. Unknown languages remain plain. `Native.WrapCode` and the
optional wrap toolbar toggle choose wrapping or local horizontal scrolling.
`CopyCode` enables the native fence's **Copy code** button once the fence closes.
It copies the parser's code lines, including their final LF. The SDK resolves
`mygo.copyCode`, `mygo.copy` and `mygo.copied` with the host's language packs
and message overrides. A pointer click keeps the current focus. A focused
button accepts Enter and Space.

Stock MyGo v0.10.0 shows “Copied” even when the platform refuses the write.
With the [optional SDK enhancement](../architecture/sdk-enhancements.md#markdown-fence-clipboard-receipts),
the fence shows “Copied” after success or “Copy failed” after refusal. The
failure caption uses `mygo.copyFailed` and the same language-pack and host
override rules. You can retry immediately. Turning `CopyCode` off and on
starts with a fresh button, even when the code body stays visible.

`ReadingMarkdown(c)` uses the scoped reading family and size for prose and
headings, and the scoped monospace family for code. Passing nil for `c` uses the
default typography. Its original
selection and host callbacks remain native, and its fences still omit the copy
button. Existing editor-document consumers share the reading rhythm without
adopting the composed reader's toolbar or viewport.

## Source, rendered copy and hiding

Source is never reformatted or rewritten. `CopySource` copies the exact supplied
string, including CRLF, tabs and trailing spaces. The source button
shows success only after a clipboard receipt. A refused write shows “Copy failed”
and can be retried immediately. Feedback lasts two seconds for the current
source and reader. Native Ctrl/Cmd+C copies the rendered selection; the native Copy as Markdown action reconstructs Markdown for
the selection (or document), so it is not an exact-source export.

Visible append and Stream → completed View use the same native identity and
retain native selection. **MyGo v0.10.0 clears shared selection when hidden.** Keep
independent scrolls for rendered/source modes, and select again after returning.
Saving `ScrollState` or seeing an unchanged clipboard does not establish hidden
selection restoration. The gallery's source-mode composition uses `RawBlock`
with a separate scroll and stable hidden parents; it does not promise mapping
between rendered and raw syntax.
Its mode action says “View source” in rendered mode and “View rendered” in
source mode, so the label describes the available transition.

## Streaming and visibility

`Streaming` reports that more bytes may arrive; it does not start a job. Append
only to the original host message and dispatch on its original window. On actual
completion set it false at the same native key. Native `mygomarkdown.Revealed(view)` says only
that available text has finished its reveal/fade, not that a request, save or
business action completed. Keep that separate from the host's completion fact.

The default reveal gives new prose a soft 700 ms arrival. In the enhanced
build, glyphs fade from an 8 DIP Gaussian blur (6 in dark mode), rising from
0.35 em below their final baseline with `cubic-bezier(0.2, 0.7, 0.2, 1)`.
Streaming keeps the native adaptive catch-up rather than
queuing a fixed 40 ms delay for every word in a large burst. Only newly revealed
source ranges animate; already-read text, native line geometry, selection,
links and source mapping remain in place. Code fences retain their native
block fade and code Body rather than splitting syntax-highlighted text into
animated UI elements. Completed documents first opened for reading appear
immediately, and Stream → View lets the final entrance finish at the same key.

Official SDK builds use the same duration and pacing with opacity only;
blur and rise require the explicit [enhanced SDK](../architecture/sdk-enhancements.md).
No DOM dependency or second Markdown renderer is introduced.
The host's `Native.Reveal` remains available for word/character/line/instant
pacing, catch-up and fade duration. A negative `Fade` disables the effect.
The component uses a temporary configuration copy and restores the original
pointer after each build. The enhanced native `Reveal.Blur` and `Rise` fields
can customize the glyph effect. `Paused`, window-hidden state and the system's
reduced-motion preference present all available text immediately without the
entrance, preserving incomplete streaming syntax and caller configuration.
These presentation changes perform no transport cancellation. Gallery token
timers are finite, owned by the original form and paused while inactive.

## Callbacks and transparent fallbacks

Host `Native.OnLink`, `LinkMenu`, `Anchor`, `AnchorVersion`, `Resolve`, image,
HTML, code, math and other native callbacks remain available. The default fence
face is installed only when `Native.CodeBlock` is nil. Never retain code-block
parts, elements or a Context in background work. Normal native links follow the
SDK's policy; applications supply their own original-document action policy.

A nil `LoadImage` loads no image/network data and displays the image description.
HTML blocks and math remain text/TeX without an explicit renderer. The `mermaid`
fence remains source unless a host renderer is supplied. This component adds no
formula/diagram engine, shell execution, automatic source formatter or file I/O.
The existing `FormatJSON` contract remains separate.

`MediaCard(c, item)` renders one keyed media/attachment row (with thumbnail
preview trigger, expandable full-name popover, metadata, source, status, and
preview/download actions). Keep `ImagePreviewSurface` mounted with its preview state even when closed. The closed surface binds its owner and returns an empty element before building dialog actions. Call `ImagePreview.Open(item)` on explicit activation, publish async results via `Window.Update` and `Apply(req, item)`, and call `ImagePreview.Close()` (or `Invalidate(ref)`) when retiring or invalidating the preview target to stop scroll/viewport resources and reject stale replies.

## Gallery and shared usage code

`MarkdownReader-01`–`14` cover typography, inline text, lists/tasks, quotes/alerts,
tables, links/anchors, code, wrapping, palettes/density, source mode, fallbacks,
long-document navigation, document find, and the reading focus margin rail. `MarkdownStream-01`–`04` cover finite simulated append,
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

Set `MarkdownReaderOptions.FocusRail` to draw a quiet vertical indicator in the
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

Set `MarkdownReaderOptions.ReduceMotion` (converged with the system
`ReduceMotion` preference), `Paused`, or hidden window state to snap the
indicator immediately with zero idle animation frames. Use `State.FocusRailBlock`
and `State.FocusRailRange` to inspect the active block or rendered span in
content coordinates without retaining any `Element` or `Context`. Switching
source resets previous block geometry cleanly. `MarkdownReader-14` defaults to
conversation mode using the standalone `FocusRail` spanning multiple replies
alongside untracked tool rows and user messages, and includes a mode switcher for
single-document `MarkdownReaderOptions.FocusRail` across mixed headings,
paragraphs, lists, quotes, tables and code fences. For standalone `FocusRail`,
retain one `FocusRailState` for the shared viewport, enable the rail, call
`FocusRailScope.Track` in vertical flow order with a stable sibling key for each
reply or reading block, and inspect tracked geometry through
`FocusRailState.ActiveBlock()` and `FocusRailState.Range()`. Build tool and
status rows outside Track to skip them. A positive Height creates a bounded
scroll viewport; zero flows in the parent. The official SDK requests a
subsequent frame to read committed bounds.

## Measured heading navigation

`TrackHeadings` enables additive native layout markers in both official and
enhanced builds. `Headings` and
`ScrollToHeading` connect the reader to [table of contents](table-of-contents.md).
If a host block renderer replaces a container, its omitted headings leave the
outline. The remaining headings keep their source-offset identities. The
current parser extensions determine their labels.
`HeadingTrackingAvailable()` reports whether post-layout `AfterLayout`
notifications are compiled in (`true` in enhanced builds, `false` in official
builds): the enhanced build refreshes snapshots automatically whenever committed
bounds change, while the official build schedules one follow-up frame after
mount or source change so `State.Headings(c)` can read committed bounds on the
subsequent build. Build the tracked reader before calling `State.Headings(c)`. Its snapshot reflects committed layout and can be empty after a source change. The `ScrollToHeading` offset is measured in DIPs below the viewport top. Negative offsets clamp to zero.

## Find in document

Enable `MarkdownReaderOptions.Find` on a complete, fixed document. `FindAvailable()`
reports native support: true with the isolated enhanced SDK, false with official
v0.10.0. Official builds retain the original reader without search controls or
shortcut interception. Streaming and paused/hidden readers do not enable find.
Keep one state and stable key per original document/window; replace source on
that same owner when updating its version.

`Controls` enables the header’s code-wrap toggle. `Find` independently enables search on supported documents. `HideHeader` hides both header buttons while the scoped find shortcut remains available.

The header button or scoped Ctrl/Cmd+F opens a compact query bar and focuses it.
Literal, case-sensitive, non-overlapping matches use the native rendered text,
including headings, prose, lists, table cells, link labels and native code Body
chunks. Inline emphasis and link boundaries do not break a visible word. Soft
line breaks match the spaces/newlines actually rendered by the native parser.
Markdown delimiters and link destinations are not searched. Image-only blocks,
inline objects, raw HTML/math blocks and custom rendered blocks without native
text records are outside this search scope. Code searches stay within native
32-line chunks; matches do not span paragraphs, cells or chunk boundaries.

The status is `current/total`, with `0/0` for an empty query or no results.
Enter/Shift+Enter and the arrow buttons advance/backtrack, wrapping at either
end; a single result stays selected. In enhanced builds, matches use blue and
brand dual-hue backgrounds across light, dark and pure black: non-current hits
use `tok.Accent.Blue.Surface` in light/dark (`tok.Accent.Blue.SurfacePressed` in
pure black), while the current hit uses `tok.Accent.Brand.Border` in light/dark
(blended 45% toward `tok.Accent.Brand.SurfacePressed` in pure black to preserve
AA text contrast). Each explicit jump reveals the native
layout range once, including horizontal code scrolling. Resizing or changing
font size uses the original layout rather than estimated line heights. Manual
scrolling remains free after the jump. Escape or close removes decorations and
returns focus to the reading surface without replacing it or editing source.
Original native selection, copy, links and heading anchors remain available.

Matching caches are invalidated by source/query changes, not by theme or width.
The reader still builds native blocks each frame; find is not virtualization.
`MarkdownReader-13` shows a long guide with seven occurrences of “压缩”, including
formatted text, a link, a table and code. Its style, color mode and body-size
controls operate on the same retained reader.

After a completed stream switches to `View`, native reveal may still be finishing.
Find follows the currently rendered paragraph/code text and updates results as
that final reveal advances. If a custom renderer removes the selected native
record without a source edit, find resets to the first remaining hit and repairs
its highlight, reveal and focus target in the same build.

`MarkdownReader-10` is 渲染预览与原始源码 / Markdown Preview and Raw Source; `MarkdownReader-11` is 媒体与备用显示 / Markdown Media and Fallbacks.

[Implementation](../../ui/markdown)
