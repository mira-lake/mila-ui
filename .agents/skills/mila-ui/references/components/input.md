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

- Import `github.com/mira-lake/mila-ui/ui/input`.
- Text & password calls: `input.Input`, `input.SearchInput`, `input.FloatInput`, `input.AutoValue`, `input.PasswordInput`, `input.StyleInput`, `input.StyleFace` with `input.Options`, `input.SearchOptions`, `input.FloatOptions`, `input.AutoValueOptions`, `input.FloatNotch`, `input.FloatInside`, `input.Outlined`, `input.Filled`, `input.Underlined`, `input.Borderless`, `input.SecretEdit`, `input.SecretIntent`.
- Composite & specialized calls: `input.InputGroup` (`input.InputSegment`), `input.SelectInput` (`input.SelectInputOptions`), `input.ActionInput` (`input.ActionInputOptions`), `input.NumberInput` (`input.NumberOptions`), `input.DecimalInput` (`input.DecimalInputOptions`), `input.CodeInput` (`input.NewCodeInput`, `input.CodeInputState`, `input.CodeInputOptions`), `input.SettingRow` (`input.FieldOptions`), `input.SettingsGroup`.
- Forms: `Input-01..Input-11` (text, icon, prefix, affixes, placeholder, label/help, tooltip, password, appearance, float notch/inside, auto-value click-to-edit), `InputGroup-01..InputGroup-04` (segments, action, select+input, loading), `CodeInput-01`, `NumberInput-01`.

## State, Identity & Host Ownership

- Key every input with `c.Key(...)`, especially across conditional siblings, `InputSegment` items (`InputSegment.ID`), and password inputs after a secret update (rotating the key discards native undo history).
- Caller retains all `*string` values, `Options.Reveal` (`*bool`), `ui.Handle` pointers, and `*input.CodeInputState` (constructed once via `input.NewCodeInput`, checked with `CodeInputState.Complete` and `CodeInputState.Value`).
- No public `Close()` method exists on `ui/input`; focus, IME preedit, and native undo belong to the underlying `ui.TextInputBase` lifecycle.
- The host owns validation rules (`Options.Invalid`, `FieldOptions.Error`), submission (`ActionInputOptions.OnSubmit`), OTP verification, and secret persistence (`input.SecretEdit.Intent`).

## Key Contracts & Pitfalls

- `input.Input` and `input.FloatInput` return the underlying native `ui.TextInputBase`, so `.Bind`, `.OnChange`, `.OnSubmit`, `.LabelledBy`, and `.DescribedBy` target the editor directly. `input.AutoValue` treats an empty bound `*string` as automatic mode, displaying `AutoValueOptions.AutoValue` with an optional `BadgeLabel` and switching in-place on click to a focused native editor seeded with `SeedText` (caret at end, no selection); untouched blur/Escape or clearing back to `SeedText` reverts `*value` to `""`, and custom values expose a trailing reset button.
- `Options.Icon`, `Options.EndIcon`, `Options.Prefix`, and `Options.Suffix` are decorative and never prepended or appended to the bound `*string`.
- For an external password toggle button, bind `Options.Password` to `!visible` on every build instead of using `Options.Reveal`; never prefill stored credentials into a draft.
- `ActionInput` fires `OnSubmit(string)` on Enter (ignoring IME composition confirm) or button click; `Busy: true` disables repeat submission while keeping text editable, and `Progress: true` draws border progress. In `input.SearchInput`, set `SearchOptions.DisableEscapeClear` when an enclosing popover or dialog should handle Escape first while keeping the inline clear button active.
- `CodeInput` supports digits by default, letters with `Alphanumeric`, and uppercase normalization with `Uppercase`; paste ignores spaces/hyphens, fills from slot 0 if full-length, and never auto-submits.
- `input.NumberInput` and `input.DecimalInput` bind exact decimal strings. `Step` defaults to `"1"` and must be positive. Non-empty `Min` and `Max` must fit its decimal places. Invalid steps or bounds panic. `NumberOptions.Scrub` commits steps live and can cancel without entering edit mode.
  `input.DecimalInput` draws one focus ring around the editor and buttons. It commits valid text edits and guards arrow-key stepping during IME composition. On blur it formats valid text or restores the last accepted value after an empty edit. Invalid drafts stay visible without changing the bound value, with a validation message below the row.

## Layout & Sizing

- `Options.Size` and `SearchOptions.Size` align heights (`20`/`24`/`28`/`36`/`44` DIP) with `ui/button`; `Borderless` omits outer frame border and focus ring across `Input`, `SearchInput`, `FloatInput`, and `NumberInput` for embedded popup/header inputs; `FloatInside` uses taller contained lanes (`46`/`52`/`58` DIP) with zero top overhang for clipped containers.
- `InputSegment.Width <= 0` shares remaining row width; `FieldOptions.Stacked` or `FieldOptions.FullWidth` places the label above the control.

## Related & Next Hop

- Multiline inputs and validation patterns: [patterns-forms.md](../patterns-forms.md)
- Button variants and sizing tokens: [button.md](button.md)
