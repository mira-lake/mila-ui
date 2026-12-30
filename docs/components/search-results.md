# Search Results

`SearchResults-01` is a persistent text/code search workspace in
`github.com/mira-lake/mila-ui/ui/searchresults`. Results remain available
for browsing after a [Command Palette](command-palette.md) handoff.
The gallery searches four embedded source documents and composes a real
read-only [CodeEditor](code-editor.md) for preview and original-source opening.

## Ownership and adoption

Mount `Panel` once with a separate `State` for each workspace in each window.
Read `Query()` in a binding to follow edits. `SetQuery(text)` changes the input
without submitting. `RanQuery()` identifies the displayed batch. A change
retires a pending request even if the user restores the original text.
Panel submission calls `Begin` before `OnSearch`. To start a search from the
command palette, configure its `commandpalette.Options` before mounting.
Tab dismisses the palette and passes its current query to `OnSearch`.
Here `options` holds the palette options, `results` is the panel state and
`hostSearch` takes a `searchresults.Request`.

```go
options.OnSearch = func(query string) {
	request := results.Begin(query)
	hostSearch(request)
}
```

`hostSearch` uses `request.Query()` for retrieval. Deliver each batch with
`results.Apply(request, batch)` on the original window's UI thread. For
background work, capture `ui.Current()` before starting the goroutine and
post the result with `Context.Post` or `Window.Update`. The host supplies its
own worker, index, network access and cancellation.
The token rejects another instance, superseded search,
edited input, completed request or retired owner. Repeated submissions create
fresh tokens. Hiding retains the state. On permanent removal, call
`State.Reset()` and cancel host work. A new lifetime must use `Begin` before accepting responses.

Partial batches replace the prior partial set; `Complete` finishes acceptance.
Errors discard supplied rows and end that request. A retry action uses the same
`OnSearch` submission flow with a fresh request identity. Loading with no received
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

Build `NewResult(hitID, document, match)` for each hit. Give every hit in
the batch a unique ID, including multiple hits in the same file. Ranges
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

`Options.Preview` mounts a reader for each visited `Preview.Document`.
Keep an `editor.State` for each source snapshot, initialize its buffer with
`editor.NewBuffer(document.Text())` and set `ReadOnly`. Return the actual
input element from `codeeditor.CodeEditor` so the panel can transfer focus.

Register `Preview.OnReveal` once when mounting the reader. Its callback runs
for each active selection, including an explicit repeat selection of the
same hit. Pass the byte offsets from `Result.Match()` to `state.Select` and
call `state.Refresh()`. Native layout reveals the selection even in wrapped
Unicode text. The panel hides inactive readers and evicts snapshots absent
from the next batch. Returning to a hidden reader preserves manual selection
and scrolling until another reveal. `Preview.Active`, `Preview.Reveal` and
`Preview.Height` are functions. Size the editor dynamically by chaining
`.Style(s.Height(...))` to the available height minus its header and status bar.

List arrows, Home and End select a hit. A click selects a hit in a wide
panel and enters preview in a narrow panel. Enter or double-click enters
preview. Escape returns to results, then input.
Alt+Enter or **Open source** emits `OnOpen(Result)` only with a current selection.
A nil callback disables opening. The host adopts that intent; in the gallery it
switches to a separately retained source editor at the exact match. Native
read-only selection, copy and scrolling stay available. Input editing shortcuts
and IME belong to the native input; preview shortcuts do not claim arrow keys
from its editor. Real OS IME composition remains platform verification work.

## Layout, motion and cost

Leave `Width` at `0` so the panel adapts to its measured container width (or
bind width with `.Style(s.Width(parentWidth.Get))` while keeping `Options.Width`
zero). Do not wrap `Panel` in `ui.DynamicOn` on container width changes, because
remounting replaces the native search input and drops active IME composition. A wide
parent uses two columns. Below 700 DIPs the same mounted subtrees switch
between results and preview with an explicit return.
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
host content. Call `searchresults.FadePreview(element, p.Reveal)`
once at mount. A zero reveal stops the fade, and `theme.WithReducedMotion` or
system reduced motion consumes each new reveal immediately.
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

Construct the model once. Pass the parent width to `View`.
Assign `Open` to the host's version-checked navigation action before mounting.
Leaving it nil disables opening. The single document below uses one read-only
editor and reserves 36 DIPs for its header and 26 for its status bar. Call
`Results.Reset()` to invalidate pending requests and release the batch while keeping the state reusable via `Begin`.

```go
package example

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/ui/codeeditor"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/searchresults"
)

type SearchWorkspace struct {
	Results  searchresults.State
	Document *searchresults.Document
	Reader   editor.State
	Open     func(searchresults.Result)
}

func NewSearchWorkspace() *SearchWorkspace {
	doc := searchresults.NewDocument("motion", "v1", "copy.go", "ui/motion/copy.go", "package motion\n// AnimateTo follows its target.\n")
	return &SearchWorkspace{
		Document: doc,
		Reader:   editor.State{Buffer: editor.NewBuffer(doc.Text()), ReadOnly: true},
	}
}

func (m *SearchWorkspace) View(parentWidth float32) {
	searchresults.Panel(&m.Results, searchresults.Options{
		Width:  parentWidth,
		OnOpen: m.Open,
		OnSearch: func(request searchresults.Request) {
			var hits []searchresults.Result
			for i, at := range searchresults.Find(m.Document.Text(), request.Query()) {
				hit, err := searchresults.NewResult(fmt.Sprintf("motion:%d", i), m.Document, at)
				if err != nil {
					m.Results.Apply(request, searchresults.Batch{Error: err.Error()})
					return
				}
				hits = append(hits, hit)
			}
			m.Results.Apply(request, searchresults.Batch{Results: hits, Complete: true})
		},
		Preview: func(p searchresults.Preview) ui.Element {
			p.OnReveal(func(hit searchresults.Result) {
				at := hit.Match()
				m.Reader.Select(at.Start, at.End)
				m.Reader.Refresh()
			})
			return codeeditor.CodeEditor(&m.Reader, codeeditor.Options{
				Title:     prop.Str(p.Document.Title()),
				Frameless: true,
			}).Style(s.Height(func() s.Length { return s.Px(max(1, p.Height()-62)) }))
		},
	})
}
```

[Implementation](../../ui/searchresults)
