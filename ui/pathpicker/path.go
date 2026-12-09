package pathpicker

import "github.com/mira-lake/mila-ui/internal/uikernel/pathcore"

// NormalizePath canonicalizes separators and resolves "." and ".." segments
// according to style while never escaping the root boundary ("/", "~", "C:\",
// or "\\server\share").
func NormalizePath(raw string, style PathStyle) string {
	return pathcore.Normalize(raw, style.toCore())
}

// IsRootPath reports whether raw normalizes to a root directory under style
// and cannot step any higher.
func IsRootPath(raw string, style PathStyle) bool {
	return pathcore.IsRoot(raw, style.toCore())
}

// ParentPath returns the parent directory of raw under style and reports
// whether moving up changed the path.
func ParentPath(raw string, style PathStyle) (string, bool) {
	return pathcore.Parent(raw, style.toCore())
}

// BaseName returns the final display segment of raw under style, or its root
// symbol when raw is already a root path.
func BaseName(raw string, style PathStyle) string {
	return pathcore.BaseName(raw, style.toCore())
}

// JoinPath joins dir and name using the separator for style and normalizes the
// result.
func JoinPath(dir, name string, style PathStyle) string {
	return pathcore.Join(dir, name, style.toCore())
}
