package sessioncanvas_test

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/x/sessioncanvas"
)

func panelTester(t testing.TB, view func(), w, h float32, options ...ui.TesterOptions) *ui.Tester {
	t.Helper()
	opts := []testkit.Option{testkit.WithoutTheme(), testkit.WithSize(w, h)}
	if len(options) > 0 {
		opts = append(opts, testkit.WithPreferences(options[0].Preferences))
	}
	return testkit.New(t, view, opts...).Tester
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

func countTextsEqual(tt *ui.Tester, target string) int {
	n := 0
	for _, s := range tt.Texts() {
		if s == target {
			n++
		}
	}
	return n
}

func TestCanvasZeroOptionsMountsCleanly(t *testing.T) {
	var st sessioncanvas.State
	var el ui.Element
	tt := panelTester(t, func() {
		el = sessioncanvas.Canvas(&st, sessioncanvas.Options{})
	}, 480, 320)
	tt.Frame()
	if !el.Valid() {
		t.Fatal("Canvas(&st, zero) returned invalid element")
	}
}
