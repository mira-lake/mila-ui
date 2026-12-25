# Activity Terrain

ActivityTerrain shows a host-defined seven-day period as 168 hourly columns.
Drag to orbit, zoom, select an hour to fly closer, or move continuously to a
top-view heatmap. The public component renders through MyGo, with no WebView.

The examples use the `terrain` package and keep the week in `week`.

```go
import (
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/terrain"
)
```

## Adopt a snapshot

Keep one `ActivityTerrainState` per chart in each window. Call `Replace` on
the UI thread during setup or from an action. This setup fragment assumes
the enclosing function can return an error.

```go
var week terrain.ActivityTerrainState
days := [7]string{"Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"}
hours := []terrain.TerrainHour{
	{ID: "2026-09-14T10:00Z", Day: 0, Hour: 10, Value: 120},
	{ID: "2026-09-14T11:00Z", Day: 0, Hour: 11, Value: 0},
}
if err := week.Replace(days, hours); err != nil {
	return err
}
```

Each day needs a readable host label. Hours need unique nonempty IDs, unique
Day/Hour coordinates (0–6/0–23), and finite nonnegative values. Invalid input
rejects the complete snapshot, including when the total overflows `float64`.
Omitted coordinates are unknown and hatched. An explicit zero is known and low.
`Summary()` totals known hours only. `Hour(day, hour)` returns a copy and a known
flag. Equal positive peaks favor the earliest hour. A week with no positive
values has no peak record. Selection follows retained IDs and clears when the
selected ID is removed. Call `week.Clear()` on the UI thread to remove the
adopted week and clear `Selected`, returning the chart to its empty unavailable
state while preserving `TopView`. An empty state (no adopted week) is distinct
from `Replace(days, nil)`, which adopts a seven-day grid whose hours are all
unknown.

The host owns timezone aggregation and determines what each day/hour slot means,
including repeated or skipped civil hours. The component never interprets IDs
as timestamps, performs I/O, resolves late reads, or measures actual token usage.

## Render

Call `ActivityTerrain` inside the view. The host supplies `openHour(string)`.
A successful `Replace` publishes the week to the mounted chart. Editing the
`Days` or `Hours` arrays alone leaves the adopted week unchanged.

```go
terrain.ActivityTerrain(&week, terrain.ActivityTerrainOptions{
	Unit: prop.Str("sessions"), ShowSummary: true,
	OnSelect: func(hour terrain.TerrainHour) { openHour(hour.ID) },
}).Label("Weekly activity")
```

`Color` defaults to a theme-derived monochrome scale and tints the value scale
and legend when set. Use `LeadingControls`
to build metric choices beside the view switch in a `func()` callback.
`FormatValue` formats readouts and totals. `OnSelect` receives the original
hour. `ShowSummary` adds totals for known hours, peak-hour toggle buttons
and the busiest day. The summary moves below the plot when the container
is narrower than 880 DIP. The default `Height` is 420 DIP and drops to 280
when the width falls below 560 DIP.

Set `TopView` before mounting to start flat. **Reset view** restores the
preset in effect at mount, fits the whole week and clears the highlight and
selection. Changing the view or replacing data keeps that reset target.
In actions, use `week.SetTopView(top)` to change the camera preset and
`week.SetSelected(id)` to inspect an hour. An empty ID clears the selection.

Dynamic option fields (`Unit`, `Color`, `Loading`, `Error`) accept getter
functions directly. Disable via `.Disabled(...)` on the returned `ui.Element`
and control reduced motion via `theme.WithReducedMotion`.

`Selected` is a viewing intent, separate from the activity facts. Clicking a
known column or peak button flies to it and invokes `OnSelect` with the adopted
hour. Repeating the active fly target returns to the week. Updating measurements
for the same hours preserves the camera position. A changed week ends the
active flight and retains the selected hour if its ID still exists. Unknown
cells can be browsed but never dispatch an invented hour. Mode changes and
resets leave the data intact. Loading, failure and disabled states retain the snapshot
and block chart actions. The host supplies the error message and retry action.

## Native interaction and motion

- The stage has one native Tab stop. Left/right browse hours; up/down browse days.
  Home/End reach the first/last hour of the current day.
- Shift+arrows orbit; plus/minus zoom. Enter/Space activate the highlighted hour
  or the pinned hour when the pointer has left it. Activating the current fly
  target returns to the whole week. Escape returns to the whole week first,
  then clears viewing selection.
- Primary-button drag orbits with bounded pitch. Release velocity adds
  a short settling motion in the same direction. Horizontal dragging follows
  the grabbed terrain. Use the wheel or pinch to zoom. Precise touchpad
  scrolling moves the containing page unless you hold Ctrl to zoom.
- Hovering or browsing an hour emphasizes its day row and its hour column
  across all seven days, both axis labels and the active cap. A restrained
  theme-focus tint distinguishes this cross from the monochrome value scale;
  column heights and the ordering of their shades remain unchanged. The intersection
  receives the same tint once. Browsing changes no selection or activity facts.
- The readout fits its content and tries either side of the active hour column,
  then space above or below it. Axis labels stay inside the stage and yield to
  the projected readout and capsules. Flying to an hour keeps its annotations
  visible when the pointer leaves; another hover or keyboard browse can take
  precedence until returning to the pinned hour or the full week.
- Camera movement uses MyGo springs. Column waves are finite and stay paint-only
  when no hovered or focused readout needs a layout update. Idle or hidden
  drawings request no frames. System or instance reduced motion snaps the camera
  and heights.

The four gallery forms are weekly activity with metric switching, token usage,
top view, and missing/loading/error/zero states. Their data is synthetic.

## Implementation and source

`ui/terrain/state.go` validates snapshots and computes totals.
`ui/terrain/terrain.go` composes the controls and stage. The stage binds motion
in `stage.go`, handles native input in `input.go` and paints in `paint.go`.
`geometry.go` handles camera projection, visible box faces and picking. The same
projected visible faces are painted and picked, in reverse order for hit testing.
Text measurement and screen-space annotation placement live in
`ui/terrain/annotations.go`; they share bounded boxes for rendering and
label collision checks. Keyboard focus uses the native stage ring.
Accelerated drawing uses native MyGo rectangles with composed 3D transforms;
software drawing keeps the same faces through MyGo's polygon scan converter.
One bounded scene cache shares geometry between layout/picking and painting; settled hover
reuses it. Camera movement does not generate a new vector mask for every face.
Columns retain their ground footprint while heights change. Top view is the
same geometry seen from above.

## Complete application

The window owns the snapshot and viewing state. **Add activity** increments
Monday’s 10:00 value and publishes the updated week on the UI thread. Select
that hour to log its ID. The example starts no background workers.

```go
package main

import (
	"log"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/terrain"
)

func main() {
	mygo.App.WhenReady(func() {
		var state terrain.ActivityTerrainState
		days := [7]string{"Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"}
		hours := []terrain.TerrainHour{
			{ID: "mon-10", Day: 0, Hour: 10, Value: 12},
			{ID: "mon-11", Day: 0, Hour: 11, Value: 0},
		}
		publish := func() {
			if err := state.Replace(days, hours); err != nil {
				panic(err)
			}
		}
		publish()
		view := func() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16), s.Gap(12)).Children(func() {
				button.Button("Add activity", button.Options{}).OnClick(func() {
					hours[0].Value++
					publish()
				})
				terrain.ActivityTerrain(&state, terrain.ActivityTerrainOptions{
					Unit: prop.Str("sessions"), Height: 320,
					OnSelect: func(hour terrain.TerrainHour) { log.Print(hour.ID) },
				}).Label("Weekly activity")
			})
		}
		mygo.NewWindow(mygo.WindowOptions{
			Title: "Activity terrain", Width: 960, Height: 640,
			Content: ui.View(view),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```

[Implementation](../../ui/terrain)
