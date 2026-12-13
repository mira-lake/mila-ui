package split

import (
	"math"

	"github.com/egoist/mygo/ui"
)

func sameF32(a, b float32) bool {
	return (math.IsNaN(float64(a)) && math.IsNaN(float64(b))) || a == b
}

func localXOf(host ui.Element, winX, winY float32) float32 {
	if host.Valid() {
		if lx, _, ok := host.WindowToLocal(winX, winY); ok {
			return lx
		}
	}
	return winX
}
