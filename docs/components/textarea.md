# Multiline inputs

`TextArea` edits one caller-owned string using native MyGo multiline editing.
Two gallery forms share this implementation: **fixed-height** (page 111) and
**auto-growing** (page 112), under **Input & Editing → Text Area**. Native visual
wrapping determines height; no character-count estimate or parallel editor is
involved.

Example imports for this page:

```go
import (
    "github.com/egoist/mygo/ui"
    "github.com/mira-lake/mila-ui/ui/input"
    "github.com/mira-lake/mila-ui/ui/textarea"
)
```

```go
// Retain draft in the host model, separately for each object and window.
c.Key("notes")
textarea.TextArea(c, &draft, textarea.Options{
    Label: "Notes", Placeholder: "Write multiple lines…",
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
`Disabled`, `ReadOnly` and `Invalid` retain native behavior. Read-only text can
still be selected and copied. An enabled standalone textarea with `Invalid`
set uses the active appearance's `Status.Danger.Mark` for its border. The
disabled style takes precedence. Supply an error explanation when appropriate.

For composite surfaces that draw their own frame (such as a message composer),
set `Borderless: true`. This returns the raw native multiline editor directly
with transparent background, zero padding, no border, no focus ring and no
inset scroll mask, while keeping `Lines`, `TextRanges`, `OnTextKey`, `OnPaste`,
`OnChange`, `Composing()` and native invalid/read-only/disabled semantics.
Set `FillHeight: true` inside a bounded column or box so the editor fills
remaining vertical space and scrolls internally (falling back to
`MinLines`/`MaxLines` when the parent height is unbounded):

```go
c.Key("composer-draft")
textarea.TextArea(c, &draft, textarea.Options{
    Label: "Message", Placeholder: "Write a message…",
    MinLines: 1, MaxLines: 6, Borderless: true,
})
```

The returned `ui.Element` is the actual editor, valid only during this build.
It accepts `Bind`, `OnChange`, native input hooks and accessibility associations.
For a visible label, help or error use the shared row:

```go
input.SettingRow(c, input.FieldOptions{
    Label: "Notes", Help: "Describe the change.", Stacked: true,
}, func() ui.Element {
    c.Key("notes")
    return textarea.TextArea(c, &draft, textarea.Options{
        MinLines: 3, MaxLines: 8,
    })
})
```

## Editing and ownership

Enter inserts a newline. Selection, copy/paste, undo/redo, focus and caret reveal
are native. Width, height and demo setting changes keep the same editor key.
This control installs no sending shortcut or callback and never clears a draft
on behalf of the caller. It imposes no character limit by default; callers may
apply native editor options explicitly if their own contract needs one.

The host owns the current draft and its object/window identity. It may explicitly
replace nonempty text by assigning the bound string. This field does not add
persistence, draft history, request state or application services. Later
compositions can use the same editor with orchestration, send or attachment
controls; manual drag sizing, expanded editing, rich text, file handling and
business sending are outside these two base forms.

Chinese sample text belongs to the gallery message catalog; missing English
messages use the established Chinese fallback. IDs, keys and user text are not
translated. Headless native tests exercise wrapping/caps/internal scroll,
newlines, native undo/redo and disabled/read-only/invalid semantics, plus gallery
routing at narrow and desktop widths. These are not physical-device IME or Web
screen-reader verification; the pinned Web accessibility bridge remains limited.

[Implementation](../../ui/textarea)
