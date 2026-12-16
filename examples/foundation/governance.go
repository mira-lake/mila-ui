package foundationexamples

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// StateMatrix demonstrates painting leading selection marks and outer focus or invalid rings.
//
//mila:example DesignFoundation-04#state-matrix
func StateMatrix() {
	// Draw the leading selection mark and outer ring independently.
	tokens := theme.TokensOf()
	direction := ui.NewMemo(ui.Current().Direction)
	row := ui.Row().Style(style.Padding(theme.SpaceTight, theme.SpaceControl),
		theme.Style(func(tok *theme.Tokens) style.Attr { return tok.InteractiveStyle(true, false, false) }))
	row.Draw(func(p *ui.Painter, r ui.Rect) {
		tokens.Peek().PaintSelectionMark(p, r, direction.Peek())
	}).DrawOver(func(p *ui.Painter, r ui.Rect) {
		tok := tokens.Peek()
		tok.PaintFocusRing(p, r, tok.Radius.Control, false)
	})
	ui.Box().Style(style.Padding(theme.SpaceTight, theme.SpaceControl),
		theme.Style(func(tok *theme.Tokens) style.Attr { return tok.Recipes.Control })).
		DrawOver(func(p *ui.Painter, r ui.Rect) {
			tok := tokens.Peek()
			tok.PaintFocusRing(p, r, tok.Radius.Control, true)
		})
}

// SelectionMarkers demonstrates the three standardized selection marker conventions.
//
//mila:example DesignFoundation-04#selection-markers
func SelectionMarkers() {
	// Navigation rows use a leading selection mark.
	tokens := theme.TokensOf()
	direction := ui.NewMemo(ui.Current().Direction)
	ui.Row().Style(style.Padding(theme.SpaceInline, theme.SpaceControl),
		theme.Style(func(tok *theme.Tokens) style.Attr { return tok.InteractiveStyle(true, false, false) })).
		Draw(func(p *ui.Painter, r ui.Rect) {
			tokens.Peek().PaintSelectionMark(p, r, direction.Peek())
		})
	// A checkmark identifies the selected dropdown option.
	ui.Icon(icons.Check()).Style(style.Width(theme.IconSmall), style.Height(theme.IconSmall),
		style.TextColor(theme.Color(func(tok *theme.Tokens) style.Color { return tok.Selection.Mark })))
	// The segmented control draws its own active outline.
	mode := ui.NewSignal("preview")
	options := []segmented.SegmentOption{{ID: "preview", Label: "Preview"}, {ID: "code", Label: "Code"}}
	segmented.Segmented(mode, options, segmented.Options{Label: prop.Str("View"), Size: button.Small})
}

// StyleRecipes demonstrates applying precomposed panel, inset, control, floating,
// interactive, and disabled style recipes.
//
//mila:example DesignFoundation-04#style-recipes
func StyleRecipes() {
	tokens := theme.TokensOf()
	ui.Column().Style(style.Padding(theme.SpaceControl), theme.Style(func(tok *theme.Tokens) style.Attr { return tok.Recipes.Panel }))
	ui.Column().Style(style.Padding(theme.SpaceControl), theme.Style(func(tok *theme.Tokens) style.Attr { return tok.Recipes.Inset }))
	ui.Column().Style(style.Padding(theme.SpaceControl), theme.Style(func(tok *theme.Tokens) style.Attr { return tok.Recipes.Control }))
	ui.Column().Style(style.Padding(theme.SpaceControl), theme.Style(func(tok *theme.Tokens) style.Attr { return tok.Recipes.Floating })).
		MaterialFunc(func() ui.Material { return tokens.Get().FloatingMaterial() })
	ui.Row().Style(style.Padding(theme.SpaceTight), theme.Style(func(tok *theme.Tokens) style.Attr {
		return tok.InteractiveStyle(true, false, false)
	}))
	button.Button("Action", button.Options{})
	ui.Box().Style(style.Padding(theme.SpaceTight), theme.Style(func(tok *theme.Tokens) style.Attr { return tok.Recipes.Disabled }))
}
