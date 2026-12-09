---
packages: ["ui/checkbox"]
---

# Checkbox (`ui/checkbox`)

Individual native checkboxes, tri-state boxes, custom icon-mark checkboxes, and select-all or nested checkbox groups.

## Use / Do Not Use

- Use `checkbox.Checkbox` for boolean form options with optional descriptions or custom accent colors, and `checkbox.CheckboxState` when binding directly to a tri-state `*ui.CheckState` (off, on, mixed).
- Use `checkbox.IconCheckbox` for 36-DIP icon targets that must retain native checkbox semantics, and `checkbox.CheckboxGroup` for finite nested lists with derived select-all parents.
- Do not use `checkbox.CheckboxGroup` for deep lazy-loaded hierarchies with arrow-key tree navigation; use `ui/treetable` or `ui/picker` (`picker.TreeMultiSelect`).
- Do not use for instant-effect settings toggles or rich descriptive card grids; use `ui/toggle` or [checkbox-cards.md](checkbox-cards.md).

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/checkbox`.
- Primary calls: `checkbox.Checkbox(c, checked, o)`, `checkbox.CheckboxState(c, state, o)`, `checkbox.IconCheckbox(c, checked, o)`, `checkbox.CheckboxGroup(c, o)`, and `checkbox.StateColors(c, color)`.
- Options & hierarchy types: `checkbox.Options`, `checkbox.IconCheckboxOptions`, `checkbox.CheckboxGroupOptions`, and `checkbox.Item`.
- Forms: `Checkbox-01..04` (basic, descriptive, custom colored, icon checkbox) and `CheckboxGroup-01..02` (select-all group, nested checkbox group).

## State, Identity & Host Ownership

- Key every `checkbox.Checkbox`, `checkbox.CheckboxState`, `checkbox.IconCheckbox`, and `checkbox.CheckboxGroup` with `c.Key(...)`, and keep every `Item.ID` stable and unique across reorders, locale changes, and theme updates.
- Caller owns every `*bool` (or `*ui.CheckState`) leaf pointer; `checkbox.CheckboxGroup` derives parent tri-state from enabled non-nil leaves rather than storing parent state separately.
- No public `Close()` method exists on `ui/checkbox`.

## Key Contracts & Pitfalls

- Native input already mutates `*checked`; observe `OnClick` / `CheckboxGroupOptions.OnChange` after mutation and never invert `*checked` again inside the handler.
- Observe `CheckboxGroupOptions.OnChange` on the group options rather than the returned layout element's `Changed` notice; `OnChange` runs once per leaf or batch edit and never during rendering.
- Zero eligible (enabled, non-nil) leaves disable a `CheckboxGroup` parent automatically; disabled leaves stay visible with their real values untouched.
- For `checkbox.IconCheckbox`, supply both `IconCheckboxOptions.Icon` and `IconCheckboxOptions.CheckedIcon` so checked vs unchecked states differ in shape as well as color, and use `Options.HideLabel` only when a labelled table cell provides the visible caption. `Options.ReduceMotion`, `IconCheckboxOptions.ReduceMotion`, and `CheckboxGroupOptions.ReduceMotion` snap transitions alongside system reduced motion.

## Related & Next Hop

- Forms and binary choice controls: [patterns-forms.md](../patterns-forms.md)
- Rich multi-select card grids: [checkbox-cards.md](checkbox-cards.md)
