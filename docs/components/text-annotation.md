# Text Annotation

`ui/annotation` collects human feedback against identified rich-text paragraphs.
Select a passage, write a comment nearby and explicitly add it. The document
keeps a highlight and numbered margin marker; a review surface pairs each quote
with its comment. Notes can overlap, cross paragraphs, be edited or removed and
be submitted together with overall feedback.

## Prepare once, compose the reader and review

```go
package example

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/annotation"
)

type Editor struct {
	Document *ui.Signal[*annotation.Document]
	Notes    annotation.State
	Submit   func(annotation.Feedback)
}

func New() (*Editor, error) {
	document, err := annotation.NewDocument("release-note", "v1", []annotation.Paragraph{
		{ID: "title", Heading: 2, Spans: []ui.Span{{Text: "Release note"}}},
		{ID: "intro", Spans: []ui.Span{
			{Text: "The "},
			{Text: "trial", Style: s.FontWeight(s.Semibold)},
			{Text: " starts next week. Please keep the existing workflow."},
		}},
	})
	if err != nil {
		return nil, err
	}
	e := &Editor{Document: ui.NewSignal(document)}
	e.Notes.Reset(document)
	return e, nil
}

func (e *Editor) View() {
	ui.Column().Style(s.Width(s.Fill)).Children(func() {
		annotation.Reader(&e.Notes, nil, annotation.ReaderOptions{
			DocumentFunc: e.Document.Get,
		}).Key("reader")
		annotation.Review(&e.Notes, nil, annotation.ReviewOptions{
			DocumentFunc: e.Document.Get,
			OnSubmit:     e.Submit,
		}).Key("feedback")
	})
}
```

Call `New` once and set `e.Submit` before mounting `e.View` to enable submission
of valid feedback. Keep one `State` per document and window. Mutate it on the
UI thread and do not copy it after first use. Both surfaces follow the same
document signal through `DocumentFunc`. Call `e.Document.Set(next)` to display
another snapshot while retaining the original notes. Use `StateFunc` on both
surfaces when switching between independently retained sets of notes.

`Reader` and `Review` can live in different host surfaces. `OnLocate` lets the
application reveal the other surface so the pending target can receive focus.
Closing a panel preserves the state. Each returned element lasts until unmount.
The optional keys name the surfaces for automation. The host owns persistence,
source parsing, chat drafts and every actual request. Adding, editing or
removing notes never calls a model or modifies the document.

## Source identity and positions

`NewDocument` copies span slices and prepares paragraph text outside rendering.
Each paragraph has a stable unique ID. Documents require nonempty identity and
revision, 1–512 paragraphs, valid UTF-8 and at most 256 KiB of text. Native span
formatting and heading levels are retained; inline objects are excluded because
they do not have the same text/offset contract. A formatting-only snapshot change
preserves notes. A revision or exact paragraph text/identity change invalidates
source location and submission, including when the host accidentally reuses a
revision label.

`Range` contains start/end paragraph identities and half-open **rune** offsets.
`Document.Quote` returns an error for a whitespace-only selection. Otherwise it retains selected paragraph text verbatim, joining different
paragraphs with two newlines. Those explicit separators are quote formatting;
they are not Markdown source ranges. DOM UTF-16 offsets and UTF-8 source byte
offsets cannot be passed through as rune positions. Repeated passages are located
by identity and range rather than first-quote search.

This is a native rich-paragraph annotation component, with no Markdown parser or
replacement Markdown renderer. Applications adapt their source to stable
paragraphs/spans and retain the original source/mapping. Existing full Markdown
reading, links, tables, images and code remain the responsibility of their source
reader; a plain-text rendering is not a full Markdown annotation integration.
See [Markdown Reader](markdown-reader.md) for that reader's contract.

`Reader` captures native selection against committed paragraph identity and exact
text. Drag across styled spans or paragraphs, or press Ctrl/Super+K after
selecting with the keyboard. This focuses the comment input so typing can
begin immediately. Add or Ctrl/Super+Enter creates the numbered note. Enter
adds a newline, and IME confirmation does not collect a comment. Escape closes the inner
selection input first and returns focus to the reader; Tab from the reader
re-enters an open draft. The special Tab shortcut applies to the source selection,
so numbered markers retain ordinary keyboard traversal while a selection draft is
open. `Embedded` places that input below the document for constrained hosts.
Clicking a highlighted annotated span without dragging locates its review card
(equivalent to clicking the margin marker); clicking an overlapping span selects
the shortest covering note first and cycles through the covering notes on
repeated clicks without interfering with drag selection.

## Notes and feedback ownership

`Select` replaces the current selection draft. Use `Draft()` and `SetDraft` to
read and edit its comment. `Collect` adds it only when the comment is valid
and nonblank. `Add` also supports host-supplied exact ranges.
`Notes` returns detached values. Their local IDs remain stable after removal;
review and feedback order follows source position (start paragraph/offset, then
end paragraph/offset). Equal ranges keep collection order. Displayed numbers
follow that order and may change after insertion or removal; use `Note.ID` for
host identity. Numbers are real buttons outside the
selectable paragraphs, so highlights and markers do not add copy characters or
shift source offsets. Overlapping notes keep independent identities/highlights.

`Update` replaces a comment, including with blank text while editing. `Remove`
removes only that note/highlight. `LocateSource` and `LocateNote` request the
corresponding surface. Read overall feedback with `Message()` and update it
with `SetMessage`, independently of any host chat input. Feedback includes
positive comments such as “please keep this” verbatim.

`Feedback(current)` creates a detached snapshot of nonblank comments and the
overall message. It rejects an entirely blank submission or changed source.
`Review` calls `OnSubmit` only through its explicit submit action. The callback
must return promptly and schedule any host work. Set `Busy` or bind `BusyFunc`
to a boolean signal's getter to prevent another submit while work is pending.
Comments remain editable. Use `OnSubmitFunc` if the callback changes after mount.
No automatic clearing or retry occurs.
The host checks its actual receipt before deciding to call `Reset`; saving is
not a prerequisite for collecting, changing or submitting feedback.

If the document changes, old feedback stays on its original State and remains
readable/editable. When `Reader` is visible, it displays a single source-change
notice together with a New version / Compare changes toggle that aligns the
previous and current documents by `Paragraph.ID` using `ui/textdiff` while
keeping the original-version note cards intact in `Review` (avoiding a duplicate
notice when both surfaces are visible). When the reader is hidden or absent, `Review`
places the source-change notice above the retained notes. Location and submission
against the new version are disabled. An uncollected selection draft is hidden
and retained with its original source; returning to that document restores the
input. `Reset(newDocument)` explicitly starts a fresh set; it clears the
current notes/inputs, without draft backup/history. To revisit old versions, keep
their original host-owned document/state pair.

## Appearance, forms and verification

The reader uses the current theme with 16 DIP body text and 1.7 line height.
Native span typography remains intact. A stronger highlight marks the selected
note. Overlapping and selected ranges have an underline, while
the current selection draft uses a dotted underline. Markers remain outside the
selectable source. Wide body paragraphs reserve a stable 68 DIP rail with wrapped
horizontal pills. Below 480 DIP of reader width, and for headings, markers sit
below full-width text; adding a note never changes the source's wrapping width.
Floating inputs use the shared elevated theme color; embedded inputs use the
ordinary surface. The floating panel anchors to the selection and bounds its
inner scroll viewport to the available space, up to 226 DIP.
A wheel over the native overlay does not currently chain to a page underneath;
page scrolling is available outside the floating panel. `Embedded` keeps input
and host scrolling in the same normal tree.

Review cards show comments as text. Click or press Enter on a comment to edit
that one note, which also becomes the current highlighted annotation; Done,
Escape or Ctrl/Super+Enter returns to reading without rolling back the current
text. Enter in the editor still inserts a newline, and
IME confirmation does not finish editing. The hidden native editor retains
selection and undo across reading/editing and display renumbering. Quotes show
a whitespace-compacted preview of at most two lines with an explicit expansion
action; expanding never changes
the stored exact quote. After a source change the historical quote remains
readable and expandable, with only its source-location action removed.
Selected cards/markers have a persistent outline for bidirectional location.
Quote and comment actions have light hover/focus surfaces; quote/marker tooltips
name their location actions.
Editing, quote expansion and removal update flow geometry immediately.
The controls respect `ReduceMotion`, `ReduceMotionFunc` and the system motion
preference. `ReadOnly` preserves source reading and markers while disabling
editing. Use `ReadOnlyFunc` to change this policy on a mounted surface.
Component labels use application-overridable `mila.annotation*` catalog keys.

`TextAnnotation-01`–`06` show selection, embedded input, collected review, rich
cross-paragraph text, overlap and version replacement. Detail, module and excerpt
owners are separate; module inputs are embedded. The example submit callback
only reports collected feedback and preserves it; it sends no model request.

The Web SDK draws to a canvas. See [Web accessibility support](../architecture/publish-web.md#web-accessibility-support).

[Implementation](../../ui/annotation)
