package changespanel_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/x/changespanel"
)

func panelTester(t testing.TB, view func(), w, h float32, options ...ui.TesterOptions) *ui.Tester {
	t.Helper()
	opts := []testkit.Option{testkit.WithoutTheme(), testkit.WithSize(w, h)}
	if len(options) > 0 {
		opts = append(opts, testkit.WithPreferences(options[0].Preferences))
	}
	return testkit.New(t, view, opts...).Tester
}

func firstAccessByRole(t *testing.T, h *testkit.Harness, role ui.AccessRole) ui.AccessInfo {
	t.Helper()
	for _, info := range h.AccessAll() {
		if info.Role == role {
			return info
		}
	}
	t.Fatalf("no accessibility node with role %v found", role)
	return ui.AccessInfo{}
}

func TestPanelNilDataMountsCleanly(t *testing.T) {
	var st changespanel.State
	var el ui.Element
	tt := panelTester(t, func() {
		el = changespanel.Panel(&st, nil, changespanel.Options{})
	}, 420, 320)
	tt.Frame()
	if !el.Valid() {
		t.Fatal("Panel(&st, nil, zero) returned invalid element")
	}
}
