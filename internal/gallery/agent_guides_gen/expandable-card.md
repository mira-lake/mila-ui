---
packages: ["ui/card"]
---

# ExpandableCard (`ui/card`)

Collapsible disclosure cards and flat accordion sections (`ExpandableCard`) that preserve folded child state, support always-visible overview strips, and reveal header actions cleanly.

## Use / Do Not Use

- Use `card.ExpandableCard` for collapsible information panels (`Flat: false`) or stacked compact sections (`Flat: true`) with optional `Summary`, `Actions`, always-visible `Overview`, and `Footer` slots.
- Use `ExpandableCardOptions.Overview` with `card.OverviewInline` or `card.OverviewStrip` for key metrics or quick controls that must stay accessible when details fold.
- Do not use for AI tool-call timelines or conversation recaps; use `card.ToolCall`, `card.ToolGroup`, or `card.Recap`.
- Do not use for clamping plain prose with a "Read more" fade; use `expandabletext.Text` ([expandable-text.md](expandable-text.md)).

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/card`.
- Primary call: `card.ExpandableCard(expanded, o, content)` with `*ui.Signal[bool]`, `card.ExpandableCardOptions`, and `card.OverviewStyle` (`card.OverviewInline`, `card.OverviewStrip`).
- Forms: `ExpandableCard-01..08` (compact, descriptive, updating summary, independent header actions, morphing expanded width, flat section, stacked flat sections, overview summary strip card).

## State, Identity & Host Ownership

- Chain `.Key(...)` on `card.ExpandableCard` among siblings and retain `expanded` (`*ui.Signal[bool]`) on the host model (`nil` keeps details open without a disclosure toggle).
- No public `Close()` method exists for `card.ExpandableCard`; unmount cleanup runs automatically and folded children retain native state via `Hidden` without receiving layout space, input, or accessibility focus.
- The host owns `expanded` and all slot callbacks (`Leading`, `Summary`, `Actions`, `Overview`, `Footer`, and `content`), which build synchronously at mount. For reactive updates, use the `*Func` fields on `ExpandableCardOptions` (`ExpandedFunc`, `TitleFunc`, `DescriptionFunc`, `IconFunc`, `LeadingFunc`, `SummaryFunc`, `ActionsFunc`, `OverviewFunc`, `FooterFunc`, `ContentFunc`, `WidthFunc`, `ExpandedWidthFunc`, `FlatFunc`, `OverviewStyleFunc`, `LeadingDisclosureFunc`, `RevealActionsFunc`, `DisabledFunc`, `ReduceMotionFunc`); reactive `*Func` overrides take precedence over static counterparts and never fall back to static values when returning `nil`.

## Key Contracts & Pitfalls

- Pressing `Escape` from inside an expanded card collapses it and returns focus to the card header.
- Set `ExpandableCardOptions.ExpandedWidth` only when an expanded framed card should morph wider than `Width`; omit `ExpandedWidth` to keep column width stable (`Flat: true` ignores `ExpandedWidth`). Set `ExpandableCardOptions.ReduceMotion` / `ReduceMotionFunc` to snap disclosure height and width changes immediately alongside system reduced motion.
- `ExpandableCardOptions.RevealActions: true` hides header `Actions` until header hover or focus-within while preserving layout width—leave it `false` while an action popup or active control is open.
- `card.OverviewStrip` applies to framed cards (`Flat: false`), giving `Overview` its own inset surface and top divider independent of header disclosure.

## Related & Next Hop

- Collapsible plain prose: [expandable-text.md](expandable-text.md)
- Metadata descriptions inside cards: [descriptions.md](descriptions.md)
