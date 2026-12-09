package pathcore

import "strings"

// StepSelectableIndex moves cyclically in the direction of delta, skipping
// unavailable rows. A nil predicate makes every row selectable. It returns -1
// when no step is possible.
func StepSelectableIndex(count, current, delta int, selectable func(int) bool) int {
	if count <= 0 || delta == 0 {
		return -1
	}
	if current < 0 || current >= count {
		current = count - 1
		if delta < 0 {
			current = 0
		}
	}
	for range count {
		if delta > 0 {
			current = (current + 1) % count
		} else if current == 0 {
			current = count - 1
		} else {
			current--
		}
		if selectable == nil || selectable(current) {
			return current
		}
	}
	return -1
}

// DetectInsertedDrillChar reports a single drill character inserted immediately
// before caretByte. Text on either side of the insertion must be unchanged.
func DetectInsertedDrillChar(prev, cur string, caretByte int, style Style, allowGreater bool) (rune, bool) {
	if len(cur) != len(prev)+1 || caretByte < 1 || caretByte > len(cur) {
		return 0, false
	}
	at := caretByte - 1
	b := cur[at]
	if b != '/' && !(b == '\\' && style == StyleWindows) && !(b == '>' && allowGreater) {
		return 0, false
	}
	if cur[:at] != prev[:at] || cur[caretByte:] != prev[at:] {
		return 0, false
	}
	return rune(b), true
}

// StepUpSegment removes a completed directory segment. Root anchors and
// unresolved parent steps have no child to exit. With allowEmptyRoot, a
// single relative segment can return to the empty workspace prefix.
func StepUpSegment(raw string, style Style, allowEmptyRoot bool) (parentWithSep, exitedPath string, ok bool) {
	style = ResolveStyle(style, raw)
	if !HasTrailingSeparator(raw, style) {
		return "", "", false
	}
	exited := Normalize(raw, style)
	switch BaseName(exited, style) {
	case "", ".", "..":
		return "", "", false
	}
	if parent, found := Parent(exited, style); found {
		return WithTrailingSep(parent, style), exited, true
	}
	if allowEmptyRoot && !IsAbsolute(exited, style) {
		return "", exited, true
	}
	return "", "", false
}

// IsHiddenLeaf reports whether the final segment is a dotfile or dot directory.
// Hidden ancestor segments do not affect the result.
func IsHiddenLeaf(raw string, style Style) bool {
	if strings.IndexByte(raw, '\\') >= 0 && ResolveStyle(style, raw) == StyleWindows {
		raw = strings.TrimRight(raw, "/\\")
		raw = raw[strings.LastIndexAny(raw, "/\\")+1:]
	} else {
		raw = strings.TrimRight(raw, "/")
		raw = raw[strings.LastIndexByte(raw, '/')+1:]
	}
	return IsHiddenName(raw)
}

// NormalizeDrillPrefix canonicalizes separators and folds Windows case for
// prefix comparisons, preserving the distinction between a leaf and a prefix.
func NormalizeDrillPrefix(raw string, style Style) string {
	style = ResolveStyle(style, raw)
	if HasTrailingSeparator(raw, style) {
		raw = WithTrailingSep(raw, style)
	} else {
		raw = Normalize(raw, style)
	}
	if style == StyleWindows {
		return strings.ToLower(raw)
	}
	return raw
}
