# Shared styling and component-specific motion

Use [theme](../../ui/theme) for semantic colors, type scales, elevation and control dimensions. [Motion](../../ui/motion) provides shared movement and text transitions. Native controls with the same window or pointer lifetime use the [shared overlay primitives](../../internal/uishared/overlay).

| Behavior | Implementation |
| --- | --- |
| Drag landing positions for tabs and reorderable lists | [Drag geometry](../../internal/uishared/draggeom) computes slot displacements. Each caller supplies its axis, bounds and scrolling. |
| Hover dwell, leave grace, floating entry and action reveal | [Overlay](../../internal/uishared/overlay) owns timing and cancellation. [Hover card](../../ui/hovercard) owns the handoff between sibling anchors. |
| Numeric changes and bounded animation | [Motion](../../ui/motion) supplies the shared numeric transitions. [Timer](../../ui/timer) formats elapsed values supplied by the host. |
| Chart series, voice waveforms and terrain | [Charts](../../ui/chart), [recorder](../../ui/recorder) and [terrain](../../ui/terrain) own the geometry and motion that depend on their data. |

The [custom-pattern test](../../tests/architecture/custom_patterns_ratchet_test.go) counts literal font sizes, `time.Millisecond` selector references (one per occurrence, regardless of multiplier) and direct shadow calls in the packages it covers. A package's ceiling must match its current count. `internal/uishared` also requires an exact budget for each file and declaration. A new use needs its own approval even if another declaration drops a use. Record the code and purpose here when a component needs a new exception.
