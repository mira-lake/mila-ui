---
packages: ["ui/textarea"]
---

# TextArea (`ui/textarea`)

Multiline plain-text editor (`textarea.TextArea`) backed by native MyGo multiline editing with visual-line bounds (`MinLines`, `MaxLines`), optional `Borderless` embedding, and `FillHeight` scrolling.

## Use / Do Not Use

- Use `textarea.TextArea` for ordinary multiline text fields (`MinLines`/`MaxLines` auto-growth or fixed height) and `Options.Borderless` inside custom composite surfaces.
- Use `ui/input` for single-line fields, or `ui/composer` when AI completion triggers (`@`, `#`, `$`, `/`), attachments, and submit/queue orchestration are needed.
- Do not expect `textarea.TextArea` to enforce a default character limit (set `MaxLength` or `MaxLengthFunc` if needed), submit on Enter (Enter inserts a newline), or render visible field labels/errors; pair with `input.SettingRow` (returning `.Element`) for visible labels and help text.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/textarea`.
- Primary call & config: `textarea.TextArea(value, o) *ui.TextAreaElement` with `*ui.Signal[string]` and `textarea.Options` (`Label`, `Placeholder`, `Size`, `MinLines`, `MaxLines`, `MaxLength`, `Disabled`, `ReadOnly`, `Invalid`, `Borderless`, `FillHeight`, plus reactive `*Func` overrides and `ValueFunc`).
- Forms: `TextArea-01..02` (fixed-height `MinLines == MaxLines` multiline field; auto-growing `MinLines < MaxLines` multiline field bounded by wrapped visual lines).

## State, Identity & Host Ownership

- Keep the bound `*ui.Signal[string]` (`value`) stable per field and window (passing `nil` creates a local fallback draft); use `Options.ValueFunc` to switch the bound draft signal on a mounted editor (starting a fresh editing session).
- Caller owns the bound `*ui.Signal[string]`, updating or clearing it directly on the UI thread (`Set(...)`); the returned `*ui.TextAreaElement` stays valid while mounted for `.OnChange`, `.OnTextKey`, `.OnPaste`, `.TextRanges`, and `.TrackLines`.
- No public `Close()` method exists on `ui/textarea`; native editor, caret, and scroll state retire automatically on unmount.
- The host owns validation rules, error messages, character limits, persistence, and draft history.

## Key Contracts & Pitfalls

- `MinLines` and `MaxLines` measure **wrapped visual lines** (not `\n` counts); nonpositive bounds default to `3` and `8`, and `MaxLines < MinLines` clamps upward to `MinLines`. Equal bounds fix height and scroll longer text internally without truncating the bound string.
- Set `Options.Borderless: true` (or `BorderlessFunc`) for composite frames (like composers) to remove built-in borders, padding, focus ring, and scroll spill masks while keeping `Lines`, `TextRanges`, `OnTextKey`, `OnPaste`, `OnChange`, and `Composing()`.
- Set `Options.FillHeight: true` (or `FillHeightFunc`) inside a height-bounded parent so the editor fills available space and scrolls internally (falling back to `MinLines`/`MaxLines` if the parent height is unbounded); set `Options.Size: theme.ControlSmall` on bordered editors for tighter padding, `1.4` line height, and a `28`-DIP minimum height when `FillHeight` is false.
- `Options.Invalid` (or `InvalidFunc`) colors the border with danger ink on enabled standalone editors (`Disabled` takes precedence); `Options.ReadOnly` (or `ReadOnlyFunc`) still allows text selection and copying.

## Related & Next Hop

- Form rows, labels, and validation patterns: [patterns-forms.md](../patterns-forms.md)
- AI message composer built over multiline editing: [composer.md](composer.md)
