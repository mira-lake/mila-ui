package overlay_test

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
)

func TestPreservePriorFocusScopeNestingPanicAndConcurrency(t *testing.T) {
	var elA, elB ui.Element
	tt := ui.NewTester(func() {
		elA = ui.Button("A")
		elB = ui.Button("B")
	}, 320, 200)
	t.Cleanup(tt.Close)

	if overlay.PreservesPriorFocus(ui.Element{}) {
		t.Fatal("zero element reported active preserve-prior-focus scope")
	}
	if overlay.PreservesPriorFocus(elA) || overlay.PreservesPriorFocus(elB) {
		t.Fatal("unscoped elements reported active preserve-prior-focus scope")
	}

	// Nil callback and zero element are safe.
	overlay.WithPreservePriorFocus(elA, nil)
	ranZero := false
	overlay.WithPreservePriorFocus(ui.Element{}, func() {
		ranZero = true
		if overlay.PreservesPriorFocus(ui.Element{}) || overlay.PreservesPriorFocus(elA) {
			t.Fatal("zero element scope unexpectedly marked an element")
		}
	})
	if !ranZero {
		t.Fatal("zero element scope did not run callback")
	}

	// Basic isolation and nested scopes (both same-element and distinct-element).
	overlay.WithPreservePriorFocus(elA, func() {
		if !overlay.PreservesPriorFocus(elA) {
			t.Fatal("elA not marked inside outer scope")
		}
		if overlay.PreservesPriorFocus(elB) {
			t.Fatal("elB leaked into elA scope")
		}
		overlay.WithPreservePriorFocus(elA, func() {
			if !overlay.PreservesPriorFocus(elA) {
				t.Fatal("elA lost inside nested same-element scope")
			}
		})
		if !overlay.PreservesPriorFocus(elA) {
			t.Fatal("exiting nested same-element scope cleared outer elA scope")
		}
		overlay.WithPreservePriorFocus(elB, func() {
			if !overlay.PreservesPriorFocus(elA) || !overlay.PreservesPriorFocus(elB) {
				t.Fatal("nested distinct scopes did not coexist")
			}
		})
		if !overlay.PreservesPriorFocus(elA) || overlay.PreservesPriorFocus(elB) {
			t.Fatal("exiting nested elB scope corrupted outer elA scope")
		}
	})
	if overlay.PreservesPriorFocus(elA) || overlay.PreservesPriorFocus(elB) {
		t.Fatal("scopes remained active after exit")
	}

	// Panic inside callback still unwinds cleanly.
	func() {
		defer func() {
			if recover() == nil {
				t.Fatal("expected panic to propagate")
			}
		}()
		overlay.WithPreservePriorFocus(elA, func() {
			if !overlay.PreservesPriorFocus(elA) {
				t.Fatal("elA not marked before panic")
			}
			panic("boom")
		})
	}()
	if overlay.PreservesPriorFocus(elA) {
		t.Fatal("panic leaked preserve-prior-focus scope")
	}

	// Concurrent non-LIFO exit across goroutines must not corrupt or leak scopes.
	enteredA := make(chan struct{})
	enteredB := make(chan struct{})
	exitedA := make(chan struct{})
	doneB := make(chan struct{})

	go func() {
		overlay.WithPreservePriorFocus(elA, func() {
			close(enteredA)
			<-enteredB
			if !overlay.PreservesPriorFocus(elA) {
				t.Error("goroutine A lost its own scope while B was active")
			}
		})
		close(exitedA)
	}()

	go func() {
		<-enteredA
		overlay.WithPreservePriorFocus(elB, func() {
			close(enteredB)
			<-exitedA
			if overlay.PreservesPriorFocus(elA) {
				t.Error("elA still active after goroutine A exited")
			}
			if !overlay.PreservesPriorFocus(elB) {
				t.Error("goroutine B lost its scope when goroutine A exited first")
			}
		})
		close(doneB)
	}()

	<-doneB
	if overlay.PreservesPriorFocus(elA) || overlay.PreservesPriorFocus(elB) {
		t.Fatal("concurrent non-LIFO scopes leaked after both goroutines exited")
	}
}
