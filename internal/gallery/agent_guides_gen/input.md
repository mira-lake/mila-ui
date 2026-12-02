---
packages: ["ui/input"]
extended: true
---

# Input (`ui/input`)

Single-line text inputs, floating-label inputs, write-only password inputs, exact-decimal and scrubbing numeric inputs, verification code cells, segmented input groups, select-prefixed inputs, and action inputs.

## Use / Do Not Use

- Use `input.Input`, `input.FloatInput`, `input.PasswordInput`, `input.ActionInput`, `input.InputGroup`, and `input.SelectInput` for single-line text fields, inline actions, and composite rows.
- Use `input.NumberInput` for exact-decimal stepping with rolling digits (`Scrub: true` optional) and `input.DecimalInput` for pinned native stepper behavior.
- Use `input.CodeInput` with `input.NewCodeInput` for multi-cell OTP or verification codes.
- Use `input.SettingRow` and `input.SettingsGroup` to attach persistent labels, help text, and error messages around fields.
- Do not use `input.Input` for multiline prose; use `ui/textarea` (or `ui.TextArea` styled with `input.StyleInput`).

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/input`.
- Text & password calls: `input.Input`, `input.FloatInput`, `input.PasswordInput`, `input.StyleInput`, `input.StyleFace` with `input.Options`, `input.FloatOptions`, `input.FloatNotch`, `input.FloatInside`, `input.InputOutlined`, `input.InputFilled`, `input.InputUnderlined`, `input.SecretEdit`, `input.SecretIntent`.
- Composite & specialized calls: `input.InputGroup` (`input.InputSegment`), `input.SelectInput` (`input.SelectInputOptions`), `input.ActionInput` (`input.ActionInputOptions`), `input.NumberInput` (`input.NumberOptions`), `input.DecimalInput` (`input.DecimalInputOptions`), `input.CodeInput` (`input.NewCodeInput`, `input.CodeInputState`, `input.CodeInputOptions`), `input.SettingRow` (`input.FieldOptions`), `input.SettingsGroup`.
- Forms: `Input-01..Input-10` (text, icon, prefix, affixes, placeholder, label/help, tooltip, password, appearance, float notch/inside), `InputGroup-01..InputGroup-04` (segments, action, select+input, loading), `CodeInput-01`, `NumberInput-01`.

## State, Identity & Host Ownership

- Key every input with `c.Key(...)`, especially across conditional siblings, `InputSegment` items (`InputSegment.ID`), and password inputs after a secret update (rotating the key discards native undo history).
- Caller retains all `*string` values, `Options.Reveal` (`*bool`), `ui.Handle` pointers, and `*input.CodeInputState` (constructed once via `input.NewCodeInput`, checked with `CodeInputState.Complete` and `CodeInputState.Value`).
- No public `Close()` method exists on `ui/input`; focus, IME preedit, and native undo belong to the underlying `ui.TextInputBase` lifecycle.
- The host owns validation rules (`Options.Invalid`, `FieldOptions.Error`), submission (`ActionInputOptions.Submit`), OTP verification, and secret persistence (`input.SecretEdit.Intent`).

## Key Contracts & Pitfalls

- `input.Input` and `input.FloatInput` return the underlying native `ui.TextInputBase`, so `.Bind`, `.OnChange`, `.OnSubmit`, `.LabelledBy`, and `.DescribedBy` target the editor directly.
- `Options.Icon`, `Options.EndIcon`, `Options.Prefix`, and `Options.Suffix` are decorative and never prepended or appended to the bound `*string`.
- For an external password toggle button, bind `Options.Password` to `!visible` on every build instead of using `Options.Reveal`; never prefill stored credentials into a draft.
- `ActionInput` fires `Submit(string)` on Enter (ignoring IME composition confirm) or button click; `Busy: true` disables repeat submission while keeping text editable, and `Progress: true` draws border progress.
- `CodeInput` supports digits by default, letters with `Alphanumeric`, and uppercase normalization with `Uppercase`; paste ignores spaces/hyphens, fills from slot 0 if full-length, and never auto-submits.
- `NumberInput` and `DecimalInput` use exact decimal strings (never binary float); `NumberOptions.Step` defaults to `"1"`, must be positive, and non-empty `Min`/`Max` must fit its decimal places (invalid `Step` or bounds panic), while `Scrub` commits steps live and cancels cleanly without entering edit mode.

## Layout & Sizing

- `Options.Size` and `FloatOptions.Size` align heights (`28`/`36`/`44` DIP) with `ui/button`; `FloatInside` uses taller contained lanes (`46`/`52`/`58` DIP) with zero top overhang for clipped containers.
- `InputSegment.Width <= 0` shares remaining row width; `FieldOptions.Stacked` or `FieldOptions.FullWidth` places the label above the control.

## Related & Next Hop

- Multiline inputs and validation patterns: [patterns-forms.md](../patterns-forms.md)
- Button variants and sizing tokens: [button.md](button.md)
