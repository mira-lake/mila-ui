---
packages: ["ui/skeleton"]
---

# Skeleton (`ui/skeleton`)

Decorative loading placeholders (`Block`, `Circle`, `Paragraph`) wrapped in a noninteractive `Group` status container while host data loads.

## Use / Do Not Use

- Use `skeleton.Group` with `skeleton.Block`, `skeleton.Circle`, and `skeleton.Paragraph` for initial layout-matched loading placeholders.
- Use `x/working` or `ui/spinner` for refresh-in-place indicators or long-running operation progress when existing content remains visible.
- Do not put interactive buttons, links, or Tab stops inside `skeleton.Group`; children are hidden from assistive technology.
- Do not rely on `ui/skeleton` to fetch data, add minimum display delays, or render error/empty states; the host replaces the group on load completion or failure.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/skeleton`.
- Primary calls: `skeleton.Group(label, children)` (accepts any `ui.StringValue`, static or reactive), `skeleton.Block(o)`, `skeleton.Circle(diameter, style)`, `skeleton.Paragraph(o)`.
- Config & animations: `skeleton.BlockOptions`, `skeleton.ParagraphOptions`, `skeleton.Style` (`Animation`), with `skeleton.Pulse` (zero-value default), `skeleton.Static`, and `skeleton.Shimmer`. Configure reduced motion via `theme.WithReducedMotion` or `motion.Adopt`.
- Forms: `Skeleton-01..08` (paragraph pulse, primitive shapes, reading-direction shimmer, avatar list, media card, shared-width table, article layout, fixed-slot content replacement).

## State, Identity & Host Ownership

- Swap between `skeleton.Group` and loaded content cleanly with `ui.Show` (or key dynamic loading rows with `ui.For` / `.Key(...)`).
- `ui/skeleton` is stateless; there is no state struct, cache, worker, or timer to retain.
- No public `Close()` method exists on `ui/skeleton`; paint-only frame scheduling stops automatically when hidden, offscreen, disabled, or unmounted.
- The host owns async requests, race/staleness cancellation, and replacing the skeleton with real content, empty states, or error views.

## Key Contracts & Pitfalls

- `skeleton.Group` exposes `ui.RoleStatus` with the caller-supplied `label` (localized fallback if empty); standalone `Block`, `Circle`, or `Paragraph` outside a `Group` are accessibility-hidden and require a host status region.
- Keep `skeleton.Group` outside any region marked `Busy(true)` so assistive technology does not delay announcing the loading status.
- `BlockOptions` fills available width when `Width <= 0`, defaults `Height` to 80 DIPs when `<= 0`, and caps positive dimensions at 16384 DIPs; `Radius` belongs to `BlockOptions.Radius` (chaining `.Style(s.Radius(...))` on the returned element does not restyle custom paint, whereas `Draw`/`DrawOver` chain safely because painting runs on an internal child).
- `Circle` defaults to 40 DIPs when `diameter <= 0`, caps diameter at 16384 DIPs, and sets `NoShrink(true)`; `ParagraphOptions` defaults to 3 lines of 14 DIPs, 10 DIP gap, and 0.64 last-line width (`Lines` capped at 64; combined heights overflowing or exceeding 16384 DIPs fall back to default `LineHeight` and `Gap`; in RTL layouts the short final line starts at the right edge).
- `skeleton.Pulse` and `skeleton.Shimmer` share a 1600 ms paint-only clock paced by `motion.CadenceAmbient` and honor scoped `theme.WithReducedMotion` as well as window/system reduced-motion preferences by rendering `skeleton.Static`.

## Related & Next Hop

- Inline activity and streaming indicators: [working.md](working.md)
- Semantic tokens and motion policies: [theme-and-tokens.md](../theme-and-tokens.md)
