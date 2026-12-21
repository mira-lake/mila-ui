package diffviewer

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uikernel/codeblockcore"
	"github.com/mira-lake/mila-ui/internal/uikernel/diffviewercore"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type appearance struct {
	gen    uint64
	face   theme.Appearance
	syntax *editor.Theme
	font   string
	diff   theme.DiffTokens
	muted  s.Color
}

// Sample raw Themed scopes outside the local code palette. Only the last
// sample is published if several paints precede the next dispatch.
func (v *viewer) appearance() *ui.Memo[*appearance] {
	base := v.tokens
	var cache codeblock.AppearanceState
	var gen uint64
	nativeMode := ui.NewMemo(func() int {
		cfg := v.config.Get()
		bits := int(cfg.layout)<<2 | int(cfg.indicators)<<4
		if cfg.editable {
			bits |= 1
		}
		return bits
	})
	return ui.NewMemo(func() *appearance {
		parent := base.Get()
		o := v.o
		custom := o.Theme
		style := o.Style
		app, syntax := cache.ResolveFor(parent, style, o.ColorMode, custom)
		tok := app.Tokens()
		muted := tok.Text.Muted
		effStyle := codeblock.CodeStyle(codeblockcore.ResolveStyleForScheme(codeblockcore.Style(style), codeblockcore.SyntaxScheme(tok.SyntaxScheme)))
		if custom != nil || effStyle != codeblock.CodeStyleMila {
			muted = app.Theme.TextMuted
		}
		diff := theme.DiffTokensFor(syntax.Background, tok.Mode, nil)
		if custom != nil {
			diff = theme.DiffTokensFor(tok.Surface.Canvas, tok.Mode, syntax)
		} else {
			bits := nativeMode.Get()
			editable := bits&1 != 0
			layout := editor.DiffLayout((bits >> 2) & 0x3)
			indicators := editor.DiffIndicators(bits >> 4)
			resolved := *syntax
			resolved.Added, resolved.Deleted, resolved.Modified = diff.AddedText, diff.DeletedText, diff.ModifiedText
			if !editable {
				resolved.MatchingBracket = theme.WithAlpha8(tok.Text.Primary, 0)
			}
			if diffviewercore.NeedUnifiedWordTint(toCoreLayout(layout), toCoreIndicators(indicators)) {
				resolved.Occurrence = tok.InlineWash(tok.Status.Success)
			}
			syntax = &resolved
		}
		gen++
		return &appearance{gen, app, syntax, parent.Typography.MonoFont, diff, muted}
	})
}
