---
packages: ["ui/textdiff"]
---

# Text Diff (`ui/textdiff`)

Word- or grapheme-level plain-text comparison (`textdiff.Compare`) and selectable inline prose diff renderer (`textdiff.View`) for `Combined`, `OriginalOnly`, and `ReplacementOnly` display modes.

## Use / Do Not Use

- Use `textdiff.Compare` + `textdiff.View` for comparing plain prose strings (prompts, messages, summaries) with inline strikethrough deletions and underlined insertions.
- Use `ui/diffviewer` for line-based unified/split code diffs with gutter line numbers and hunk actions.
- Do not call `textdiff.Compare` inside a view render closure on every frame; compute the immutable `*textdiff.Comparison` when inputs change (and off the UI thread for large inputs).
- Do not expect `textdiff.View` to parse Markdown/HTML, virtualize huge files, or accept edits; wrap it in a caller-owned scroll container for long prose.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/textdiff` (and `github.com/egoist/mygo/ui` for `ui.Reader`, `ui.Signal`, and `ui.Element`).
- Comparison & inspection: `textdiff.Compare(original, replacement, granularity)` returning `(*textdiff.Comparison, error)`, with `Comparison.Original()`, `Comparison.Replacement()`, `Comparison.Segments()`, and `Comparison.Coarse()`.
- Rendering & enums: `textdiff.View(comparison, o)` returning `ui.Element` (`comparison` satisfies `textdiff.ComparisonValue`: static `*textdiff.Comparison` or a `func() *textdiff.Comparison` getter from a signal or memo, not `*ui.Signal` or `*ui.Memo` directly), with `textdiff.Options` (`Description prop.Text`, `Display`, `FontSize`, `Compact`, `LineHeight`), `textdiff.Granularity` (`textdiff.Words`, `textdiff.Characters`), `textdiff.Display` (`textdiff.Combined`, `textdiff.OriginalOnly`, `textdiff.ReplacementOnly`), and `textdiff.Kind` (`textdiff.Unchanged`, `textdiff.Deleted`, `textdiff.Inserted`).
- Forms: `TextDiff-01..06` (word diff with whitespace refinement, grapheme cluster diff, multi-paragraph diff, visible whitespace symbols and exact source copy, equal/empty/one-sided inputs, bounded `Coarse` fallback).

## State, Identity & Host Ownership

- Mount `textdiff.View` once and pass a reactive `func() *textdiff.Comparison` getter (from a signal or memo) to update snapshots in place without remounting or losing native selection across width and theme changes (wrap `Display` mode switches in `ui.DynamicOn`); chain `.Key(...)` on the returned `ui.Element` in lists.
- Caller owns the immutable `*textdiff.Comparison` snapshot (a `nil` comparison or empty sources render an empty flow safely).
- No public `Close()` method exists on `textdiff.Comparison`; it holds only immutable strings and segments.
- The host owns async comparison scheduling (capture `c := ui.Current()` before spawning work and publish via `c.Post`), error handling, scroll bounding, and exact-source copy actions using `Comparison.Original()` / `Comparison.Replacement()`.

## Key Contracts & Pitfalls

- `textdiff.Compare` rejects invalid UTF-8, unknown granularity, or inputs exceeding 256 KiB each, returning an error with no partial snapshot.
- When remaining differing regions after prefix/suffix trimming exceed 8,192 tokens combined or a 1,048,576 token-count product, `Compare` falls back deterministically to a single delete+insert hunk and sets `Comparison.Coarse()` to true without truncating text.
- `textdiff.Words` groups non-CJK alphanumeric runs as words and CJK/punctuation/emoji as grapheme clusters (with second-pass whitespace refinement on non-coarse replacement hunks); inputs are never Unicode-normalized.
- `Segment` offsets are half-open rune ranges into `Original()` and `Replacement()` (not offsets into `Combined` visible text), and native visual copy in `Combined` includes both deleted and inserted runs—pair `button.CopyButton` with `Original()`/`Replacement()` for exact source export.

## Related & Next Hop

- Code diffs and turn-level file changes: [turn-changes.md](turn-changes.md)
- Copy action buttons: [button.md](button.md)
