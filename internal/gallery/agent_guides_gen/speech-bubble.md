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
- Primary calls: `speechbubble.Bubble(c, o)` and `speechbubble.Attachment(c, o)` with `speechbubble.Options`, `speechbubble.AttachmentOptions`, and `speechbubble.InlineTag`.
- Alignment & inline tag kinds: `speechbubble.End` (default), `speechbubble.Start`, `speechbubble.Center`; `speechbubble.TagCommand`, `speechbubble.TagSkill`, `speechbubble.TagReference`, `speechbubble.TagAttachment`.
- Forms: `SpeechBubble-01..05` (user message with metadata and copy action, leading/centered/trailing alignments, long-text line disclosure, image and file attachment cards, inline tags with queued state).

## State, Identity & Host Ownership

- Key every `speechbubble.Bubble` (and keyed `speechbubble.Attachment` cards) with `c.Key(...)` using stable message/attachment IDs rather than slice indices.
- `Options.Expanded` (`*bool`) optionally binds disclosure state to caller-owned per-message storage; leave nil to retain local disclosure state under the bubble's key.
- No public `Close()` method exists on `ui/speechbubble`; disclosure animations and state clean up automatically on unmount.
- The host owns message storage, copy actions, attachment decoding/opening (`AttachmentOptions.OnOpen`), and inline tag clicks (`Options.OnInlineTagClick`).

## Key Contracts & Pitfalls

- `Options.Content` replaces `Options.Text` and `Options.InlineTags`, while `Options.Attachments` appends below the body and shares the same `PreviewLines` height budget (default 6; negative keeps everything expanded).
- While a combined preview is cropped or still opening, its folded content subtree is inert and hidden from accessibility/Tab focus; copy actions still receive the full original text.
- `InlineTag` ranges (`Start`, `End`) are UTF-8 byte offsets into `Options.Text` (not rune indices from `composer.Reference.RuneStart` / `RuneEnd`); invalid, out-of-range, or overlapping ranges are ignored safely.
- Set `Queued: true` for pending prompts waiting to dispatch (dashed neutral frame, subdued ink, localized queued caption when `Metadata` is empty) and `Unframed: true` to strip frame chrome while preserving disclosure.
- Leave `AttachmentOptions.OnOpen` nil for noninteractive cards; `AttachmentOptions.Unavailable` styles `Metadata` with the error tone while keeping card geometry stable. `Options.ReduceMotion` and `AttachmentOptions.ReduceMotion` snap disclosure and attachment transitions alongside system reduced motion.

## Related & Next Hop

- AI conversation and composer integration: [patterns-code-and-ai.md](../patterns-code-and-ai.md)
- Message composer: [composer.md](composer.md)
