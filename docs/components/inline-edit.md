# AI Inline Edit

`x/inlineedit` adds a rewrite prompt to a native text selection and presents a
prepared proposal in the same sentence. The person can stop, edit the instruction,
retry, accept or discard. It composes [Text Diff](text-diff.md), existing
[input](input.md), [button](button.md) and [surface](surface.md) controls.

## Ownership and a complete consumer

Retain one `State` per document and window. The application owns its current
text, model client, cancellation, persistence and any document undo system.
`View` creates no request worker and never changes document storage itself.

```go
package example

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/textdiff"
	"github.com/mira-lake/mila-ui/x/inlineedit"
)

type Editor struct {
	Text           *ui.Signal[string]
	Edit           inlineedit.State
	RequestRewrite func(inlineedit.Request)
	CancelRewrite  func(inlineedit.Request)
}

func (e *Editor) View() {
	if e.Text == nil {
		e.Text = ui.NewSignal("")
	}
	inlineedit.View(&e.Edit, e.Text, inlineedit.Options{
		Description: prop.Str("Document body"),
		OnRequest:   e.RequestRewrite,
		OnCancel:    e.CancelRewrite,
		OnAccept: func(change inlineedit.Change) {
			if e.Text.Peek() == change.Before {
				e.Text.Set(change.After)
				// Schedule persistence separately.
			}
		},
	})
}

// Receive runs on this Editor's original UI thread, normally in Window.Update.
// The provider prepares comparison outside View using
// textdiff.Compare(request.Text, completeText, textdiff.Words).
func (e *Editor) Receive(request inlineedit.Request, comparison *textdiff.Comparison, err error) {
	if err != nil {
		e.Edit.Fail(request, err.Error())
		return
	}
	_ = e.Edit.Resolve(request, comparison) // ErrStaleRequest is an obsolete reply.
}
```

Initialize `Text` with `ui.NewSignal(document)` and set `RequestRewrite` and
`CancelRewrite` before mounting `Editor.View`. The example defaults to an empty
document. Passing `e.Text` (or `e.Text.Get`) as the second argument follows the
signal as the host publishes changes with `Set`. Wrap `View` in `ui.DynamicOn`
to switch document state owners.

`OnRequest` must schedule work and return promptly. Capture the request and the
original owner/window, compute its comparison off the UI thread for large inputs,
then publish `Preview`, `Resolve` or `Fail` on that same owner through
`Window.Update` or a window context's `Post`. Capture `ui.Current()` on the UI
thread before starting a worker that calls `Post`. Publish only to the original
document. A nil `OnRequest` disables submitting. A nil `OnAccept` disables acceptance.
`OnCancel` cancels the exact host request when stopped, discarded or invalidated
by a source change. Entering read-only mode stops the current request regardless
of who started it and invokes `OnCancel` if supplied. Unmounting or switching
the state owner cancels only view-started requests via the callback captured
at submission. A host-started request survives unmount.
Cancel remaining jobs when the host owner is disposed.

## Selection and exact source

Drag to select native text; releasing opens the prompt beside the selected span.
For keyboard selection, select text and press Ctrl+K or Super+K. The selected
inline span is the native popover anchor: wrapping and viewport edges use MyGo's
layout and attached placement. `Options.Placement` controls whether the floating
bar anchors below (`PlacementBelow`, default), above (`PlacementAbove`), or
below with automatic flipping when space runs out (`PlacementAuto`). The
anchor reserves room for up to five lines of following text. `Embedded`
places the same controls below the body for constrained hosts. `ReadOnly` renders
the current body/proposal without editing controls, while retaining native copy
selection. Entering `ReadOnly` stops any running request, including one started
by the host, and restores the last completed proposal or the current instruction.

`State.Select` also accepts a programmatic `Selection`: a nonempty, half-open rune
range in the exact source. Ranges are not UTF-8 byte or UTF-16 offsets. The
component does not expand words or trim source whitespace. The native
`Selectable` container preserves raw CRLF text and rune offsets. Selection capture
requires its complete source text to equal the supplied document; a mismatch
does not become a substring replacement. Repeated sentences therefore remain
distinct targets.

Documents must be valid UTF-8 and at most 256 KiB for editing. A proposal that
would grow the merged document above that limit fails without changing source.
The view lays out the entire document. Use the host's scroll container to bound
its viewport. A nil `State` renders read-only text. Keep each `State` with its
original document and never copy it after first use. The returned `ui.Element`
is valid for the lifetime of its mount.

## Request and review lifecycle

The phases are `Idle`, `Prompt`, `Generating`, `Review` and `Failed`. `Begin`
snapshots the current instruction, exact selected text and range into a Request.
A request begun directly by the host can outlive view unmount. The host owns its
cancellation and can use the request returned by `Discard` to cancel it.
`Attempt` starts at zero and increases for retries. Each request identifies
its owner and generation. For an obsolete, canceled or other-owner reply,
`Preview` and `Resolve` return `ErrStaleRequest` and `Fail` returns false,
even when the text or local request numbers match.

The provider can accumulate deltas and prepare immutable comparisons as data
arrives. `Preview` displays its replacement in a bounded 64 DIP viewport in the
bar while generation continues. The document keeps the selected source or last
completed proposal as a stable reference; unseen streamed text is not marked as
deleted. `Resolve` installs the complete inline diff and makes it reviewable.
Choose **Read revision** to read the replacement between the exact source prefix
and suffix, including punctuation outside the selection. **Show edits** restores
the inline diff. For deletion, reading joins the surrounding text and the action
remains **Delete selection**. An unchanged result needs no view switch.
Neither previewing nor switching views changes the source. Retrying keeps the
last completed proposal visible until the new result resolves.
The component does not invent streamed progress or animate text that the provider
has not supplied. Limit updates as appropriate to the host's frame budget.

`Stop` discards partial text and returns to the last completed proposal or current
instruction. It returns the exact request the host should cancel. `Fail` preserves
the current instruction and any completed proposal, shows the supplied error and
allows retry. There is one current instruction and proposal, with no hidden draft
history. A preset explicitly replaces the instruction before starting an attempt.

`Accept` requires a completed proposal and matching exact source document. A
changed document returns `ErrDocumentChanged`. `Change` carries Before, After,
Selection and Replacement so the host can check its current document again before
applying. Deletion is an empty replacement; an unchanged result has an explicit
no-change status, retains the selection highlight in prose, promotes Retry as the
focused primary action and demotes Accept to a quiet button. While a retry is
generating, any previous inline diff in prose is dimmed until the new result
resolves. Accept never depends on a save succeeding. Discard leaves source
text intact and releases the current interaction.

The floating bar handles Escape one step at a time: a running request stops;
otherwise the interaction closes. Clicking outside discards and cancels current
work. Enter activates the focused action. When focus follows the request,
a deletion proposal initially focuses Discard. Other changed results focus
Accept when available. Ctrl/Super+Enter
accepts a completed proposal during review, including after a failed retry.
Returning to instruction editing retains the proposal but requires another
review before acceptance. The control consumes the shortcut while editing
without accepting the proposal or forwarding the key to the host.
Instruction typing uses the existing native composition-aware ActionInput; IME
Enter is not a submit shortcut. Controls wrap at narrow widths, and floating
content scrolls within the available viewport.

## Appearance and localization

Font size defaults to 16 DIP and line height to 1.7. Source text remains primary;
Accent marks the selection, and TextDiff's semantic colors, underline/strike and
insertion/deletion roles identify changes. `Labels` overrides chrome, `Presets`
configures explicit actions, and `mila.inlineEdit*` library catalog keys allow
application-localized defaults. Caller-owned errors and document text remain
caller-localized. Host titles, frames and save feedback are separate composition.
The bar uses the existing elevated surface color and a 160ms native height/
position transition. Reduced motion (`theme.WithReducedMotion`, `motion.Adopt`,
or the system preference) removes these transitions and uses a static generating
mark instead of a spinner.

`InlineEdit-01`–`06` demonstrate selection, embedded controls, partial responses,
completed review, error recovery and deletion under **AI Conversation → AI Inline Edit**.
Catalog cards show labelled read-only excerpts; detail/module pages expose the
actual controls. Modules place multiple instances in embedded mode; detail pages
keep the floating selection bar except for the explicit embedded form. Each form,
preview and module retains separate state. Local
rewrite samples are labelled as examples and do not claim a connected model.
Samples prepare bounded word/grapheme-aligned partial comparisons in the request
action. Timed rendering only publishes those snapshots. Usage code follows the
current presentation/lifecycle and refers to host-owned document/instruction
values, so typing does not regenerate its syntax tree.

The Web SDK draws to a canvas. See [Web accessibility support](../architecture/publish-web.md#web-accessibility-support).

[Implementation](../../x/inlineedit)
