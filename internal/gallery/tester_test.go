package gallery

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// The gallery installs its own theme and window services. Keep the host
// supplied by the example and check its bindings through unmount.
func newGalleryTester(t testing.TB, view func(), width, height float32, opts ...ui.TesterOptions) *ui.Tester {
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
	t.Cleanup(func() { closeGalleryTester(t, tt) })
	return tt
}

func galleryPending(tt *ui.Tester) bool {
	return tt.FrameRequested() || tt.Animating() || tt.Timers() != 0
}

func closeGalleryTester(t testing.TB, tt *ui.Tester) {
	t.Helper()
	tt.Close()
	for kind, issues := range map[string][]string{
		"untracked read": tt.Untracked(),
		"owned write":    tt.OwnedWrites(),
		"store write":    tt.StoreWrites(),
		"static effect":  tt.StaticEffects(),
	} {
		if len(issues) != 0 {
			t.Errorf("%s (%d occurrences), first at %s", kind, len(issues), issues[0])
		}
	}
}
