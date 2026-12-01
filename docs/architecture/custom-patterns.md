# Shared styling and component-specific motion

Use [theme](../../ui/theme) for semantic colors, type scales, elevation and control dimensions. [Motion](../../ui/motion) provides shared movement and text transitions. Native controls with the same window or pointer lifetime use the [shared overlay primitives](../../internal/uishared/overlay).

| Behavior | Implementation |
| --- | --- |
| Drag landing positions for tabs and reorderable lists | [Drag geometry](../../internal/uishared/draggeom) computes slot displacements. Each caller supplies its axis, bounds and scrolling. |
| Hover dwell, leave grace, floating entry and action reveal | [Overlay](../../internal/uishared/overlay) owns timing and cancellation. [Hover card](../../ui/hovercard) owns the handoff between sibling anchors. |
| Numeric changes and bounded animation | [Motion](../../ui/motion) supplies the shared numeric transitions. [Timer](../../ui/timer) formats elapsed values supplied by the host. |
| Chart series, voice waveforms and terrain | [Charts](../../ui/chart), [recorder](../../ui/recorder) and [terrain](../../ui/terrain) own the geometry and motion that depend on their data. |

The [custom-pattern test](../../tests/architecture/custom_patterns_ratchet_test.go) counts literal font sizes, `time.Millisecond` selector references (one per occurrence, regardless of multiplier) and direct shadow calls in the packages it covers. A package's ceiling must match its current count. `internal/uishared` also requires an exact budget for each file and declaration. A new use needs its own approval even if another declaration drops a use. Record the code and purpose here when a component needs a new exception.

## Permanent styling exceptions

| Metric | Location | Value | Rationale |
| --- | --- | --- | --- |
| `directShadow` | [ui/composer/appearance.go](../../ui/composer/appearance.go) (`insideStroke`) | `InsetShadow(0, 0, 0, width, color)` | Paints a 1–2 DIP inset perimeter ring stroke without shifting layout bounds or overriding `DrawOver`. |
| `directShadow` | [ui/reorderlist/pose.go](../../ui/reorderlist/pose.go) | `InsetShadow(0, 1, 0, 0, tok.Border.Hairline)` | Paints a 1 DIP dark-mode top-edge specular hairline on elevated drag rows alongside `tok.Shadow.*`. |
| `numericFontSize` | [ui/speechbubble/attachment.go](../../ui/speechbubble/attachment.go) | `FontSize(8)` | Format tag inside a fixed 40×40 DIP attachment thumbnail tile; scaling with base typography overflows the tile. |
| `numericFontSize` | [ui/composer/execution_providers.go](../../ui/composer/execution_providers.go) | `FontSize(7.5)` | Two-character corner badge inside a fixed 12 DIP pill over a 16×16 provider emblem; geometry-locked to the emblem box. |
| `numericFontSize` | [ui/chart/pie.go](../../ui/chart/pie.go) | `FontSize(26)` | Donut-center KPI figure bounded by the fixed 120 DIP inner-ring geometry rather than interface text scale. |
| `numericFontSize` | [ui/terrain/terrain.go](../../ui/terrain/terrain.go) | `FontSize(26)` | Summary hero KPI numeral paired with the terrain telemetry readout layout. |
