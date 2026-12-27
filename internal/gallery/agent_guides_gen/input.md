---
packages: ["ui/input", "ui/numberinput", "ui/codeinput", "ui/floatinput"]
extended: true
---

# Input (`ui/input`, `ui/numberinput`, `ui/codeinput`, `ui/floatinput`)

Single-line text inputs, floating-label inputs, write-only password inputs, exact-decimal and scrubbing numeric inputs, click-to-edit auto-value inputs, verification code cells, segmented input groups, select-prefixed inputs, and action inputs.

## Use / Do Not Use

- Use `input.Input`, `floatinput.Input`, `numberinput.AutoValue`, `input.PasswordInput`, `input.ActionInput`, `input.Group`, and `input.SelectInput` for single-line text fields, floating-label fields, click-to-edit auto-default fields, inline actions, and composite rows.
- Use `numberinput.NumberInput` for rolling digits and optional scrubbing, or `numberinput.DecimalInput` for a compact exact-decimal editor with inline vector minus and plus buttons.
- Use `codeinput.Input` with `codeinput.NewState` for multi-cell OTP or verification codes.
- Use `input.SettingRow` and `input.SettingsGroup` to attach persistent labels, help text, and error messages around fields.
- Do not use `input.Input` for multiline prose; use `ui/textarea` (or `ui.TextArea` styled with `input.StyleInput`).

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/input`, `github.com/mira-lake/mila-ui/ui/numberinput`, `github.com/mira-lake/mila-ui/ui/codeinput`, and `github.com/mira-lake/mila-ui/ui/floatinput` as needed (plus `github.com/mira-lake/mila-ui/ui/prop` for `prop.Text` / `prop.Bool` options).
- Text, floating & password calls: `input.Input(value, o)`, `input.SearchInput(value, o)`, `input.PasswordInput(value, o)`, `input.StyleInput(el)`, `input.StyleFace(el)` (`input.FieldElement` accepts `ui.Element`, `*ui.TextInputElement`, `*ui.TextAreaElement`) with `input.Options`, `input.SearchOptions`, `input.Outlined`, `input.Filled`, `input.Underlined`, `input.Borderless`, `input.SecretEdit`, `input.SecretIntent` (`input.KeepSecret`, `input.ReplaceSecret`, `input.RemoveSecret`); floating labels use `floatinput.Input(value, o)` with `floatinput.Options`, `floatinput.Style`, `floatinput.Notch`, and `floatinput.Inside`.
- `input.QueryEditor(value, o)` returns `(ui.Element, *ui.TextInputElement)` (a pass-through layout slot and a stable unstyled single-line editor for composite fields), taking a `*ui.Signal[string]` and `input.QueryOptions{OnEdit}`.
- Composite, numeric & code calls: `input.Group(label, segments)` (`input.InputSegment`), `input.SelectInput(selected, value, o)` (`input.SelectInputOptions` with `Choices func() []string`), `input.ActionInput(value, o)` (`input.ActionInputOptions`), `numberinput.NumberInput(value, o)` (`numberinput.NumberOptions`, returning `*ui.TextInputElement`), `numberinput.DecimalInput(value, o)` (`numberinput.DecimalInputOptions`), `numberinput.AutoValue(value, o)` (`numberinput.AutoValueOptions`), `codeinput.Input(state, o)` (`codeinput.NewState`, `codeinput.State`, `codeinput.Options`), `input.SettingRow(o, build)` (`input.FieldOptions`), `input.SettingsGroup(title, description, build)`.
- Reactive option channels: text fields (`Label`, `Placeholder`, `Prefix`, `Suffix`, `Help`, `Error`, `ClearLabel`, `AutoValue`, `BadgeLabel`, `SeedText`, `ResetLabel`, `Action`, `SelectLabel`) take `prop.Text` (`prop.Str` for literals, live closures for localized text); boolean state fields (`ReadOnly`, `Invalid`, `Busy`, `input.InputSegment.Disabled`) take `prop.Bool` (`prop.True`, `prop.Flag`, or `func() bool`); icons take `func() *ui.SVG`; `BorderColor` takes `func() s.Color`. Disable fields by chaining native `.Disabled(...)` on the returned editor/element or an ancestor, and scope reduced motion via `theme.WithReducedMotion` or `motion.Adopt`.
- Forms: `Input-01..Input-11` (text, icon, prefix, affixes, placeholder, label/help, tooltip, password, appearance, float notch/inside, auto-value click-to-edit), `InputGroup-01..InputGroup-04` (segments, action, select+input, loading), `CodeInput-01` (Verification Code Input), `NumberInput-01`.

## State, Identity & Host Ownership

- Keep each field `*ui.Signal[string]` (or `*codeinput.State`) stable on the host model; wrap the control in `ui.DynamicOn` when swapping bound value, `Reveal`, or `codeinput.State` owners. Give repeated `input.InputSegment` items unique non-empty `input.InputSegment.ID` values.
- Caller retains all `*ui.Signal[string]` values, `input.Options.Reveal` / `floatinput.Options.Reveal` (`*ui.Signal[bool]`), `input.InputSegment.Ref` (`*ui.Element`), and `*codeinput.State` (constructed once via `codeinput.NewState(length)`, which panics if `length < 1`; checked with `codeinput.State.Complete` and `codeinput.State.Value`, updated via `SetCell`, `SetCells`, `Resize`, and `Clear`). Passing `nil` for `value` creates a local fallback draft; passing `nil` `state` to `codeinput.Input` renders a disabled empty group.
- No public `Close()` method exists on `ui/input`, `ui/numberinput`, `ui/codeinput`, or `ui/floatinput`; focus, IME preedit, caret cleanup, and native undo belong to the mounted `*ui.TextInputElement` lifecycle.
- Hiding or disabling an ancestor during IME composition commits the pending text on blur, so call `field.InputMethod(false)` first to discard it and re-enable input methods when editing resumes.
- The host owns validation rules (`input.Options.Invalid`, `input.FieldOptions.Error`), submission (`input.ActionInputOptions.OnSubmit`), OTP verification, and secret persistence (`input.SecretEdit.Intent`).

## Key Contracts & Pitfalls

- `input.Input`, `input.PasswordInput`, `input.SearchInput`, `floatinput.Input`, `input.SelectInput`, `input.ActionInput`, and `numberinput.NumberInput` return `*ui.TextInputElement`, so `.Disabled`, `.Password`, `.OnChange`, `.OnSubmit`, `.OnTextKey`, `.OnPaste`, `.LabelledBy`, and `.DescribedBy` target the editor directly (read `Peek()` in callbacks, `Get()` in reactive bindings). Chaining `.ReadOnly(...)` on a returned composite editor affects only the native editor; pass `input.Options.ReadOnly` (`input.SearchOptions.ReadOnly`, `input.SelectInputOptions.Input.ReadOnly`, `input.ActionInputOptions.Input.ReadOnly`) so clear buttons, dropdowns, Shift+Enter, and frame chrome stay in sync. `input.Options.MaxLength` and `input.SearchOptions.MaxLength` count 16-bit UTF code units (matching native `TextInputElement.MaxLength`; host `Signal.Set` values are not truncated). `numberinput.AutoValue` treats an empty bound `*ui.Signal[string]` as automatic mode, displaying `numberinput.AutoValueOptions.AutoValue` with an optional `BadgeLabel` and switching in-place on click (or Enter/Space) to a focused native editor seeded with `SeedText` (caret at end, no selection); untouched blur/Escape or clearing back to `SeedText` reverts the signal to `""`, and custom values expose a trailing reset button.
- `input.Options.Icon`, `input.Options.EndIcon`, `input.Options.Prefix`, and `input.Options.Suffix` are decorative and never prepended or appended to the bound `*ui.Signal[string]`.
- For an external reveal button, omit `input.Options.Reveal` and chain native `.Password(...)` with a live boolean closure on the `*ui.TextInputElement` returned by `input.Input`. Keep stored credentials out of the initial draft.
- `input.ActionInput` fires `input.ActionInputOptions.OnSubmit` on Enter (ignoring IME composition confirm and held Enter key-repeats so one physical press submits once; Shift+Enter also submits when editable) or button click; register only `input.ActionInputOptions.OnSubmit` for normal submission (chaining native `.OnSubmit(...)` intercepts Enter/Shift+Enter before `ActionInput` and bypasses `Busy`, while the button still calls `input.ActionInputOptions.OnSubmit`). `Busy` (`prop.Bool`) disables repeat submission while keeping text editable, and `Progress: true` draws border progress. In `input.SearchInput`, `OnClear` runs after focus returns to the editor so the callback owns final focus; set `input.SearchOptions.DisableEscapeClear` when an enclosing popover or dialog should handle Escape first while keeping the inline clear button and `OnClear` active.
- `codeinput.Input` supports ASCII digits by default, letters with `Alphanumeric`, and uppercase normalization with `Uppercase`; paste ignores spaces/hyphens, fills from slot 0 if full-length (else from the focused slot), and never auto-submits.
- `numberinput.NumberInput` and `numberinput.DecimalInput` bind exact decimal `*ui.Signal[string]` values. `Step` defaults to `"1"` and must be positive. Invalid steps and bounds panic. Nonempty `Min` and `Max` must fit the step precision. In `numberinput.NumberInput`, Up and Down commit a changed valid draft before stepping from the accepted value. `numberinput.NumberOptions.OnChange` can run twice. Rebinding or leaving the field in the first callback cancels the step. `numberinput.NumberOptions.Scrub` commits live and can cancel without entering edit mode. `numberinput.DecimalInput` shares a focus ring across the row, commits valid edits and guards arrow stepping during IME composition. Blur formats valid text or restores the accepted value for an empty draft. Invalid drafts stay visible with a message and leave the signal unchanged. Use `numberinput.DecimalInputOptions.OnChange` or `.OnChange(func())` on the returned `ui.Element`.

## Layout & Sizing

- `input.Options.Size` and `input.SearchOptions.Size` align heights (`20`/`24`/`28`/`36`/`44` DIP) with `ui/button`; `input.Borderless` omits outer frame border and focus ring across `input.Input`, `input.SearchInput`, `floatinput.Input`, and `numberinput.NumberInput` for embedded popup/header inputs; `floatinput.Inside` uses taller contained lanes (`46`/`52`/`58` DIP) with zero top overhang for clipped containers. `numberinput.AutoValueOptions.Monospace` switches both display and editor to the theme monospace font.
- `input.InputSegment.Width <= 0` shares remaining row width; `input.FieldOptions.Stacked` or `input.FieldOptions.FullWidth` places the label above the control; `input.SettingRow`'s `build` callback runs once on mount.

## Related & Next Hop

- Multiline inputs and validation patterns: [patterns-forms.md](../patterns-forms.md)
- Button variants and sizing tokens: [button.md](button.md)
