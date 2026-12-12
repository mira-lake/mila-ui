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
- Primary calls: `descriptions.Descriptions(o)` and `descriptions.PathValue(value, o)` (`PathValue` accepts any `ui.StringValue`: static `string`, `func() string`, or `ui.Reader[string]`).
- Configuration types: `descriptions.Options`, `descriptions.DescriptionItem`, and `descriptions.PathValueOptions`.
- Forms: `Descriptions-01..09` (basic, compact, bordered, compact bordered, responsive multi-column, vertical labels, grouped sections, compact icon labels, interactive content values).

## State, Identity & Host Ownership

- Chain `.Key(...)` on `descriptions.Descriptions(o)` and `descriptions.PathValue(value, o)` when siblings reorder, and keep every `DescriptionItem.ID` stable and unique within a list.
- For reactive updates without rebuilding, supply `Options.ItemsReader` (`ui.Reader[[]DescriptionItem]`, keyed by `DescriptionItem.ID`), per-item `LabelReader`/`ValueReader`/`DetailReader` (`ui.Reader[string]`) and `IconReader` (`ui.Reader[*ui.SVG]`), and `PathValueOptions.CompactReader`/`MonoReader` (`ui.Reader[bool]`).
- `ui/descriptions` retains no caller-owned state struct; selection, actions inside `DescriptionItem.Content`, and formatted values belong to the host.
- No public `Close()` method exists on `ui/descriptions`; retain no returned `ui.Element`.

## Key Contracts & Pitfalls

- `DescriptionItem.Content`, when non-nil, replaces plain `DescriptionItem.Value` and builds synchronously at mount; do not start async side effects or retain elements inside it. Under `Options.ItemsReader`, switching an `ID` between `Content` and `Value` or replacing `Content` with a distinct function updates the slot automatically, while replacing a closure from the same factory with different captured state requires changing `DescriptionItem.ContentKey` to remount that slot (keeping `ContentKey` unchanged preserves focus across reorders).
- Plain `DescriptionItem.Value` is selectable text, whereas `descriptions.PathValue` is non-selectable and preserves the full path in its accessible name and tooltip—pair it with `button.CopyButton` when users need one-click copy.
- `DescriptionItem.SingleLine` ellipsizes the label and plain `Value` (preserving original text for selection/AX/tooltip) without constraining `Content` or `Detail`.
- Setting `Options.MinColumnWidth > 0` enables flex-wrapping columns (with `DescriptionItem.FullWidth` starting a dedicated full row); `Options.LabelWidth` defaults to 112 DIP and caps at 42% of each field's width.

## Related & Next Hop

- Collection, badge, and metadata patterns: [patterns-data.md](../patterns-data.md)
- Expandable cards and inspectors: [expandable-card.md](expandable-card.md)
