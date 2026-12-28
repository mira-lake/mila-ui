# Context occupancy reading standard

`ContextPercent` (in the experimental `github.com/mira-lake/mila-ui/x/contextmeter`
package) is the shared, unboxed percentage reading used by the basic
context panel, the advanced context window and the existing capacity-ring
entry. Packages under `x/*` are experimental, are not covered by the stable
`ui/*` v1 compatibility commitment, and may change as domain patterns evolve.
Find its interactive reference at **AI Ops & Setup → Context → Context-01** (`#components/Context-01`). Find design standards in the separate Design Foundations module.

Example imports for this page:

```go
import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/x/contextmeter"
	"github.com/mira-lake/mila-ui/ui/theme"
)
```

In a view, start with a host-supplied `initial` of type `contextmeter.ContextSnapshot`.
Publish new observations with `snapshot.Set(next)` on the UI thread. The two
readings and the companion label follow the same data and appearance.

```go
snapshot := ui.NewSignalFunc(initial, nil)
tokens := theme.TokensOf()
contextmeter.ContextPercent(snapshot.Get)

contextmeter.ContextPercent(snapshot.Get).Style(
	s.FontSize(func() float32 { return tokens.Get().Typography.Section }),
	s.FontWeight(s.Semibold),
)

ui.Text("Context").Style(s.TextColor(func() s.Color {
	return contextmeter.ContextPercentColor(tokens.Get(), snapshot.Get())
}))
```

`contextmeter.ContextPercent` takes a `func() contextmeter.ContextSnapshot` reader (such as a
signal getter). `contextmeter.ContextPercentColor(tok *theme.Tokens, v contextmeter.ContextSnapshot)`
takes resolved tokens and a concrete snapshot; pass `tokens.Get()` from
`theme.TokensOf()` inside reactive closures to track theme changes, or pass
`nil` to sample a non-reactive fallback snapshot of the active window's scoped
tokens (or default Light tokens outside a window).

`contextmeter.ContextRatio(v contextmeter.ContextSnapshot) (float64, bool)` returns the
unclamped `Used.Amount / Window.Amount` ratio (or `false` for unknown,
non-finite, or invalid amounts). `contextmeter.ContextRing(read func() contextmeter.ContextSnapshot)`
draws the companion decorative capacity ring with its fill clamped to one turn
(dashed neutral track for unknown capacity, continuous unfilled track for a
known zero); it owns no input or accessibility label, leaving semantics to the
containing control.

When a pending snapshot resolves to known zero usage, `ContextRing` replaces the dashed unknown track with an empty meter.

The reading and color functions use observed `Used.Amount / Window.Amount` from one snapshot.
They never sum categories, count loaded files or infer an unavailable total.
Amounts must be known, finite and nonnegative, with a positive window and a
finite percentage. Unknown or invalid input is a neutral dash, not zero.

| Observed occupancy | Shared theme role |
| --- | --- |
| Below 70%, including explicit zero | Success, a restrained green |
| 70% to below 90% | Warning, a restrained amber |
| 90% or above, including overflow | Danger, a restrained red |
| Unknown or invalid | `Status.Neutral.Text` |

These are Mila UI presentation bands. They do not change with a compaction
marker, select a model policy or execute work. Category colors continue to
identify content types. Color comes from the consuming window's Theme; no
global appearance or new card background is installed.

The default text uses one decimal place and tabular figures. A supplied
`ContextSnapshot.Percent` preserves host formatting for those same observations;
the host must keep it consistent with Used and Window. Bands always use full
numeric precision, not a parsed or rounded label. Above-window readings retain
their real percentage. A capacity ring saturates geometrically at the window
while its text still shows values above 100%, in the same high-occupancy tone.
The companion ring uses a dashed neutral track for unavailable readings and
a continuous unfilled track for a known zero.

Apply `s.FontSize` and `s.FontWeight` through the returned element's `Style`
method. The basic panel uses the same percentage size and weight open and
folded. The advanced window keeps the percentage secondary while open and gives
it more emphasis when folded.

Numeric content transitions use native MyGo behavior and settle without a
timer or persistent view loop. Inspection, folding and reading remain separate
from authoritative snapshot updates and business execution.


## Capacity entry and detail track

`Context-01` also contains `ContextCapacity`, the quiet ring/readout trigger
that opens the anchored capacity summary. Keep one `ContextCapacityState` on the
original host object, even while hidden. Initialize it with
`contextmeter.NewContextCapacityState(initial)` before mounting
`contextmeter.ContextCapacity(state, options)`. Passing a nil state returns an empty
`ui.Element{}`; wrap owner or structural option switches in `ui.DynamicOn`.

Call `state.Update(expected, next)` on the owning UI thread to publish a new
snapshot. Pass the current `ContextRef` as the expected value. The state rejects a
stale reference or a different program, session or window.
The host decides which source revisions and requests can publish.
Reading callbacks carry the exact displayed `ContextRef`; nil disables read
actions while leaving the summary available. Call `state.Dismiss()` to close the
open popover and retain the detail-expanded preference for the next opening.

`ContextCapacity` accepts `ContextCapacityOptions` to configure `Read`,
`OnCompact` (unified `pixelbutton.Button` quick-compact CTA aligned with
`Context-03` that closes the popover on click), `CompactDisabled` (`prop.Bool`),
`ReserveLabel` (`prop.Text`, naming the optional hatched `ContextSnapshot.Buffer`
reserve segment right-aligned on complete budgets and listed in the expanded
budget table), `Compact` (a 28-DIP ring-only icon trigger for dense toolbars),
and `Placement` (forwarded to `surface.PopoverWith`, such as
`surface.PlacementAboveEnd`). Compaction state
(`ContextSnapshot.Compaction`) and reserve buffer (`ContextSnapshot.Buffer`) live
on `ContextSnapshot`. The popover inherits the active `theme.Adopt` /
`theme.WithAppearance` scope, native `Element.Disabled`, and ambient reduced
motion (`theme.WithReducedMotion` / `motion.Adopt`). The trigger aligns naturally
inside centered rows and applies an active pressed surface fill while its
popover is open.

Hovering the compact ring shows the occupancy percentage beside the used
and total amounts, with a neutral track below. These values follow the live
snapshot and preserve host formatting. The preview closes when the summary
opens. During compaction the preview shows the current status instead.

The anchored popover uses a calm two-stage disclosure layout at a steady width:

- **Level 1 (initial open)**: An occupancy percentage in the shared semantic
  band, a compacting or over-window badge when applicable, and right-aligned
  `Used / Window` totals. Hovering a track segment shows its caption inline
  between the percentage and totals without moving the popover or its controls.
  The segmented track matches `Context-03` and pulses exact
  `Compaction.Targets` prefixes while running. The 28-DIP footer strip has compact
  tooltip icon buttons on the left (**Details** toggle and, when `Read != nil`
  and `snapshot.Readable`, a direct one-click **View full context** action)
  paired with the unified `pixelbutton.Button` (**Compact context** /
  **Summarizing…** with `Minimize2`, transient `Check` on completion, and
  `CircleAlert` on failure) on the right when `OnCompact` is supplied.
  Reopening the popover while compaction is running immediately reflects the
  active compacting state.
- **Level 2 (expanded details)**: An aligned breakdown table (color dot, name,
  right-aligned amount and share) with bidirectional hover/focus sync against
  the track, clickable readable categories when `Read != nil`, optional
  **Reserve** and **Available** budget rows (carrying the keyboard-accessible
  last-compaction receipt tooltip), and screen-reader status announcements.
- **Live compaction motion**: While compaction is running, the capacity ring
  renders a breathing halo and orbiting sweep when visible and active.
  Reduced motion (`theme.WithReducedMotion`, `motion.Adopt`, or system
  preference) makes the halo and sweep static. With motion enabled, a known
  reading outside the running state triggers a one-shot settle halo if clamped
  occupancy drops at least five percentage points from a known reading, or if
  it drops as compaction stops.

Host-formatted amounts and quality remain intact. Without a formatted Text,
amounts retain numeric precision, including fractions smaller than one.
Unknown or invalid amounts show a neutral dash. Component chrome follows the
active library locale, while category names and formatted amounts remain
host-owned.

`ContextCapacityTrack(snapshot.Get)` is also independently callable. It retains
an eight-DIP detail rail: known zero is empty, known overage saturates at Window
in the shared occupancy tone (`ContextPercentColor`), uncategorized usage uses
that same occupancy tone, and unavailable observations keep an empty rail plus
a specific unavailable notice. Over-window usage has one concrete notice, never
an ambiguous unknown fallback. Trustworthy comparable category estimates may
still be shown when Used is unknown and Window is known. Their common
denominator is Window; they are not stretched to the observed total. Invalid
comparable compositions retain `meter.CompositionTrack`'s (in `ui/meter`) strict fallback, rather
than being normalized to fit.

Transparent category colors use the shared `UsageColor` sequence. Expanded
category rows carry matching color marks and readable amounts. Adjacent segments
retain their measured proportions without adding hard gutters that erase small
amounts. No categories means no empty classification tail. The trigger exposes
its expanded state to assistive technology. Escape dismisses the popup and
returns focus from its controls to the trigger.
Categories with missing or duplicate IDs retain their values without a read
action. A category action requires a stable, nonempty ID unique in the snapshot.

`ContextSnapshot.CategoriesEstimated` distinguishes readable request estimates
from native occupancy for the related ContextUsage/ContextWindow compositions.
It never substitutes an estimated sum for this component's native Used/Window
percentage. See [independent readable composition](context-window.md#independent-readable-composition).

[Implementation](../../x/contextmeter)
