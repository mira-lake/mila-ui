//go:build !mila_enhanced

package markdown

// HeadingTrackingAvailable reports whether committed-layout notifications are
// available. The official SDK compiles without them; enhanced builds provide them.
func HeadingTrackingAvailable() bool { return false }
