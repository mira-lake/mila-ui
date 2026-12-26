package diffviewercore

import (
	"strconv"
	"testing"
)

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
	rebuildScopeLines(&cache, 1, 1, 3, hunks, len(lines), func(i int) string { return lines[i] })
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
	rebuildScopeLines(&cache, 2, 2, 3, hunks[:1], len(lines), func(i int) string { return lines[i] })
	full = cache.lineScratch[:cap(cache.lineScratch)]
	for i, s := range full {
		if s != "" {
			t.Fatalf("lineScratch backing slot %d retained string %q after early-return Rebuild", i, s)
		}
	}

	// Empty buffer rebuild must release the backing array immediately.
	rebuildScopeLines(&cache, 3, 3, 3, nil, 0, nil)
	if cache.lineScratch != nil || cap(cache.lineScratch) != 0 {
		t.Fatalf("after empty Rebuild lineScratch = (len=%d cap=%d), want nil", len(cache.lineScratch), cap(cache.lineScratch))
	}
}

func TestScopeHintCacheReleasesOversizedLineScratch(t *testing.T) {
	const totalLines = 6000
	largeHunks := []Hunk{
		{OldStart: 1, OldEnd: 2, NewStart: 1, NewEnd: 2},
		{OldStart: 5500, OldEnd: 5501, NewStart: 5500, NewEnd: 5501},
	}
	largeLine := func(i int) string {
		if i == 10 {
			return "func Huge() {"
		}
		return "    step()"
	}

	var cache ScopeHintCache
	rebuildScopeLines(&cache, 1, 1, 3, largeHunks, totalLines, largeLine)
	if cap(cache.lineScratch) < 5497 {
		t.Fatalf("first large Rebuild did not retain lineScratch for reuse: cap=%d", cap(cache.lineScratch))
	}
	firstBacking := &cache.lineScratch[:cap(cache.lineScratch)][0]

	// Consecutive large-file Rebuild must reuse the exact same backing array.
	rebuildScopeLines(&cache, 2, 2, 3, largeHunks, totalLines, largeLine)
	if cap(cache.lineScratch) < 5497 {
		t.Fatalf("second large Rebuild dropped lineScratch: cap=%d", cap(cache.lineScratch))
	}
	secondBacking := &cache.lineScratch[:cap(cache.lineScratch)][0]
	if secondBacking != firstBacking {
		t.Fatalf("consecutive large Rebuild reallocated lineScratch: %p -> %p", firstBacking, secondBacking)
	}
	for i, s := range cache.lineScratch[:cap(cache.lineScratch)] {
		if s != "" {
			t.Fatalf("lineScratch slot %d retained string %q after large Rebuild", i, s)
		}
	}

	// Switching to a small file (maxLine <= 4096) releases the oversized backing array.
	smallHunks := []Hunk{
		{OldStart: 1, OldEnd: 2, NewStart: 1, NewEnd: 2},
		{OldStart: 25, OldEnd: 26, NewStart: 25, NewEnd: 26},
	}
	rebuildScopeLines(&cache, 3, 3, 3, smallHunks, 40, largeLine)
	if cap(cache.lineScratch) > 4096 {
		t.Fatalf("small Rebuild after large file retained oversized lineScratch cap=%d (want <= 4096)", cap(cache.lineScratch))
	}
}

func TestIdentityCacheBoundedRetention(t *testing.T) {
	var cache IdentityCache

	const burstN = 400
	burst := make([]IdentityInput, burstN)
	for i := range burst {
		burst[i] = IdentityInput{
			ID:   "id-" + strconv.Itoa(i),
			Path: "dir/file-" + strconv.Itoa(i) + ".go",
			Kind: fileModified,
		}
	}

	keys := cache.Sync(burstN, func(i int) IdentityInput { return burst[i] })
	if len(keys) != burstN {
		t.Fatalf("burst Sync len = %d, want %d", len(keys), burstN)
	}
	if len(cache.explicitIDCount) != 0 || len(cache.pathOnlyCount) != 0 || len(cache.keyTotal) != 0 || len(cache.seen) != 0 || len(cache.used) != 0 {
		t.Fatal("scratch maps must be cleared after Sync so host strings are not retained")
	}
	if cache.peakEntries < burstN {
		t.Fatalf("peakEntries = %d, want >= %d", cache.peakEntries, burstN)
	}

	// Shrinking to <= peak/4 after a large burst must drop oversized maps and slices.
	const smallN = 8
	smallKeys := cache.Sync(smallN, func(i int) IdentityInput { return burst[i] })
	if len(smallKeys) != smallN {
		t.Fatalf("small Sync len = %d, want %d", len(smallKeys), smallN)
	}
	if cap(cache.sigs) > maxRetainedIdentityEntries || cap(cache.keys) > maxRetainedIdentityEntries {
		t.Fatalf("oversized slices not shrunk: cap(sigs)=%d cap(keys)=%d", cap(cache.sigs), cap(cache.keys))
	}
	if cache.peakEntries > maxRetainedIdentityEntries {
		t.Fatalf("peakEntries not reset after shrink: %d", cache.peakEntries)
	}
	for i := range smallN {
		if smallKeys[i] != burst[i].ID {
			t.Fatalf("smallKeys[%d] = %q, want %q", i, smallKeys[i], burst[i].ID)
		}
	}

	// Burst again, then Sync(0, nil): all oversized maps and slices must be released.
	_ = cache.Sync(burstN, func(i int) IdentityInput { return burst[i] })
	if got := cache.Sync(0, nil); got != nil {
		t.Fatalf("empty Sync = %v, want nil", got)
	}
	if cache.sigs != nil || cache.keys != nil {
		t.Fatalf("oversized slices not released on empty Sync: sigs=%v keys=%v", cache.sigs != nil, cache.keys != nil)
	}
	if cache.explicitIDCount != nil || cache.pathOnlyCount != nil || cache.keyTotal != nil || cache.seen != nil || cache.used != nil {
		t.Fatal("oversized scratch maps not nilled on empty Sync")
	}
	if cache.peakEntries != 0 {
		t.Fatalf("peakEntries after empty Sync = %d, want 0", cache.peakEntries)
	}
}

// Keep the last lookup at the same line as the number of unique gaps
// grows. Every lookup has a nearby header.
func BenchmarkScopeHintRebuild(b *testing.B) {
	for _, lines := range []int{4096, 8192} {
		for _, gaps := range []int{1, 16, 64} {
			b.Run(strconv.Itoa(lines)+"/"+strconv.Itoa(gaps), func(b *testing.B) {
				hunks := make([]Hunk, gaps+1)
				at := lines - 1
				for i := gaps; i >= 0; i-- {
					hunks[i] = Hunk{OldStart: at, OldEnd: at + 1, NewStart: at, NewEnd: at + 1}
					at -= i + 4
				}
				var cache ScopeHintCache
				read := func(i int) string {
					if i%2 == 0 {
						return "func example() {"
					}
					return "    call()"
				}
				rebuildScopeLines(&cache, 1, 1, 0, hunks, lines, read)
				if len(cache.hints) != gaps {
					b.Fatalf("got %d hints for %d gaps", len(cache.hints), gaps)
				}
				b.ReportAllocs()
				for b.Loop() {
					rebuildScopeLines(&cache, 1, 1, 0, hunks, lines, read)
				}
			})
		}
	}
}
