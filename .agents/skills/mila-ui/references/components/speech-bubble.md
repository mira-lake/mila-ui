---
packages: ["x/speechbubble"]
---

# Speech Bubble (`x/speechbubble`)

Softly elevated message container (`Bubble`) with configurable alignment, whole-message line-budget disclosure, inline reference tags, attachment cards (`Attachment`), metadata, and independent footer actions.

## Use / Do Not Use

- Use `speechbubble.Bubble` and `speechbubble.Attachment` for user messages, queued prompts, or structured message rows with shared text-plus-attachment disclosure.
- Use `markdown.Reader` (`ui/markdown`) directly on the conversation canvas for ordinary assistant responses without bubble chrome.
- Do not expect `speechbubble.Bubble` to render Markdown from `Options.Text`; `Text` is literal plain text—pass rich content via `Options.Content`.
- Do not rely on `x/speechbubble` to store conversation history, upload files, or open full-screen media; compose `ui/imageviewer` and uploads in the host.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/x/speechbubble`.
- Primary calls: `speechbubble.Bubble(o)`, `speechbubble.Attachment(o)`, and `speechbubble.TranslationToggle(o)` with `speechbubble.Options` (`InlineTagsReader` for reactive byte offsets), `speechbubble.AttachmentOptions`, `speechbubble.TranslationToggleOptions` (`ShowingOriginal` `prop.Bool`, pressed when false; `ShowOriginalLabel`/`ShowTranslatedLabel` `prop.Text` overrides; `IconOnly`, `OnToggle`), and `speechbubble.InlineTag`.
- `speechbubble.Alignment` & `speechbubble.InlineTagKind`: `speechbubble.End` (default), `speechbubble.Start`, `speechbubble.Center`; `speechbubble.TagCommand`, `speechbubble.TagSkill`, `speechbubble.TagReference`, `speechbubble.TagAttachment`, `speechbubble.TagVerbatim`.
- Forms: `SpeechBubble-01..06` (user message with metadata and copy action, leading/centered/trailing alignments, long-text line disclosure, image and file attachment cards, inline tags with queued state, session and bubble translation toggle with `TagVerbatim`).

## State, Identity & Host Ownership

- For reorderable conversations or attachment lists, key `ui.For` with stable message/attachment IDs (`.Key(...)` alone is only for automation targeting and does not preserve local disclosure state on rebuild) and pass reactive getters on `Options` and `AttachmentOptions` (`Text`, `Metadata`, `Queued`, `Name`, `Image`, `Unavailable`) so rows stay mounted and preserve disclosure.
- `Options.Expanded` (`*ui.Signal[bool]`) optionally binds disclosure state to caller-owned per-message storage; leave `nil` to retain element-local disclosure state, and use `ui.DynamicOn` if switching the bound signal owner.
- No public `Close()` method exists on `x/speechbubble`; disclosure animations and state clean up automatically on unmount.
- The host owns message storage, copy actions, attachment decoding/opening (`AttachmentOptions.OnOpen`), and inline tag clicks (`Options.OnInlineTagClick`).
- Use `Options.SideAction` for one compact icon button beside the body. Hover or keyboard focus reveals it without moving the message. Touch devices show it continuously. Build persistent footer controls in `Options.Actions`. Transient labels and copy receipts extend inward above the visible row on hover or keyboard focus. They keep icons and click targets fixed, even when covering a neighbor. A standalone translation toggle uses the space up to the nearest clip. Partially clipped controls and tight spaces use tooltips.

## Key Contracts & Pitfalls

- `Options.Content` replaces `Options.Text` and `Options.InlineTags`, while `Options.Attachments` appends below the body and shares the same `PreviewLines` height budget (default 6; negative keeps everything expanded). `Content` and `Attachments` build at mount—bind changing values inside their child controls or swap via `ui.DynamicOn`.
- While a combined preview is cropped or still opening, its folded content subtree is inert and hidden from accessibility/Tab focus; copy actions still receive the full original text.
- `InlineTag` ranges (`Start`, `End`) are UTF-8 byte offsets into `Options.Text` (not rune indices from `composer.Reference.RuneStart` / `RuneEnd`); invalid, out-of-range, or overlapping ranges are ignored safely.
- Set `Options.Queued` (a `prop.Bool` getter such as `prop.True`) for pending prompts waiting to dispatch (dashed neutral frame, subdued ink, localized queued caption when `Metadata` is empty) and `Unframed: true` to strip frame chrome while preserving disclosure.
- Leave `AttachmentOptions.OnOpen` nil for noninteractive cards; `AttachmentOptions.Unavailable` (`prop.Bool`) styles `Metadata` with the error tone while keeping card geometry stable. `theme.WithReducedMotion` (alongside system reduced motion) snaps disclosure and attachment transitions.

## Related & Next Hop

- AI conversation and composer integration: [patterns-code-and-ai.md](../patterns-code-and-ai.md)
- Message composer: [composer.md](composer.md)
