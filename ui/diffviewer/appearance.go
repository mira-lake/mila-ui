package diffviewer

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uikernel/diffviewercore"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type appearance struct {
	face   theme.Appearance
	syntax *editor.Theme
	font   string
	diff   theme.DiffTokens
	muted  s.Color
}

// Sample raw Themed scopes outside the local code palette. Only the last
// sample is published if several paints precede the next dispatch.
func (v *viewer) appearance() *ui.Memo[*appearance] {
	base := v.host.Tokens()
	var cache codeblock.AppearanceState
	type mode struct {
		editable   bool
		layout     editor.DiffLayout
		indicators editor.DiffIndicators
	}
	native := ui.NewMemoFunc(func() *mode {
		cfg := v.config.Get()
		return &mode{cfg.editable, cfg.layout, cfg.indicators}
	}, func(a, b *mode) bool { return *a == *b })
	return ui.NewMemo(func() *appearance {
		parent := base.Get()
		o := v.o
		custom := readers.Resolve(o.Theme, o.ThemeFunc)
		style := readers.Resolve(o.Style, o.StyleFunc)
		app, syntax := cache.ResolveFor(parent, style, readers.Resolve(o.ColorMode, o.ColorModeFunc), custom)
		tok := app.Tokens()
		muted := tok.Text.Muted
		if custom != nil || codeblock.ResolveStyleFor(style, tok.Preset) != codeblock.CodeStyleMila {
			muted = app.Theme.TextMuted
		}
		diff := theme.DiffTokensFor(syntax.Background, tok.Mode, nil)
		if custom != nil {
			diff = theme.DiffTokensFor(tok.Surface.Canvas, tok.Mode, syntax)
		} else {
			m := native.Get()
			resolved := *syntax
			resolved.Added, resolved.Deleted, resolved.Modified = diff.AddedText, diff.DeletedText, diff.ModifiedText
			if !m.editable {
				resolved.MatchingBracket = theme.WithAlpha8(tok.Text.Primary, 0)
			}
			if diffviewercore.NeedUnifiedWordTint(toCoreLayout(m.layout), toCoreIndicators(m.indicators)) {
				tone := tok.Status.Success
				resolved.Occurrence = tone.SurfacePressed
				if tok.Traits.FlatRestingSurfaces {
					resolved.Occurrence = tok.Surface.Canvas.Mix(tone.Mark, .30)
				}
			}
			syntax = &resolved
		}
		return &appearance{app, syntax, parent.Typography.MonoFont, diff, muted}
	})
}
