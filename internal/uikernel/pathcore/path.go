package pathcore

import (
	"strconv"
	"strings"
)

// Style identifies the path syntax rules used for parsing and formatting.
type Style uint8

const (
	// StyleAuto infers POSIX or Windows rules from supplied paths.
	StyleAuto Style = iota
	// StylePOSIX uses '/' separators and POSIX roots ('/' and '~').
	StylePOSIX
	// StyleWindows uses '\' separators and Windows drive or UNC roots.
	StyleWindows
)

// Segment describes one clickable step in a breadcrumb path trail.
type Segment struct {
	Label  string
	Path   string
	IsRoot bool
	IsHome bool
}

// InputParts splits raw editable path or filter text into its browsed base
// directory and trailing query segment.
type InputParts struct {
	Style          Style
	Dir            string
	Query          string
	HasTrailingSep bool
	FullTarget     string
	IsRelative     bool
}

// DetectStyle infers StyleWindows or StylePOSIX from one or more path hints.
// Windows paths are detected by drive prefixes (such as "C:\" or "D:/"),
// UNC prefixes ("\\server\share"), or backslash separators.
func DetectStyle(hints ...string) Style {
	for _, raw := range hints {
		s := strings.TrimSpace(raw)
		if s == "" {
			continue
		}
		if HasWindowsDrive(s) || hasUNCPrefix(s) || strings.ContainsRune(s, '\\') {
			return StyleWindows
		}
	}
	return StylePOSIX
}

// ResolveStyle resolves StyleAuto using hints, falling back to StylePOSIX.
func ResolveStyle(style Style, hints ...string) Style {
	if style == StylePOSIX || style == StyleWindows {
		return style
	}
	return DetectStyle(hints...)
}

// Separator returns the canonical path separator for style.
func Separator(style Style) string {
	if style == StyleWindows {
		return `\`
	}
	return "/"
}

// HasTrailingSeparator reports whether raw ends with a path separator.
func HasTrailingSeparator(raw string, style Style) bool {
	if raw == "" {
		return false
	}
	last := raw[len(raw)-1]
	if last == '/' {
		return true
	}
	if last != '\\' {
		return false
	}
	return ResolveStyle(style, raw) == StyleWindows
}

// Normalize canonicalizes separators and resolves "." and ".." segments while
// never escaping the root boundary ("/", "~", "C:\", or "\\server\share").
// POSIX paths preserve leading and trailing spaces in non-blank segment names.
func Normalize(raw string, style Style) string {
	if strings.TrimSpace(raw) == "" {
		return ""
	}
	resolved := ResolveStyle(style, raw)
	if resolved == StyleWindows {
		return normalizeWindows(strings.TrimSpace(raw))
	}
	return normalizePOSIX(raw)
}

func isCanonicalPOSIX(s string) bool {
	if s == "" {
		return false
	}
	if s == "/" || s == "~" {
		return true
	}
	start := 0
	rooted := false
	switch {
	case s[0] == '/':
		start = 1
		rooted = true
	case len(s) >= 2 && s[0] == '~' && s[1] == '/':
		start = 2
		rooted = true
	}
	if start >= len(s) || s[len(s)-1] == '/' {
		return false
	}
	segStart := start
	segCount := 0
	for i := start; i <= len(s); i++ {
		if i < len(s) && s[i] != '/' {
			continue
		}
		segLen := i - segStart
		if segLen == 0 {
			return false
		}
		if segLen == 1 && s[segStart] == '.' {
			return false
		}
		if segLen == 2 && s[segStart] == '.' && s[segStart+1] == '.' {
			return false
		}
		segCount++
		segStart = i + 1
	}
	if !rooted && segCount == 1 && strings.TrimSpace(s) == "" {
		return false
	}
	return true
}

func normalizePOSIX(s string) string {
	if isCanonicalPOSIX(s) {
		return s
	}
	if len(s) > 1 && s[len(s)-1] == '/' && isCanonicalPOSIX(s[:len(s)-1]) {
		return s[:len(s)-1]
	}
	isAbs := strings.HasPrefix(s, "/")
	isHome := !isAbs && (s == "~" || strings.HasPrefix(s, "~/"))

	rest := s
	switch {
	case isAbs:
		rest = strings.TrimLeft(s, "/")
	case isHome:
		rest = strings.TrimPrefix(s, "~")
		rest = strings.TrimLeft(rest, "/")
	}

	segs := collapseSegments(strings.Split(rest, "/"), isAbs || isHome)
	switch {
	case isAbs:
		return "/" + strings.Join(segs, "/")
	case isHome:
		if len(segs) == 0 {
			return "~"
		}
		return "~/" + strings.Join(segs, "/")
	default:
		if len(segs) == 0 {
			return "."
		}
		if len(segs) == 1 && strings.TrimSpace(segs[0]) == "" {
			return ""
		}
		return strings.Join(segs, "/")
	}
}

func normalizeWindows(s string) string {
	// Convert forward slashes to backslashes for consistent Windows processing.
	clean := strings.ReplaceAll(s, "/", `\`)

	if hasUNCPrefix(clean) {
		rest := strings.TrimLeft(clean, `\`)
		parts := strings.Split(rest, `\`)
		var nonEmpty []string
		for _, p := range parts {
			if p != "" {
				nonEmpty = append(nonEmpty, p)
			}
		}
		if len(nonEmpty) == 0 {
			return `\\`
		}
		if len(nonEmpty) == 1 {
			return `\\` + nonEmpty[0]
		}
		root := `\\` + nonEmpty[0] + `\` + nonEmpty[1]
		segs := collapseSegments(nonEmpty[2:], true)
		if len(segs) == 0 {
			return root
		}
		return root + `\` + strings.Join(segs, `\`)
	}

	if HasWindowsDrive(clean) {
		drive := strings.ToUpper(clean[:1]) + ":"
		rest := strings.TrimLeft(clean[2:], `\`)
		segs := collapseSegments(strings.Split(rest, `\`), true)
		return drive + `\` + strings.Join(segs, `\`)
	}

	if clean == "~" || strings.HasPrefix(clean, `~\`) {
		rest := strings.TrimLeft(strings.TrimPrefix(clean, "~"), `\`)
		segs := collapseSegments(strings.Split(rest, `\`), true)
		if len(segs) == 0 {
			return "~"
		}
		return `~\` + strings.Join(segs, `\`)
	}

	isRooted := strings.HasPrefix(clean, `\`)
	rest := strings.TrimLeft(clean, `\`)
	segs := collapseSegments(strings.Split(rest, `\`), isRooted)
	if isRooted {
		return `\` + strings.Join(segs, `\`)
	}
	if len(segs) == 0 {
		return "."
	}
	if HasWindowsDrive(segs[0]) {
		return strings.ToUpper(segs[0]) + `\` + strings.Join(segs[1:], `\`)
	}
	return strings.Join(segs, `\`)
}

func collapseSegments(raw []string, rooted bool) []string {
	out := make([]string, 0, len(raw))
	for _, seg := range raw {
		switch seg {
		case "", ".":
			continue
		case "..":
			if len(out) > 0 && out[len(out)-1] != ".." {
				out = out[:len(out)-1]
			} else if !rooted {
				out = append(out, "..")
			}
		default:
			out = append(out, seg)
		}
	}
	return out
}

// HasWindowsDrive reports whether s begins with a Windows drive prefix
// (such as "C:", "C:\", or "D:/").
func HasWindowsDrive(s string) bool {
	if len(s) < 2 || s[1] != ':' {
		return false
	}
	c := s[0]
	if !((c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z')) {
		return false
	}
	return len(s) == 2 || s[2] == '\\' || s[2] == '/'
}

func hasUNCPrefix(s string) bool {
	return strings.HasPrefix(s, `\\`)
}

// IsAbsolute reports whether raw carries a root, home tilde, drive, or UNC anchor.
func IsAbsolute(raw string, style Style) bool {
	if strings.TrimSpace(raw) == "" {
		return false
	}
	resolved := ResolveStyle(style, raw)
	if resolved == StyleWindows {
		s := strings.TrimSpace(raw)
		return HasWindowsDrive(s) || hasUNCPrefix(s) || strings.HasPrefix(s, `\`) || strings.HasPrefix(s, "/") || s == "~" || strings.HasPrefix(s, `~\`) || strings.HasPrefix(s, "~/")
	}
	return strings.HasPrefix(raw, "/") || raw == "~" || strings.HasPrefix(raw, "~/")
}

// IsRoot reports whether the normalized path cannot step any higher.
func IsRoot(raw string, style Style) bool {
	resolved := ResolveStyle(style, raw)
	norm := Normalize(raw, resolved)
	if norm == "" {
		return true
	}
	if resolved == StyleWindows {
		if norm == `\` || norm == `\\` || norm == "~" {
			return true
		}
		if len(norm) == 3 && HasWindowsDrive(norm) && norm[2] == '\\' {
			return true
		}
		if hasUNCPrefix(norm) {
			parts := strings.Split(strings.TrimPrefix(norm, `\\`), `\`)
			return len(parts) <= 2
		}
		return false
	}
	return norm == "/" || norm == "~"
}

// WithTrailingSep appends the canonical separator to norm when not already present.
func WithTrailingSep(raw string, style Style) string {
	resolved := ResolveStyle(style, raw)
	if resolved == StylePOSIX && len(raw) > 1 && raw[len(raw)-1] == '/' && raw != "//" && isCanonicalPOSIX(raw[:len(raw)-1]) {
		return raw
	}
	norm := Normalize(raw, resolved)
	if norm == "" {
		return ""
	}
	sep := Separator(resolved)
	if strings.HasSuffix(norm, sep) {
		return norm
	}
	return norm + sep
}

// Join joins dir and name using the active style's separator and normalizes.
// On POSIX, name preserves significant leading and trailing spaces.
func Join(dir, name string, style Style) string {
	resolved := ResolveStyle(style, dir, name)
	normDir := Normalize(dir, resolved)
	cleanName := name
	if resolved == StyleWindows {
		cleanName = strings.TrimSpace(name)
	}
	if cleanName == "" {
		return normDir
	}
	if normDir == "" {
		return Normalize(cleanName, resolved)
	}
	sep := Separator(resolved)
	if strings.HasSuffix(normDir, sep) {
		return Normalize(normDir+cleanName, resolved)
	}
	return Normalize(normDir+sep+cleanName, resolved)
}

// JoinRoot resolves rawPath against rootPath using style (or StyleAuto inferred
// from the supplied paths). Empty rawPath returns "", while empty rootPath or
// an already-absolute rawPath returns rawPath unchanged.
func JoinRoot(rootPath, rawPath string, style Style) string {
	if rawPath == "" {
		return ""
	}
	if rootPath == "" || IsAbsolute(rawPath, style) {
		return rawPath
	}
	return Join(rootPath, rawPath, style)
}

// RelativeToRoot strips a matching rootPath prefix from an absolute rawPath
// using style (or StyleAuto inferred from the supplied paths). Empty inputs,
// relative paths, paths equal to rootPath, and paths outside rootPath are
// returned unchanged.
func RelativeToRoot(rootPath, rawPath string, style Style) string {
	if rawPath == "" || rootPath == "" || !IsAbsolute(rawPath, style) {
		return rawPath
	}
	resolved := ResolveStyle(style, rootPath, rawPath)
	normRoot := Normalize(rootPath, resolved)
	normRaw := Normalize(rawPath, resolved)
	if normRoot == "" || normRaw == "" {
		return rawPath
	}
	if tail, ok := trimPathPrefix(normRaw, normRoot, resolved); ok && tail != "" {
		return tail
	}
	return rawPath
}

// Parent returns the parent directory of raw and whether moving up changed the path.
func Parent(raw string, style Style) (string, bool) {
	resolved := ResolveStyle(style, raw)
	norm := Normalize(raw, resolved)
	if norm == "" || IsRoot(norm, resolved) {
		return norm, false
	}
	sep := Separator(resolved)
	idx := strings.LastIndex(norm, sep)
	if idx < 0 {
		return norm, false
	}
	if resolved == StyleWindows {
		if HasWindowsDrive(norm) && idx <= 2 {
			return norm[:3], true
		}
		if hasUNCPrefix(norm) {
			rest := strings.TrimPrefix(norm, `\\`)
			parts := strings.Split(rest, `\`)
			if len(parts) <= 2 {
				return norm, false
			}
			return `\\` + strings.Join(parts[:len(parts)-1], `\`), true
		}
		if idx == 0 {
			return `\`, true
		}
		return norm[:idx], true
	}
	if idx == 0 {
		return "/", true
	}
	return norm[:idx], true
}

// BaseName returns the final display segment of raw (or its root symbol when at root).
func BaseName(raw string, style Style) string {
	resolved := ResolveStyle(style, raw)
	norm := Normalize(raw, resolved)
	if norm == "" || IsRoot(norm, resolved) {
		return norm
	}
	sep := Separator(resolved)
	idx := strings.LastIndex(norm, sep)
	if idx < 0 || idx+1 >= len(norm) {
		return norm
	}
	return norm[idx+1:]
}

// EqualPath compares two paths after normalization, folding ASCII case on Windows.
func EqualPath(a, b string, style Style) bool {
	resolved := ResolveStyle(style, a, b)
	na := Normalize(a, resolved)
	nb := Normalize(b, resolved)
	if resolved == StyleWindows {
		return strings.EqualFold(na, nb)
	}
	return na == nb
}

// CompactHome replaces a matching homePath prefix with "~" for concise display.
func CompactHome(raw, homePath string, style Style) string {
	resolved := ResolveStyle(style, raw, homePath)
	norm := Normalize(raw, resolved)
	if homePath == "" || norm == "" {
		return norm
	}
	normHome := Normalize(homePath, resolved)
	if normHome == "" || normHome == "~" {
		return norm
	}
	if EqualPath(norm, normHome, resolved) {
		return "~"
	}
	sep := Separator(resolved)
	if tail, ok := trimPathPrefix(norm, normHome, resolved); ok {
		return "~" + sep + tail
	}
	return norm
}

// SplitInput splits editable omnibar/input text into the browsed base directory
// and the active trailing filter segment. Relative paths (with or without a
// trailing separator) resolve against baseDir.
func SplitInput(raw, baseDir string, style Style) InputParts {
	resolved := ResolveStyle(style, raw, baseDir)
	normBase := Normalize(baseDir, resolved)

	if strings.TrimSpace(raw) == "" {
		return InputParts{
			Style:      resolved,
			Dir:        normBase,
			Query:      "",
			FullTarget: normBase,
			IsRelative: true,
		}
	}

	s := raw
	if resolved == StyleWindows {
		s = strings.TrimSpace(raw)
	}

	isRel := !IsAbsolute(s, resolved)
	hasSep := strings.ContainsRune(s, '/')
	if resolved == StyleWindows {
		hasSep = hasSep || strings.ContainsRune(s, '\\') || HasWindowsDrive(s)
	}

	// Plain filter text with no separator and no root/tilde/drive prefix filters baseDir.
	if !hasSep && s != "~" && isRel {
		target := s
		if normBase != "" {
			target = Join(normBase, s, resolved)
		}
		return InputParts{
			Style:          resolved,
			Dir:            normBase,
			Query:          s,
			HasTrailingSep: false,
			FullTarget:     target,
			IsRelative:     true,
		}
	}

	// Exact root or bare "~" stays browsed at that root.
	if !isRel && IsRoot(s, resolved) {
		dir := Normalize(s, resolved)
		return InputParts{
			Style:          resolved,
			Dir:            dir,
			Query:          "",
			HasTrailingSep: HasTrailingSeparator(s, resolved) || HasTrailingSeparator(dir, resolved),
			FullTarget:     dir,
			IsRelative:     false,
		}
	}

	// Relative paths containing separators (including trailing-separator paths
	// such as "sub/" or "../other/") resolve relative to baseDir before splitting.
	working := s
	if isRel && normBase != "" {
		sep := Separator(resolved)
		if strings.HasSuffix(normBase, sep) {
			working = normBase + s
		} else {
			working = normBase + sep + s
		}
	}

	if HasTrailingSeparator(s, resolved) {
		dir := Normalize(working, resolved)
		return InputParts{
			Style:          resolved,
			Dir:            dir,
			Query:          "",
			HasTrailingSep: true,
			FullTarget:     dir,
			IsRelative:     isRel,
		}
	}

	// Split at the final separator so the leaf becomes the live filter query.
	lastIdx := strings.LastIndexByte(working, '/')
	if resolved == StyleWindows {
		if bs := strings.LastIndexByte(working, '\\'); bs > lastIdx {
			lastIdx = bs
		}
	}
	if lastIdx < 0 {
		return InputParts{
			Style:      resolved,
			Dir:        normBase,
			Query:      s,
			FullTarget: Join(normBase, s, resolved),
			IsRelative: isRel,
		}
	}

	rawBase := working[:lastIdx+1]
	leaf := working[lastIdx+1:]
	dir := Normalize(rawBase, resolved)

	// If leaf is "." or "..", keep it as query text until a trailing separator
	// is typed, while still computing the normalized FullTarget.
	full := Join(dir, leaf, resolved)
	return InputParts{
		Style:          resolved,
		Dir:            dir,
		Query:          leaf,
		HasTrailingSep: false,
		FullTarget:     full,
		IsRelative:     isRel,
	}
}

func trimPathPrefix(path, parent string, resolved Style) (string, bool) {
	sep := Separator(resolved)
	prefix := parent
	if !strings.HasSuffix(prefix, sep) {
		prefix += sep
	}
	if strings.HasPrefix(path, prefix) {
		return path[len(prefix):], true
	}
	if resolved == StyleWindows {
		// Equal-fold components may have different byte lengths. Consume
		// complete components on both sides and return the target's tail.
		for prefix != "" {
			var a, b string
			var found bool
			a, prefix, _ = strings.Cut(prefix, sep)
			b, path, found = strings.Cut(path, sep)
			if !found || !strings.EqualFold(a, b) {
				return "", false
			}
		}
		return path, path != ""
	}
	return "", false
}

// FormatCompactSize formats a byte count into a restrained tabular-friendly string.
func FormatCompactSize(bytes int64) string {
	if bytes < 0 {
		return ""
	}
	const (
		kb = 1024
		mb = 1024 * kb
		gb = 1024 * mb
	)
	var buf [32]byte
	switch {
	case bytes < kb:
		b := strconv.AppendInt(buf[:0], bytes, 10)
		return string(append(b, " B"...))
	case bytes < mb:
		return formatCompactUnit(buf[:0], float64(bytes)/kb, " KB", true)
	case bytes < gb:
		return formatCompactUnit(buf[:0], float64(bytes)/mb, " MB", true)
	default:
		return formatCompactUnit(buf[:0], float64(bytes)/gb, " GB", false)
	}
}

func formatCompactUnit(buf []byte, v float64, unit string, dropDecimalAt100 bool) string {
	prec := 1
	if dropDecimalAt100 && v >= 100 {
		prec = 0
	}
	buf = strconv.AppendFloat(buf, v, 'f', prec, 64)
	return string(append(buf, unit...))
}
