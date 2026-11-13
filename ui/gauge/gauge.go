package gauge

import (
	"github.com/egoist/mygo/ui"
	gaugecore "github.com/mira-lake/mila-ui/internal/uikernel/gaugecore"
)

// GaugeTone aliases the public gauge type.
type GaugeTone = gaugecore.GaugeTone

// GaugeAccent is a gauge constant.
const GaugeAccent = gaugecore.GaugeAccent

// GaugeSuccess is a gauge constant.
const GaugeSuccess = gaugecore.GaugeSuccess

// GaugeWarning is a gauge constant.
const GaugeWarning = gaugecore.GaugeWarning

// GaugeDanger is a gauge constant.
const GaugeDanger = gaugecore.GaugeDanger

// GaugeThreshold aliases the public gauge type.
type GaugeThreshold = gaugecore.GaugeThreshold

// GaugeOptions aliases the public gauge type.
type GaugeOptions = gaugecore.GaugeOptions

// Gauge delegates to the gauge component implementation.
func Gauge(c *ui.Context, o GaugeOptions) ui.Element {
	return gaugecore.Gauge(c, o)
}
