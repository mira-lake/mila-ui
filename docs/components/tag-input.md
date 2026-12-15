# Tag Input

`ui/taginput` turns free text into removable tags. `TagInput-01` (`tag-input`, numeric page `459`) is the complete base form, with width, read-only and disabled settings in the gallery.

```go
import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/taginput"
)
```

Create the state and confirmed values once per field in the window view.

```go
draftState := taginput.NewState("")
tags := ui.NewSignalFunc([]string(nil), nil)
taginput.Input(draftState, tags, taginput.Options{
	Label:       prop.Str("Project tags"),
	Placeholder: prop.Str("Add a tag…"),
	Description: prop.Str("Enter or comma to add. Backspace twice to remove."),
	Comma:       true,
	OnChange:    func(next []string) { /* apply the confirmed list */ },
})
```

## Values and confirmation

The application owns a `*ui.Signal[[]string]` for the confirmed tags.
`State.Draft` is a separate `*ui.Signal[string]` for the editor text. Enter trims leading and trailing Unicode whitespace and adds a nonempty
value. Duplicate checks trim the same whitespace from each existing tag and
compare case-insensitively using `strings.EqualFold`. A duplicate keeps the draft,
marks the existing tag with a neutral edge and displays localized feedback.
This transient feedback clears on leaving the field, switching to
read-only/disabled, or changing the draft or matching value. Blue remains
reserved for actual keyboard focus. The callback receives a detached full
snapshot once per successful add or removal. Empty confirmation, duplicate
rejection, draft edits and external assignments do not call it.

`Comma: true` also confirms a draft ending in an ASCII comma. Only that final comma is consumed; other commas remain literal, including pasted text. This deliberately is not a bulk paste parser. With `Comma: false`, commas remain ordinary text. Chinese punctuation is literal. Native composition owns Enter and keys while composing; change-based confirmation is also suppressed across the composition boundary.

Blur preserves unfinished text. Leaving the field keeps the draft uncommitted. There is no Tab confirmation. The optional candidate mode below adds a popup.

## Keyboard and focus

With an empty draft, Left (Right in RTL) or Backspace focuses the last tag without deleting it. Left/Right move through tags (mirrored in RTL layouts); Right after the last tag (Left in RTL) and Escape return to the editor. On a focused tag, only Backspace or Delete (or a pointer click) removes it and returns focus to the editor; Enter and Space do not trigger tag removal. Typing printable text or committing IME composition while a tag is focused forwards the filtered single-line text to the end of `State.Draft`, moves focus back to the editor with the caret at the end, and opens suggestions when enabled. Active IME composition on a focused tag suppresses keyboard tag removal, Escape and arrow navigation until composition finishes. With `Comma: true` (outside suggestion mode), a directly typed trailing ASCII comma forwarded from a focused tag still commits the draft, whereas IME-committed text suppresses trailing-comma auto-commit across the composition boundary. Each removable tag is a native button labelled “Remove {value}”; the whole pill is its hit area. Ordinary nonempty text retains native caret, selection, clipboard and undo behavior.

Tag chips are keyed by value and occurrence index. Supply unique strings from the host; externally supplied values (including duplicates) are displayed verbatim with independent focus, arrow-key navigation, and per-occurrence removal, and are never silently normalized or rewritten. Use a separate `State` for each instance. Do not share a State across windows.

## External updates and states

Call `tags.Set(next)` with a new slice to replace the confirmed list and `draftState.Draft.Set(text)` to replace the draft. Clear both with `tags.Set(nil)` and `draftState.Draft.Set("")`. No hidden draft or save condition blocks replacement. These host actions remain possible while the field is disabled or read-only.

Disabled suppresses all field interactions. Read-only preserves text selection and copying while removing tag actions. `Invalid` changes the input edge; validation rules and any business error messages belong to the host. Nil state/value pointers display a disabled field.

Tags wrap, the editor keeps an 80 DIP minimum and moves to the next row when needed, and long tags ellipsize with full text in their tooltip only when actually truncated (on hover or native Tab focus). Complete short labels have no tooltip. Hover emphasizes the whole removable pill and its close glyph, matching its hit area. Insets, typography and focus rings follow Mila tokens. Add/remove and row growth are immediate so continuous entry never waits on a layout spring. The only component animation is a 120ms tag-edge transition; reduced motion (`theme.WithReducedMotion`, `motion.Adopt`, or the system preference) disables it.

## Host ownership

Business validation, persistence and effects stay with the application.

## Local suggestions and creation

`TagInput-02` (`tag-input-suggestions`, page `461`) uses the same field, tags,
focus identities and commit path with `Options.Suggestions` (`func() []string`)
returning a host-owned string slice. Returning a nil slice keeps the base
behavior; returning a non-nil empty slice still offers creation. Existing free
values survive directory changes.

```go
draftState := taginput.NewState("")
tags := ui.NewSignalFunc([]string(nil), nil)
taginput.Input(draftState, tags, taginput.Options{
	Label:       prop.Str("Project tags"),
	Suggestions: func() []string { return []string{"设计系统", "设计评审", "release"} },
})
```

Typing filters by case-insensitive substring after trimming. Directory duplicates
are collapsed using `strings.EqualFold`, already-selected values are omitted,
and exact matches lead the list and suppress creation. Choosing an exact match
uses the directory spelling; host values already in the field are never rewritten.
A separate localized **Create** row adds the trimmed draft. Enter confirms only
the active row, never both a candidate and creation. In this mode commas remain
literal even with `Comma: true`. An already-selected exact value produces the
base duplicate feedback on Enter. Up/Down opens and navigates; Escape dismisses
without changing the draft or selected tags. The editor keeps focus after
selection unless the host moves it in `OnChange`. Blur closes the panel
without creating a tag.

For a changing directory, bind `Suggestions` to a slice signal’s `Get`
method. Replacing the directory or selected values requires no reset. Host
validation can restore or replace the selected values in `OnChange`.
Persistence and directory lifecycle remain host responsibilities. Native
ComboboxBase owns active-row scrolling, pointer selection, dismissal and focus;
the surface follows the full wrapping field width, including long tags.
Composition suppresses the popup and confirmation. Tester composition checks do
not establish real system IME behavior.

This family is L2 because it now owns selection-surface composition, with one
explicit dependency on `surface`; it does not depend on `picker`. For a finite
collection that disallows free creation, see [Picker](picker.md).

`TagInput-01` and `Select-08` establish the field and floating-surface baselines.

The gallery uses the actual native component compiled to WebAssembly. Web screen-reader exposure remains subject to the pinned SDK's [accessibility limitation](../architecture/publish-web.md#web-accessibility-support).

[Implementation](../../ui/taginput)
