---
packages: ["ui/annotation"]
---

# Annotation (`ui/annotation`)

Version-bound rich-paragraph reading and annotation collection paired with an editable review feedback list anchored to exact rune ranges.

## Use / Do Not Use

- Use `annotation.Reader` and `annotation.Review` together on a shared `*annotation.State` when users highlight text passages, attach margin notes, and submit structured feedback against an immutable document revision.
- Use `annotation.NewDocument` outside frame rendering to snapshot `[]annotation.Paragraph` with stable paragraph IDs and rich `[]ui.Span` styling.
- Do not use for inline AI diff editing or direct source-buffer mutation; use `ui/inlineedit` or `ui/codeeditor`.
- Do not use for plain prose diff comparison; use `ui/textdiff` or [compare.md](compare.md).

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/annotation`.
- Primary calls: `annotation.Reader(c, s, d, o)` with `annotation.ReaderOptions` and `annotation.Review(c, s, current, o)` with `annotation.ReviewOptions`.
- Document and state APIs: `annotation.NewDocument`, `annotation.Document`, `annotation.Paragraph`, `annotation.Position`, `annotation.Range`, `annotation.Note`, `annotation.Feedback`, `annotation.State`, and `annotation.ErrDocumentChanged`.
- Forms: `TextAnnotation-01..06` (selection annotation, embedded draft input, collected notes review, rich styled spans, overlapping ranges, version-bound revision guard).

## State, Identity & Host Ownership

- Key `annotation.Reader` and `annotation.Review` calls with `c.Key(...)` among siblings.
- Retain one `*annotation.State` per document and window, shared between `annotation.Reader` and `annotation.Review` even while one surface is hidden; do not copy after use and mutate only on the UI thread.
- No public `Close()` method exists on `ui/annotation`; call `State.Reset` to switch to a new `*annotation.Document` or pass `nil` to unbind.
- The host owns document preparation, persistence, and network submission in `ReviewOptions.OnSubmit`; `ReviewOptions.OnLocate` and `ReaderOptions.OnLocate` let the host switch tabs or reveal the target surface before calling `State.LocateSource` or `State.LocateNote`.

## Key Contracts & Pitfalls

- `annotation.NewDocument` requires non-empty `id` and `revision` and bounds snapshots to 256 KiB and 512 paragraphs; `Position.Offset` counts rendered runes per paragraph, never Markdown bytes or surrogate code-unit offsets.
- Passing a changed `*annotation.Document` keeps prior notes readable on their original `State` but disables new selection capture, source location, and submission (`annotation.ErrDocumentChanged`) until `State.Reset` is called.
- `State.Feedback` rejects empty submissions and changed documents while leaving edits intact; clear notes only after a confirmed host receipt.
- `State.Update` allows temporarily blank comments while editing, which are omitted from `State.Feedback` until filled.

## Related & Next Hop

- Code, diff, and review workbench patterns: [patterns-code-and-ai.md](../patterns-code-and-ai.md)
- Surface overlays and dialogs: [dialog.md](dialog.md)
