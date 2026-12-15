package workbench

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	b1NewTabMaxWidth      float32 = 480
	b1NewTabCardMinWidth  float32 = 196
	b1NewTabCardHeight    float32 = 112
	b1NewTabIconWellSize  float32 = 32
	b1NewTabTopOpticalPad float32 = 56
)

// b1NewTabAction describes one extensible tab-creation entry rendered on a
// workspace New Tab page. Future tab kinds (such as embedded web pages or
// scratchpads) append entries here without branching in the tab strip.
type b1NewTabAction struct {
	ID          string
	Title       string
	Description string
	Icon        *ui.SVG
	OnLaunch    func()
}

func renderNewTabPage(title string, contextLine ui.Reader[string], actions []b1NewTabAction, reduced bool) {
	tokens := theme.TokensOf()
	ui.Column().Key("wb-new-tab-page").Style(style.Size(style.Fill), style.MinWidth(0), style.MinHeight(0),
		wbStyle(wbRecipeSurfaceCanvas),
		style.Align(style.Center), style.Justify(style.Center),
		style.Padding(theme.SpacePanel, theme.SpacePanel, b1NewTabTopOpticalPad, theme.SpacePanel)).Children(func() {
		ui.Column().Key("wb-new-tab-inner").Style(style.Width(style.Fill), style.MaxWidth(b1NewTabMaxWidth),
			style.MinWidth(0), style.Gap(theme.SpaceSection)).Children(func() {
			ui.Column().Key("wb-new-tab-heading").Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(theme.SpaceMicro)).Children(func() {
				ui.Text(title).Style(style.FontSize(func() float32 { return tokens.Get().Typography.Section }),
					style.FontWeight(600), wbStyle(wbRecipePrimaryInk), style.SingleLine(true))
				ui.Text(contextLine.Get).Hidden(func() bool { return contextLine.Get() == "" }).Style(
					wbStyle(wbRecipeMonoFont), wbStyle(wbRecipeMutedCaption),
					style.SingleLine(true), style.Ellipsis("…"), style.MinWidth(0))
			})
			ui.Row().Key("wb-new-tab-actions").Style(style.Width(style.Fill), style.MinWidth(0),
				style.Wrap(true), style.Gap(theme.SpaceControl), style.Align(style.Stretch)).Children(func() {
				for _, action := range actions {
					renderNewTabAction(action, reduced)
				}
			})
		})
	})
}

func renderNewTabAction(action b1NewTabAction, reduced bool) {
	tokens := theme.TokensOf()
	direction := ui.Current().Direction
	card := button.Button(action.Title, button.Options{
		Style: button.Style{Variant: button.Neutral},
		Content: func() {
			ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(theme.SpaceControl), style.Align(style.Start)).Children(func() {
				ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Center), style.Justify(style.SpaceBetween)).Children(func() {
					ui.Box().Style(style.Size(b1NewTabIconWellSize), style.NoShrink(true),
						style.Align(style.Center), style.Justify(style.Center), style.BorderWidth(theme.BorderWidthBase),
						wbStyle(wbRecipeControlRadius),
						theme.Style(func(t *theme.Tokens) style.Attr {
							if t.Mode == theme.AppearanceBlack {
								return style.Of(style.Background(t.Surface.Canvas), style.BorderColor(t.Border.Base))
							}
							return style.Of(style.Background(t.Surface.Inset), style.BorderColor(t.Border.Hairline))
						})).AccessHidden(true).Children(func() {
						ui.Icon(action.Icon).Style(style.Size(theme.IconDefault), wbStyle(wbRecipePrimaryInk)).AccessHidden(true)
					})
					ui.Icon(func() *ui.SVG {
						if direction() == ui.RightToLeft {
							return icons.ArrowLeft()
						}
						return icons.ArrowRight()
					}).Style(style.Size(theme.IconSmall), style.NoShrink(true), wbStyle(wbRecipeMutedInk)).AccessHidden(true)
				})
				ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(theme.SpaceHairline)).Children(func() {
					ui.Text(action.Title).Style(wbStyle(wbRecipePrimaryLabel),
						style.FontWeight(600), style.SingleLine(true), style.Ellipsis("…"), style.MinWidth(0))
					ui.Text(action.Description).Style(wbStyle(wbRecipeMutedCaption),
						style.LineHeight(theme.LineHeightCaption), style.MinWidth(0))
				})
			})
		},
	}).Key("new-tab-act-"+action.ID).Style(style.Grow(1), style.Basis(b1NewTabCardMinWidth), style.MinWidth(b1NewTabCardMinWidth),
		style.Height(b1NewTabCardHeight), style.Align(style.Start), style.Justify(style.Start), style.Padding(theme.SpaceControl),
		style.Radius(func() float32 { return tokens.Get().Radius.Card })).Description(action.Description)
	if action.OnLaunch != nil {
		onLaunchClick(card, action.OnLaunch)
	}
}
