package notificationcenter_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
)

func tester(t testing.TB, view func(), width, height float32, reduced ...bool) *ui.Tester {
	t.Helper()
	return testkit.New(t, view, testkit.WithoutTheme(), testkit.WithSize(width, height), testkit.WithReduceMotion(len(reduced) > 0 && reduced[0])).Tester
}
