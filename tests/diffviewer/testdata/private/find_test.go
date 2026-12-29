package diffviewer

import (
	"context"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui/editor"
)

func TestFindFirstRegexMatchAllocations(t *testing.T) {
	s := editor.NewBuffer(strings.Repeat("a", 100000)).Snapshot()
	var m findMatcher
	if !m.prepare("a", true, true) {
		t.Fatal("query rejected")
	}
	allocs := testing.AllocsPerRun(3, func() {
		if n, at := m.scan(context.Background(), &s, 0, s.Len(), 1); n != 1 || at != 0 {
			t.Fatalf("first match: %d at %d", n, at)
		}
	})
	if allocs > 50 {
		t.Errorf("collecting extra matches: %g allocations", allocs)
	}
}

type cancelOnRetry struct {
	context.Context
	cancel context.CancelFunc
	checks int
}

func (c *cancelOnRetry) Err() error {
	c.checks++
	if c.checks == 2 {
		c.cancel()
	}
	return c.Context.Err()
}

func TestFindRegexStopsOnCanceledRetry(t *testing.T) {
	s := editor.NewBuffer(strings.Repeat("x", 10000) + " x").Snapshot()
	m := findMatcher{whole: true}
	if !m.prepare("x", true, true) {
		t.Fatal("query rejected")
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	probe := &cancelOnRetry{Context: ctx, cancel: cancel}
	if count, _ := m.scan(probe, &s, 0, s.Len(), 1); count != 0 || probe.checks != 2 {
		t.Fatalf("canceled scan kept %d matches after %d checks", count, probe.checks)
	}
}
