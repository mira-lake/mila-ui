package threadpanel_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/x/threadpanel"
)

func panelTester(t testing.TB, view func(), w, h float32, options ...ui.TesterOptions) *ui.Tester {
	t.Helper()
	opts := []testkit.Option{testkit.WithoutTheme(), testkit.WithSize(w, h)}
	if len(options) > 0 {
		opts = append(opts, testkit.WithPreferences(options[0].Preferences))
	}
	return testkit.New(t, view, opts...).Tester
}

func TestOverviewNilDataMountsCleanly(t *testing.T) {
	var st threadpanel.OverviewState
	var el ui.Element
	tt := panelTester(t, func() {
		el = threadpanel.Overview(&st, nil, threadpanel.OverviewOptions{})
	}, 360, 240)
	tt.Frame()
	if !el.Valid() {
		t.Fatal("Overview(&st, nil, zero) returned invalid element")
	}
}
