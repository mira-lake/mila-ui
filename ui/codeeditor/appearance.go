package codeeditor

import (
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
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
	tokens := paintutil.ObserveTheme(root)
	var cache codeblock.AppearanceState
	return ui.NewMemo(func() *appearance {
		tok := tokens.Get()
		o := v.o
		face, syntax := cache.ResolveFor(tok, readers.Resolve(o.Style, o.StyleFunc), readers.Resolve(o.ColorMode, o.ColorModeFunc), readers.Resolve(o.Theme, o.ThemeFunc))
		return &appearance{face, syntax, tok.Typography.MonoFont}
	})
}
