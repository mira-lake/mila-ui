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
			matchColor := tok.Accent.Blue.Surface
			active := tok.Accent.Brand.Border
			if tok.Mode == theme.AppearanceBlack {
				// Pure-black surfaces use SurfacePressed so non-current matches
				// remain visibly distinct while preserving AA text contrast.
				matchColor = tok.Accent.Blue.SurfacePressed
				// Black-mode accent borders use elevated opacity for 1px strokes;
				// blend toward SurfacePressed so inline find fills preserve AA text contrast.
				active = active.Mix(tok.Accent.Brand.SurfacePressed, 0.45)
			}
			s.find.native.MatchColor = matchColor
			s.find.native.CurrentColor = active
		}
		s.Native.Find = &s.find.native.FindState
	}
}

func (f *nativeFind) count() int                   { return f.Count() }
func (f *nativeFind) current() int                 { return f.Current() }
func (f *nativeFind) move(delta int)               { f.Move(delta) }
func (f *nativeFind) focusReading(view ui.Element) { f.FocusReading(view) }
