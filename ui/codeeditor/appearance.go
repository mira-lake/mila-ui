package codeeditor

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type appearance struct {
	face   theme.Appearance
	syntax *editor.Theme
	font   string
}

// Raw Themed scopes can change independently of the adopted token reader.
// Sample the parent outside the code theme and publish only the latest paint.
func (v *view) appearance(root ui.Element) *ui.Memo[*appearance] {
	base := theme.TokensOf()
	override := ui.NewSignal[*ui.Theme](nil)
	var latest *ui.Theme
	pending := false
	root.Children(func() {
		ui.Box().Style(s.Position(s.Absolute), s.Insets(0)).PassThrough(true).IgnoreInput(true).AccessHidden(true).Draw(func(p *ui.Painter, _ ui.Rect) {
			current := p.Theme()
			if parent := base.Peek().Native; current != nil && parent != nil && *parent == *current {
				current = nil
			}
			latest = current
			old := override.Peek()
			if pending || current == old || current != nil && old != nil && *current == *old {
				return
			}
			pending = true
			v.c.Post(func() {
				pending = false
				if root.Valid() {
					override.Set(latest)
				}
			})
		})
	})
	var cache codeblock.AppearanceState
	return ui.NewMemo(func() *appearance {
		tok := base.Get()
		if raw := override.Get(); raw != nil {
			tok = theme.TokensPtrFor(raw)
		}
		o := v.o
		face, syntax := cache.ResolveFor(tok, value(o.Style, o.StyleFunc), value(o.ColorMode, o.ColorModeFunc), value(o.Theme, o.ThemeFunc))
		return &appearance{face, syntax, tok.Typography.MonoFont}
	})
}
