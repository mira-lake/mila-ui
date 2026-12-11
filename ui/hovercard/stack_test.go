package hovercard

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestWithParentCardClearsPoppedStackSlotsOnReturnAndPanic(t *testing.T) {
	var backing []parentCardEntry
	st1 := &cardController{token: 1}
	st2 := &cardController{token: 2}

	_ = ui.NewTester(func() {
		c := ui.Current()
		withParentCard(c, st1, func() {
			withParentCard(c, st2, func() {
				parentCardMu.Lock()
				backing = parentCardStack[:cap(parentCardStack)]
				parentCardMu.Unlock()
				if len(backing) < 2 || backing[0].c == nil || backing[1].c == nil || backing[0].st != st1 || backing[1].st != st2 {
					t.Fatalf("expected two live stack entries, got %+v", backing)
				}
			})
		})
	}, 100, 60)

	parentCardMu.Lock()
	afterNormal := parentCardStack
	parentCardMu.Unlock()
	if afterNormal != nil {
		t.Fatalf("expected nil parentCardStack after normal return, got len=%d cap=%d", len(afterNormal), cap(afterNormal))
	}
	for i, entry := range backing {
		if entry.c != nil || entry.st != nil {
			t.Fatalf("backing[%d] retained non-zero entry after normal return: %+v", i, entry)
		}
	}

	var panicBacking []parentCardEntry
	panicked := false
	_ = ui.NewTester(func() {
		c := ui.Current()
		defer func() {
			if recover() != nil {
				panicked = true
			}
		}()
		withParentCard(c, st1, func() {
			withParentCard(c, st2, func() {
				parentCardMu.Lock()
				panicBacking = parentCardStack[:cap(parentCardStack)]
				parentCardMu.Unlock()
				panic("boom")
			})
		})
	}, 100, 60)

	if !panicked {
		t.Fatal("expected inner panic to unwind withParentCard")
	}
	parentCardMu.Lock()
	afterPanic := parentCardStack
	parentCardMu.Unlock()
	if afterPanic != nil {
		t.Fatalf("expected nil parentCardStack after panic unwind, got len=%d cap=%d", len(afterPanic), cap(afterPanic))
	}
	for i, entry := range panicBacking {
		if entry.c != nil || entry.st != nil {
			t.Fatalf("panicBacking[%d] retained non-zero entry after panic unwind: %+v", i, entry)
		}
	}
}
