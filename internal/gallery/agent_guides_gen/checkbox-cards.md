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
- `checkboxcard.CheckboxCards(options, o) ui.Element` takes `ui.ListValue[checkboxcard.Option]` and `checkboxcard.Options` (`Label prop.Text`, `Layout`, `MinCardWidth`, `OnChange`). A static slice is shallow-copied at mount; for a live list, pass `func() []checkboxcard.Option`, `*ui.Signal`, or `*ui.Memo` of that slice. `checkboxcard.Layout` supports `checkboxcard.Grid` and `checkboxcard.List`.
- Disable the whole group via native `.Disabled(...)` on the returned element, and configure reduced motion via `theme.WithReducedMotion` or `motion.Adopt`.
- Forms: `CheckboxCards-01..03` (icon cards grid, metadata cards, full-width list cards).

## State, Identity & Host Ownership

- Keep each `Option.ID` nonempty and unique among siblings across reorders, locale updates, and availability changes, keeping each ID paired with its signal.
- Caller owns each `Option.Checked` (`ui.Reader[bool]`): pass a writable `*ui.Signal[bool]` to allow edits, a read-only `ui.Reader[bool]` for live-synced disabled display, or `nil` for an unchecked, unavailable card. Rendering never initializes, clears, or normalizes host values.
- No public `Close()` method exists on `ui/checkboxcard`.

## Key Contracts & Pitfalls

- Setting `Option.Disabled: true` or a nonempty `Option.DisabledReason` disables that card while keeping the reason text visible; chaining `.Disabled(...)` on the returned element (or an ancestor) gates the whole group without altering values.
- Every enabled card is an independent Tab stop (`ui.CheckboxBase`); clicking anywhere on the card or pressing `Space` toggles only that card's signal.
- Observe `Options.OnChange` (`func(id string, checked bool)`) rather than events on the returned layout element; `OnChange` fires once per user edit with the original `Option.ID` and never during render or external updates.
- `Options.MinCardWidth` defaults to 160 DIP in `checkboxcard.Grid` and collapses automatically to one column inside narrow parents.

## Related & Next Hop

- Choice controls and form ergonomics: [patterns-forms.md](../patterns-forms.md)
- Standard and grouped checkboxes: [checkbox.md](checkbox.md)
