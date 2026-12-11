package diffviewercore

import "testing"

func TestScopeHintCacheLineScratchReleasesReferences(t *testing.T) {
	lines := make([]string, 40)
	lines[0] = "package sample"
	lines[10] = "func Target() {"
	for i := range lines {
		if lines[i] == "" {
			lines[i] = "    statement()"
		}
	}
	hunks := []Hunk{
		{OldStart: 1, OldEnd: 2, NewStart: 1, NewEnd: 2},
		{OldStart: 25, OldEnd: 26, NewStart: 25, NewEnd: 26},
	}

	var cache ScopeHintCache
	cache.Rebuild(1, 1, 3, hunks, len(lines), func(i int) string { return lines[i] })
	if len(cache.lineScratch) != 0 {
		t.Fatalf("after normal Rebuild len(lineScratch) = %d, want 0", len(cache.lineScratch))
	}
	if cap(cache.lineScratch) == 0 {
		t.Fatal("after normal Rebuild expected backing array capacity to be retained for reuse")
	}
	full := cache.lineScratch[:cap(cache.lineScratch)]
	for i, s := range full {
		if s != "" {
			t.Fatalf("lineScratch backing slot %d retained string %q after normal Rebuild", i, s)
		}
	}

	// Early return (same buffer, fewer than 2 hunks) must also leave zero string refs.
	cache.Rebuild(2, 2, 3, hunks[:1], len(lines), func(i int) string { return lines[i] })
	full = cache.lineScratch[:cap(cache.lineScratch)]
	for i, s := range full {
		if s != "" {
			t.Fatalf("lineScratch backing slot %d retained string %q after early-return Rebuild", i, s)
		}
	}

	// Empty buffer rebuild must release the backing array immediately.
	cache.Rebuild(3, 3, 3, nil, 0, nil)
	if cache.lineScratch != nil || cap(cache.lineScratch) != 0 {
		t.Fatalf("after empty Rebuild lineScratch = (len=%d cap=%d), want nil", len(cache.lineScratch), cap(cache.lineScratch))
	}
}
