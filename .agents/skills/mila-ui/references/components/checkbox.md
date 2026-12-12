---
packages: ["ui/checkbox"]
---

# Checkbox (`ui/checkbox`)

Individual native checkboxes, tri-state boxes, custom icon-mark checkboxes, and select-all or nested checkbox groups.

## Use / Do Not Use

- Use `checkbox.Checkbox` for boolean form options with optional descriptions or custom accent colors, and `checkbox.CheckboxState` when binding directly to a tri-state `ui.Reader[ui.CheckState]` (off, on, mixed).
- Use `checkbox.IconCheckbox` for 36-DIP icon targets that must retain native checkbox semantics, and `checkbox.CheckboxGroup` for finite nested lists with derived select-all parents.
- Do not use `checkbox.CheckboxGroup` for deep lazy-loaded hierarchies with arrow-key tree navigation; use `ui/treetable` or `ui/picker` (`picker.TreeMultiSelect`).
- Do not use for instant-effect settings toggles or rich descriptive card grids; use `ui/toggle` or [checkbox-cards.md](checkbox-cards.md).

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/checkbox`.
- Primary calls: `checkbox.Checkbox(checked, o)`, `checkbox.CheckboxState(state, o)`, `checkbox.IconCheckbox(checked, o)`, `checkbox.CheckboxGroup(o)`, and `checkbox.StateColors(color)` / `checkbox.StateColorsFor(tok, color)` (each control returns `ui.Element`).
- Options & hierarchy types: `checkbox.Options`, `checkbox.IconCheckboxOptions`, `checkbox.CheckboxGroupOptions` (`Items` / `ItemsFunc`), and `checkbox.Item` (`ID`, `Label`/`LabelFunc`, `Description`/`DescriptionFunc`, `Checked`, `Disabled`/`DisabledFunc`, `Children`).
- Static vs reactive options: `*Options` structs pair static fields (`Label`, `Description`, `Color`, `Disabled`, `Invalid`, `ReduceMotion`) with reactive `*Func` counterparts.
- Forms: `Checkbox-01..04` (basic, descriptive, custom colored, icon checkbox) and `CheckboxGroup-01..02` (select-all group, nested checkbox group).

## State, Identity & Host Ownership

- Keep every `Item.ID` nonempty and unique among siblings across reorders, locale changes, and theme updates, keeping each leaf's signal paired with its ID.
- Caller owns every leaf `ui.Reader[bool]` (or `ui.Reader[ui.CheckState]`): pass a writable `*ui.Signal[bool]` / `*ui.Signal[ui.CheckState]` to allow user edits, a read-only reader (such as a memo) for live-synced disabled display (pair read-only `CheckboxState` with `OnClick` for custom aggregate control), or `nil` for an unchecked, disabled, non-tabbable box. `checkbox.CheckboxGroup` derives parent tri-state from enabled writable leaves rather than storing parent state separately.
- No public `Close()` method exists on `ui/checkbox`.

## Key Contracts & Pitfalls

- Native input already mutates the writable signal before notifying; observe `OnChange` on the returned `ui.Element` (or `CheckboxGroupOptions.OnChange` for `CheckboxGroup`) after mutation and never invert the signal again inside the handler.
- Observe `CheckboxGroupOptions.OnChange` on the group options rather than the returned layout element's `OnChange` notice; `OnChange` runs once per leaf or batch edit and never during rendering.
- Zero eligible (enabled, writable) leaves disable a `CheckboxGroup` parent automatically; disabled leaves stay visible with their real values untouched.
- For `checkbox.IconCheckbox`, supply both `IconCheckboxOptions.Icon` and `IconCheckboxOptions.CheckedIcon` so checked vs unchecked states differ in shape as well as color, and use `Options.HideLabel` only when a labelled table cell provides the visible caption. `Options.ReduceMotion`, `IconCheckboxOptions.ReduceMotion`, and `CheckboxGroupOptions.ReduceMotion` (and their `*Func` counterparts) snap transitions alongside system reduced motion.

## Related & Next Hop

- Forms and binary choice controls: [patterns-forms.md](../patterns-forms.md)
- Rich multi-select card grids: [checkbox-cards.md](checkbox-cards.md)
