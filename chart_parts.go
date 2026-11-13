package mila

import (
	"github.com/egoist/mygo/ui"
	"math"
)

func chartLegend(c *ui.Context, s *LineChartState, o LineChartOptions) string {
	t := c.Theme()
	var highlighted string
	if !o.HideLegend {
		c.Key("legend")
		ui.Row(c).Wrap().GapX(SpaceControl).GapY(SpaceMicro).Children(func() {
			for _, series := range s.data.Series {
				visible := !s.hidden[series.ID]
				c.Key(series.ID)
				b := ToggleButton(c, &visible, series.Label, ButtonOptions{Style: ButtonStyle{Size: Small, Variant: Quiet}})
				b.Border(1, t.Border).Disabled(o.Disabled).Tooltip(componentText(c, "lineLegendHelp", nil))
				if b.Hovered() || b.FocusVisible() {
					highlighted = series.ID
				}
				color := s.lineColor(t, series)
				if !visible {
					color = t.TextMuted
				}
				b.TextColor(color).OnClick(func() { s.SetSeriesVisible(series.ID, visible) })
			}
		})
	}
	return highlighted
}

func chartReadout(c *ui.Context, s *LineChartState, geometry *areaChartGeometry, index int, format func(float64) string, width float32, extra func()) {
	t := c.Theme()
	ui.Column(c).Width(width).Padding(10).Gap(6).Radius(6).Background(t.Surface).Border(1, t.Border).Shadow(0, 2, 8, 0, t.Text.Alpha(.08)).Children(func() {
		ui.Text(c, s.data.Points[index].Label).FontSize(FontCaption).FontWeight(600)
		for k, series := range s.data.Series {
			if s.hidden[series.ID] {
				continue
			}
			value := componentText(c, "lineMissing", nil)
			if v := series.Values[index]; !math.IsNaN(v) {
				value = format(v)
			}
			if geometry != nil {
				value = areaValue(c, s, geometry, k, index, format)
			}
			ui.Text(c, series.Label+"  "+value).FontSize(FontCaption).TextColor(s.lineColor(t, series)).FontFeatures("tnum")
		}
		if geometry != nil && geometry.mode != AreaOverlay {
			value := componentText(c, "lineMissing", nil)
			if geometry.complete[index] {
				value = format(geometry.total[index])
			}
			ui.Text(c, componentText(c, "areaTotal", nil)+"  "+value).FontSize(FontCaption).FontWeight(600).FontFeatures("tnum")
		}
		if extra != nil {
			extra()
		}
	})
}
