package pathcore

import "strings"

// NameProblem classifies validation failures for a new directory name.
type NameProblem uint8

const (
	// NameOK indicates the directory name is valid and unique.
	NameOK NameProblem = iota
	// NameEmpty indicates the trimmed name is empty.
	NameEmpty
	// NameDotSegment indicates "." or "..".
	NameDotSegment
	// NameInvalidChars indicates path separators, control characters, or Windows-disallowed characters.
	NameInvalidChars
	// NameReserved indicates a reserved Windows device name or trailing dot/space.
	NameReserved
	// NameDuplicate indicates an entry with the same name already exists in the parent directory.
	NameDuplicate
)

// IsHiddenName reports whether a file or directory name follows dotfile hiding conventions.
func IsHiddenName(name string) bool {
	return strings.HasPrefix(name, ".") && name != "." && name != ".."
}

// ShouldRevealHidden reports whether hidden dotfiles should be displayed,
// honoring the user's explicit preference or an active leading-dot query.
func ShouldRevealHidden(showHiddenPref bool, query string) bool {
	if showHiddenPref {
		return true
	}
	trimmed := strings.TrimSpace(query)
	return strings.HasPrefix(trimmed, ".")
}

// ValidateEntryName validates a proposed new child directory name against path
// syntax rules and existing sibling names. On POSIX, non-blank names preserve
// significant spaces so "log" and "log " remain distinct.
func ValidateEntryName(raw string, existing []string, style Style) NameProblem {
	resolved := ResolveStyle(style)
	name := CreationName(raw, resolved)
	if problem := validateSegment(name, resolved); problem != NameOK {
		return problem
	}
	if resolved == StyleWindows && strings.HasSuffix(raw, " ") {
		return NameReserved
	}
	for _, ex := range existing {
		if equalName(ex, name, resolved) {
			return NameDuplicate
		}
	}
	return NameOK
}

// validateSegment checks an already parsed leaf without applying draft trimming.
func validateSegment(name string, resolved Style) NameProblem {
	if strings.TrimSpace(name) == "" {
		return NameEmpty
	}
	if name == "." || name == ".." {
		return NameDotSegment
	}
	for _, r := range name {
		if r < 0x20 || r == '/' {
			return NameInvalidChars
		}
		if resolved == StyleWindows {
			switch r {
			case '\\', '<', '>', ':', '"', '|', '?', '*':
				return NameInvalidChars
			}
		}
	}
	if resolved == StyleWindows && windowsReserved(name) {
		return NameReserved
	}
	return NameOK
}

// validMissingPath checks the components that automatic creation may need to
// add. The normalized target can start with an anchor or unresolved parents.
func validMissingPath(target string, style Style) bool {
	if style == StyleWindows {
		target = target[windowsRootLen(target):]
	} else if target == "~" {
		return false
	}
	hasLeaf := false
	for part := range strings.SplitSeq(target, Separator(style)) {
		switch part {
		case "", ".", "..":
			continue
		}
		if validateSegment(part, style) != NameOK {
			return false
		}
		hasLeaf = true
	}
	return hasLeaf
}
