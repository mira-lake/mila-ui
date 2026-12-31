# Working bar

`Bar` (in the experimental `github.com/mira-lake/mila-ui/x/working` package)
presents a host-supplied activity label with a decorative mark and
optional current-round observations. Packages under `x/*` are experimental, are
not covered by the stable `ui/*` v1 compatibility commitment, and may change as
domain patterns evolve. **AI Conversation → Working State** starts with
the live visual state directory `Working-01`. The lifecycle example
`Working-02` includes round controls, readings and details. The next eight
examples (`Working-03`–`Working-10`) show the sheen dot, moon phases,
starburst, color dots, five-line mark, fluid orb, particle orb and particle
ring. The round-ending metrics footer is `Working-11`.
The standalone `ParticleOrb-01` sphere and `ParticleRing-01` ring
live under **Feedback & Status → Activity Indicator**.

Example imports for this page:

```go
import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/x/working"
)
```

Working-02 separates execution, connection and round controls.
Readers can select any of the eight activity marks. Measurement values and
round identity survive appearance changes. The other eight pages demonstrate the mark and state text without metrics. Every bar
supports Working / Thinking / Waiting / Completed and reduced motion. Advanced
metric options sit in the collapsed Data settings below the primary controls.

Set `Docked` to seat a 32-DIP bar flush above a composer. The optional
`Trailing` slot renders host controls at the end of the same bar, including
when there are no round metrics. Keep collapsible controls mounted. As the
last control closes, the separator and spacing shrink with it. A zero-width
slot leaves the same room as omitting `Trailing`.
Wrap owner-bound controls inside `Trailing`
with `ui.DynamicOn` when switching to a different owner. Set `Minimal: true` for a frameless 28-DIP
single-line CLI-style status strip (no background surface, border, metrics,
Details button, or Trailing controls) that still reserves one row above the
composer so streaming content is never covered. Set `HideActivity: true` to
omit the leading decorative mark in either Minimal or standard layouts.

Use one set of signals per session and window. Here `hasObservation`,
`running`, `connected` and `active` are boolean signals and `status` is a
string signal. `ui.Show` mounts the bar only while an observation exists.
The data function reads subsequent updates in place.

```go
ui.Show(hasObservation, func() {
	working.Bar(func() working.BarData {
		return working.BarData{
			Visible:         true,
			Status:          status.Get(),
			Disconnected:    !connected.Get(),
			AnimateActivity: running.Get() && connected.Get() && active.Get(),
		}
	}, working.BarOptions{})
})
```

The zero value of `Activity` selects the moving sheen dot. The next three
variants show shaded lunar phases with procedural maria relief, a centered
warm starburst and color-cycling dot frames. Use `ActivityRaster` for the
five-line mark, `ActivityOrb` for pearl-like folds, `ActivityParticles` for a
point sphere or `ActivityParticleRing` for a circular orbit. The
[activity variants](../../x/working/activity.go) do not select
a provider or infer execution. `Activity` exposes the same 28-DIP-wide
decorative mark (28 DIP high for `ActivityOrb`, `ActivityParticles` and `ActivityParticleRing`, 20 for the other variants) for a composition with its own truthful status label.

## Sheen dot

The dot has a fixed 8-DIP contour. A quiet highlight travels from upper-left
to lower-right and back as the center clears toward a hollow pose. Inside `Bar`, the dot phase-locks to the same shared paint clock as the status-text wave (`2.2` seconds for `Working`, `2.85` seconds for explicit `Thinking`) so the pulse relays from the dot peak into the word and trailing dots; standalone `Activity` retains its two-second shared cycle.
The outer size and position remain fixed. The active status label uses the word
wave described below; readings remain steady and the dot keeps its own internal
material. The standalone dot mixes the info mark color with primary text ink.

Native radial gradients are clipped to the circle. There is no outer glow,
shadow, particle layer or per-frame SVG generation. Paused, reduced-motion,
unfocused and hidden markers stop requesting animation frames. The static
pose is a filled dot with a restrained highlight.

`Working-03` shows the dot. `Working-04` renders a theme-aware shaded lunar
sphere cycling smoothly across 64 pre-baked phase frames over 3.2 seconds
and resting on the full moon when inactive. `Working-05` and `Working-06`
show the starburst and color dots. `Working-07` shows `ActivityRaster`.

## Fluid and static orb

`Working-08` presents Working / Thinking / Waiting for reply / Completed.
Generic resting and resumable-pause materials remain available.
The sheen dot and five-line mark remain separate examples.

```go
working.Bar(func() working.BarData {
	return working.BarData{
		Visible:         true,
		Status:          "Thinking",
		OrbPhase:        working.OrbThinking,
		Disconnected:    !connected.Get(),
		AnimateActivity: running.Get() && connected.Get(),
	}
}, working.BarOptions{
	Activity: working.ActivityOrb,
})
```

The orb has a fixed 20-DIP core inside a 28×28 marker slot. Two
curved, counter-flowing ribbons sit inside a pearl/graphite body, a stationary
soft reflection and a fine rim. The silhouette remains fixed while the active
status label carries a quiet word wave. Readings remain steady. The body layers
are clipped inside the core.
A soft 28-DIP ambient halo supports the sphere; active phases add two fine
concentric contours with counterposed conic highlights. Their radii remain
fixed while the light turns around them, sharing the retained paint pose.
The theme-derived ink reads as soft light on dark surfaces and soft gray on
light surfaces. Resting retains only ambient haze; paused dims it further.
The neutral palette adapts to the native theme. Broad light folds and a darker
inner eddy preserve contrast at its normal size; the stationary reflection stays
subdued so it does not wash out the moving material.

`OrbWorking` opens the folds and flows at 46 degrees per second; `OrbThinking`
contracts and slows toward 24 degrees per second. Active phase changes ease
from the retained pose over roughly half a second. Host value updates do not
restart rotation. `OrbResting` retains a glossy held pose; `OrbPaused` lowers
its luster to a matte finish. Both are static even if `AnimateActivity` is true.
These are presentation choices, not execution states inferred by the library.

Each mounted marker retains its pose, speed and last paint time.
The paint binding cancels scheduled updates when the marker leaves view. Two immutable fold paths and two even-odd circle contours are
initialized once and transformed by the native painter, without per-frame SVG
parsing. Reduced-motion, inactive, hidden and fully clipped markers stop requesting
frames. A partly visible marker keeps moving. Returning from an observed
fully clipped frame or a long paint gap resumes from the held pose.
Set a truthful status label separately.

## Particle alternative

`Working-09` uses `ActivityParticles`: 48 native points in a 28×28 slot. The
sphere stays round. Silent (`OrbResting`) holds its pose; Working accelerates
and breathes as a whole between gray and the theme accent. `ParticleOrb-01` shows
the same design at 144 DIP through [ParticleOrb](particle-orb.md).
`Working-10` / `ParticleRing-01` retain the [independent circular ring](particle-ring.md).
All working-bar presentations share the same active/quiet face and status-text motion.
The dot and fluid orb remain available.

For the particle sphere, map silent/working host facts to `OrbResting`/
`OrbWorking`; `AnimateActivity` grants motion permission while working. The
standalone ring may retain slow idle rotation. The host measurement clock
remains separate. Explicit pause, terminal snapshots and reduced motion stop
motion.

## Layout and observations

The bar reserves 28 DIP when minimal, otherwise 32 DIP when docked or 36 DIP by default, even when hidden. The default face uses a 1-DIP border, the theme's card radius and 10-DIP horizontal padding.
Active phases use the info border, primary text and a hairline top sheen in dark mode.
Waiting, completed, stopped, paused and ready observations use the neutral border
and secondary text. Failure uses danger ink and border, and disconnection uses
warning ink and border. The default dot follows the bar's semantic ink.
Explicit execution facts determine the face independently of animation permission. Native 300ms transitions crossfade surface and border colors smoothly across states. The border remains steady during continuous work. Reduced motion and inactive windows settle immediately.
The marker, label, readings region and fixed detail action stay on one line.
Status text expands naturally to its label width without a fixed 112/180-DIP cap and retains leading priority on narrow bars. Inside `Bar`, readings align to the right beside the fixed quiet `Details` button (separated by a 1-DIP hairline vertical divider whenever at least one reading fits) without horizontal scrolling: overflowing metric groups yield whole in order (`3 → 2 → 1 → 0`) while `Details` keeps the complete snapshot reachable (with optional `Metric.Group` section headers in the popover). Standalone `MetricStrip` retains horizontal scrolling. Reading values sit in subdued secondary regular weight (`400`) below the primary status label, unknown placeholders and units recede in muted caption ink, and the idle `Details` button rests in muted caption weight (`400`) before brightening on hover, press or open. The host owns the surrounding working area and actions; do not put a second editor or execution queue in this bar.

### Metrics ownership and exact values

With no metrics the bar presents its marker, label and any trailing controls. For current-round readings and a fixed detail button, set
`BarData.Slot` to `Snapshot.Ref`. Use a distinct `MetricsRef.Window`
for each open window. A mismatch leaves the reserved slot empty. An explicitly empty `IDs` hides summary fields
while keeping Details for an available snapshot. `DetailIDs` independently
selects the visible detail rows in caller order. Sections follow the first
listed row for each `Metric.Group`, and each section follows the row order.
With nil `DetailIDs`, `Bar` shows every available reading in snapshot order, while `RoundMetrics` uses its structured sections.
With an empty slice, Details keeps the available round information and omits
the reading sections. Missing values remain missing;
the component does not generate elapsed time, token counts, percentages or speed.

With nil `IDs`, WorkingBar selects `elapsed`, `total`, `speed` in order.
RoundMetrics selects `model`, `thinking`, `elapsed`, `total`, `speed`, `hit`.
Standalone `working.MetricStrip` applies no default IDs—pass explicit
`MetricStripOptions.IDs` (for example `[]string{working.MetricIDElapsed, working.MetricIDTotal, working.MetricIDSpeed}`), because a nil or empty slice renders empty.
`OnSettings(ref, location)` receives the snapshot reference and either `"working"` (WorkingBar) or `"round"` (RoundMetrics).
Details headings format explicit positive integer `MetricsRef.Round` ordinals as numbered rounds and fall back to the localized current-turn label (`This turn`) for opaque, blank, or overlong identifiers while keeping exact `MetricsRef` matching, terminal gating, and `OnSettings` identity unchanged.

For new callers, supply explicit `Execution` and independent `Disconnected`
facts. Explicit execution selects the phase and running state independently of `AnimateActivity`. Waiting retains the
current task; a real resumable suspension can use ExecutionPaused. After a
confirmed ending keep Visible=true with the original terminal snapshot and
its Completed, Stopped or Failed result. An interrupted connection freezes
presentation without modifying the execution or snapshot. Before any observation exists the host can omit WorkingBar;
Visible=false intentionally retains the public component's reserved geometry. Reduced motion (`theme.WithReducedMotion`, `motion.Adopt`, or the native preference), an inactive
window, an ending snapshot and invisible content stop activity motion. Hidden
content has no detail focus target and closes its popover. An ordinary value
update retains the original ref, detail disclosure and metric scroll state.

Motion uses the painter's shared clock and cancellable repaint requests. Updating a number does not restart a per-label clock.
The bar applies a micro-hop wave to the active status
label in every activity variant, flowing directly into three trailing dots
separated by a comfortable 3-DIP lead space and phase-locked to the default
dot clock. Every wave travels at the same crisp physical speed (500ms hop, 90ms per glyph
up to 720ms word span) and then rests quietly until the shared breath restarts:
`Working` launches every 2.2 seconds (lifting up to 1.75 DIP, 82%–100% opacity),
while explicit `Thinking` launches on a calmer 2.85-second breathing cycle
(lifting up to 1.30 DIP, 85%–100% opacity).
Three baseline-anchored trailing dots (decorative when absent, or animating
caller-supplied trailing `...` without duplicating them) rest quietly in muted
gray and brighten sequentially to crisp primary ink as the wave passes through
them. Readings stay steady. No model execution or collection service is
included.

## Simulated gallery readings

`Working-02` updates its in-memory observation once a second
by default: elapsed time and output/total/reasoning tokens increase, while an
eight-step rate sequence varies the displayed output speed. The detail popover
uses the same observation, original ref and exact values as the compact strip.
The module showcase has independent demo clocks; directory thumbnails stay static.

Use the automatic-update checkbox to freeze readings or reset the example to
its seed. Pausing, disconnecting, idling, changing pages, an inactive/hidden
window or closing the gallery stops the clock. Returning resumes from retained
values without counting hidden or paused time. Reduced motion affects decoration
only and does not stop data updates. No goroutine, service, collector or model
execution is started. This clock belongs to the demo host, not `Bar`.
Usage code shows the initial observation and host update seam; ticking readings
do not regenerate the code block or restart activity motion.

Bar controls use Working / Thinking / Waiting for reply / Completed. Working-02
also demonstrates confirmed Stopped and Failed outcomes, an independent
connection choice, and separate empty/new-round controls. Reconnecting keeps
the last execution and same-round observation. Starting a new round clears the
simulated clock and adopts a new reference. Standalone figures retain a Ready
material; the generic OrbPaused phase remains available for real suspension.

## Execution and status-text motion

Use explicit `Execution` and independent `Disconnected` observations for new
consumers; [state definitions](working-state.md) describe their meaning. Set `AnimateActivity` to permit continuous motion while working or thinking. Waiting uses a resting phase. The state gates movement; stopping holds the pose immediately,
then light, halo and glyph highlights fade for about 300ms. Reduced motion,
inactive windows and hidden drawings settle immediately. The 300ms
face/border transition remains.

With metrics, the status slot uses the natural label width plus trailing
dots while active. Whole metric groups disappear before the status truncates.
The Details action stays fixed. Without metrics the status fills the remaining width. While active, graphemes ride a fixed-speed micro-hop wave (`500ms` per hop,
`90ms` per glyph) launched by the shared dot breathing clock so the
hop never slows into floaty hang-time: `Working` restarts every `2.2` seconds
(`-1.75 DIP`, 82%–100% opacity), while explicit `ExecutionThinking` rests longer
between waves on a `2.85`-second breathing cycle (`-1.30 DIP`, 85%–100%
opacity). Separated by a 3-DIP lead space and anchored to the word's first-line
baseline, three muted-gray decorative dots stay visible while active and
brighten sequentially (`28%→100%` for Working, `26%→92%` for Thinking) in the
same wave without altering the authoritative accessible label; when work stops
they fade away smoothly. A real host-supplied label change moves the old word
and any displayed decorative dots up by 3 DIP while fading and softening them
over 64ms. At one fifth of full ink, the same slot switches to the new word,
which brightens over 64ms. New graphemes spring in from 4.5 DIP below with a
subtle overshoot. Each spring settles over 260ms, staggered by up to 20ms per grapheme
and at most 100ms in total.
Initial labels appear immediately; metrics updates do not replay the transition.
No decorative word rotation, simulated progress or automatic completion is generated.

Native shaping and grapheme boundaries keep CJK, combining marks, emoji and
ligatures intact, and custom paint is explicitly clipped horizontally while
preserving vertical motion. The accessible status adopts the new label
immediately while the slot paints one word at a time. A rapid
change retains at most one outgoing word. The outgoing display keeps the same
native single-line ellipsis and layout direction as the current label.
A fully clipped status skips its wave and settles its word transition.
Reduced motion, an inactive window or disconnection also settles glyphs
immediately.

The status uses the body size (14 DIP by default, weight 500) while metric labels sit at
12 DIP muted and metric values step down to 12 DIP regular secondary ink so
status clearly leads the bar; common elapsed, total and speed formats reserve
width for the whole group. The label, value and unit stay close together, with
spare digit width after the unit. The label and the first digit stay anchored
as the value grows. Inside `Bar`, readings yield whole
groups beside the fixed Details action. The details popover keeps its aligned
values clear of the native scrollbar in either layout direction.

See [Status Indicator](status-indicator.md), [Activity Indicator](particle-orb.md), and [Session Status](session-status.md) for the distinct task, activity, and session status controls.

## Round metrics footer (`RoundMetrics`)

`RoundMetrics` (`Working-11`) renders a 36-DIP footer at rest after a terminal round (`Snapshot.Terminal && Slot == Snapshot.Ref`). A 1-DIP hairline separates it from the round. On narrow rows, the footer prioritizes flagged readings and keeps the complete snapshot available in Details.

Build `button.ExpandingIconButton` and `button.CopyButton` with `ExpandLabel` synchronously in `MetricsOptions.Actions`. Hover and keyboard focus reveal labels over the readings. Copy feedback uses the same surface. The readings, footer height, and click targets stay fixed, with or without a translation toggle. If a full label cannot fit before Details, a tooltip shows it.

Buttons with `Style.Selected` reserve layout space for their labels. These buttons and custom actions that grow in width can still move readings to a second line. Controls mounted later by a conditional branch miss registration. The footer infers expansion from width changes on hover or focus only when no registered buttons remain. A delayed control in a fixed-width slot can overlap readings.

Each `Metric` supports optional `Tone` (`MetricToneDefault`, `MetricToneWarning`, `MetricToneDanger`, `MetricTonePositive`) and `AlertNote`:

- `Tone` applies only to `Known` readings; unknown readings (`Known == false`) remain quiet.
- `MetricToneWarning` and `MetricToneDanger` render as semantic pills with an alert icon, add a subtle corner dot to the details trigger, and stay prioritized in narrow containers (e.g. 390 DIP).

For summary defaults and settings callbacks, see [Metrics ownership and exact values](#metrics-ownership-and-exact-values).

With nil `DetailIDs`, the footer places readings by `Metric.ID`:

| Section | IDs |
| --- | --- |
| Header subtitle | `model`, `thinking` |
| Hero readings | `total`, `elapsed`, `speed` |
| Token breakdown | `input` with indented `read`, `write`; `output` with indented `reasoning` |
| Cache-hit bar | `hit` |
| Trailing rows | Every reading not placed above |

Any non-nil `DetailIDs` uses the plain grouped layout. An empty non-nil slice shows no readings.

[Implementation](../../x/working)
