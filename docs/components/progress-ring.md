# Segmented progress ring

`ProgressRing-01` under **Feedback & Status → Progress Ring** renders a compact
circular progress indicator that lights discrete arc segments for small step
counts and switches to a continuous clockwise arc above the segment limit
(eight steps by default at 22 DIP and larger). `ExpandableCard-03` uses it as
its leading header indicator. `TodoList-01` uses it in both the compact
trigger button and the open popover header.

```go
package example

import (
	"github.com/mira-lake/mila-ui/ui/progressring"
	"github.com/mira-lake/mila-ui/ui/prop"
)

func PlanRing() {
	progressring.Ring(5, 3, progressring.Options{
		InProgress: func() int { return 1 },
		Size:       progressring.Large,
		Center:     prop.Str("3"),
		Label:      prop.Str("Plan progress"),
	})
}
```

For a live plan, pass signal getters (`total.Get`, `completed.Get`) directly as
the first two arguments to `progressring.Ring`, and bind `InProgress` and
`Center` to reactive readers. The ring clamps
`completed` to `total` and `InProgress` to the remaining steps. A positive
total exposes a meter with the completed count as its current value.

Preset diameters are `Small` (20 DIP), `Medium` (24 DIP), `Large` (28 DIP,
default when `Size` is zero) and `XLarge` (36 DIP); custom positive sizes clamp
to 16–64 DIP. `StrokeWidth` defaults to a proportional width and is capped at
one quarter of the diameter. The default colors use the theme's monochrome
`Progress` ramp. `Color` (`func() s.Color`) overrides the completed arc and tints
the active arc.

Discrete segments start from twelve o'clock and run clockwise with balanced
gaps so round caps never blur into dots:

- `Total <= 0`: draws an empty muted track (`RoleGroup`).
- `Total == 1`: draws one unbroken ring without a split notch.
- `2 <= Total <= MaxSegments` (default `8`, or `6` below 22 DIP): lights
  `InProgress` segments as the brighter, gently breathing focal tone, completed
  segments as a calm neutral gray, and remaining slots as subtle track
  segments.
- The ring switches to a continuous arc when `Total > MaxSegments` or when the
  resolved diameter and stroke width leave too little clearance between round
  caps. The arc shows `Completed / Total` and optional trailing `InProgress`
  progress.

`Center` renders optional centered tabular text (such as the completed count)
when the resolved diameter is at least 22 DIP. Value changes animate smoothly
over 180–200 ms, including a rolling center count. Active (`InProgress`) arcs
breathe gently between `Progress.Active` and `Progress.ActiveDim` while visible in
an active window (preserving contrast and prominence above `Progress.Complete`
throughout the cycle), glide smoothly from the current painted shade when a step
completes, and settle with zero idle frame scheduling when no active step remains
or the ring is offscreen, hidden, or in an inactive window. Reduced motion
(`theme.WithReducedMotion`, `motion.Adopt`, or the system preference) suppresses
breathing and jumps immediately to the current state.

[Implementation](../../ui/progressring)
