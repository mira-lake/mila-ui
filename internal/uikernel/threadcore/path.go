package threadcore

import (
	"path"
	"strconv"
	"strings"
)

const literalPathSeparators = `/\`

// GitPathParts splits a Git repository-relative path strictly on '/' while
// preserving literal backslashes inside file or directory names.
func GitPathParts(raw string) (dir, base string) {
	cleaned := strings.TrimPrefix(path.Clean(raw), "./")
	dir = path.Dir(cleaned)
	if dir == "." || dir == "/" || dir == "" {
		dir = ""
	}
	base = path.Base(cleaned)
	return dir, base
}

// PathBaseOrTitle returns the final path segment of rawPath, or title when
// rawPath trims to empty.
func PathBaseOrTitle(rawPath, title string) string {
	trimmed := strings.TrimRight(rawPath, literalPathSeparators)
	if trimmed != "" {
		if idx := strings.LastIndexAny(trimmed, literalPathSeparators); idx >= 0 && idx+1 < len(trimmed) {
			return trimmed[idx+1:]
		}
		return trimmed
	}
	return title
}

// EncodeCompositeKey joins namespace and value using unambiguous length-prefix
// encoding ("<len(namespace)>:<namespace>:<value>") so distinct pairs never
// collide regardless of embedded delimiters or control bytes.
func EncodeCompositeKey(namespace, value string) string {
	var lenBuf [20]byte
	lenBytes := strconv.AppendInt(lenBuf[:0], int64(len(namespace)), 10)
	var b strings.Builder
	b.Grow(len(lenBytes) + 1 + len(namespace) + 1 + len(value))
	b.Write(lenBytes)
	b.WriteByte(':')
	b.WriteString(namespace)
	b.WriteByte(':')
	b.WriteString(value)
	return b.String()
}

func asciiLowerByte(b byte) byte {
	if b >= 'A' && b <= 'Z' {
		return b + ('a' - 'A')
	}
	return b
}

func isASCIIString(s string) bool {
	for i := range len(s) {
		if s[i] >= 0x80 {
			return false
		}
	}
	return true
}

// NormalizeQuery trims surrounding whitespace and lowercases raw. Already
// trimmed lowercase ASCII queries return without heap allocation.
func NormalizeQuery(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return ""
	}
	for i := range len(trimmed) {
		b := trimmed[i]
		if b >= 0x80 || (b >= 'A' && b <= 'Z') {
			return strings.ToLower(trimmed)
		}
	}
	return trimmed
}

// ContainsFold reports whether s contains lowerNeedle case-insensitively,
// assuming lowerNeedle is already lowercased (for example via NormalizeQuery).
// Pure-ASCII inputs match in place with zero heap allocations.
func ContainsFold(s, lowerNeedle string) bool {
	if lowerNeedle == "" {
		return true
	}
	if !isASCIIString(s) || !isASCIIString(lowerNeedle) {
		return strings.Contains(strings.ToLower(s), lowerNeedle)
	}
	nLen := len(lowerNeedle)
	if nLen > len(s) {
		return false
	}
	first := lowerNeedle[0]
	limit := len(s) - nLen
	for i := 0; i <= limit; i++ {
		if asciiLowerByte(s[i]) != first {
			continue
		}
		match := true
		for j := 1; j < nLen; j++ {
			if asciiLowerByte(s[i+j]) != lowerNeedle[j] {
				match = false
				break
			}
		}
		if match {
			return true
		}
	}
	return false
}
