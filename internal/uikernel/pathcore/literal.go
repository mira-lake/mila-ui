package pathcore

import "strings"

const literalSeparators = "/\\"

// LiteralBase returns the final component without rewriting path separators.
func LiteralBase(raw string) string {
	_, base := splitLiteral(raw)
	return base
}

// LiteralDir returns the parent prefix without resolving dot components.
func LiteralDir(raw string) string {
	dir, _ := splitLiteral(raw)
	return dir
}

func splitLiteral(raw string) (dir, base string) {
	if raw == "" {
		return ".", "."
	}
	root := 0
	switch {
	case hasWindowsDrive(raw):
		root = min(len(raw), 3)
	case hasUNCPrefix(raw):
		root = len(raw)
		server := strings.IndexAny(raw[2:], literalSeparators)
		if server >= 0 {
			shareStart := 3 + server
			if end := strings.IndexAny(raw[shareStart:], literalSeparators); end >= 0 {
				root = shareStart + end
			}
		}
	case strings.ContainsRune(literalSeparators, rune(raw[0])):
		root = 1
	}
	tail := strings.TrimRight(raw[root:], literalSeparators)
	if tail == "" {
		return raw[:root], raw[:root]
	}
	i := strings.LastIndexAny(tail, literalSeparators)
	if i < 0 && root == 0 {
		return ".", tail
	}
	end := root + len(strings.TrimRight(tail[:max(0, i)], literalSeparators))
	parent := raw[:end]
	return parent, tail[i+1:]
}
