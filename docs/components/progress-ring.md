# Segmented progress ring

`ProgressRing-01` under **Feedback & Status → Progress Ring** renders a compact
circular progress indicator that lights discrete arc segments for small step
counts and automatically degrades to a continuous clockwise arc past eight
steps. `ExpandableCard-03` consumes it as its leading header indicator, and
`TodoList-01` consumes it in both the compact trigger button and the open
popover header.

```go
package example

import (
    "github.com/egoist/mygo/ui"
    "github.com/mira-lake/mila-ui/ui/progressring"
)

func PlanRing(c *ui.Context) {
    progressring.Ring(c, progressring.Options{
        Total:      5,
        Completed:  3,
        InProgress: 1,
        Size:       progressring.Large,
        Center:     "3",
    })
}
```

Preset diameters are `Small` (20 DIP), `Medium` (24 DIP), `Large` (28 DIP,
default when `Size` is zero) and `XLarge` (36 DIP); custom positive sizes clamp
to 16–64 DIP. `StrokeWidth` defaults to proportional width and `Color` defaults
to the theme's monochrome neutral `Progress` ramp.

Discrete segments start from twelve o'clock and run clockwise with balanced
gaps so round caps never blur into dots:

- `Total <= 0`: draws an empty muted track (`RoleGroup`).
- `Total == 1`: draws one unbroken ring without a split notch.
- `2 <= Total <= MaxSegments` (default `8`, or `6` below 22 DIP): lights
  `InProgress` segments as the brighter, gently breathing focal tone, completed
  segments as a calm settled neutral gray,
  and remaining slots as subtle track segments.
- The ring switches to a continuous arc when `Total > MaxSegments` or when the
  resolved diameter and stroke width leave too little clearance between round
  caps. The arc shows `Completed / Total` and optional trailing `InProgress`
  progress.

`Center` renders optional centered tabular text (such as the completed count)
when the resolved diameter is at least 22 DIP. Value changes animate smoothly
over 180–200 ms with numeric `ContentTransition`; active (`InProgress`) arcs
breathe gently between `Progress.Active` and `Progress.ActiveDim` while visible in
an active window (preserving contrast and prominence above `Progress.Complete`
throughout the cycle), glide smoothly from the current painted shade when a step
completes, and settle with zero idle frame scheduling when no active step remains
or the ring is offscreen, hidden, or in an inactive window. `ReduceMotion` or the
system preference suppresses breathing and jumps immediately to the current state.

[Implementation](../../ui/progressring)
