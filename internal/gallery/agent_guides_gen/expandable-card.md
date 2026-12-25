---
packages: ["ui/card"]
---

# ExpandableCard (`ui/card`)

Collapsible disclosure cards and flat accordion sections (`ExpandableCard`) that preserve folded child state, support always-visible overview strips, and reveal header actions cleanly.

## Use / Do Not Use

- Use `card.ExpandableCard` for collapsible information panels (`Flat: false`) or stacked compact sections (`Flat: true`) with optional `Summary`, `Actions`, always-visible `Overview`, and `Footer` slots.
- Use `ExpandableCardOptions.Overview` with `card.OverviewInline` or `card.OverviewStrip` for key metrics or quick controls that must stay accessible when details fold.
- Do not use for AI tool-call timelines or conversation recaps; use `toolcall.ToolCall`, `toolcall.Group`, or `toolcall.Recap` (`x/toolcall`, [tool-call.md](tool-call.md)).
- Do not use for clamping plain prose with a "Read more" fade; use `expandabletext.Text` ([expandable-text.md](expandable-text.md)).

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/card`.
- Primary call: `card.ExpandableCard(expanded, o, content)` with `*ui.Signal[bool]`, `card.ExpandableCardOptions`, and `card.OverviewStyle` (`card.OverviewInline`, `card.OverviewStrip`).
- Forms: `ExpandableCard-01..08` (compact, descriptive, updating summary, independent header actions, morphing expanded width, flat section, stacked flat sections, overview summary strip card).

## State, Identity & Host Ownership

- Chain `.Key(...)` on `card.ExpandableCard` among siblings and retain `expanded` (`*ui.Signal[bool]`) on the host model (`nil` keeps details open without a disclosure toggle). Wrap in `ui.DynamicOn` when switching `expanded` or structural options (`Flat`, `OverviewStyle`, `Width`, `ExpandedWidth`, `LeadingDisclosure`, `RevealActions`) while mounted.
- No public `Close()` method exists for `card.ExpandableCard`; unmount cleanup runs automatically and folded children retain native state via `Hidden` without receiving layout space, input, or accessibility focus.
- The host owns `expanded` and all slot callbacks (`Leading`, `Summary`, `Actions`, `Overview`, `Footer`, and `content`), which build synchronously at mount. `Title` and `Description` accept `prop.Text` (`func() string`, via `prop.Str` or a signal getter). Disable the card via native `Element.Disabled` on the returned `ui.Element` or an ancestor, and control reduced motion via `theme.WithReducedMotion` or `motion.Adopt`.

## Key Contracts & Pitfalls

- Pressing `Escape` from inside an expanded card collapses it and returns focus to the card header.
- Set `ExpandableCardOptions.ExpandedWidth` only when an expanded framed card should morph wider than `Width`; omit `ExpandedWidth` to keep column width stable (`Flat: true` ignores `ExpandedWidth`). Reduced motion (`theme.WithReducedMotion` or system reduced motion) snaps disclosure height and width changes immediately.
- `ExpandableCardOptions.RevealActions: true` hides header `Actions` until header hover or focus-within while preserving layout width—leave it `false` while an action popup or active control is open.
- `card.OverviewStrip` applies to framed cards (`Flat: false`), giving `Overview` its own inset surface and top divider independent of header disclosure.

## Related & Next Hop

- Collapsible plain prose: [expandable-text.md](expandable-text.md)
- Metadata descriptions inside cards: [descriptions.md](descriptions.md)
