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

- Import `github.com/mira-lake/mila-ui/ui/annotation` (and `github.com/egoist/mygo/ui` for `ui.Span` and `ui.Element`).
- Primary calls: `annotation.Reader(state, d, o)` returning `ui.Element` with `annotation.ReaderOptions`, and `annotation.Review(state, current, o)` returning `ui.Element` with `annotation.ReviewOptions` (a `nil` `state` without `StateFunc` returns an empty `ui.Element{}`).
- Reactive `*Func` overrides: both options structs accept optional `*Func` getters (`StateFunc`, `DocumentFunc`, `ReadOnlyFunc`, `ReduceMotionFunc`, `DisabledFunc`, `OnLocateFunc`, plus `ReaderOptions`: `LabelFunc`, `FontSizeFunc`, `LineHeightFunc`, `EmbeddedFunc`; `ReviewOptions`: `TitleFunc`, `BusyFunc`, `OnSubmitFunc`) that reactively override their static fields when non-nil.
- Document and state APIs: `annotation.NewDocument`, `annotation.Document`, `annotation.Paragraph`, `annotation.Position`, `annotation.Range`, `annotation.Note`, `annotation.Feedback`, `annotation.State`, and `annotation.ErrDocumentChanged`.
- Forms: `TextAnnotation-01..06` (selection annotation, embedded draft input, collected notes review, rich styled spans, overlapping ranges, version-bound revision guard).

## State, Identity & Host Ownership

- Retain one `*annotation.State` per document and window, shared between `annotation.Reader` and `annotation.Review` even while one surface is hidden; do not copy after use and mutate only on the UI thread.
- Use `DocumentFunc` to follow `*annotation.Document` snapshots reactively at a mount point, or `StateFunc` to swap between retained `*annotation.State` instances (returning `nil` from `StateFunc` finishes any inline editing and hides the surface without adding flex gap); chain `.Key(...)` on the returned `ui.Element` for sibling or dynamic surfaces.
- No public `Close()` method exists on `ui/annotation`; `State` is zero-value ready, its read methods (`Draft`, `Message`, `SelectedID`, `HasSelection`, `Notes`, `Feedback`) are nil-safe and reactive, and `State.Reset(d)` switches to a new `*annotation.Document` (or pass `nil` to unbind).
- The host owns document preparation, persistence, and network submission in `ReviewOptions.OnSubmit`; `ReviewOptions.OnLocate` and `ReaderOptions.OnLocate` let the host switch tabs or reveal the target surface before calling `State.LocateSource` or `State.LocateNote`.

## Key Contracts & Pitfalls

- `annotation.NewDocument` requires non-empty `id` and `revision` and 1–512 paragraphs bounded to 256 KiB; `Position.Offset` counts rendered runes per paragraph, never Markdown bytes or surrogate code-unit offsets.
- Passing a changed `*annotation.Document` keeps prior notes readable on their original `State`, surfaces a source-change notice (with a `Compare changes` diff toggle aligned by `Paragraph.ID` in `Reader`), and disables new selection capture, source location, and submission (`annotation.ErrDocumentChanged`) until `State.Reset` is called.
- `State.Feedback` rejects empty submissions and changed documents while leaving edits intact; clear notes only after a confirmed host receipt.
- `State.Update` allows temporarily blank comments while editing, which are omitted from `State.Feedback` until filled; both the `Disabled` and `DisabledFunc` settings in `ReaderOptions` and `ReviewOptions` and outer `.Disabled(...)` on the returned element block interaction cleanly.

## Related & Next Hop

- Code, diff, and review workbench patterns: [patterns-code-and-ai.md](../patterns-code-and-ai.md)
- Surface overlays and dialogs: [dialog.md](dialog.md)
