---
packages: ["ui/input"]
extended: true
---

# Input (`ui/input`)

Single-line text inputs, floating-label inputs, write-only password inputs, exact-decimal and scrubbing numeric inputs, verification code cells, segmented input groups, select-prefixed inputs, and action inputs.

## Use / Do Not Use

- Use `input.Input`, `input.FloatInput`, `input.AutoValue`, `input.PasswordInput`, `input.ActionInput`, `input.InputGroup`, and `input.SelectInput` for single-line text fields, click-to-edit auto-default fields, inline actions, and composite rows.
- Use `input.NumberInput` for rolling digits and optional scrubbing, or `input.DecimalInput` for a compact exact-decimal editor with inline vector minus and plus buttons.
- Use `input.CodeInput` with `input.NewCodeInput` for multi-cell OTP or verification codes.
- Use `input.SettingRow` and `input.SettingsGroup` to attach persistent labels, help text, and error messages around fields.
- Do not use `input.Input` for multiline prose; use `ui/textarea` (or `ui.TextArea` styled with `input.StyleInput`).

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/input` (and `github.com/mira-lake/mila-ui/ui/prop` for `prop.Text` / `prop.Bool` options).
- Text & password calls: `input.Input(value, o)`, `input.SearchInput(value, o)`, `input.FloatInput(value, o)`, `input.AutoValue(value, o)`, `input.PasswordInput(value, o)`, `input.StyleInput(el)`, `input.StyleFace(el)` (`FieldElement` accepts `ui.Element`, `*ui.TextInputElement`, `*ui.TextAreaElement`) with `input.Options`, `input.SearchOptions`, `input.FloatOptions`, `input.AutoValueOptions`, `input.FloatNotch`, `input.FloatInside`, `input.Outlined`, `input.Filled`, `input.Underlined`, `input.Borderless`, `input.SecretEdit`, `input.SecretIntent` (`KeepSecret`, `ReplaceSecret`, `RemoveSecret`).
- `input.QueryEditor(value, o)` returns `(ui.Element, *ui.TextInputElement)` (a pass-through layout slot and a stable unstyled single-line editor for composite fields), taking a `*ui.Signal[string]` and `input.QueryOptions{OnEdit}`.
- Composite & specialized calls: `input.InputGroup(label, segments)` (`input.InputSegment`), `input.SelectInput(selected, value, o)` (`input.SelectInputOptions` with `Choices func() []string`), `input.ActionInput(value, o)` (`input.ActionInputOptions`), `input.NumberInput(value, o)` (`input.NumberOptions`, returning `*ui.TextInputElement`), `input.DecimalInput(value, o)` (`input.DecimalInputOptions`), `input.CodeInput(state, o)` (`input.NewCodeInput`, `input.CodeInputState`, `input.CodeInputOptions`), `input.SettingRow(o, build)` (`input.FieldOptions`), `input.SettingsGroup(title, description, build)`.
- Reactive option channels: text fields (`Label`, `Placeholder`, `Prefix`, `Suffix`, `Help`, `Error`, `ClearLabel`, `AutoValue`, `BadgeLabel`, `SeedText`, `ResetLabel`, `Action`, `SelectLabel`) take `prop.Text` (`prop.Str` for literals, live closures for localized text); boolean state fields (`ReadOnly`, `Invalid`, `Busy`, `InputSegment.Disabled`) take `prop.Bool` (`prop.True`, `prop.Flag`, or `func() bool`); icons take `func() *ui.SVG`; `BorderColor` takes `func() s.Color`. Disable fields by chaining native `.Disabled(...)` on the returned editor/element or an ancestor, and scope reduced motion via `theme.WithReducedMotion` or `motion.Adopt`.
- Forms: `Input-01..Input-11` (text, icon, prefix, affixes, placeholder, label/help, tooltip, password, appearance, float notch/inside, auto-value click-to-edit), `InputGroup-01..InputGroup-04` (segments, action, select+input, loading), `CodeInput-01` (Verification Code Input), `NumberInput-01`.

## State, Identity & Host Ownership

- Keep each field `*ui.Signal[string]` (or `*input.CodeInputState`) stable on the host model; wrap the control in `ui.DynamicOn` when swapping bound value, `Reveal`, or `CodeInputState` owners. Give repeated `InputSegment` items unique non-empty `InputSegment.ID` values.
- Caller retains all `*ui.Signal[string]` values, `Options.Reveal` / `FloatOptions.Reveal` (`*ui.Signal[bool]`), `InputSegment.Ref` (`*ui.Element`), and `*input.CodeInputState` (constructed once via `input.NewCodeInput(length)`, which panics if `length < 1`; checked with `CodeInputState.Complete` and `CodeInputState.Value`, updated via `SetCell`, `SetCells`, `Resize`, and `Clear`). Passing `nil` for `value` creates a local fallback draft; passing `nil` `state` to `CodeInput` renders a disabled empty group.
- No public `Close()` method exists on `ui/input`; focus, IME preedit, caret cleanup, and native undo belong to the mounted `*ui.TextInputElement` lifecycle.
- The host owns validation rules (`Options.Invalid`, `FieldOptions.Error`), submission (`ActionInputOptions.OnSubmit`), OTP verification, and secret persistence (`input.SecretEdit.Intent`).

## Key Contracts & Pitfalls

- `input.Input`, `input.PasswordInput`, `input.SearchInput`, `input.FloatInput`, `input.SelectInput`, `input.ActionInput`, and `input.NumberInput` return `*ui.TextInputElement`, so `.Disabled`, `.Password`, `.OnChange`, `.OnSubmit`, `.OnTextKey`, `.OnPaste`, `.LabelledBy`, and `.DescribedBy` target the editor directly (read `Peek()` in callbacks, `Get()` in reactive bindings). `input.AutoValue` treats an empty bound `*ui.Signal[string]` as automatic mode, displaying `AutoValueOptions.AutoValue` with an optional `BadgeLabel` and switching in-place on click (or Enter/Space) to a focused native editor seeded with `SeedText` (caret at end, no selection); untouched blur/Escape or clearing back to `SeedText` reverts the signal to `""`, and custom values expose a trailing reset button.
- `Options.Icon`, `Options.EndIcon`, `Options.Prefix`, and `Options.Suffix` are decorative and never prepended or appended to the bound `*ui.Signal[string]`.
- For an external reveal button, omit `Options.Reveal` and chain native `.Password(...)` with a live boolean closure on the `*ui.TextInputElement` returned by `input.Input`. Keep stored credentials out of the initial draft.
- `ActionInput` fires `OnSubmit(string)` on Enter (ignoring IME composition confirm; Shift+Enter also submits when editable) or button click; `Busy` (`prop.Bool`) disables repeat submission while keeping text editable, and `Progress: true` draws border progress. In `input.SearchInput`, set `SearchOptions.DisableEscapeClear` when an enclosing popover or dialog should handle Escape first while keeping the inline clear button and `OnClear` active.
- `CodeInput` supports ASCII digits by default, letters with `Alphanumeric`, and uppercase normalization with `Uppercase`; paste ignores spaces/hyphens, fills from slot 0 if full-length (else from the focused slot), and never auto-submits.
- `input.NumberInput` and `input.DecimalInput` bind exact decimal `*ui.Signal[string]` values. `Step` defaults to `"1"` and must be positive. Invalid steps and bounds panic. Nonempty `Min` and `Max` must fit the step precision. In `input.NumberInput`, Up and Down commit a changed valid draft before stepping from the accepted value. `NumberOptions.OnChange` can run twice. Rebinding or leaving the field in the first callback cancels the step. `NumberOptions.Scrub` commits live and can cancel without entering edit mode. `input.DecimalInput` shares a focus ring across the row, commits valid edits and guards arrow stepping during IME composition. Blur formats valid text or restores the accepted value for an empty draft. Invalid drafts stay visible with a message and leave the signal unchanged. Use `DecimalInputOptions.OnChange(string)` or `.OnChange(func())` on the returned `ui.Element`.

## Layout & Sizing

- `Options.Size` and `SearchOptions.Size` align heights (`20`/`24`/`28`/`36`/`44` DIP) with `ui/button`; `Borderless` omits outer frame border and focus ring across `Input`, `SearchInput`, `FloatInput`, and `NumberInput` for embedded popup/header inputs; `FloatInside` uses taller contained lanes (`46`/`52`/`58` DIP) with zero top overhang for clipped containers.
- `InputSegment.Width <= 0` shares remaining row width; `FieldOptions.Stacked` or `FieldOptions.FullWidth` places the label above the control; `SettingRow`'s `build` callback runs once on mount.

## Related & Next Hop

- Multiline inputs and validation patterns: [patterns-forms.md](../patterns-forms.md)
- Button variants and sizing tokens: [button.md](button.md)
