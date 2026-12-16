# Particle ring

The standalone `ActivityIndicator-02` lives under **Feedback & Status → Activity Indicator**.
`Working-10` remains the compact working-bar composition.

`ParticleRing` (in the experimental `github.com/mira-lake/mila-ui/x/working`
package) is an independent circular point orbit with an open center. Packages
under `x/*` are experimental, are not covered by the stable `ui/*` v1
compatibility commitment, and may change as domain patterns evolve.
Its shape remains a ring in every phase. `Working-10` integrates it into the
Working bar; `ActivityIndicator-02` shows its full 144-DIP form. The sphere remains in
`Working-09` / `ActivityIndicator-01`.

Example imports for this page:

```go
import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/x/working"
)
```

In the view, `visible` and `paused` are boolean signals, and the host provides
`status` as a string signal. Pass a reactive `active` reader as the first
argument so the mounted figure keeps its pose; control reduced motion via
`theme.WithReducedMotion` or `motion.Adopt`.

```go
working.ParticleRing(func() bool {
	return visible.Get() && !paused.Get()
}, working.ParticleRingOptions{
	Size:  144,
	Phase: func() working.WorkingOrbPhase { return working.OrbThinking },
})
ui.Text(status).Role(ui.RoleStatus)
```

`ParticleRingOptions` aliases the shared [ParticleOrb](particle-orb.md) display
options. Size defaults to 144 DIP. The shorter laid-out edge controls the orbit
and dot size, with 48 points below 72 DIP and 256 from 72 DIP. The ring stays
circular with an open center as light flows around it. The renderer shares
immutable point sets and retains a pose and fixed projection buffer per mount.

While active, Working targets 0.70 rad/s, Thinking 1.05 rad/s, and Resting
0.16 rad/s. Pausing or withdrawing activity permission holds the pose and fades
the retained light over 300 ms. Reduced motion and inactive windows settle
immediately. Hidden and fully clipped rings stop requesting paints. A retained
ring skips gaps longer than 250 ms when it resumes.

This is a decorative alternative. Hosts provide actual state, status labels
and any observations. Idle visual rotation does not advance the demo's elapsed
or token readings.

Inside WorkingBar, quiet execution states, terminal snapshots and disconnection
stop rotation. A standalone ring with motion permission keeps its slow
Resting drift.

[Implementation](../../x/working)
