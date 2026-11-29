//go:build mila_enhanced

package markdown

import (
	"github.com/egoist/mygo/ui"
	native "github.com/egoist/mygo/ui/markdown"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type nativeFind struct{ native.FindState }

// FindAvailable reports whether this build includes native Markdown search support.
func FindAvailable() bool { return true }

func (s *State) configureFind(enabled bool) {
	s.Native.Find = nil
	if enabled && s.find.session != nil {
		s.find.native.Query = s.find.query
		if s.face != nil {
			tok := theme.TokensFor(s.face)
			s.find.native.MatchColor = tok.Selection.Mark.Alpha(.18)
			activeAlpha := float32(.44)
			if tok.HighContrast {
				activeAlpha = .52
			}
			s.find.native.CurrentColor = tok.Brand.Primary.Alpha(activeAlpha)
		}
		s.Native.Find = &s.find.native.FindState
	}
}

func (f *nativeFind) count() int                   { return f.Count() }
func (f *nativeFind) current() int                 { return f.Current() }
func (f *nativeFind) move(delta int)               { f.Move(delta) }
func (f *nativeFind) focusReading(view ui.Element) { f.FocusReading(view) }
