package workbench

import "github.com/egoist/mygo/ui"

func stringKey(id string) string { return id }
func intKey(id int) int          { return id }

// Append-only histories reuse the index of each existing row.
func rowIndices(start, count int) []int {
	ids := make([]int, count)
	for i := range ids {
		ids[i] = start + i
	}
	return ids
}

func bumpRev(sig *ui.Signal[uint64]) {
	if sig != nil {
		sig.Set(sig.Peek() + 1)
	}
}

// wbWatchChange runs apply immediately and whenever any reactive dependency
// read by track invalidates.
func wbWatchChange(track, apply func()) {
	var rev uint64
	ui.Watch(func() uint64 {
		track()
		rev++
		return rev
	}, func(_, _ uint64) {
		apply()
	})
}

// wbWatchWhen runs apply immediately and whenever probe reports that a derived
// state changed.
func wbWatchWhen(probe func() bool, apply func()) {
	var rev uint64
	ui.Watch(func() uint64 {
		if probe() {
			rev++
		}
		return rev
	}, func(_, _ uint64) {
		apply()
	})
}

func stringSlicesEqual(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func stringSliceIndex(s []string, target string) int {
	for i, v := range s {
		if v == target {
			return i
		}
	}
	return -1
}

func stringSliceContains(s []string, target string) bool {
	return stringSliceIndex(s, target) >= 0
}
