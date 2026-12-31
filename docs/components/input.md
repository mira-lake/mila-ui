# Input forms and combinations

The component index enumerates concrete forms while sharing native editing,
field appearance and buttons underneath. All current entries are **Input & Editing**
components; a complete login/subscription flow remains application composition.

Each example runs in a MyGo view. Create each draft signal once per field and
window. Keep it in the host if the draft must survive unmounting. The examples
use these imports and a host validation callback named `updateLocalValidation`
of type `func()` for the name and email fields.

```go
import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/codeinput"
	"github.com/mira-lake/mila-ui/ui/floatinput"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/numberinput"
	"github.com/mira-lake/mila-ui/ui/prop"
)
```

| Code | Type | Forms shown |
| --- | --- | --- |
| `Input-01` | Input | Ordinary single-line text |
| `Input-02` | Input | Leading and trailing decorative glyphs |
| `Input-03` | Input | Fixed text prefix |
| `Input-04` | Input | Prefix and suffix together |
| `Input-05` | Input | Empty hint, distinct from current value |
| `Input-06` | Input | Persistent label, help and associated error |
| `Input-07` | Input | Native supplementary hover help |
| `Input-08` | Input | Inline reveal, external reveal, disabled |
| `Input-09` | Input | Outlined, filled, underlined, local border, multiline |
| `FloatInput-01` | Input | Floating label (`floatinput.Input`), top-border notch (`floatinput.Notch`) and contained inside-frame (`floatinput.Inside`) styles, leading icon, password reveal, error/help, read-only, disabled |
| `InputGroup-01` | Input combination | Independent area code and phone fields |
| `InputGroup-02` | Input combination | Text action; protocol prefix and icon action |
| `InputGroup-03` | Input combination | Independent native selection and text |
| `InputGroup-04` | Input combination | Icon/text actions using shared busy/progress behavior |
| `CodeInput-01` | Code input | Six-digit code; uppercase alphanumeric code (`codeinput.Input`) |
| `NumberInput-01` | Number input | Integer (`numberinput.DecimalInput`, step `1`), rolling digits with horizontal drag (`numberinput.NumberInput`), and exact-decimal stepping (`numberinput.DecimalInput`) |

## Shared editor and decorations

```go
name := ui.NewSignal("")
field := input.Input(name, input.Options{
	Label: prop.Str("Project name"), Placeholder: prop.Str("Enter a name"),
	Icon: icons.Search,
})
field.OnChange(updateLocalValidation)
```

`Input` returns the native `*ui.TextInputElement`. Its `OnChange` and `OnSubmit`
both take `func()`. Selection, `LabelledBy` and `DescribedBy` target the editor.
The surrounding frame reflects focus, disabled and invalid state. The editor
stays valid while mounted. Read `name.Peek()` in callbacks and use `name.Get`
in reactive bindings. A host call to `name.Set` updates the display without firing
`OnChange`. Wrap the input in `ui.DynamicOn` to switch the bound signal owner.

`Icon`/`EndIcon` and `Prefix`/`Suffix` are decorative content, not text prepended
to the bound value. Supply a meaningful label including units or protocol context
where needed. Host code explicitly assembles a business URL or amount if that is
its intent. Placeholders appear only while empty and never imply a stored value.

`input.Options` includes `Size` (the shared `theme.ControlSize` 20/24/28/36/44 DIP scale),
`ReadOnly`, `Invalid`, `MaxLength`, `Appearance` and optional resting `BorderColor`.
Chain `.Disabled(...)` on the returned editor element (or an ancestor) to disable the field.
Hiding or disabling the field or an ancestor during IME composition commits the pending text on blur. To discard it on desktop, set `input.Options.ReadOnly` or `input.InputSegment.Disabled` first, or call `field.InputMethod(false)` and re-enable input methods when editing resumes. The SDK ignores `InputMethod` in browsers and on iOS and Android.
For search fields, `input.SearchInput` (`input.SearchOptions`) uses the same
`Size` and `Appearance` tokens, adds `Pill` (capsule radius for collection
headers; zero `false` uses the standard control radius) and `HideIcon` (omits
the leading magnifying-glass icon for compact find bars; zero `false` shows it),
and offers `DisableEscapeClear` to suppress Escape-to-clear so an enclosing
popover or dialog can handle Escape first while keeping the inline clear button
active.
Read-only uses a flat face and remains selectable; disabled dims the complete
frame once, including its decorations, and does not edit. A separate focus halo
remains visible alongside the invalid edge. Invalid marks the native
editor and frame, with error explanation supplied by a field wrapper when needed.
Appearance changes retain native editing and identity. Focus/errors override a
custom resting border; they must not be hidden by local appearance customization.

```go
// Use the same name signal in this labelled version.
nameError := ui.NewSignal("")
input.SettingRow(input.FieldOptions{
	Label: prop.Str("Project name"), Help: prop.Str("A recognizable local name."),
	Error: nameError.Get, Stacked: true,
}, func() ui.Element {
	return input.Input(name, input.Options{
		Placeholder: prop.Str("For example mila-ui"),
		Invalid:     func() bool { return nameError.Get() != "" },
	}).Element
})
```

Keep labels, persistent help and optional tooltips distinct. Native `.Tooltip`
is supplementary; it is not the only label or an essential error message.
`SettingRow` places an error immediately below its control, followed by persistent
help. Set `nameError` from validation. The same signal drives the frame's
`Invalid` (`prop.Bool`) and the row's `Error` (`prop.Text`). For multiline editing, use
`ui.TextArea` with `input.StyleInput` and an explicit height.

## Floating label input

```go
email := ui.NewSignal("")
field := floatinput.Input(email, floatinput.Options{
	Label:       prop.Str("Work email"),
	Placeholder: prop.Str("name@example.com"),
	Help:        prop.Str("Used for build receipts and account alerts."),
	Icon:        icons.Mail,
})
field.OnChange(updateLocalValidation)
```

`floatinput.Input` frames a native `ui.TextInputBase` editor with an animated floating
label. It returns the native `*ui.TextInputElement` so `Ref`, `OnChange`, `OnSubmit`,
`OnTextKey`, `OnPaste`, selection and undo target the editor directly.

While the field is empty and unfocused, the label rests vertically centered
inside the input frame aligned with the text start edge. Focusing the editor,
entering or binding a non-empty value, or composing text through a live input
method (IME preedit) smoothly elevates the label to `0.85` scale over
`theme.DurationSlow` using `ui.CubicBezier(0.4, 0, 0.2, 1)`. The focused label
uses `tok.Action.InlineText`. After blur, a nonempty field keeps the label
raised in `tok.Text.Secondary`. An empty field returns it to the center.
For enabled fields with `Invalid` or `Error`, the label uses
`tok.Status.Danger.Text` even after blur.
Placeholders appear only after the label lifts past the midpoint, preventing
overlap in the resting state.

`floatinput.Options.Style` chooses between two layouts without changing editing
semantics:

- `floatinput.Notch` (default) uses 28, 36, or 44 DIP control heights
  (`theme.ControlMini` and `theme.ControlCompact` promote to `theme.ControlSmall`
  at 28 DIP), keeping sibling controls in place.
  As the label crosses the top edge, both the 1 DIP border and the outer focus
  ring open a matching cutout sized to the label width. Editable outlined
  fields use `tok.FieldSurface()` in light mode and remain transparent in
  dark and pure black modes. The label has no separate background. With a
  leading icon, it glides from the text column into the start-side notch.
- `floatinput.Inside`: keeps the raised label inside a taller framed lane (`46` /
  `52` / `58` DIP) with zero vertical overhang, suited to narrow mobile layouts
  and clipped containers without top padding.

`floatinput.Options` supports `Style`, `Icon`, `EndIcon`, `Size`, `Appearance`
(`input.Outlined`, `input.Filled`, `input.Underlined`, `input.Borderless`), `BorderColor`,
`ReadOnly`, `Invalid`, `Error`, `Help`, `Password`, `Reveal`, and `MaxLength`.
Chain `.Disabled(...)` on the returned editor to disable it, and control reduced
motion via `theme.WithReducedMotion` or `motion.Adopt`. Long labels truncate on a single line with an ellipsis,
preserving leading icon and trailing button clearance in both LTR and RTL
layouts. The label settles immediately under reduced motion, when the window
is hidden or inactive, when the field is disabled or when its value signal
changes to a different source.

## Local password visibility

```go
password := ui.NewSignal("")
visible := ui.NewSignal(false)
input.PasswordInput(password, input.Options{
	Label: prop.Str("New password"), Placeholder: prop.Str("Enter password"), Reveal: visible,
})
```

The inline button toggles `visible` without replacing the text or remounting
the editor. While masked, native clipboard and input-method protections apply.
Revealed text follows normal text behavior. Omitting `Reveal` gives a masked
field without an inline button.

For an external visibility toggle, pass the shared `visible` signal to `Reveal`
(or wrap `input.Input` in `ui.DynamicOn` on `visible.Get` with `Password`) and
toggle that signal from `button.Button`. Disable the external action when the field is
unavailable. Never read a stored credential into the draft,
log it, or claim encryption/storage from a visual mock. Saved/keep/remove
semantics remain with the existing `input.SecretEdit` / `input.SecretIntent`
write-only editing contract in `ui/input`.

## Independent fields and choices

```go
area := ui.NewSignal("")
number := ui.NewSignal("")
input.Group("Phone", []input.InputSegment{
	{ID: "area", Value: area, Width: 88, Options: input.Options{Label: prop.Str("Area code")}},
	{ID: "number", Value: number, Options: input.Options{Label: prop.Str("Phone number")}},
})
```

`InputSegment` contains stable `ID`, retained `Value`, `Options`, optional fixed
`Width`, and optional `Ref *ui.Element` for the mounted editor. Nonpositive
widths share remaining space.
Fields retain their own labels, values, errors and native undo. A compact row
is not a segmented selection or OTP; completing an area code does not move focus
or submit. The group joins adjacent borders and follows native layout direction.

```go
province := ui.NewSignal("Zhejiang")
address := ui.NewSignal("")
input.SelectInput(province, address, input.SelectInputOptions{
	SelectLabel: prop.Str("Province"),
	Choices:     func() []string { return []string{"Zhejiang", "Jiangsu"} },
	Input: input.Options{
		Label: prop.Str("Address"), Placeholder: prop.Str("Street address"),
	},
})
```

Choice and text remain independent. Native Select owns popup, keys and closing.
Choosing an option never clears or submits the text. A read-only combination
keeps text selectable and disables changing its choice.

## Actions and loading

The host supplies a `working` signal of type `*ui.Signal[bool]` and a
`startSearch func(string)` callback. Set the signal when work starts and
clear it when that request finishes on the UI thread.

```go
query := ui.NewSignal("")
input.ActionInput(query, input.ActionInputOptions{
	Input:   input.Options{Label: prop.Str("Search"), Prefix: prop.Str("https://")},
	Action:  prop.Str("Search"), Icon: icons.Search, IconOnly: true,
	Variant: button.Primary, Progress: true, Busy: working.Get,
	OnSubmit: startSearch,
})
```

Enter and the attached shared button call the same explicit `OnSubmit(string)`.
Confirming an IME composition with Enter does not submit the action.
A read-only draft can still be submitted through either route.
A nil callback disables the button. Busy blocks repeat activation while preserving
continued editing; the callback owns the submitted value and actual result.
No click, timer or end of Busy implies success. The component does not clear the
current input. Parent applications that freeze an edit can supply ReadOnly.

The action uses the existing button face/content/progress implementation. Set
`Progress` to draw progress along the button border while `Busy` is true.
System reduced motion uses the shared static outline. Labels,
variant, glyph and size belong to this one real action, not another input-only
button implementation. The joined halves preserve frame height and RTL corners.

## Code/OTP input

```go
code := codeinput.NewState(6)
codeinput.Input(code, codeinput.Options{Label: prop.Str("Code"), Uppercase: true})
// Explicit verification later reads code.Value(), gated by code.Complete().
```

`code.Cells()` returns a snapshot. Use `SetCell` or `SetCells` to write slots,
`Resize` to change the length and `Clear` to empty the slots. Retain one model
per field and window. `Complete()` requires at least one slot and checks that
each slot holds exactly one byte. Validation
of character classes for host-written cells belongs to the host. Interactive
input accepts ASCII digits by default. `Alphanumeric` enables ASCII letters as
well, and `Uppercase` enables alphanumeric input and normalizes letters to
uppercase. Paste ignores separating whitespace and hyphens and rejects other
invalid characters. Verification and submission belong to the host.

Typing a character advances focus. Empty Backspace clears and returns to the
prior slot. Left/Right follow the visual order of the slots, and Tab follows
native fields. A full-length paste fills from the first slot, even when pasted
later. A shorter paste fills from the current slot, preserving unrelated slots.
On focus or after paste, the active slot selects its character for replacement,
even if paste leaves focus in the same slot. During IME preedit, the native
editor handles Backspace and arrows. Normalization resumes after composition.
Disabled/read-only suppress edits and focus moves.
Each cell retains native editing; distribution is not an atomic cross-cell undo.

## Exact numeric stepping

```go
amount := ui.NewSignal("0.00")
numberinput.DecimalInput(amount, numberinput.DecimalInputOptions{
	Label: prop.Str("Amount"), Min: "0.00", Max: "100.00", Step: "0.05",
})
```

The native editor and two localized step buttons share a 36 DIP row.
The row draws one focus ring when any child has focus. A localized validation
message appears below the row. `DecimalInput` returns the row as a `ui.Element`
for layout and `.OnChange(func())`. Use `DecimalInputOptions.OnChange` to
receive the new string directly. To hide the entire field including its
message, wrap the call in `ui.Show` or hide a containing layout.

`DecimalInput` shares the exact-decimal `big.Int` engine with `NumberInput`:
minus/plus buttons and Up/Down keys use exact decimal units, never binary float
amounts. Passing `value == nil` is tolerated safely without panicking. `Step`
defaults to `"1"` and must be a positive valid decimal; non-empty `Min` and `Max`
must be valid decimals with at most `Step`'s decimal places (invalid `Step` or
bounds panic). `Disabled` disables the composite. Valid text formats on blur.
Invalid drafts stay visible with an explanation. If a draft is out of range,
pressing either step button or the Up or Down key first clamps it to the nearest
bound. For other invalid drafts, these controls step from the last accepted
value. An empty edit leaves the previous value unchanged and restores its
display after blur.

## Rolling digit stepping (`numberinput.NumberInput`)

```go
budget := ui.NewSignal("50.00")
numberinput.NumberInput(budget, numberinput.NumberOptions{
	Label: prop.Str("Monthly budget"), Prefix: prop.Str("$"),
	Min: "0.00", Max: "500.00", Step: "1.00", Scrub: true,
})
```

`numberinput.NumberInput` uses exact-decimal arithmetic in both modes.

- **Stepping and scrubbing mode** renders the value through `motion.NumericText`
  (`NumericCompact`, tabular numerals, clipped to the value slot), rolling only
  changing digits when using the `−`/`+` buttons, arrow keys (`Shift` ×10,
  `Home`/`End`), or horizontal pointer scrubbing (`Scrub: true`).
- **Text editing mode** mounts a real native `ui.TextInputBase` when the user
  clicks the value without dragging or presses Enter/Space, preserving native
  caret, selection, IME, invalid draft feedback, Escape cancellation, and
  optional `ClampOnBlur`.

In the `NumberInput` editor, Up and Down first commit a changed valid draft,
then step from the value the host accepts. One keypress can therefore call
`NumberOptions.OnChange` twice. Rebinding the field or moving focus out of it
in the first callback cancels the step.

`Step` defaults to `"1"` and must be a positive decimal; non-empty `Min` and
`Max` must be valid decimals with at most `Step`'s decimal places.
Invalid steps or bounds panic. Reduced motion suppresses rolling. Disabled
and read-only fields block edits. Scrubbing applies steps as you drag.
Canceling the gesture ends the scrub without entering text editing. A host
write supersedes a draft or scrub. Remounting with `ui.DynamicOn` to switch
signals ends the previous interaction cleanly.

## Auto-value click-to-edit (`numberinput.AutoValue`)

`numberinput.AutoValue` displays `AutoValueOptions.AutoValue` and an optional
`BadgeLabel` when the bound string is empty. Any nonempty value is a custom
name, even if it matches the current automatic name. Use the same source for
`AutoValue` and `ResetLabel` to show what resetting the field will restore.

Click or press Enter or Space to edit the custom name or start from `SeedText`
in automatic mode. A blank or seed-only draft restores automatic mode.
Escape cancels the edit and returns focus to the field unless the host moves
focus elsewhere. Press Enter to edit again. Set `AutoValueOptions.Monospace`
to use the theme's monospace font for both the display and the editor.

## Presentation and scope

Text/combined inputs fill a realistically bounded example width and shrink with
the actual container. OTP cells and decimal steppers keep their own geometry.
Do not use layout stability alone to justify an unintentionally stretched field.
Demo settings sit below the preview, followed by necessary feedback and matching
usage. Real data, persistence, authentication and job outcomes belong to the host.

For fixed-height and auto-growing multiline editing, use the separately
discoverable [multiline inputs](textarea.md). The retained textarea appearance
sample on this page demonstrates the earlier direct native styling only.

`CodeInput-01` uses the canonical display name Verification Code Input; its paste, focus and explicit submission contracts are unchanged.

Implementation: [ui/input](../../ui/input), [ui/numberinput](../../ui/numberinput), [ui/codeinput](../../ui/codeinput), [ui/floatinput](../../ui/floatinput)
