package composer

import "github.com/egoist/mygo/ui"

// startAt and endAt are the opaque stops adjoining the edge fades.
func scrollEdgeGradient(opaque ui.Color, hasStart, hasEnd bool, startAt, endAt, angle float32) ui.LinearGradient {
	stops := make([]ui.GradientStop, 0, 4)
	if hasStart {
		stops = append(stops,
			ui.GradientStop{Color: ui.Transparent, At: 0},
			ui.GradientStop{Color: opaque, At: startAt},
		)
	} else {
		stops = append(stops, ui.GradientStop{Color: opaque, At: 0})
	}
	if hasEnd {
		stops = append(stops,
			ui.GradientStop{Color: opaque, At: endAt},
			ui.GradientStop{Color: ui.Transparent, At: 1},
		)
	} else {
		stops = append(stops, ui.GradientStop{Color: opaque, At: 1})
	}
	return ui.LinearGradient{Angle: angle, Stops: stops}
}
