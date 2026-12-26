package statusbar

import (
	"github.com/mira-lake/mila-ui/internal/uikernel/statuscore"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type barGeometry = statuscore.BarGeometry

func barLayout(scale float32, count int, visualH, radius float32, rtl bool) statuscore.BarLayout {
	return statuscore.BarLayout{
		Scale: scale, Count: count, VisualHeight: visualH, MicroRadius: radius,
		GapWidth: theme.SpaceHairline, RTL: rtl,
	}
}
