package helptip

import (
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func sectionSource(o Options) (func() []Section, bool) {
	if o.SectionsFunc == nil {
		return readers.Fixed(slices.Clone(o.Sections)), false
	}
	data := ui.NewMemoFunc(func() *[]Section {
		v := slices.Clone(o.SectionsFunc())
		return &v
	}, nil)
	return func() []Section { return *data.Get() }, true
}

type versionedOpenChange struct {
	fn  func(bool)
	rev uint64
}

func openChangeOpt(static func(bool), fn func() func(bool)) (read ui.Reader[*versionedOpenChange]) {
	if fn != nil {
		var rev uint64
		return ui.NewMemoFunc(func() *versionedOpenChange {
			rev++
			return &versionedOpenChange{fn: fn(), rev: rev}
		}, nil)
	}
	v := versionedOpenChange{fn: static, rev: 1}
	return ui.NewSignal(&v)
}

func oledStrokeAttr(tok theme.Tokens, framed, active bool) s.Attr {
	if !tok.Traits.StrokeElevation {
		return s.Attr{}
	}
	restShadow := s.Shadow(s.BoxShadow{})
	if active {
		restShadow = theme.InsideStrokeStyle(theme.BorderWidthBase, tok.Selection.Border)
	} else if framed {
		restShadow = theme.InsideStrokeStyle(theme.BorderWidthBase, tok.Border.Control)
	}
	focusWidth := theme.BorderWidthBase
	if tok.Focus.Width > theme.BorderWidthStrong {
		focusWidth = tok.Focus.Width
	}
	hoverStroke := theme.InsideStrokeStyle(theme.BorderWidthBase, tok.Border.Strong)
	if active {
		hoverStroke = theme.InsideStrokeStyle(theme.BorderWidthBase, tok.Selection.Border)
	}
	return s.Of(
		s.Background(tok.Surface.Canvas),
		s.BorderColor(s.Transparent),
		restShadow,
		s.Hover(s.Background(tok.Surface.Canvas), hoverStroke),
		s.Pressed(s.Background(tok.Surface.Canvas), hoverStroke),
		s.Focused(hoverStroke),
		s.FocusVisible(theme.InsideStrokeStyle(focusWidth, tok.Focus.Ring)),
		s.Disabled(s.Background(s.Transparent), s.BorderColor(s.Transparent), s.Shadow(s.BoxShadow{})),
	)
}
