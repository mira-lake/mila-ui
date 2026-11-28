# Gauge

Gauge presents one measured value within a known range as a complete clockwise
ring. It is a meter for occupancy, capacity or a sensor reading. Task completion
belongs to a progress indicator; unavailable work belongs to a status indicator.

Example imports for this page:

```go
import (
    "github.com/mira-lake/mila-ui/ui/gauge"
)
```

```go
gauge.Gauge(c, gauge.Options{
    Label: "Context usage", Value: usedTokens, Max: contextLimit,
    Compact: true, Decimals: 1,
    Thresholds: []gauge.GaugeThreshold{
        {From: 0, Tone: gauge.GaugeSuccess, Label: "Available"},
        {From: .7 * contextLimit, Tone: gauge.GaugeWarning, Label: "Nearly full"},
        {From: .9 * contextLimit, Tone: gauge.GaugeDanger, Label: "Critical"},
    },
})
```

The caller supplies localized `Label`, optional `Detail`, values and thresholds.
Bounds default to 0..100 when both are zero. Explicit bounds must be finite,
increasing, and have a finite difference. Values outside them clamp to the range;
nonfinite values, invalid bounds or `Unknown` display a dash and neutral track,
with a named unavailable state instead of a false numerical meter. Zero is valid.

Empty `Unit` displays normalized percent. A nonempty unit shows original units
(for example `Min: -20, Max: 120, Value: 36, Unit: "°C"`). `Decimals` is 0..2.
`Size` defaults to 144 DIPs and is bounded to 80..240; compact mode instead uses
an 18-DIP ring with inline tabular figures and stable range-based width. Compose
compact mode with host labels and exact quantities, rather than hiding the only
name in a tooltip. Keep long band labels short enough for their chosen layout.

`Tone` is accent by default; success, warning and danger use theme semantic
colors. `Thresholds` use original units, not normalized percentages. The highest
finite `From` reached wins, independent of input order; equal starts use the last
entry. Supply meaningful labels whenever color communicates a state. Full and
compact presentations both show that active label beside the animated readout.

Give each measurement a stable Context key. Native element-local animation
starts on the first paint and settles in 700ms without overshoot. Updates start
from the currently displayed fraction, including decreases and rapid retargets.
The ring, tabular readout and band use that same fraction. At rest the readout
and band use the exact clamped value supplied by the caller. No timer, worker or
host-value mutation is involved; animation stops requesting frames at rest.
Hidden/clipped drawing does not schedule its own loop; elapsed animations settle
when painted again. System reduced motion and `ReduceMotion` land immediately.
Replay in the gallery is an explicit demo action that creates a new dial identity.

Available readings expose `RoleMeter` with the current numeric value and range.
Unavailable readings expose `RoleGroup` with the supplied label, detail as its
accessible description, and a localized unavailable value.

`Gauge-01..05` demonstrate the ring, labelled thresholds, custom range, compact
reading and unavailable data. Clear the availability checkbox in `Gauge-05` to
see the measured zero. For context occupancy with exact token counts and
inspection, see the [capacity entry](context-percent.md#capacity-entry-and-detail-track).

[Implementation](../../ui/gauge)
