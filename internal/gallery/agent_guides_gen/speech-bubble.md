---
packages: ["ui/speechbubble"]
---

# Speech Bubble (`ui/speechbubble`)

Softly elevated message container (`Bubble`) with configurable alignment, whole-message line-budget disclosure, inline reference tags, attachment cards (`Attachment`), metadata, and independent footer actions.

## Use / Do Not Use

- Use `speechbubble.Bubble` and `speechbubble.Attachment` for user messages, queued prompts, or structured message rows with shared text-plus-attachment disclosure.
- Use `ui/markdown` (`MarkdownReader`) directly on the conversation canvas for ordinary assistant responses without bubble chrome.
- Do not expect `speechbubble.Bubble` to render Markdown from `Options.Text`; `Text` is literal plain text—pass rich content via `Options.Content`.
- Do not rely on `ui/speechbubble` to store conversation history, upload files, or open full-screen media; compose `ui/imageviewer` and uploads in the host.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/speechbubble`.
- Primary calls: `speechbubble.Bubble(o)` and `speechbubble.Attachment(o)` with `speechbubble.Options`, `speechbubble.AttachmentOptions`, and `speechbubble.InlineTag`.
- Alignment & inline tag kinds: `speechbubble.End` (default), `speechbubble.Start`, `speechbubble.Center`; `speechbubble.TagCommand`, `speechbubble.TagSkill`, `speechbubble.TagReference`, `speechbubble.TagAttachment`.
- Forms: `SpeechBubble-01..05` (user message with metadata and copy action, leading/centered/trailing alignments, long-text line disclosure, image and file attachment cards, inline tags with queued state).

## State, Identity & Host Ownership

- For reorderable conversations or attachment lists, key `ui.For` with stable message/attachment IDs (or chain `.Key(...)` on `Bubble`/`Attachment`) and read mutable fields through `*Func` getters (`TextFunc`, `MetadataFunc`, `QueuedFunc`, `AttachmentCountFunc`, `InlineTagsFunc`, `ImageFunc`, `UnavailableFunc`, `OnOpenFunc`, etc.) so rows stay mounted and preserve disclosure.
- `Options.Expanded` (`*ui.Signal[bool]`) optionally binds disclosure state to caller-owned per-message storage; leave `nil` to retain element-local disclosure state. `Options.ExpandedFunc` switches the bound message signal reactively and retires previous slots.
- No public `Close()` method exists on `ui/speechbubble`; disclosure animations and state clean up automatically on unmount.
- The host owns message storage, copy actions, attachment decoding/opening (`AttachmentOptions.OnOpen` / `OnOpenFunc`), and inline tag clicks (`Options.OnInlineTagClick` / `OnInlineTagClickFunc`).

## Key Contracts & Pitfalls

- `Options.Content` / `ContentFunc` replaces `Options.Text` and `Options.InlineTags`, while `Options.Attachments` appends below the body and shares the same `PreviewLines` height budget (default 6; negative keeps everything expanded). `Content` and `Attachments` build at mount—bind changing values inside their child controls or swap via `ContentFunc`.
- While a combined preview is cropped or still opening, its folded content subtree is inert and hidden from accessibility/Tab focus; copy actions still receive the full original text.
- `InlineTag` ranges (`Start`, `End`) are UTF-8 byte offsets into `Options.Text` (not rune indices from `composer.Reference.RuneStart` / `RuneEnd`); invalid, out-of-range, or overlapping ranges are ignored safely. For live text, bind `TextFunc` and `InlineTagsFunc` to the same snapshot.
- Set `Queued: true` for pending prompts waiting to dispatch (dashed neutral frame, subdued ink, localized queued caption when `Metadata` is empty) and `Unframed: true` to strip frame chrome while preserving disclosure.
- Leave `AttachmentOptions.OnOpen` nil (or return `nil` from `OnOpenFunc`) for noninteractive cards; `AttachmentOptions.Unavailable` styles `Metadata` with the error tone while keeping card geometry stable. `Options.ReduceMotion` and `AttachmentOptions.ReduceMotion` (and their `*Func` getters) snap disclosure and attachment transitions alongside system reduced motion.

## Related & Next Hop

- AI conversation and composer integration: [patterns-code-and-ai.md](../patterns-code-and-ai.md)
- Message composer: [composer.md](composer.md)
