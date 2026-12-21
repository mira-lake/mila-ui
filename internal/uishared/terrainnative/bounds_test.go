package terrainnative

import (
	"math"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/terraincore"
)

func TestInvalidFacesClearReusedMatrices(t *testing.T) {
	faces := []terraincore.Face{{Cell: -1}, {Cell: 168}, {Side: -1}, {Side: 5}, {}}
	dst := make([]ui.Matrix, len(faces))
	for _, heights := range []*[168]float32{nil, {1}} {
		for i := range dst {
			dst[i] = ui.Matrix{A: 2}
		}
		got := Faces(dst, ViewMatrix{identity4()}, faces, heights)
		for i, m := range got {
			if (m != (ui.Matrix{})) != (i == 4 && heights != nil) {
				t.Fatalf("face %d: %+v", i, m)
			}
		}
	}
}

func TestFlatRejectsFloat32Overflow(t *testing.T) {
	for _, v := range []float64{math.MaxFloat64, -math.MaxFloat64} {
		m := identity4()
		m[3] = v
		if got := m.flat(); got != (ui.Matrix{}) {
			t.Fatalf("overflowing matrix %+v", got)
		}
	}
}
