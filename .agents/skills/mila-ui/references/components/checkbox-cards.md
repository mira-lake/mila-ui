---
packages: ["ui/checkboxcard"]
---

# CheckboxCards (`ui/checkboxcard`)

Structured multi-select card group using native checkbox semantics with icons, descriptions, metadata badges, and responsive grid or stacked list layouts.

## Use / Do Not Use

- Use `checkboxcard.CheckboxCards` when each independent boolean choice benefits from supporting copy, an icon, metadata, or an inline `DisabledReason` explanation.
- Use `checkboxcard.Grid` for wrapping multi-column cards and `checkboxcard.List` for full-width stacked rows with trailing metadata.
- Do not use for mutually exclusive single choice; use `ui/radiocard` (`radiocard.RadioCards`).
- Do not use for compact inline checkboxes or select-all trees; use [checkbox.md](checkbox.md).

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/checkboxcard`.
- Primary call: `checkboxcard.CheckboxCards(c, options, o)` with `checkboxcard.Option`, `checkboxcard.Options`, and `checkboxcard.Layout` (`checkboxcard.Grid`, `checkboxcard.List`).
- Forms: `CheckboxCards-01..03` (icon cards grid, metadata cards, full-width list cards).

## State, Identity & Host Ownership

- Key `checkboxcard.CheckboxCards` with `c.Key(...)` and keep each `Option.ID` non-empty and unique among siblings across reorders, locale updates, and availability changes.
- Caller owns each `Option.Checked` (`*bool`) pointer; rendering never initializes, clears, or normalizes host values.
- No public `Close()` method exists on `ui/checkboxcard`.

## Key Contracts & Pitfalls

- Passing `Option.Checked == nil` displays an unchecked, unavailable card; setting a non-empty `Option.DisabledReason` also disables that card while keeping the reason visible.
- Every enabled card is an independent Tab stop; clicking anywhere on the card or pressing `Space` toggles only that card's `*bool`.
- Observe `Options.OnChange` (`func(id string, checked bool)`) rather than `Changed` on the returned layout element; `OnChange` fires once per user edit with the original `Option.ID` and never during render or external updates.
- `Options.MinCardWidth` defaults to 160 DIP in `checkboxcard.Grid` and collapses automatically to one column inside narrow parents.

## Related & Next Hop

- Choice controls and form ergonomics: [patterns-forms.md](../patterns-forms.md)
- Standard and grouped checkboxes: [checkbox.md](checkbox.md)
