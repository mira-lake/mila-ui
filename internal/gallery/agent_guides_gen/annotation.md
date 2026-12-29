---
packages: ["ui/annotation"]
---

# Annotation (`ui/annotation`)

Version-bound rich-paragraph reading and annotation collection paired with an editable review feedback list anchored to exact rune ranges.

## Use / Do Not Use

- Use `annotation.Reader` and `annotation.Review` together on a shared `*annotation.State` when users highlight text passages, attach margin notes, and submit structured feedback against an immutable document revision.
- Use `annotation.NewDocument` outside frame rendering to snapshot `[]annotation.Paragraph` with stable paragraph IDs and rich `[]ui.Span` styling.
- Do not use for inline AI diff editing or direct source-buffer mutation; use `x/inlineedit` or `ui/codeeditor`.
- Do not use for plain prose diff comparison; use `ui/textdiff` or [compare.md](compare.md).

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/annotation` (and `github.com/egoist/mygo/ui` for `ui.Span` and `ui.Element`, plus `github.com/mira-lake/mila-ui/ui/prop` for `prop.Text` and `prop.Bool`).
- Primary calls: `annotation.Reader(state, doc, o)` (`func Reader[D DocumentValue](state *State, doc D, o ReaderOptions) ui.Element`) and `annotation.Review(state, current, o)` (`func Review[D DocumentValue](state *State, current D, o ReviewOptions) ui.Element`), where `annotation.DocumentValue` accepts `*annotation.Document` or `func() *annotation.Document` (such as a signal or memo getter). Passing a `nil` `*State` returns an empty `ui.Element`.
- Options channels: `ReaderOptions` exposes reactive `Label` (`prop.Text`), `ReadOnly` (`prop.Bool`), mount-time static `FontSize`, `LineHeight`, `Embedded`, and callback `OnLocate`; `ReviewOptions` exposes reactive `Title` (`prop.Text`), `Busy` (`prop.Bool`), `ReadOnly` (`prop.Bool`), and callbacks `OnSubmit`, `OnLocate`. `prop.Text` accepts `prop.Str` or `func() string`; `prop.Bool` accepts `prop.True`, `prop.False`, `prop.Flag`, or `func() bool`.
- Document and state APIs: `annotation.NewDocument`, `annotation.Document`, `annotation.Paragraph`, `annotation.Position`, `annotation.Range`, `annotation.Note`, `annotation.Feedback`, `annotation.State`, and `annotation.ErrDocumentChanged`.
- Forms: `Annotation-01..06` (selection annotation, embedded draft input, collected notes review, rich styled spans, overlapping ranges, version-bound revision guard).

## State, Identity & Host Ownership

- Retain one `*annotation.State` per document and window, shared between `annotation.Reader` and `annotation.Review` even while one surface is hidden; do not copy after use and mutate only on the UI thread.
- Pass a `func() *annotation.Document` getter to `doc` / `current` to follow document snapshots reactively at a mount point. Wrap the mount in `ui.DynamicOn` to swap between retained `*annotation.State` instances or reconfigure mount-time options (`FontSize`, `LineHeight`, `Embedded`), and chain `.Key(...)` on the returned `ui.Element` for sibling or dynamic surfaces.
- No public `Close()` method exists on `ui/annotation`; `State` is zero-value ready, its read methods (`Draft`, `Message`, `SelectedID`, `HasSelection`, `Notes`, `Feedback`) are nil-safe and reactive, and `State.Reset(d)` switches to a new `*annotation.Document` (or pass `nil` to unbind).
- The host owns document preparation, persistence, and network submission in `ReviewOptions.OnSubmit`; `ReviewOptions.OnLocate` and `ReaderOptions.OnLocate` run after the control requests `State.LocateSource` or `State.LocateNote`. Reveal the target surface without repeating the request.

## Key Contracts & Pitfalls

- `annotation.NewDocument` requires non-empty `id` and `revision` and 1–512 paragraphs bounded to 256 KiB; `Position.Offset` counts rendered runes per paragraph, never Markdown bytes or surrogate code-unit offsets.
- Passing a changed `*annotation.Document` keeps prior notes readable on their original `State`, surfaces a source-change notice (with a `Compare changes` diff toggle aligned by `Paragraph.ID` in `Reader`), and disables new selection capture, source location, and submission (`annotation.ErrDocumentChanged`) while the source differs. Returning to the original document restores the draft and enables these actions. Use `State.Reset` only to clear the notes and inputs and start fresh.
- Readers sharing a state use one draft editor, preferring a visible selection in an editable reader. Only its current owner can add the annotation.
- `State.Feedback` rejects empty submissions and changed documents while leaving edits intact; clear notes only after a confirmed host receipt.
- `State.Update` allows temporarily blank comments while editing, which are omitted from `State.Feedback` until filled; chain native `.Disabled(...)` on the returned `ui.Element` (or an ancestor) to block interaction cleanly, and configure reduced motion via `theme.WithReducedMotion` or `motion.Adopt`.

## Related & Next Hop

- Code, diff, and review workbench patterns: [patterns-code-and-ai.md](../patterns-code-and-ai.md)
- Surface overlays and dialogs: [dialog.md](dialog.md)
