---
packages: ["ui/descriptions"]
---

# Descriptions (`ui/descriptions`)

Structured read-only key-value metadata lists (`Descriptions`) and middle-ellipsized path readouts (`PathValue`) with responsive multi-column wrapping.

## Use / Do Not Use

- Use `descriptions.Descriptions` for thread metadata, inspector properties, configuration summaries, and read-only object details with selectable values or inline `DescriptionItem.Content` controls.
- Use `descriptions.PathValue` inside `DescriptionItem.Content` or detail rows to display long filesystem/route paths with middle ellipsis preferring the final segment.
- Do not use for interactive settings pages with toggle/reset rows; use `ui/settings`.
- Do not use for large virtualized tabular datasets; use `ui/table`.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/descriptions`.
- Primary calls: `descriptions.Descriptions(c, o)` and `descriptions.PathValue(c, value, o)`.
- Configuration types: `descriptions.Options`, `descriptions.DescriptionItem`, and `descriptions.PathValueOptions`.
- Forms: `Descriptions-01..09` (basic, compact, bordered, compact bordered, responsive multi-column, vertical labels, grouped sections, compact icon labels, interactive content values).

## State, Identity & Host Ownership

- Key `descriptions.Descriptions` and each `descriptions.PathValue` with `c.Key(...)` when siblings reorder, and keep every `DescriptionItem.ID` stable and unique within a list.
- `ui/descriptions` retains no caller-owned state struct; selection, actions inside `DescriptionItem.Content`, and formatted values belong to the host.
- No public `Close()` method exists on `ui/descriptions`; retain no returned `ui.Element`.

## Key Contracts & Pitfalls

- `DescriptionItem.Content`, when non-nil, replaces plain `DescriptionItem.Value` and builds synchronously during the frame; do not start async side effects or retain elements inside it.
- Plain `DescriptionItem.Value` is selectable text, whereas `descriptions.PathValue` is non-selectable and preserves the full path in its accessible name and tooltip—pair it with `button.CopyButton` when users need one-click copy.
- `DescriptionItem.SingleLine` ellipsizes the label and plain `Value` (preserving original text for selection/AX/tooltip) without constraining `Content` or `Detail`.
- Setting `Options.MinColumnWidth > 0` enables flex-wrapping columns (with `DescriptionItem.FullWidth` starting a dedicated full row); `Options.LabelWidth` defaults to 112 DIP and caps at 42% of each field's width.

## Related & Next Hop

- Collection, badge, and metadata patterns: [patterns-data.md](../patterns-data.md)
- Expandable cards and inspectors: [expandable-card.md](expandable-card.md)
