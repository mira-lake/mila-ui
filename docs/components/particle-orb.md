# Particle sphere

`ParticleOrb` (in the experimental `github.com/mira-lake/mila-ui/x/working`
package) retains a round sphere in every phase. Packages under `x/*` are
experimental, are not covered by the stable `ui/*` v1 compatibility commitment,
and may change as domain patterns evolve. `Working-09` shows its
28-DIP compact bar; `ActivityIndicator-01` shows the standalone 144-DIP form under
**Feedback & Status → Activity Indicator**. The independently
selectable [particle ring](particle-ring.md) is `Working-10` / `ActivityIndicator-02`.

Example imports for this page:

```go
import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/x/working"
)
```

In the view, `visible` and `paused` are boolean signals, and the host provides
`status` as a string signal. Pass a reactive `active` reader as the first
argument so the mounted figure keeps its pose; control reduced motion via
`theme.WithReducedMotion` or `motion.Adopt`.

```go
ui.Column().Style(s.Align(s.Center), s.Gap(14)).Children(func() {
	working.ParticleOrb(func() bool {
		return visible.Get() && !paused.Get()
	}, working.ParticleOrbOptions{
		Size:  144,
		Phase: func() working.WorkingOrbPhase { return working.OrbResting },
	})
	ui.Text(status).Role(ui.RoleStatus)
})
```

Size is the requested square edge in DIP and defaults to 144. The shorter
laid-out edge determines the painted diameter and point density. Below 72 DIP
the renderer uses 48 points, and larger sizes use 256. The circular shell and
depth-scaled points fit inside the layout box, including at small sizes.
Orthographic projection preserves the same round silhouette in each phase.

`OrbResting` holds its pose and stops animation. `OrbWorking` accelerates
smoothly toward the size-aware Working rate (2.8 radians/second at 28 DIP).
The entire sphere follows the sheen dot's eased two-second breathing curve,
shifting together from neutral gray toward the theme accent (blue by default).
Depth shading remains visible. Compact points emphasize this shared color and
brightness; larger foreground points also retain a fine contour and glint.
Point positions, sizes and the circular silhouette do not pulse.

A host can map its silent/working status directly to `OrbResting`/`OrbWorking`,
with Active supplied as visual motion permission. `OrbThinking` remains
available for hosts with that fact and adds a surface highlight at the thinking
rotation speed. `OrbPaused` stops and dims. Switching `Active` from true to
false stops rotation immediately and the afterglow continues requesting paint
frames through its 300ms fade. Reduced motion, inactive windows, hidden nodes
and a sphere fully outside the visible rectangle stop frame requests.
After a paint gap over 250ms, motion resumes from the held pose. The independent
ring retains its own slower motion profile.

The component is decorative and accessibility-hidden; the caller supplies an
adjacent truthful status label. It does not collect audio or execute tasks.
Two immutable Fibonacci point sets are initialized once; each instance retains
angle, speed, light and a fixed 256-element projection buffer. Paint rotates
and projects points, depth-sorts and fills native circles. No per-frame point
set, image asset, external drawing dependency or goroutine is needed.
Directory thumbnails are still 72-DIP excerpts.

The sphere and ring use compact point fields with phase-specific speed and lighting.

## Size and phase motion

At 28 DIP, Working targets 2.8 rad/s and Thinking 1.6 rad/s. Thinking narrows
the highlight and gives it a concentrated glint, retaining the fixed round shell
and gray/accent breathing. At 144 DIP speeds scale to 30% of the compact rate
and the large-area breathing amplitude to 45%; intermediate sizes interpolate.
A quiet transition also holds the breath phase at its current position during
the fade. On re-entry the sphere starts from the displayed light and resumes
the held rotation and breathing phases. Breath strength and paused dimming
return to their running levels within 300ms of motion. Reduced motion and
inactive windows settle immediately. Independent rings keep their existing idle
drift, while rings inside WorkingBar stop in quiet execution states.

[Implementation](../../x/working)
