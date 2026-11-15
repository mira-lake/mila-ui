//go:build !mila_enhanced

package markdown

import "github.com/egoist/mygo/ui"

type nativeFind struct{}

func (*nativeFind) count() int   { return 0 }
func (*nativeFind) current() int { return 0 }
func (*nativeFind) move(int)     {}

// FindAvailable reports whether this build includes native Markdown search support.
func FindAvailable() bool                 { return false }
func (*MarkdownState) configureFind(bool) {}

func findComposing(k ui.TextKey) bool { return false }

func (*nativeFind) focusReading(ui.Element) {}
