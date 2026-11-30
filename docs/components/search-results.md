# Search Results

`SearchResults-01` is a persistent text/code search workspace in
`github.com/mira-lake/mila-ui/ui/searchresults`. Unlike the temporary
[Command Palette](command-palette.md), results remain available for browsing.
The gallery searches four embedded source documents and composes a real
read-only [CodeEditor](code-editor.md) for preview and original-source opening.

## Ownership and adoption

Keep one `State` per original window and give `Panel` a stable key. `Query` is
editable input; `RanQuery()` identifies the displayed batch. Explicit submission
calls `Begin` before `OnSearch`. For another entry point, use the same flow:

```go
// Within the host's commandpalette.Options:
OnSearch: func(query string) {
    request := results.Begin(query)
    hostSearch(request)
},
```

`hostSearch` uses `request.Query()` and returns `Batch` to `results.Apply` on the
original window's update queue. No worker, index, network or cancellation
framework is installed. The token rejects another instance, superseded search,
edited input, completed request or retired owner. Repeated submissions create
fresh tokens. Hiding retains the state; permanent removal must call `Close` and
cancel host work. A new lifetime must use `Begin` before accepting responses.

Partial batches replace the prior partial set; `Complete` finishes acceptance.
Errors discard supplied rows and end that request. A retry action uses the same
OnSearch submission flow with a fresh request identity. Loading with no received
rows reports the query without a premature zero count. Counts mean individual text
hits, not files or a guessed total. Editing retains old rows with their original
query label and disables selection/opening until the input matches the batch.
Pure rendering launches no search or open operation.

## Source coordinates

Create one immutable `NewDocument(id, version, title, path, text)` per source
snapshot. It normalizes CRLF and lone CR to LF using the native editor buffer. Search
`Document.Text()`, never disk offsets. `Find` performs nonoverlapping literal
Unicode simple-case-fold matching; it interprets neither markup nor regular
expressions. Whitespace-only queries have no matches. It does not apply accent
normalization or language-specific stemming.

Build `NewResult(hitID, document, range)` for each hit. Hit IDs are unique across
the batch and distinct from file IDs; two hits in one file need two IDs. Ranges
are half-open UTF-8 byte offsets at Unicode scalar boundaries in the normalized
full text. `Position()` reports one-based logical lines and Unicode scalar
columns. `Snippet()` has separate local decoration coordinates and may elide
context; never use those indices to navigate the full document. Title/path
highlights are derived from real literal matches on adoption. Apply rejects
nonmatching hits, duplicate IDs and mixed source snapshots for one file.

On a document change, begin a new query and provide new immutable snapshots and
ranges. Host readers and open handlers must verify that the result's original
ID/version is still authoritative before acting. The component cannot infer a
filesystem revision that the host has not supplied.

## Native preview and actions

`Options.Preview` is a synchronous slot returning the actual reader element for
focus. Keep its `editor.State` and buffer per original document, outside View.
Use `editor.NewBuffer(document.Text())`, set `ReadOnly`, and return
`codeeditor.CodeEditor`. Within the slot, consume `Preview.Reveal` once while
`Active`: call `state.Select(match.Start, match.End)` using `Result.Match()`.
Native layout reveals the real selection, including wrapped Unicode text;
there is no fixed-line-height scroll estimate. Subsequent manual scrolling is
preserved. Keep visited document children under stable keys when switching;
`Hidden` preserves the reader tree. `Preview.Height` is the available content
height; subtract CodeEditor's header/status chrome when sizing its body.

Pointer selection and list arrows/Home/End choose one result, without opening.
Enter or double-click enters preview; Escape returns to results, then input.
Alt+Enter or **Open source** emits `OnOpen(Result)` only with a current selection.
A nil callback disables opening. The host adopts that intent; in the gallery it
switches to a separately retained source editor at the exact match. Native
read-only selection, copy and scrolling stay available. Input editing shortcuts
and IME belong to the native input; preview shortcuts do not claim arrow keys
from its editor. Real OS IME composition remains platform verification work.

## Layout, motion and cost

Supply the actual parent content `Width`, excluding padding, as for
`split.SplitLayout`. A wide parent uses two columns; below 700 DIPs the same
keyed subtrees switch between results and preview with an explicit return.
This uses parent width even in a large window. Height defaults to 460 DIPs.
The status row sits above the wide list and below the search bar in narrow
layout, where the search progress and result count stay visible while reading.
Loading placeholders use the same 80-DIP row height and align with the result
icon and text. Long paths ellipsize with the full path in a tooltip, and the
line/column has a fixed trailing slot. The preview toolbar shows the source path
with its tooltip, the current hit position and navigation. Selection stays
distinct from hover through a leading mark and a stronger surface or outline.
Footer keycaps and localized action labels follow the visible region and
available actions. At widths below 400 DIPs the footer reserves two lines for
wrapped groups. Empty, failed and loading states without matches omit preview
and open hints.

The public list constructs only native viewport rows. `Apply` validates and
prepares the current batch once; views do not repeat retrieval or source parsing.
`Results()` returns a copy for inspection. The host owns any document cache and
must bound it. `FadePreview` provides a finite 100ms paint-only transition for
host content, with one initial build per reveal; `ReduceMotion` removes it.
There is no resident ticker or per-frame source reveal. The gallery retains a
finite four-document set and one pending local response per owner. Software
Tester/benchmark results establish algorithmic and idle behavior, not device FPS.

## Native implementation

Rows show a file-type icon, title, path and snippet with subdued literal
highlights, and the preview toolbar shares the same file-type icon renderer.
`Options.IconTint` scales those file-type icons via `theme.Tint` from `0%`
neutral monochrome to `100%` vivid semantic tint (defaulting to `40%`).
Preview and open are separate actions.

## Complete retained workspace

Construct the model once and call View with the actual parent width. Assign Open
to the host's version-checked source navigation action; leaving it nil disables
opening.

```go
package example

import (
 "fmt"
 "github.com/egoist/mygo/ui"
 "github.com/egoist/mygo/ui/editor"
 "github.com/mira-lake/mila-ui/ui/searchresults"
 "github.com/mira-lake/mila-ui/ui/codeeditor"
)
type SearchWorkspace struct {
 Results searchresults.State
 Document *searchresults.Document
 Reader editor.State
 Reveal uint64
 Open func(searchresults.Result)
}
func NewSearchWorkspace() *SearchWorkspace {
 doc := searchresults.NewDocument("motion", "v1", "copy.go", "ui/motion/copy.go", "package motion\n// AnimateTo follows its target.\n")
 return &SearchWorkspace{Document:doc, Reader:editor.State{Buffer:editor.NewBuffer(doc.Text()), ReadOnly:true}}
}
func (m *SearchWorkspace) View(c *ui.Context, parentWidth float32) {
 searchresults.Panel(c.Key("search"), &m.Results, searchresults.Options{
  Width:parentWidth, OnOpen:m.Open,
  OnSearch:func(request searchresults.Request) {
   var hits []searchresults.Result
   for i, at := range searchresults.Find(m.Document.Text(), request.Query()) {
    hit, err := searchresults.NewResult(fmt.Sprintf("motion:%d",i), m.Document, at)
    if err == nil { hits = append(hits,hit) }
   }
   m.Results.Apply(request,searchresults.Batch{Results:hits,Complete:true})
  },
  Preview:func(c *ui.Context,p searchresults.Preview) ui.Element {
   if p.Active && p.Reveal!=m.Reveal { at:=p.Result.Match(); m.Reader.Select(at.Start,at.End); m.Reveal=p.Reveal }
   return codeeditor.CodeEditor(c.Key("source"),&m.Reader,codeeditor.Options{Height:p.Height-62,Title:m.Document.Title()})
  },
 })
}
```

[Implementation](../../ui/searchresults)
