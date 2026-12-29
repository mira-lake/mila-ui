---
packages: ["ui/divider"]
---

# Divider (`ui/divider`)

Quiet horizontal and vertical section breaks supporting hairline rules, double-line frames, tinted strips, text labels, inline child controls, and trailing action slots.

## Use / Do Not Use

- Use `divider.Divider` for horizontal conversation event breaks, timeline/day markers, section headers with optional labels (`Options.Text`), `Options.Content`, or `Options.Actions`, and plain horizontal or vertical hairlines (`Options.Orientation`, `Options.Hairline`, `Options.Length`, `Options.Decorative`).
- Use `divider.Single` for hairline breaks, `divider.Double` for framed markers, and `divider.Filled` for quiet full-width strip headers.
- Do not use `divider.Divider` as a clickable accordion or disclosure header; compose `ui/card` ([expandable-card.md](expandable-card.md)) or `ui/button` ([button.md](button.md)).

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/divider`.
- Primary call: `divider.Divider(o)` with `divider.Options` (`Variant`, `Align`, `Orientation`, `Hairline`, `Length`, `Decorative`, `Inset`, `Text prop.Text`, `Content`, `Actions`), `divider.Variant` (`divider.Single`, `divider.Double`, `divider.Filled`), and `divider.Alignment` (`divider.Center`, `divider.Start`, `divider.End`).
- Bind reactive `Options.Text` via `prop.Text` (such as `prop.Str("Label")` or a `func() string` getter) to update labels in place without remounting `Content` or `Actions` slots; wrap structural `Variant`/`Align` switches in `ui.DynamicOn`, and defer `Align` swaps between `Start` and `End` while focus is inside a divider with both `Content` and `Actions` controls so focus does not jump to the other slot.
- Forms: `Divider-01..06` (single line, double line, filled strip, divider with controls, event divider, inset action divider).

## State, Identity & Host Ownership

- Key dynamic lists of dividers with `ui.For` using a stable item ID, and retain child state and keys in the host when `Options.Content` / `Options.Actions` mount stateful children.
- `ui/divider` retains no internal state and returns a mounted `ui.Element`.
- No public `Close()` method exists on `ui/divider`.
- The host owns all child state, sizing, and action callbacks inside `Options.Content` and `Options.Actions`.

## Key Contracts & Pitfalls

- Plain dividers (nil `Text`, `Content`, and `Actions`) expose a non-focusable separator role unless `Options.Decorative` hides them from accessibility trees; populated horizontal dividers expose a group role so interactive children inside `Content` and `Actions` keep their own roles, names, and focus behavior. `Options.Orientation: ui.Vertical` always renders a plain 1-DIP vertical rule and ignores `Text`, `Content`, and `Actions`.
- `Options.Content` builds in a bounded row and replaces `Options.Text` when non-nil; size custom children to fit available width.
- Long `Options.Text` visually ellipsizes while keeping its full string in native accessibility metadata.
- `Options.Inset` applies only to `divider.Single` with `divider.Start` or `divider.End` alignment and shrinks gracefully when horizontal space is tight.

## Related & Next Hop

- Surface tokens and hairline borders: [theme-and-tokens.md](../theme-and-tokens.md)
- Expandable cards and disclosure headers: [expandable-card.md](expandable-card.md)
