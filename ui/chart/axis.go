package chart

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/theme"
	"math"
)

func chartLegend(c *ui.Context, s *LineChartState, o LineChartOptions) string {
	t := c.Theme()
	var highlighted string
	if !o.HideLegend {
		c.Key("legend")
		ui.Row(c).Wrap().GapX(theme.SpaceControl).GapY(theme.SpaceMicro).Children(func() {
			for _, series := range s.data.Series {
				visible := !s.hidden[series.ID]
				c.Key(series.ID)
				b := button.ToggleButton(c, &visible, series.Label, button.ButtonOptions{Style: button.ButtonStyle{Size: button.Small, Variant: button.Quiet}})
				b.Border(1, t.Border).Disabled(o.Disabled).Tooltip(i18n.Text(c, "lineLegendHelp", nil))
				if b.Hovered() || b.FocusVisible() {
					highlighted = series.ID
				}
				color := s.lineColor(t, series)
				if !visible {
					color = t.TextMuted
					if theme.ModeOf(t) == theme.AppearanceBlack {
						b.Strikethrough().BorderColor(t.Border.Alpha(.65))
					}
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
		ui.Text(c, s.data.Points[index].Label).FontSize(theme.FontCaption).FontWeight(600)
		for k, series := range s.data.Series {
			if s.hidden[series.ID] {
				continue
			}
			value := i18n.Text(c, "lineMissing", nil)
			if v := series.Values[index]; !math.IsNaN(v) {
				value = format(v)
			}
			if geometry != nil {
				value = areaValue(c, s, geometry, k, index, format)
			}
			ui.Text(c, series.Label+"  "+value).FontSize(theme.FontCaption).TextColor(s.lineColor(t, series)).FontFeatures("tnum")
		}
		if geometry != nil && geometry.mode != AreaOverlay {
			value := i18n.Text(c, "lineMissing", nil)
			if geometry.complete[index] {
				value = format(geometry.total[index])
			}
			ui.Text(c, i18n.Text(c, "areaTotal", nil)+"  "+value).FontSize(theme.FontCaption).FontWeight(600).FontFeatures("tnum")
		}
		if extra != nil {
			extra()
		}
	})
}
