package chart

import (
	"fmt"
	"math"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func barValueFormat(c *ui.Context, g *areaChartGeometry, index int, format func(float64) string) func(float64) string {
	if g.mode != AreaNormalized {
		return format
	}
	unknown := i18n.Text(c, "areaShareUnknown", nil)
	return func(value float64) string {
		text := format(value)
		if !g.complete[index] {
			return text + " · " + unknown
		}
		if g.total[index] == 0 {
			return text + " · —"
		}
		// The ratio is bounded; multiplying an original supported value by
		// 100 first can overflow even when its share is ordinary.
		return text + fmt.Sprintf(" · %.1f%%", (value/g.total[index])*100)
	}
}

func barTotal(c *ui.Context, g *areaChartGeometry, index int, format func(float64) string) string {
	if g.complete[index] {
		return format(g.total[index])
	}
	return i18n.Text(c, "lineMissing", nil)
}

func barReading(c *ui.Context, s *LineChartState, g *areaChartGeometry, index int, format func(float64) string, unit string) string {
	valueFormat := barValueFormat(c, g, index, format)
	var b strings.Builder
	b.WriteString(s.data.Points[index].Label)
	for _, series := range s.data.Series {
		if s.hidden[series.ID] {
			continue
		}
		value := i18n.Text(c, "lineMissing", nil)
		if v := series.Values[index]; !math.IsNaN(v) {
			value = valueFormat(v)
		}
		fmt.Fprintf(&b, ", %s: %s %s", series.Label, value, unit)
	}
	if g.mode != AreaOverlay {
		fmt.Fprintf(&b, ", %s: %s %s", i18n.Text(c, "areaTotal", nil), barTotal(c, g, index, format), unit)
	}
	return b.String()
}

func barReadout(c *ui.Context, s *LineChartState, g *areaChartGeometry, index int, format func(float64) string, width float32, extra func()) {
	chartReadout(c, s, nil, index, barValueFormat(c, g, index, format), width, func() {
		if g.mode != AreaOverlay {
			ui.Text(c, i18n.Text(c, "areaTotal", nil)+"  "+barTotal(c, g, index, format)).
				FontSize(theme.FontCaption).FontWeight(600).FontFeatures("tnum")
		}
		extra()
	})
}
