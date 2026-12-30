# Multiline inputs

`TextArea` edits one caller-owned string signal using native MyGo multiline editing.
Two gallery forms share this implementation: **fixed-height** (`TextArea-01`)
and **auto-growing** (`TextArea-02`), under **Input & Editing → Text Area**. Native visual
wrapping determines height; no character-count estimate or parallel editor is
involved.

Create the draft once per object and window. The three views below show
alternative ways to present the same draft with these imports.

```go
import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/textarea"
)
```

```go
draft := ui.NewSignal("")
textarea.TextArea(draft, textarea.Options{
	Label: prop.Str("Notes"), Placeholder: prop.Str("Write multiple lines…"),
	MinLines: 3, MaxLines: 8,
})
```

For a fixed visible height, set `MinLines: 4, MaxLines: 4`. Longer text remains
editable and scrolls inside the field. The bounds count **wrapped visual lines**,
including newlines and wrapping caused by a narrower width. A growing field
shrinks when text is deleted and stops at its cap. Bounds do not truncate text
or limit how much the caller may supply. The built-in field face keeps the top
and bottom padding visually clear as the text scrolls. Padding and borders sit
outside the line count; the host still needs to supply reasonable available space.

Nonpositive bounds default to 3 and 8. If the effective maximum is below the
minimum, it is raised to the minimum. `Size` (`theme.ControlSize`) selects
visual density for bordered editors: zero (`theme.ControlMedium`) keeps standard
padding and `1.5` line height, while `theme.ControlSmall` switches to tighter
padding, `1.4` line height, and a `28`-DIP minimum height unless `Borderless`
or `FillHeight` is set. `Label` is the accessible name and
`Placeholder` is a hint, never a value or a replacement for a visible label.
Chaining `.Disabled(...)`, and `ReadOnly` / `Invalid` (`prop.Bool`) retain native behavior. Read-only text can
still be selected and copied. An enabled standalone textarea with `Invalid`
set uses the active appearance's `Status.Danger.Mark` for its border. The
disabled style takes precedence. Supply an error explanation when appropriate.
Hiding or disabling the field or an ancestor during IME composition commits the pending text on blur. To discard it on desktop, let `textarea.Options.ReadOnly` flush first (calling `ui.Flush()` if disabling or hiding in the same callback), or call `field.InputMethod(false)` and re-enable input methods when editing resumes. The SDK ignores `InputMethod` in browsers and on iOS and Android.

For composite surfaces that draw their own frame (such as a message composer),
set `Borderless: true`. This returns the raw native multiline editor directly
with transparent background, zero padding, no border, no focus ring and no
inset scroll mask, while keeping `Lines`, `TextRanges`, `OnTextKey`, `OnPaste`,
`OnChange`, `Composing()` and native invalid/read-only/disabled semantics.
Set `FillHeight: true` inside a bounded column or box so the editor fills
remaining vertical space and scrolls internally (falling back to
`MinLines`/`MaxLines` when the parent height is unbounded):

```go
textarea.TextArea(draft, textarea.Options{
	Label: prop.Str("Message"), Placeholder: prop.Str("Write a message…"),
	MinLines: 1, MaxLines: 6, Borderless: true, FillHeight: true,
})
```

The returned `*ui.TextAreaElement` stays valid while mounted. Use its
`OnChange` callback, input hooks and accessibility associations directly.
Return its embedded `Element` from a shared row to associate the visible label,
help and any error with the editor.

```go
input.SettingRow(input.FieldOptions{
	Label: prop.Str("Notes"), Help: prop.Str("Describe the change."), Stacked: true,
}, func() ui.Element {
	return textarea.TextArea(draft, textarea.Options{
		MinLines: 3, MaxLines: 8,
	}).Element
})
```

## Editing and ownership

Enter inserts a newline. Selection, copy/paste, undo/redo, focus and caret reveal
are native. Width, height and demo setting changes preserve the mounted editor.
This control installs no sending shortcut or callback and never clears a draft
on behalf of the caller. It imposes no character limit by default; callers may
set `MaxLength` and update a live limit on the returned `*ui.TextAreaElement`
via `ed.MaxLength(n)` inside `ui.Watch` rather than remounting with
`ui.DynamicOn` (remounting during IME composition drops undo history). Lowering
`MaxLength` caps new edits but does not truncate existing undo/redo snapshots,
so validate hard UTF-16 limits before committing.

The host owns the current draft and its object/window identity. It may explicitly
replace text with `draft.Set(text)`. Wrap in `ui.DynamicOn` to switch draft
signals cleanly. The new draft starts its own editing session. The host
owns persistence, draft history, request state and application services. Later
compositions can use the same editor with orchestration, send or attachment
controls; manual drag sizing, expanded editing, rich text, file handling and
business sending are outside these two base forms.

Chinese sample text belongs to the gallery message catalog; missing English
messages use the established Chinese fallback. IDs and user text are not
translated. Headless native tests exercise wrapping/caps/internal scroll,
newlines, native undo/redo and disabled/read-only/invalid semantics, plus gallery
routing at narrow and desktop widths. These are not physical-device IME or Web
screen-reader verification; the pinned Web accessibility bridge remains limited.

[Implementation](../../ui/textarea)
