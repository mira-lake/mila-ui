# Text Diff

`ui/textdiff` compares plain text and renders its changes within one selectable,
wrapping prose flow. It complements the code-oriented [Diff Viewer](diff-viewer.md).
It does not interpret Markdown, HTML or code, and does not call AI or accept edits.

```go
package example

import (
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/textdiff"
)

func ComparisonView(original, replacement string) (func(), error) {
	// Prepare the snapshot before mounting the view.
	comparison, err := textdiff.Compare(original, replacement, textdiff.Words)
	if err != nil {
		return nil, err
	}
	return func() {
		textdiff.View(comparison, textdiff.Options{
			Description: prop.Str("Text comparison"),
			FontSize:    16,
		}).Key("comparison")
	}, nil
}
```

## Comparison units and exact source

`Words` initially groups contiguous letters and numbers outside Han, Hiragana,
Katakana and Hangul into word tokens, while Han/Hiragana/Katakana/Hangul text,
punctuation, other whitespace and emoji use Unicode grapheme clusters; in that
first pass, following ASCII spaces and tabs attach to any preceding
non-line-break token so whitespace alone does not align unrelated words in a
rewritten sentence. For non-coarse `Words` comparisons, a second refinement pass
re-diffs contiguous replacement hunks containing both deletions and insertions
with spaces and tabs separated from preceding tokens—preserving unchanged words
and punctuation when only whitespace or line breaks change, collapsing isolated
horizontal spaces sandwiched between non-whitespace rewrites so multi-word
replacements stay cohesive (updating `Coarse` if a refined hunk exceeds the fine
budget), and shifting matching adjacent sentence-ending punctuation onto the
unchanged side on appended sentences. This gives readable English
word replacements and fine Chinese changes without requiring spaces or a
dictionary. It is not linguistic Chinese word segmentation. `Characters` uses
grapheme clusters for every unit, so combining accents, flags, skin tones and
joined emoji remain whole. Canonically equivalent Unicode sequences still
compare as different: inputs are never normalized.

`Comparison` is an immutable snapshot. Retain it when the inputs have not changed.
Views may share it while keeping independent selections and scroll owners. Its zero
value represents two empty strings. `Segments` returns a detached copy containing
ordered `Unchanged`, `Deleted` and `Inserted` runs. All offsets are half-open rune
ranges into the original and replacement strings, matching native text selection
units. An insertion has an empty old range; a deletion has an empty new range.
These ranges do not identify a document or authorize applying a replacement.
They are not offsets into the combined visible flow or a native buffer that has
normalized line endings; an editing composition must map selections explicitly.

`Original` and `Replacement` return exact inputs, including CRLF, tabs, trailing
spaces and blank lines. `Compare` rejects invalid UTF-8, unknown granularity and
inputs above 256 KiB each; errors return no comparison. Callers decide whether to
retain or replace their displayed snapshot after an error.

## Bounded work

The comparison removes shared token prefixes and suffixes first. If the remaining
regions exceed 8,192 tokens combined or their token-count product exceeds
1,048,576, it shows that changed region as one deletion and one insertion.
`Coarse` reports this deterministic fallback; it does not mean text was truncated
or that comparison failed. Small local changes in long inputs can still receive
fine detail. Other comparisons use `go-diff` v1.4.0 without a clock-dependent
timeout. No semantic cleanup runs against the encoded Unicode token IDs.

The example returns a view for one prepared snapshot. For changing inputs,
create `current := ui.NewSignal(comparison)`, pass `current.Get` as
the `comparison` argument to `textdiff.View` and call `current.Set(next)` when a new comparison
is ready. For large comparisons, capture
`c := ui.Current()` before starting a worker. Compute off the UI thread and
use `c.Post` to publish only if the document and request are still current.
The view starts no jobs and performs no comparison during rendering.
Native text layout caches wrapping and lays out the entire flow. Use a
caller-owned `ui.ScrollView` to bound its viewport.

## Rendering and copy

`Combined` shows both versions in order, with deleted text struck through and
inserted text underlined, each using semantic theme colors and subtle backgrounds.
Decoration and native deletion/insertion roles distinguish changes beyond color.
Changed spans have native inline padding to separate adjacent old/new words
without inserting characters. Leading and trailing ASCII spaces, tabs and line
breaks on non-whitespace changed segments sit outside the highlight and text
decorations; pure ASCII whitespace/line-break changes render visible symbols
(`·` for space, `→` for tab, `⏎` for CR/LF/CRLF, with inserted line breaks
retaining a trailing LF for line wrapping) inside their highlighted spans.
These visual treatments do not alter exact-source exports or source ranges.
`OriginalOnly` and `ReplacementOnly` render the corresponding undecorated text.
Wrap `textdiff.View` in `ui.DynamicOn` to switch `Display` modes across mounts.
The mounted view retains native selection while width and appearance change.
displayed text or snapshot may reset selection. The component adds no toolbar,
frame, placeholder, request state or scroll owner.

Selection and its native copy action follow the displayed flow. In `Combined`,
copying both deleted and inserted text includes both contributions. For an exact
source export, provide existing `button.CopyButton` controls with `Original()` and
`Replacement()`; native visual copy can normalize line endings. Always label those
actions with their actual target. A nil snapshot and two empty sources render an
empty flow; callers may supply a localized empty state alongside it.

`View` returns the root `ui.Element`, valid until unmount. The optional
`.Key("comparison")` names it for automation. Font size defaults to the
theme's body size (normally 14 DIP) and line height to 1.7. Wrap `textdiff.View`
in `ui.DynamicOn` if `FontSize` or `LineHeight` changes at runtime. The caller controls the available
width. The component uses native text, selection and accessibility roles.
The Web SDK draws to a canvas. See [Web accessibility support](../architecture/publish-web.md#web-accessibility-support).

## Gallery forms

`TextDiff-01`–`06` live under **Reading & Developer → Text Diff**: word changes, grapheme
changes, multiple paragraphs, whitespace and exact copy, equal/empty text, and
bounded large changes. Each has independent detail, catalog-preview and module
owners. Edit both inputs and press Compare to update the displayed snapshot;
the source view selector and copy actions use that snapshot. The equal form also
demonstrates insertion-only and deletion-only inputs by clearing either field.
AI requests, per-change acceptance, undo of accepted edits, document revisions,
selection-anchored toolbars and persistence belong to a later editing composition.

`TextDiff-01` is 词与字符级差异 / Word Text Diff. Letters and numbers outside Han, Hiragana, Katakana and Hangul form contiguous word tokens, with second-pass whitespace refinement on non-coarse replacement hunks (containing both deletions and insertions); Han/Hiragana/Katakana/Hangul and other text use grapheme clusters. This is not linguistic Chinese word segmentation.

[Implementation](../../ui/textdiff)
