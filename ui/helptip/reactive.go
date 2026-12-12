package helptip

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type versionedOpenChange struct {
	fn  func(bool)
	rev uint64
}

func openChangeOpt(static func(bool), fn func() func(bool)) (read func() versionedOpenChange, dynamic bool) {
	if fn != nil {
		var rev uint64
		m := ui.NewMemoFunc(func() versionedOpenChange {
			rev++
			return versionedOpenChange{fn: fn(), rev: rev}
		}, nil)
		return m.Get, true
	}
	v := versionedOpenChange{fn: static, rev: 1}
	return func() versionedOpenChange { return v }, false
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
