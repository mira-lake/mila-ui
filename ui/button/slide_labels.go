package button

import (
	"math"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func resolveSlideLabels(c *ui.Context, o SlideConfirmOptions, keyMode bool) (armedLabel, confirmedLabel, busyLabel string) {
	if keyMode {
		armedLabel = o.KeyArmedLabel
		if armedLabel == "" {
			armedLabel = i18n.Text(c, "slideConfirmKeyArmed", nil)
		}
	} else {
		armedLabel = o.ArmedLabel
		if armedLabel == "" {
			armedLabel = i18n.Text(c, "slideConfirmArmed", nil)
		}
	}
	confirmedLabel = o.ConfirmedLabel
	if confirmedLabel == "" {
		confirmedLabel = i18n.Text(c, "slideConfirmConfirmed", nil)
	}
	busyLabel = o.BusyLabel
	if busyLabel == "" {
		busyLabel = i18n.Text(c, "slideConfirmBusy", nil)
	}
	return armedLabel, confirmedLabel, busyLabel
}

func configureSlideAccessAndLabels(
	c *ui.Context,
	track ui.Element,
	tok theme.Tokens,
	pal slidePalette,
	label string,
	o SlideConfirmOptions,
	frame slideMotionFrame,
	h float32,
	rtl, done, reduced, keyMode bool,
) {
	armedLabel, confirmedLabel, busyLabel := resolveSlideLabels(c, o, keyMode)

	accessLabel := label
	if o.Busy {
		accessLabel = busyLabel
	} else if done {
		accessLabel = confirmedLabel
	}
	pct := math.Round(float64(frame.rawProgress) * 100)
	track.Role(ui.RoleSlider).
		Range(0, 100, pct).
		Step(float64(slideKeyboardStep * 100)).
		Label(accessLabel).
		Description(i18n.Text(c, "slideConfirmHint", nil))

	// Text corridor padding keeps resting text optically centered between the
	// home puck and destination lock receiver, and active/confirmed text cleanly
	// centered in the filled wake without colliding with the docked puck.
	_, nominalThumbW, _, _ := slideThumbMetrics(slideDefaultWidth, h)
	corridorPad := slideTrackPad + nominalThumbW + 12
	restEndPad := float32(46)
	activeStartPad := float32(18)

	restAlpha := float32(1)
	restShift := float32(0)
	if done || o.Busy {
		restAlpha = 0
	} else if reduced {
		if frame.armed {
			restAlpha = 0
		}
	} else {
		fade := min(max((frame.visualProgress-0.02)/0.22, 0), 1)
		restAlpha = 1 - fade*fade*(3-2*fade)
		dir := float32(1)
		if rtl {
			dir = -1
		}
		restShift = dir * fade * 8
	}

	activeText := armedLabel
	if o.Busy {
		activeText = busyLabel
	} else if done {
		activeText = confirmedLabel
	}
	activeAlpha := float32(0)
	if o.Busy || done {
		activeAlpha = 1
	} else if frame.armed {
		if reduced {
			activeAlpha = 1
		} else {
			// Reveal armed label once the puck has cleared the active text corridor.
			clearT := min(max((frame.visualProgress-0.78)/0.18, 0), 1)
			activeAlpha = max(frame.armedBlend*clearT, 0.01)
		}
	}

	fontSize := tok.Typography.Body
	if o.Size == Small || o.Size == Compact || o.Size == Mini {
		fontSize = tok.Typography.Label
	}

	track.Children(func() {
		ui.Grid(c).Columns(1).Fill().MinWidth(0).
			PassThrough().IgnoreInput(true).Unselectable().AccessHidden(true).
			Children(func() {
				restRow := ui.Row(c).ColumnStart(1).RowStart(1).Fill().MinWidth(0).
					PaddingStart(corridorPad).PaddingEnd(restEndPad).
					AlignItems(ui.Center).Justify(ui.Center).
					Opacity(restAlpha)
				if restShift != 0 {
					restRow.Translate(restShift, 0)
				}
				restRow.Children(func() {
					ui.Text(c, label).FontSize(fontSize).FontWeight(600).
						TextColor(pal.restText).MinWidth(0).SingleLine().Ellipsis("…").
						AccessHidden(true)
				})

				if activeAlpha > 0.005 {
					ui.Row(c).ColumnStart(1).RowStart(1).Fill().MinWidth(0).
						PaddingStart(activeStartPad).PaddingEnd(corridorPad).
						AlignItems(ui.Center).Justify(ui.Center).
						Opacity(activeAlpha).
						Children(func() {
							ui.Text(c, activeText).FontSize(fontSize).FontWeight(600).
								TextColor(pal.activeText).MinWidth(0).SingleLine().Ellipsis("…").
								AccessHidden(true)
						})
				}
			})
	})
}
