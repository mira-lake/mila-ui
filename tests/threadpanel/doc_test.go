package threadpanel_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/threadpanel"
)

func panelTester(t testing.TB, view func(), w, h float32, options ...ui.TesterOptions) *ui.Tester {
	t.Helper()
	opts := []testkit.Option{testkit.WithoutTheme(), testkit.WithSize(w, h)}
	if len(options) > 0 {
		opts = append(opts, testkit.WithPreferences(options[0].Preferences))
	}
	return testkit.New(t, view, opts...).Tester
}

func TestWideSplitThresholdPositive(t *testing.T) {
	if threadpanel.WideSplitThreshold <= 0 {
		t.Fatalf("WideSplitThreshold = %v, want > 0", threadpanel.WideSplitThreshold)
	}
}
