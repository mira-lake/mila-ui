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

func TestPlaneChecksRoundedCoefficients(t *testing.T) {
	view := ViewMatrix{identity4()}
	const tiny = math.SmallestNonzeroFloat32
	if got := Plane(view, 0, 0, 0, 0, tiny, LocalSize); got != (ui.Matrix{}) {
		t.Errorf("underflow produced %+v", got)
	}
	if got := Plane(view, 0, 0, 0, 0, tiny*LocalSize, LocalSize); got != (ui.Matrix{A: tiny, D: 1}) {
		t.Errorf("representable plane produced %+v", got)
	}
	view.m[1], view.m[4], view.m[5] = 1, 1, 1+1e-9
	if got := view.m.flat(); got != (ui.Matrix{}) {
		t.Errorf("rounded singular matrix %+v", got)
	}
}

func TestFlatRejectsSingularBeforeRounding(t *testing.T) {
	m := identity4()
	m[1], m[4] = 0.1, 3
	m[5] = m[1] * m[4]
	if got := m.flat(); got != (ui.Matrix{}) {
		t.Errorf("rounding revived a singular projection: %+v", got)
	}
}
