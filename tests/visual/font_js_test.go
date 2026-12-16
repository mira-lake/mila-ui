//go:build js

package visual_test

import "testing"

func requireVisualFontFamily(t *testing.T) string {
	t.Helper()
	t.Skip("visual regression baseline skipped: native software rasterizer and embedded desktop fonts are unavailable on js")
	return ""
}
