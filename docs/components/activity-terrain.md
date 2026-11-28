# Activity Terrain

ActivityTerrain shows a host-defined seven-day period as 168 hourly columns.
Drag to orbit, zoom, select an hour to fly closer, or move continuously to a
top-view heatmap. The public component renders through MyGo, with no WebView.

Example imports for this page (`terrain` is this library; the retained variable
below is named `chart` so it never shadows the package):

```go
import (
    "github.com/mira-lake/mila-ui/ui/terrain"
)
```

## Adopt a snapshot

Keep one `ActivityTerrainState` per chart/window. On its UI thread, outside
rendering, call `Replace(days [7]string, hours []TerrainHour) error`:

```go
var chart terrain.ActivityTerrainState
days := [7]string{"Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"}
hours := []terrain.TerrainHour{
    {ID: "2026-09-14T10:00Z", Day: 0, Hour: 10, Value: 120},
    {ID: "2026-09-14T11:00Z", Day: 0, Hour: 11, Value: 0},
}
if err := chart.Replace(days, hours); err != nil {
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
selected ID is removed.

The host owns timezone aggregation and determines what each day/hour slot means,
including repeated or skipped civil hours. The component never interprets IDs
as timestamps, performs I/O, resolves late reads, or measures actual token usage.

## Render

```go
terrain.ActivityTerrain(c, &chart, terrain.ActivityTerrainOptions{
    Label: "Weekly activity", Unit: "sessions", ShowSummary: true,
    OnSelect: func(hour terrain.TerrainHour) { openHour(hour.ID) },
})
```

`Color` defaults to a theme-derived monochrome scale. `LeadingControls` optionally
composes host-owned metric choices beside the native view switch. `FormatValue` formats readouts and totals;
the callback still receives the original value. `ShowSummary` adds known-only
totals, peak-hour toggle buttons and busiest-day information. It moves below the
plot in containers below 880 DIP. `Height` defaults to 420 DIP, or 280 below
560 DIP. Set `TopView` on the state to start flat or change the view externally.

`Selected` is a viewing intent, separate from the activity facts. Clicking a
known column or peak button flies to it and invokes `OnSelect` with the adopted
hour. Repeating the active fly target returns to the week. Unknown cells can be
browsed but never dispatch an invented hour. Mode changes and resets affect
presentation, not data. Loading, failure and disabled states retain the snapshot
and block chart actions; the host supplies `Error` and retry behavior.

## Native interaction and motion

- The stage has one native Tab stop. Left/right browse hours; up/down browse days.
  Home/End reach the first/last hour of the current day.
- Shift+arrows orbit; plus/minus zoom. Enter/Space activate the highlighted hour
  or the pinned hour when the pointer has left it. Activating the current fly
  target returns to the whole week. Escape returns to the whole week first,
  then clears viewing selection.
- Primary-button drag orbits with bounded pitch; native release velocity adds
  a short settling motion in the same direction. Horizontal dragging follows
  the grabbed terrain. Wheel and native pinch zoom. Precise vertical
  touchpad scrolling passes to the containing page.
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

State validation and totals live in `ui/terrain/state.go`; component
composition, native input and painting in `ui/terrain/terrain.go`; camera projection,
visible box faces and picking in `ui/terrain/geometry.go`. The same
projected visible faces are painted and picked, in reverse order for hit testing.
Text measurement and screen-space annotation placement live in
`ui/terrain/annotations.go`; they share bounded boxes for rendering and
label collision checks. Keyboard focus uses the native stage ring.
Accelerated drawing uses native MyGo rectangles with composed 3D transforms;
software drawing keeps the same faces through MyGo's polygon scan converter.
One bounded scene cache shares geometry between layout/picking and painting; settled hover
reuses it. Camera movement does not generate a new vector mask for every face.
Columns retain their ground footprint while heights change. Top view is the
same geometry seen from above, not a replacement chart.

## Complete application

The window owns the snapshot and viewing state. Updating observations happens
in an action on the UI thread. Closing the window releases this owner; this
example has no host workers to cancel. Both verification tracks compile it as
an external consumer.

```go
package main

import (
	"log"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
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
		mygo.NewWindow(mygo.WindowOptions{
			Title: "Activity terrain", Width: 960, Height: 640,
			Content: ui.View(func(c *ui.Context) {
				ui.Column(c).Fill().Padding(16).Gap(12).Children(func() {
					ui.Button(c, "Add activity").OnClick(func() { hours[0].Value++; publish() })
					terrain.ActivityTerrain(c.Key("week"), &state, terrain.ActivityTerrainOptions{
						Label: "Weekly activity", Unit: "sessions", Height: 320,
						OnSelect: func(hour terrain.TerrainHour) { log.Print(hour.ID) },
					})
				})
			}),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```

[Implementation](../../ui/terrain)
