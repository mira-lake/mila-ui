---
packages: ["ui/spinner"]
---

# Spinner (`ui/spinner`)

Indeterminate arc-glow loading circle (`spinner.Spinner`) with five size presets, optional track hiding, and paint-only frame scheduling that honors reduced motion.

## Use / Do Not Use

- Use `spinner.Spinner` for indeterminate loading indicators beside status copy, inside buttons, or inside compact task rows.
- Use `ui/skeleton` (`Group`, `Block`, `Paragraph`) when reserving layout shapes for initial page/card loads, or `ui/progressring` / `ui/meter` when a completion fraction is known.
- Do not expect `spinner.Spinner` to track progress percentages, start tasks, or manage timeouts; it draws only from caller state.
- Do not leave redundant accessibility labels enabled when adjacent visible text already announces the loading state; call `.AccessHidden(true)` on the returned element.

## Entry Points & Forms

- Import `github.com/mira-lake/mila-ui/ui/spinner`.
- Primary call: `spinner.Spinner(o)` with `spinner.Options` (`Size`, `Color func() style.Color`, `Label prop.Text`, `HideTrack`). An empty `Label` falls back to the localized loading label. Configure reduced motion via `theme.WithReducedMotion` or `motion.Adopt`.
- Size presets (`spinner.Size`): `spinner.XSmall` (12 DIP), `spinner.Small` (16 DIP), `spinner.Medium` (20 DIP, default for zero/unsupported values), `spinner.Large` (24 DIP), `spinner.XLarge` (32 DIP).
- Forms: `Spinner-01` (all five size presets, text-row composition, `HideTrack`, and reduced motion).

## State, Identity & Host Ownership

- `spinner.Spinner` itself is stateless; mount and unmount it conditionally with `ui.Show` (or key surrounding list items with `ui.For` / `.Key(...)` when sibling order changes).
- No public `Close()` method exists on `ui/spinner`; paint-only frame scheduling cancels pending callbacks on unmount (`ui.OnCleanup`) and stops automatically when hidden, offscreen, disabled, inactive, or unmounted.
- The host owns async work, cancellation, completion facts, and replacing the spinner once finished.

## Key Contracts & Pitfalls

- An asynchronous `Color` getter repaints the arc on its first result, including when reduced motion holds the spinner still.
- `Options.Color` defaults to muted theme text (`tok.Text.Muted`); pass the surrounding text color explicitly (for example `func() style.Color { return s.Palette.Text }`) when pairing with an action or status label. Symbolic palette colors resolve against the active painter theme.
- `Options.Label` (`prop.Text`) defaults to a localized loading phrase and exposes an indeterminate `ui.RoleProgress` (`Range(0, 1, -1)`) without a keyboard focus stop.
- Standard motion runs a 1.2s orbit paced by the window `motion.Policy` (`motion.CadenceAmbient`, honoring its `MaxFPS` cap and 30 FPS software-renderer default); scoped `theme.WithReducedMotion`, window `motion.Adopt`, or the system preference slows the orbit to 6s (discrete updates capped at 100 ms, or slower under lower `MaxFPS`) instead of pretending work has stopped.
- `Spinner` paints on an internal child and sets `NoShrink(true)`, so chaining `Draw` or `DrawOver` on the returned element preserves the spinner graphic; keep the preset size intact rather than resizing fluently so stroke and glow proportions stay calibrated.

## Related & Next Hop

- Task phase indicator using the 16-DIP spinner: [status-indicator.md](status-indicator.md)
- Rich AI working bars and orbs: [working.md](working.md)
- Semantic tokens and motion cadence: [theme-and-tokens.md](../theme-and-tokens.md)
