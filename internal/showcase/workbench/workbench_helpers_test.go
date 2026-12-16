package workbench

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// NewWorkbenchTester exposes newWorkbenchTester to external workbench_test files
// so both test packages share a single tester helper definition.
func NewWorkbenchTester(t testing.TB, view func(), width, height float32, opts ...ui.TesterOptions) *ui.Tester {
	t.Helper()
	return newWorkbenchTester(t, view, width, height, opts...)
}

// WorkbenchPending exposes workbenchPending to external workbench_test files.
func WorkbenchPending(tt *ui.Tester) bool {
	return workbenchPending(tt)
}

func newWorkbenchTester(t testing.TB, view func(), width, height float32, opts ...ui.TesterOptions) *ui.Tester {
	t.Helper()
	ui.TakeTurn(t)
	var options ui.TesterOptions
	switch len(opts) {
	case 1:
		options = opts[0]
	case 0:
	default:
		t.Fatal("only one set of window options may be supplied")
	}
	tt := ui.NewTesterWith(view, width, height, options)
	t.Cleanup(func() {
		tt.Close()
		assertWorkbenchClean(t, tt)
	})
	return tt
}

func assertWorkbenchClean(t testing.TB, tt *ui.Tester) {
	t.Helper()
	if got := tt.Untracked(); len(got) > 0 {
		t.Errorf("untracked signal reads: %v", got)
	}
	if got := tt.OwnedWrites(); len(got) > 0 {
		t.Errorf("owned signal writes: %v", got)
	}
	if got := tt.StaticEffects(); len(got) > 0 {
		t.Errorf("static effects: %v", got)
	}
	if got := tt.StoreWrites(); len(got) > 0 {
		t.Errorf("store writes: %v", got)
	}
	if got := tt.DisposedMemos(); len(got) > 0 {
		t.Errorf("disposed memos: %v", got)
	}
}

func workbenchPending(tt *ui.Tester) bool {
	return tt.FrameRequested() || tt.Animating() || tt.Timers() != 0
}
