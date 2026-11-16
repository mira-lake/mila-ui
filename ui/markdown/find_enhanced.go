//go:build mila_enhanced

package markdown

import "github.com/egoist/mygo/ui"

import native "github.com/egoist/mygo/ui/markdown"

type nativeFind struct{ native.FindState }

// FindAvailable reports whether this build includes native Markdown search support.
func FindAvailable() bool { return true }

func (s *MarkdownState) configureFind(enabled bool) {
	s.Native.Find = nil
	if enabled && s.find.open {
		s.find.native.Query = s.find.query
		s.Native.Find = &s.find.native.FindState
	}
}

func findComposing(k ui.TextKey) bool { return k.Composing() }

func (f *nativeFind) count() int                   { return f.Count() }
func (f *nativeFind) current() int                 { return f.Current() }
func (f *nativeFind) move(delta int)               { f.Move(delta) }
func (f *nativeFind) focusReading(view ui.Element) { f.FocusReading(view) }
