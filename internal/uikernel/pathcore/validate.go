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

// MatchExtension reports whether name matches one of the allowed extensions.
// Empty allowed slice permits all files. Extensions may be passed with or
// without a leading dot (e.g. ".go" or "go"), matched case-insensitively.
func MatchExtension(name string, allowed []string) bool {
	if len(allowed) == 0 {
		return true
	}
	lowerName := strings.ToLower(strings.TrimSpace(name))
	if lowerName == "" {
		return false
	}
	for _, ext := range allowed {
		e := strings.ToLower(strings.TrimSpace(ext))
		if e == "" || e == "*" || e == ".*" {
			return true
		}
		if !strings.HasPrefix(e, ".") {
			e = "." + e
		}
		if strings.HasSuffix(lowerName, e) && len(lowerName) > len(e) {
			return true
		}
	}
	return false
}

// ValidateEntryName validates a proposed new child directory name against path
// syntax rules and existing sibling names. On POSIX, non-blank names preserve
// significant spaces so "log" and "log " remain distinct.
func ValidateEntryName(raw string, existing []string, style Style) NameProblem {
	if strings.TrimSpace(raw) == "" {
		return NameEmpty
	}
	resolved := ResolveStyle(style)
	name := raw
	if resolved == StyleWindows {
		name = strings.TrimSpace(raw)
	}
	if name == "." || name == ".." {
		return NameDotSegment
	}
	for _, r := range name {
		if r == 0 || r < 0x20 || r == '/' || r == '\\' {
			return NameInvalidChars
		}
		if resolved == StyleWindows {
			switch r {
			case '<', '>', ':', '"', '|', '?', '*':
				return NameInvalidChars
			}
		}
	}
	if resolved == StyleWindows {
		if strings.HasSuffix(name, ".") || strings.HasSuffix(raw, " ") {
			return NameReserved
		}
		base := name
		if dot := strings.IndexByte(base, '.'); dot >= 0 {
			base = base[:dot]
		}
		if isWindowsReservedDevice(base) {
			return NameReserved
		}
	}
	for _, ex := range existing {
		if resolved == StyleWindows {
			if strings.EqualFold(ex, name) {
				return NameDuplicate
			}
		} else if ex == name {
			return NameDuplicate
		}
	}
	return NameOK
}

func isWindowsReservedDevice(base string) bool {
	switch strings.ToUpper(base) {
	case "CON", "PRN", "AUX", "NUL",
		"COM1", "COM2", "COM3", "COM4", "COM5", "COM6", "COM7", "COM8", "COM9",
		"LPT1", "LPT2", "LPT3", "LPT4", "LPT5", "LPT6", "LPT7", "LPT8", "LPT9":
		return true
	default:
		return false
	}
}
