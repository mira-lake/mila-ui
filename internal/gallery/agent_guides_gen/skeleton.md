---
packages: ["ui/skeleton"]
---

# Skeleton (`ui/skeleton`)

Decorative loading placeholders (`Block`, `Circle`, `Paragraph`) wrapped in a noninteractive `Group` status container while host data loads.

## Use / Do Not Use

- Use `skeleton.Group` with `skeleton.Block`, `skeleton.Circle`, and `skeleton.Paragraph` for initial layout-matched loading placeholders.
- Use `ui/working` or `ui/spinner` for refresh-in-place indicators or long-running operation progress when existing content remains visible.
- Do not put interactive buttons, links, or Tab stops inside `skeleton.Group`; children are hidden from assistive technology.
- Do not rely on `ui/skeleton` to fetch data, add minimum display delays, or render error/empty states; the host replaces the group on load completion or failure.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/skeleton`.
- Primary calls: `skeleton.Group(c, label, children)`, `skeleton.Block(c, o)`, `skeleton.Circle(c, diameter, style)`, `skeleton.Paragraph(c, o)`.
- Config & animations: `skeleton.BlockOptions`, `skeleton.ParagraphOptions`, `skeleton.Style`, with `skeleton.Pulse` (zero-value default), `skeleton.Static`, and `skeleton.Shimmer`.
- Forms: `Skeleton-01..08` (paragraph pulse, primitive shapes, reading-direction shimmer, avatar list, media card, shared-width table, article layout, fixed-slot content replacement).

## State, Identity & Host Ownership

- Key the outer loading container or `skeleton.Group` with `c.Key(...)` when toggling between loading and loaded subtrees cleanly.
- `ui/skeleton` is stateless; there is no state struct, cache, worker, or timer to retain.
- No public `Close()` method exists on `ui/skeleton`; paint-only frame scheduling stops automatically when hidden, offscreen, disabled, or unmounted.
- The host owns async requests, race/staleness cancellation, and replacing the skeleton with real content, empty states, or error views.

## Key Contracts & Pitfalls

- `skeleton.Group` exposes `RoleStatus` with the caller-supplied `label` (localized fallback if empty); standalone `Block`, `Circle`, or `Paragraph` outside a `Group` are accessibility-hidden and require a host status region.
- Keep `skeleton.Group` outside any region marked `Busy(true)` so assistive technology does not delay announcing the loading status.
- `BlockOptions` fills available width when `Width <= 0` and defaults `Height` to 80 DIPs when `<= 0`; `Radius` belongs to `BlockOptions.Radius` (fluent `.Radius(...)` on the returned element does not restyle custom paint).
- `Circle` defaults to 40 DIPs when `diameter <= 0`; `ParagraphOptions` defaults to 3 lines of 14 DIPs, 10 DIP gap, and 0.64 last-line width (`Lines` capped at 64).
- `skeleton.Pulse` and `skeleton.Shimmer` share a 1600 ms paint-only clock and honor `Style.ReduceMotion` and system reduced-motion preferences by rendering `skeleton.Static`.

## Related & Next Hop

- Inline activity and streaming indicators: [working.md](working.md)
- Semantic tokens and motion policies: [theme-and-tokens.md](../theme-and-tokens.md)
