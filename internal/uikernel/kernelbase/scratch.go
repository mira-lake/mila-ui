package kernelbase

// ResetStringSlice clears all elements in s[:cap(s)] so retained storage does
// not pin strings. It returns nil when cap(s) is zero or exceeds maxRetain (or
// maxRetain <= 0), and s[:0] otherwise.
func ResetStringSlice(s []string, maxRetain int) []string {
	if cap(s) == 0 {
		return nil
	}
	clear(s[:cap(s)])
	if maxRetain <= 0 || cap(s) > maxRetain {
		return nil
	}
	return s[:0]
}

// ResetIntSlice returns nil when cap(s) is zero or exceeds maxRetain (or
// maxRetain <= 0), and s[:0] otherwise so reusable scratch stays bounded.
func ResetIntSlice(s []int, maxRetain int) []int {
	if cap(s) == 0 || maxRetain <= 0 || cap(s) > maxRetain {
		return nil
	}
	return s[:0]
}

// StringsEqual reports whether a and b have the same length and identical
// elements at every index.
func StringsEqual(a, b []string) bool {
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

// StringsIndex returns the index of the first occurrence of target in s, or -1
// if target is not present.
func StringsIndex(s []string, target string) int {
	for i := range s {
		if s[i] == target {
			return i
		}
	}
	return -1
}

// StringsContains reports whether target is present in s.
func StringsContains(s []string, target string) bool {
	return StringsIndex(s, target) >= 0
}

// StringsClone returns a shallow copy of s, preserving nil vs non-nil empty slices.
func StringsClone(s []string) []string {
	if s == nil {
		return nil
	}
	out := make([]string, len(s))
	copy(out, s)
	return out
}
