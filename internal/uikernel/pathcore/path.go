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
// UNC prefixes ("\\server\share"), or backslash separators outside POSIX roots.
func DetectStyle(hints ...string) Style {
	for _, raw := range hints {
		s := strings.TrimSpace(raw)
		if strings.HasPrefix(s, "/") || strings.HasPrefix(s, "~/") || isProtectedPOSIXRelative(s) {
			return StylePOSIX
		}
		if HasWindowsDrive(s) || hasUNCPrefix(s) || strings.ContainsRune(s, '\\') {
			return StyleWindows
		}
	}
	return StylePOSIX
}

// isProtectedPOSIXRelative reports whether s carries the "./" prefix emitted by
// relativeSpelling to shield a POSIX relative path whose leading segment would
// otherwise be inferred as a root or Windows anchor under StyleAuto.
func isProtectedPOSIXRelative(s string) bool {
	rest, ok := strings.CutPrefix(s, "./")
	if !ok {
		return false
	}
	return rest == "~" || strings.HasPrefix(rest, "~/") || hasPOSIXAutoAnchorHint(rest)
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
		norm := normalizeWindows(raw)
		// Removing separators or dot segments may leave only whitespace.
		if strings.TrimSpace(norm) == "" {
			return ""
		}
		return norm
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
	if (!rooted && hasPOSIXAutoAnchorHint(s)) || start >= len(s) || s[len(s)-1] == '/' {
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
		return relativeSpelling(strings.Join(segs, "/"), StylePOSIX)
	}
}

func collapseSegments(raw []string, rooted bool) []string {
	// Callers pass a private split buffer. Compact it in place.
	out := raw[:0]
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
		s := windowsSegment(raw)
		return HasWindowsDrive(s) || hasUNCPrefix(s) || strings.HasPrefix(s, `\`) || strings.HasPrefix(s, "/") || s == "~" || strings.HasPrefix(s, `~\`) || strings.HasPrefix(s, "~/")
	}
	return strings.HasPrefix(raw, "/") || raw == "~" || strings.HasPrefix(raw, "~/")
}

// IsRoot reports whether the normalized path cannot step any higher.
func IsRoot(raw string, style Style) bool {
	resolved := ResolveStyle(style, raw)
	return isRootNormalized(Normalize(raw, resolved), resolved)
}

func isRootNormalized(norm string, style Style) bool {
	if norm == "" || norm == "~" {
		return true
	}
	if style == StyleWindows {
		return windowsRootLen(norm) == len(norm)
	}
	return norm == "/"
}

// WithTrailingSep appends the canonical separator to norm when not already present.
func WithTrailingSep(raw string, style Style) string {
	resolved := ResolveStyle(style, raw)
	if resolved == StylePOSIX && len(raw) > 1 && raw[len(raw)-1] == '/' && raw != "//" && isCanonicalPOSIX(raw[:len(raw)-1]) {
		return raw
	}
	norm := Normalize(raw, resolved)
	return appendSeparator(norm, resolved)
}

func appendSeparator(norm string, resolved Style) string {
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
// Leading spaces in child names are significant in both styles.
func Join(dir, name string, style Style) string {
	style = ResolveStyle(style, dir, name)
	return Normalize(joinRaw(Normalize(dir, style), name, style), style)
}

func joinRaw(dir, name string, style Style) string {
	if name == "" {
		return dir
	}
	sep := Separator(style)
	if dir == "" || strings.HasSuffix(dir, sep) {
		return dir + name
	}
	return dir + sep + name
}

func isExplicitWindowsAnchor(raw string) bool {
	s := windowsSegment(raw)
	return HasWindowsDrive(s) || hasUNCPrefix(s) || strings.HasPrefix(s, `~\`)
}

func resolveRootStyle(style Style, rootPath, rawPath string) Style {
	if style == StylePOSIX || style == StyleWindows {
		return style
	}
	if strings.TrimSpace(rootPath) == "~" {
		return StylePOSIX
	}
	return DetectStyle(rootPath, rawPath)
}

// JoinRoot resolves rawPath against rootPath using style (or StyleAuto inferred
// from the supplied paths). Empty rawPath returns "", while empty rootPath or
// an already-absolute rawPath returns rawPath unchanged.
func JoinRoot(rootPath, rawPath string, style Style) string {
	if rawPath == "" {
		return ""
	}
	if rootPath == "" {
		return rawPath
	}
	if style == StyleAuto && isExplicitWindowsAnchor(rawPath) {
		return rawPath
	}
	resolved := resolveRootStyle(style, rootPath, rawPath)
	if IsAbsolute(rawPath, resolved) {
		return rawPath
	}
	return Join(rootPath, rawPath, resolved)
}

// RelativeToRoot strips a matching rootPath prefix from an absolute rawPath
// using style (or StyleAuto inferred from the supplied paths). Empty inputs,
// relative paths, paths equal to rootPath, and paths outside rootPath are
// returned unchanged.
func RelativeToRoot(rootPath, rawPath string, style Style) string {
	if rawPath == "" || rootPath == "" || !IsAbsolute(rawPath, style) {
		return rawPath
	}
	resolved := resolveRootStyle(style, rootPath, rawPath)
	normRoot := Normalize(rootPath, resolved)
	normRaw := Normalize(rawPath, resolved)
	if normRoot == "" || normRaw == "" {
		return rawPath
	}
	if tail, ok := trimPathPrefix(normRaw, normRoot, resolved); ok && tail != "" {
		return relativeSpelling(tail, resolved)
	}
	return rawPath
}

// Match the whitespace handling of DetectStyle for POSIX names that
// could otherwise be mistaken for a Windows drive, UNC, or Windows home prefix.
func hasPOSIXAutoAnchorHint(s string) bool {
	trimmed := strings.TrimSpace(s)
	return HasWindowsDrive(trimmed) || hasUNCPrefix(trimmed) || strings.HasPrefix(trimmed, `~\`)
}

// Protect a literal first component from being parsed as an anchor when
// the relative path is consumed with automatic style detection.
func relativeSpelling(path string, style Style) string {
	if path == "~" || strings.HasPrefix(path, "~"+Separator(style)) || (style == StylePOSIX && hasPOSIXAutoAnchorHint(path)) {
		return "." + Separator(style) + path
	}
	return path
}

// Parent returns the parent directory of raw and whether moving up changed the path.
func Parent(raw string, style Style) (string, bool) {
	style = ResolveStyle(style, raw)
	return parentNormalized(Normalize(raw, style), style)
}

func parentNormalized(norm string, style Style) (string, bool) {
	if isRootNormalized(norm, style) {
		return norm, false
	}
	idx := strings.LastIndex(norm, Separator(style))
	if idx < 0 || norm[idx+1:] == ".." {
		return norm, false
	}
	if idx == 0 || (style == StyleWindows && idx == 2 && HasWindowsDrive(norm)) {
		return norm[:idx+1], true
	}
	parent := norm[:idx]
	if strings.TrimSpace(parent) == "" {
		return norm, false
	}
	if style == StylePOSIX && !strings.HasPrefix(parent, "/") && !strings.HasPrefix(parent, "~") {
		parent = relativeSpelling(parent, style)
	}
	return parent, true
}

// BaseName returns the final display segment of raw (or its root symbol when at root).
func BaseName(raw string, style Style) string {
	style = ResolveStyle(style, raw)
	return baseNormalized(Normalize(raw, style), style)
}

func baseNormalized(norm string, style Style) string {
	if isRootNormalized(norm, style) {
		return norm
	}
	return norm[strings.LastIndex(norm, Separator(style))+1:]
}

// EqualPath compares two paths after normalization, folding Unicode case on Windows.
func EqualPath(a, b string, style Style) bool {
	resolved := ResolveStyle(style, a, b)
	na := Normalize(a, resolved)
	nb := Normalize(b, resolved)
	return equalName(na, nb, resolved)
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
	if equalName(norm, normHome, resolved) {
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
		s = strings.ReplaceAll(windowsSegment(raw), "/", `\`)
	}
	sep := Separator(resolved)
	rel := !IsAbsolute(s, resolved)
	trailing := strings.HasSuffix(s, sep)
	working := s
	if rel {
		working = joinRaw(normBase, s, resolved)
	}
	target := Normalize(working, resolved)
	parts := InputParts{Style: resolved, Dir: target, FullTarget: target, IsRelative: rel, HasTrailingSep: trailing}
	if trailing || s == "~" {
		return parts
	}
	if resolved == StyleWindows && !rel && windowsRootLen(s) == len(s) {
		parts.HasTrailingSep = HasTrailingSeparator(target, resolved)
		return parts
	}
	// Only a typed separator commits a final "." or ".." to navigation.
	idx := strings.LastIndex(s, sep)
	parts.Query = s[idx+1:]
	if idx < 0 {
		parts.Dir = normBase
	} else if parent, ok := parentNormalized(target, resolved); ok && parts.Query != "." && parts.Query != ".." {
		parts.Dir = parent
	} else {
		parts.Dir = Normalize(working[:len(working)-len(parts.Query)], resolved)
	}
	return parts
}

func trimPathPrefix(path, parent string, resolved Style) (string, bool) {
	sep := Separator(resolved)
	if resolved == StyleWindows && hasUNCPrefix(path) != hasUNCPrefix(parent) {
		return "", false
	}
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
