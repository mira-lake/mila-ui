package filepanel_test

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/x/filepanel"
)

func TestPanelNilDataMountsCleanly(t *testing.T) {
	var st filepanel.State
	var el ui.Element
	tt := panelTester(t, func() {
		el = filepanel.Panel(&st, nil, filepanel.Options{})
	}, 420, 320)
	tt.Frame()
	if !el.Valid() {
		t.Fatal("Panel(&st, nil, zero) returned invalid element")
	}
}

func panelTester(t testing.TB, view func(), w, h float32, options ...ui.TesterOptions) *ui.Tester {
	t.Helper()
	opts := []testkit.Option{testkit.WithoutTheme(), testkit.WithSize(w, h)}
	if len(options) > 0 {
		opts = append(opts, testkit.WithPreferences(options[0].Preferences))
	}
	return testkit.New(t, view, opts...).Tester
}

func solidTestBitmap(w, h int, c color.RGBA) *ui.Bitmap {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			img.SetRGBA(x, y, c)
		}
	}
	return ui.NewBitmap(img)
}

func diffCountInRect(a, b *image.RGBA, r image.Rectangle) int {
	n := 0
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			if a.RGBAAt(x, y) != b.RGBAAt(x, y) {
				n++
			}
		}
	}
	return n
}

func almostEqual(a, b, tol float32) bool {
	return float32(math.Abs(float64(a-b))) <= tol
}

func formatAccess(tt *ui.Tester) []string {
	var out []string
	for _, a := range tt.AccessAll() {
		out = append(out, fmt.Sprintf("(%v %q %v)", a.Role, a.Name, a.Bounds))
	}
	return out
}

func clickNamed(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	if err := tt.Click(label); err != nil {
		t.Fatalf("click %q: %v; access=%+v", label, err, formatAccess(tt))
	}
	tt.Frame()
}
