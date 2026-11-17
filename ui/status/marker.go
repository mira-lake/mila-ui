package status

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/spinner"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// TaskMarkerSize is the shared task mark diameter in device-independent pixels.
const TaskMarkerSize float32 = 16

// TaskMarkerOptions supplies a decorative task phase. Text optionally numbers
// waiting/unknown steps; Icon optionally decorates waiting/completed steps.
// Running and failure always retain their distinct symbols. The host owns State.
type TaskMarkerOptions struct {
	State        StatusState
	Text         string
	Icon         *ui.SVG
	ReduceMotion bool
}

// TaskMarker builds the shared 16-DIP monochrome task marker: a waiting ring,
// arc-glow spinner or filled completion check. Failure uses the theme's danger
// cross; unknown uses a neutral minus. It is decorative; its owning row supplies
// accessible task/state text. A stable Context key preserves the done reveal.
// Reduced motion slows the shared spinner and skips the completion transition.
func TaskMarker(c *ui.Context, o TaskMarkerOptions) ui.Element {
	ink := c.Theme().Text
	marker := ui.Box(c).Size(TaskMarkerSize, TaskMarkerSize).Shrink(0).Radius(8).Center().AccessHidden(true)
	reduced := o.ReduceMotion || c.Preferences().ReduceMotion
	previous := ui.Local(marker, "previous-status", func() StatusState { return o.State })
	progress := float32(1)
	if o.State == StatusDone {
		if *previous != StatusDone {
			marker.Jump("check", 0)
		}
		if reduced {
			marker.Jump("check", 1)
		} else {
			progress = marker.AnimateTo("check", 1, ui.Animation{Duration: 180 * time.Millisecond})
		}
		marker.Background(ink)
		paper := theme.OverlaySurfaceColor(c.Theme())
		if o.Icon != nil {
			marker.Children(func() { ui.Icon(c, o.Icon).Size(12, 12).TextColor(paper) })
		} else {
			marker.DrawOver(func(p *ui.Painter, r ui.Rect) {
				// Trace the same two-segment check used by the Todo list.
				points := [3][2]float32{{r.X + 4, r.Y + 8}, {r.X + 7, r.Y + 11}, {r.X + 12, r.Y + 5}}
				if progress < .36 {
					points[1] = [2]float32{points[0][0] + 3*progress/.36, points[0][1] + 3*progress/.36}
					p.StrokePolyline(points[:2], 1.6, paper)
				} else {
					part := (progress - .36) / .64
					points[2] = [2]float32{points[1][0] + 5*part, points[1][1] - 6*part}
					p.StrokePolyline(points[:], 1.6, paper)
				}
			})
		}
	} else if o.State == StatusRunning {
		marker.Children(func() {
			spinner.Spinner(c, spinner.Options{Size: spinner.Small, Color: ink, ReduceMotion: reduced}).AccessHidden(true)
		})
	} else if o.State == StatusFailed {
		marker.Background(c.Theme().Danger.Alpha(.12)).Children(func() {
			ui.Icon(c, icons.X()).Size(12, 12).TextColor(c.Theme().Danger)
		})
	} else {
		marker.Border(1.25, ink.Alpha(.3)).Children(func() {
			if o.Icon != nil && o.State == StatusPending {
				ui.Icon(c, o.Icon).Size(12, 12).TextColor(c.Theme().TextMuted)
			} else if o.Text != "" {
				ui.Text(c, o.Text).FontSize(theme.FontCaption).FontWeight(500).FontFeatures("tnum").TextColor(c.Theme().TextMuted)
			} else if o.State != StatusPending {
				ui.Icon(c, icons.Minus()).Size(10, 10).TextColor(c.Theme().TextMuted)
			}
		})
	}
	*previous = o.State
	return marker
}
