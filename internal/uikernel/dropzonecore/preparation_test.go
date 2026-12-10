package dropzonecore_test

import (
	"sync"
	"testing"

	"github.com/mira-lake/mila-ui/internal/uikernel/dropzonecore"
)

func TestPreparationBudgetLimitsAndIdempotentRelease(t *testing.T) {
	var nilBudget *dropzonecore.PreparationBudget
	if nilBudget.Admit(10) != nil {
		t.Fatal("nil budget admitted lease")
	}
	if jobs, bytes := nilBudget.Stats(); jobs != 0 || bytes != 0 {
		t.Fatalf("nil budget stats = %d, %d", jobs, bytes)
	}

	var nilLease *dropzonecore.PreparationLease
	if !nilLease.Reserve(100) || nilLease.Canceled() || nilLease.CancelChannel() != nil {
		t.Fatal("nil lease contract mismatch")
	}
	nilLease.SetCancel(make(chan struct{}))
	nilLease.Release()

	b := dropzonecore.NewPreparationBudget(2, 100)
	if b.Admit(-1) != nil || b.Admit(101) != nil {
		t.Fatal("budget admitted invalid size")
	}
	l1 := b.Admit(40)
	l2 := b.Admit(40)
	if l1 == nil || l2 == nil {
		t.Fatal("expected first two leases to be admitted")
	}
	if b.Admit(1) != nil {
		t.Fatal("budget exceeded maxJobs")
	}
	if l1.Reserve(-1) || l1.Reserve(21) || !l1.Reserve(20) {
		t.Fatal("unexpected Reserve behavior at byte cap")
	}
	if jobs, bytes := b.Stats(); jobs != 2 || bytes != 100 {
		t.Fatalf("stats = %d, %d; want 2, 100", jobs, bytes)
	}

	ch := make(chan struct{})
	l1.SetCancel(ch)
	if l1.CancelChannel() != ch || l1.Canceled() {
		t.Fatal("open cancel channel reported canceled")
	}
	close(ch)
	if !l1.Canceled() {
		t.Fatal("closed cancel channel did not report canceled")
	}

	// Double release must not underflow budget or allow subsequent reserves.
	l1.Release()
	l1.Release()
	if l1.Reserve(1) {
		t.Fatal("released lease accepted reserve")
	}
	if jobs, bytes := b.Stats(); jobs != 1 || bytes != 40 {
		t.Fatalf("stats after l1 release = %d, %d; want 1, 40", jobs, bytes)
	}
	l2.Release()
	if jobs, bytes := b.Stats(); jobs != 0 || bytes != 0 {
		t.Fatalf("stats after all released = %d, %d; want 0, 0", jobs, bytes)
	}
}

func TestPreparationBudgetConcurrentRace(t *testing.T) {
	b := dropzonecore.NewPreparationBudget(4, 1024)
	var wg sync.WaitGroup
	for range 16 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 100 {
				lease := b.Admit(64)
				if lease == nil {
					continue
				}
				_ = lease.Reserve(32)
				_, _ = b.Stats()
				lease.Release()
			}
		}()
	}
	wg.Wait()
	if jobs, bytes := b.Stats(); jobs != 0 || bytes != 0 {
		t.Fatalf("leaked budget after concurrent stress: jobs=%d bytes=%d", jobs, bytes)
	}
}
