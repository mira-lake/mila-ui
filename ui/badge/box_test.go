package badge

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestWithCutoutColorClearsPoppedStackSlotsOnReturnAndPanic(t *testing.T) {
	var backing []cutoutEntry

	_ = ui.NewTester(func() {
		WithCutoutColor(s.Hex("#112233"), func() {
			WithCutoutColor(s.Hex("#445566"), func() {
				cutoutMu.Lock()
				backing = cutoutStack[:cap(cutoutStack)]
				cutoutMu.Unlock()
				if len(backing) < 2 || backing[0].c == nil || backing[1].c == nil || backing[0].read == nil || backing[1].read == nil {
					t.Fatalf("expected two live stack entries, got %+v", backing)
				}
			})
		})
	}, 100, 60)

	cutoutMu.Lock()
	afterNormal := cutoutStack
	cutoutMu.Unlock()
	if afterNormal != nil {
		t.Fatalf("expected nil cutoutStack after normal return, got len=%d cap=%d", len(afterNormal), cap(afterNormal))
	}
	for i, entry := range backing {
		if entry.c != nil || entry.read != nil {
			t.Fatalf("backing[%d] retained non-zero entry after normal return: %+v", i, entry)
		}
	}

	// Verify panic unwind clears every nested backing slot too.
	var panicBacking []cutoutEntry
	panicked := false
	_ = ui.NewTester(func() {
		defer func() {
			if recover() != nil {
				panicked = true
			}
		}()
		WithCutoutColor(s.Hex("#abcdef"), func() {
			WithCutoutColor(s.Hex("#fedcba"), func() {
				cutoutMu.Lock()
				panicBacking = cutoutStack[:cap(cutoutStack)]
				cutoutMu.Unlock()
				panic("boom")
			})
		})
	}, 100, 60)

	if !panicked {
		t.Fatal("expected inner panic to unwind WithCutoutColor")
	}
	cutoutMu.Lock()
	afterPanic := cutoutStack
	cutoutMu.Unlock()
	if afterPanic != nil {
		t.Fatalf("expected nil cutoutStack after panic unwind, got len=%d cap=%d", len(afterPanic), cap(afterPanic))
	}
	for i, entry := range panicBacking {
		if entry.c != nil || entry.read != nil {
			t.Fatalf("panicBacking[%d] retained non-zero entry after panic unwind: %+v", i, entry)
		}
	}
}
