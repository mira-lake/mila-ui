---
packages: ["ui/textarea"]
---

# TextArea (`ui/textarea`)

Multiline plain-text editor (`textarea.TextArea`) backed by native MyGo multiline editing with visual-line bounds (`MinLines`, `MaxLines`), optional `Borderless` embedding, and `FillHeight` scrolling.

## Use / Do Not Use

- Use `textarea.TextArea` for ordinary multiline text fields (`MinLines`/`MaxLines` auto-growth or fixed height) and `Options.Borderless` inside custom composite surfaces.
- Use `ui/input` for single-line fields, or `x/composer` when AI completion triggers (`@`, `#`, `$`, `/`), attachments, and submit/queue orchestration are needed.
- Do not expect `textarea.TextArea` to enforce a default character limit (set `Options.MaxLength` if needed), submit on Enter (Enter inserts a newline), or render visible field labels/errors; pair with `input.SettingRow` (returning `.Element`) for visible labels and help text.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/textarea`.
- Primary call & config: `textarea.TextArea(value, o) *ui.TextAreaElement` with `*ui.Signal[string]` and `textarea.Options` (`Label prop.Text`, `Placeholder prop.Text`, `Size`, `MinLines`, `MaxLines`, `MaxLength`, `ReadOnly prop.Bool`, `Invalid prop.Bool`, `Borderless`, `FillHeight`). Disable via native `.Disabled(...)` on the returned element or an ancestor.
- Forms: `TextArea-01..02` (fixed-height `MinLines == MaxLines` multiline field; auto-growing `MinLines < MaxLines` multiline field bounded by wrapped visual lines).

## State, Identity & Host Ownership

- Keep the bound `*ui.Signal[string]` (`value`) stable per field and window (passing `nil` creates a local fallback draft); wrap in `ui.DynamicOn` to switch the bound draft signal (starting a fresh editing session).
- Caller owns the bound `*ui.Signal[string]`, updating or clearing it directly on the UI thread (`Set(...)`); the returned `*ui.TextAreaElement` stays valid while mounted for `.OnChange`, `.OnTextKey`, `.OnPaste`, `.TextRanges`, and `.TrackLines`.
- Hiding or disabling the field or an ancestor during IME composition commits the pending text on blur. To discard it on desktop, let `textarea.Options.ReadOnly` flush first (calling `ui.Flush()` before disabling or hiding in the same callback), or call `field.InputMethod(false)` and re-enable input methods when editing resumes. The SDK ignores `InputMethod` in browsers and on iOS and Android.
- No public `Close()` method exists on `ui/textarea`; native editor, caret, and scroll state retire automatically on unmount.
- The host owns validation rules, error messages, character limits, persistence, and draft history.

## Key Contracts & Pitfalls

- `MinLines` and `MaxLines` measure **wrapped visual lines** (not `\n` counts); nonpositive bounds default to `3` and `8`, and `MaxLines < MinLines` clamps upward to `MinLines`. Equal bounds fix height and scroll longer text internally without truncating the bound string.
- `Options.MaxLength` caps user edits in 16-bit UTF code units (matching native `TextAreaElement.MaxLength` / HTML `maxlength`: newlines count as `1`, supplementary-plane characters count as `2`, nonpositive leaves length unbounded, and host `Signal.Set` assignments are not truncated). Update a dynamic limit on the mounted `*ui.TextAreaElement` via `TextAreaElement.MaxLength` instead of remounting with `ui.DynamicOn` (which drops undo history during IME composition), and validate hard limits before commit because undo/redo can restore snapshots recorded under a higher prior limit.
- Set `Options.Borderless: true` for composite frames (like composers) to remove built-in borders, padding, focus ring, and scroll spill masks while keeping `Lines`, `TextRanges`, `OnTextKey`, `OnPaste`, `OnChange`, and `Composing()`.
- Set `Options.FillHeight: true` inside a height-bounded parent so the editor fills available space and scrolls internally (falling back to `MinLines`/`MaxLines` if the parent height is unbounded); set `Options.Size: theme.ControlSmall` on bordered editors for tighter padding, `1.4` line height, and a `28`-DIP minimum height when `FillHeight` is false.
- `Options.Invalid` (`prop.Bool`) colors the border with danger ink on enabled standalone editors (native `.Disabled(...)` takes precedence); `Options.ReadOnly` (`prop.Bool`) still allows text selection and copying.

## Related & Next Hop

- Form rows, labels, and validation patterns: [patterns-forms.md](../patterns-forms.md)
- AI message composer built over multiline editing: [composer.md](composer.md)
