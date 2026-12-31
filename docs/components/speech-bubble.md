# Speech Bubble

`x/speechbubble` presents a message as a softly elevated, rounded surface with
metadata and independent actions underneath. The gallery places it under
**AI Conversation → Speech Bubbles**:

- `SpeechBubble-01`: user message, turn metadata and native copy feedback.
- `SpeechBubble-02`: leading, centered and trailing short messages.
- `SpeechBubble-03`: the same bubble with long text, default six-line disclosure
  and an adjustable preview budget.
- `SpeechBubble-04`: one attachment composition for images, PDFs and files.
  Image count and file inclusion are settings, not separate forms.
- `SpeechBubble-05`: inline message tags (`/command`, `$skill`, `@file`/`@dir`,
  and attachment anchors) with hover details, optional click callbacks, narrow
  truncation, queued state and long-message folding.
- `SpeechBubble-06`: `speechbubble.TagVerbatim` protected literal chips (with
  reactive `InlineTagsReader` for UTF-8 byte-offset changes across languages)
  paired with `speechbubble.TranslationToggle` for unified two-state
  translated/original switching alongside `sessioncanvas.TranslationToggle` and
  `sessioncanvas.Reply`. `TranslationToggleOptions.ShowingOriginal` (`prop.Bool`)
  controls whether the original text is active (the toggle is pressed when
  `ShowingOriginal` is `false`/nil); `ShowOriginalLabel` and
  `ShowTranslatedLabel` (`prop.Text`) override the localized button label and
  tooltip for each state, and `IconOnly` renders a non-expanding compact icon
  button for tight `SideAction` slots while `OnToggle` handles clicks.

Set `ExpandLabel: true` on the copy button beside the translation toggle in
`Options.Actions`. On hover and keyboard focus, the button label extends over
the row while the icons and metadata stay in place. Labels and copy receipts
extend toward the start of an end-aligned message. In a leading action row,
including `working.MetricsOptions.Actions` with a translation toggle, they
extend toward the end. Both directions mirror in RTL. The label can cover
another icon without taking its clicks. If the visible row has too little
room in that direction, a tooltip shows the full label. A standalone
translation toggle can extend beyond a compact group up to the nearest
clip or window edge. Partially clipped icons do not expand. Buttons with
`Style.Selected` keep their in-flow labels.
Bind copy to the same live text as the bubble so the clipboard matches the
version on screen.

## Placement and appearance

The host puts the message row in its conversation reading column. `Bubble` fills
that row and owns alignment within it. Its zero-value alignment is `End`, suitable
for user messages; `Start` and `Center` are also available. Short messages fit
their content. Long messages stop at 640 DIPs by default and shrink with the
available row. `MaxWidth` sets a different cap; nonpositive or nonfinite values
use the default. With `FullWidth: true`, the bubble fills the row up to any
positive finite cap and otherwise uses the whole row. The cap covers body
and footer together, so a long footer can widen a short message. Metadata
has clearance from the footer actions' keyboard focus outlines. The footer
wraps to fit the available width.

The body uses the theme's raised surface, text, 1-DIP edge and card shadow.
OLED uses a black surface and a neutral edge. Attachment cards keep a black
face on hover and focus. With compact radii, the corners are 6 DIPs. The
lower corner on the sender’s side follows the reading direction and tightens
to 2 DIPs (centered messages keep four equal corners). Padding is 12 DIPs
vertically and 16 DIPs horizontally. Text uses the theme's reading size
(16 DIPs by default) at 1.6 line height. A positive finite `FontSize`
overrides that size. Metadata uses muted caption text (12 DIPs by default)
with an 8-DIP gap below the body.

For ordinary assistant output, the host composes
[`markdown.Reader`](markdown-reader.md) directly on the conversation canvas,
with no bubble or message disclosure. Keep metadata and copy below that reader.
Native result cards require explicit host integration of structured output or
tool results; ordinary Markdown does not instantiate arbitrary native widgets.

`Unframed: true` remains an optional message presentation: it removes surface
chrome and padding while retaining the component's disclosure and attachment
semantics. It does not assign a sender role or define assistant rendering.

`Queued` (`prop.Bool`) renders a pending user message waiting to dispatch after the
active turn completes: a neutral dashed border without elevation shadow,
subdued secondary body ink, and a localized default `"Queued"` caption in the
footer metadata slot when `Metadata` is empty.

There is no speech tail, avatar or fixed sender label; these are host composition
choices. Actions remain visible for keyboard and touch access.

## Usage

```go
package example

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/x/speechbubble"
)

func View() {
	body := "Keep the original text.\n\nPut message actions underneath."
	ui.Column().Style(s.Width(s.Fill)).Children(func() {
		speechbubble.Bubble(speechbubble.Options{
			Text: prop.Str(body), Metadata: prop.Str("Turn 73"), MaxWidth: 640, PreviewLines: 6,
			AttachmentCount: 1,
			Attachments: func() {
				speechbubble.Attachment(speechbubble.AttachmentOptions{
					Name: prop.Str("brief.pdf"), Metadata: prop.Str("24 KB"),
				})
			},
			Actions: func() {
				button.CopyButton("Copy message", body, button.CopyButtonOptions{
					ExpandLabel: true,
					Style: button.Style{
						Variant: button.Quiet, Size: button.Small,
					},
				})
			},
		})
	})
}
```

For editable or streaming text, put the original body in a string signal.
Pass `Text: body.Get` and pass `body` to `button.CopyButton`. This keeps
the displayed text and the copy source in sync, including while folded.

## Message disclosure

`Text` is literal text; newlines and Markdown punctuation remain intact.
`PreviewLines` defaults to six. For a nonnegative limit, a nonempty message
with only plain text uses [`expandabletext.Text`](expandable-text.md) and
its measured line boxes. The opaque body supplies the color for a small
painted preview edge, avoiding a whole-text alpha mask during height changes. Unframed text keeps the transparent-surface behavior. When
attachments, inline tags or custom content are present, the line budget
sets one height limit for the whole message using the body typography.
Images and files therefore contribute to overflow even when the text is short.
A negative value keeps the complete message open. Short complete messages have
no disclosure.

One localized control folds or expands text and attachments together. Attachment
messages use “展开全部” / “Show all”; text-only messages retain “展开全文” /
“Read more”. Both use “收起” / “Show less” when open. Text and attachments share
one preview with a fade at its lower edge. Plain text uses a 240 ms
height transition. Composite content uses `theme.DurationSlow` (260 ms).
Both honor `theme.WithReducedMotion` and system reduced motion. The long-message
example exposes a 2–12 line budget below its preview. Copied usage follows
that setting.

Composite previews use a rectangular clip and paint a one-line fade into the
opaque message surface. This avoids a gradient mask across every attachment
during height animation. A custom translucent surface keeps the rectangular
clip without the painted fade. Unframed responses also use a plain clip, so no
invented background covers the host canvas.

When the boundary falls inside plain text, trailing empty preview rows are
omitted and the last complete line stays readable. Internal paragraph spacing
and the original message remain intact. The disclosure follows that line rather
than a blank strip; short text can still naturally reveal attachments within the
shared budget. Custom content retains its own geometry. Text-preview measurements
are retained only for the current text, font, width and line budget.

`AttachmentCount` adds a quiet localized total at the right of the disclosure
row, such as “附件 4 个” or “4 attachments”. Include images and other files in
the count (remount via `ui.DynamicOn` if the attachment collection count changes). The total
remains visible when expanded. Zero or negative values omit it. Short
complete messages have no disclosure row or count.
The host supplies the count for its rendered collection because native content
slots are opaque to the bubble.

`Expanded` accepts a host-owned `*ui.Signal[bool]` per message and window.
The disclosure sets it directly. A nil signal gives the mounted bubble its
own expansion state; use `ui.DynamicOn` if switching to another message's signal.
Text and width bindings preserve expansion
intent while the same bubble stays mounted.

While a combined preview is cropped or still opening, its complete content subtree is inert and
hidden from accessibility actions, preventing invisible or partial attachment
controls from taking clicks, Tab focus or selection. The message's original text
remains available as its accessible summary. Once fully expanded, native content
actions and selection return. A host collapse moves focus from a descendant to
the disclosure. When a host update makes the complete message fit, its full
height and actions become available together. An empty content or attachment
slot contributes no preview height.

Metadata and footer actions remain outside the folded content. Copy actions
always receive the original text, including when the message is collapsed;
see [button usage](button.md). `Attachments` appends native cards after Text or
Content inside the same foldable message. The budget measures the complete
presentation, rather than creating a separate image-count threshold.

With `Queued` and `Unframed` together, the body keeps its secondary ink and
default queued caption but draws no dashed frame.

## Custom content and ownership

`Content func()` replaces `Text` and its inline tags and builds synchronously inside the padded body.
Use this slot for a rich-text reader or other native content. The slot owns its
own selection semantics when fully visible. Its native content shares the
complete-message preview and is inert while cropped. `Actions func()` builds native
controls in the footer. Callbacks can report the original message identity
to the host. Slots run when mounted. Bind changing values inside their
controls and keep external effects in event handlers; use `ui.DynamicOn` to
swap content builders.

The component retains only optional local message-disclosure intent. Message data,
conversation state, drafts, send status and retry logic remain host-owned.
Metadata, localization and action effects belong to the application.
For a reorderable conversation, use `ui.For` over stable message IDs and
look up each message's signals in its row. Pass getters to `Text`,
`Metadata` and `Queued` for live updates. Changing the item value
under a `ui.For` key can remount the row. Keep mutable fields in signals to
preserve local disclosure. The returned `ui.Element` lasts until unmount.

The package uses native MyGo controls, `expandabletext.Text`, library
localization, theme tokens and icons for the message layout. Applications
can supply higher-level content through the slots.

## Attachments in messages

`SpeechBubble-04` shows an elevated user message with attachments followed by
a complete assistant Markdown reply. Only the user message has attachment
cards, an attachment count and whole-message disclosure.
Its settings vary one to eight images and optional file attachments through the
same message objects and public API. User body text uses `Options.Text`; cards use
`Options.Attachments`. The assistant uses the public Markdown reader directly,
without a Bubble, attachments, preview limit or nested reader viewport. Each side
retains its own metadata and original-source copy action. File storage, uploads,
opening effects and interpretation of tool results remain host-owned.

`Attachment` takes a filename, localized metadata (such as file size), an optional
decoded thumbnail and an optional `OnOpen` callback. Without a callback it is a noninteractive group;
with a callback it is a native keyboard-accessible button. Disable it via
`.Disabled(...)` on the returned `ui.Element`; `Unavailable` (`prop.Bool`)
gives the metadata an error tone; `theme.WithReducedMotion` snaps attachment
button transitions alongside system reduced motion.
Use a stable occurrence ID in `ui.For` and pass getters for `Image`, `Name`,
`Metadata`, and `Unavailable` to refresh a thumbnail or mark a failure in place.
Cards have no remove control.

Each card is 66 DIPs tall with 12-DIP padding and gap, a 40-DIP preview
and two lines of filename and metadata at the body and caption sizes.
Compact radii give the card 5-DIP corners and the preview 4-DIP corners.
Long names truncate visually but remain complete in the accessible name.
Images use a square cover thumbnail; opening shows the complete original.
Without a bitmap, the filename extension selects a PDF, document, image,
structured-file, archive or generic glyph. Unknown files have a neutral file
shape. Colors derive from the active theme. File sizes and availability wording
are supplied by the host; this presentation does not start uploads.

The gallery uses a 300-DIP attachment column (334-DIP bubble maximum) and
12-DIP vertical gaps, shrinking within narrow parents. All attachments follow
one vertical flow in the conversation scroll. Image count does not introduce
a four-card threshold, collection toggle, reserved caption or nested viewport.
Text and attachments share the bubble's ordinary disclosure. Fully expanded
attachments retain their native controls; the combined cropped preview is inert.

Compose [`imageviewer.Viewer`](image-viewer.md) at the host layer.
Retain one `imageviewer.Trigger` per occurrence and call `trigger.Bind(card)`
with the element returned by `speechbubble.Attachment`. The binding clears
on unmount. In `OnOpen`, call `State.Open` with an `imageviewer.Item` carrying
the original image, its `Origin` and the same trigger pointer. Retain one
viewer state per window and mount the viewer once. The host imports
`ui/imageviewer` independently of `speechbubble`.
The gallery's unavailable image cards keep their geometry; the failed card
adopts an already prepared bitmap on retry. The unified example displays
file metadata without inventing file-opening destinations.

The sent-message composition presents compact file-type cards. Opening, fitting,
zooming, panning and dismissing images use the shared ImageViewer.

Set `Origin.Window`, `Origin.Source` and `Origin.Item` to the window incarnation,
message ID and original occurrence ID. Keep the original objects and triggers
across reorders. Call `State.Invalidate(origin)` when removing an occurrence
or replacing its contents. Keep the state across group switches so each
`Open` advances `Request.Generation`. Load, decode and retry outside rendering.
Deliver the result on the UI thread through `Window.Update` and call
`State.Apply(req, item)` with the exact request returned by `Open` and the
same origin. The gallery reserves each loading or failure slot independently
and uses an already prepared bitmap on retry.

Host toolbar buttons switch only within the originating message and skip
unavailable images. Direction keys continue to pan the single-image viewer.
The viewer shows the original's one-based position/total and message metadata;
Previous/Next are disabled at available-image ends. Closing reveals the
originating message when necessary and returns focus to the current card,
or to the message group when the card has been removed. Changing the
configured image count invalidates a viewer whose occurrence is no longer
present. Switching images retains the message's expansion state.
The composition does not implement another zoom engine.

## Inline tags

`Options.InlineTags` accepts explicit host-supplied `InlineTag` ranges over
`Options.Text` when there is no custom body. When text and tags change together,
remount with `ui.DynamicOn` so offsets always match. Each tag anchors to a
UTF-8 byte range `[Start, End)` with a stable `ID`, semantic `Kind`
(`TagCommand`, `TagSkill`, `TagReference` or `TagAttachment`), optional
display `Label` (defaulting to `Text[Start:End]`), optional hover `Detail`
tooltip/description and optional `Disabled` flag.

Prefer a unique stable ID per chip. Duplicate or missing IDs are disambiguated
by occurrence. Composer references expose Unicode rune offsets in `RuneStart`
and `RuneEnd`. Convert both to UTF-8 byte offsets in the submitted text before
constructing bubble tags. For example, the start of `@` in `猫 @file` is rune 2
but byte 4.

Invalid, out-of-range, non-UTF-8-boundary or overlapping ranges are ignored
without panicking. Inputs are ordered by start, then shorter end, then input
order. The first accepted range wins each overlap.
When `InlineTags` is empty (or contains no valid entries), `Bubble` takes its
existing plain-text rendering path unchanged.

Each valid tag renders as an atomic inline chip aligned to the body text
baseline without inflating adjacent line heights. Chips wrap as whole units,
truncate long labels with a single-line ellipsis on narrow viewports so they
never overflow the bubble surface, and adapt to Light, Dark, OLED Pure Black,
`Queued`, `Unframed` and right-to-left layouts. `Options.InlineTagTint` scales
chip color concentration via `theme.Tint` from `0%` neutral monochrome to
`100%` vivid semantic tint (unset inherits the appearance tint, normally 40%).
Selection and copy preserve the original `Text` substring for every inline tag.

When `Options.OnInlineTagClick` is non-nil, enabled tags expose native button
semantics, hover/press styling, pointer cursor, keyboard focus rings and click
callbacks; `Disabled: true` renders disabled tokens and suppresses activation.
When `OnInlineTagClick` is nil, tags remain quiet and read-only while still
displaying `Detail` tooltips on hover. Long messages with inline tags share the
same `PreviewLines` / `Expanded` disclosure: collapsed chips are inert and
unfocusable until expanded.

[Implementation](../../x/speechbubble)
