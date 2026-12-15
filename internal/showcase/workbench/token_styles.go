package workbench

import (
	"github.com/egoist/mygo/style"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type wbRecipe uint8

const (
	wbRecipeCaption wbRecipe = iota
	wbRecipeMutedCaption
	wbRecipeSecondaryCaption
	wbRecipePrimaryCaption
	wbRecipeWarningCaption
	wbRecipeMicroCaption
	wbRecipeMutedMicro
	wbRecipeSecondaryMicro
	wbRecipeInfoMicro
	wbRecipePrimaryLabel
	wbRecipePrimaryBody
	wbRecipeSecondaryBody
	wbRecipeLabelRolePrimary
	wbRecipeLabelRoleSecondary
	wbRecipeCaptionRoleMuted
	wbRecipeCaptionRoleDanger
	wbRecipePanel
	wbRecipeSurfaceCanvas
	wbRecipeSurfaceBase
	wbRecipeSubtleBox
	wbRecipeBaseSmallBox
	wbRecipeRaisedBox
	wbRecipeHairlineFrame
	wbRecipeCanvasFrame
	wbRecipeSmallSubtleFrame
	wbRecipeHairlineBorder
	wbRecipePrimaryInk
	wbRecipeSecondaryInk
	wbRecipeMutedInk
	wbRecipeMonoFont
	wbRecipeControlRadius
	wbRecipeCaptionSize
	wbRecipeLabelSize
)

func wbStyle(role wbRecipe) style.Attr {
	return theme.Style(func(tok *theme.Tokens) style.Attr {
		switch role {
		case wbRecipeCaption:
			return tok.Recipes.Caption
		case wbRecipeMutedCaption:
			return tok.Recipes.MutedCaption
		case wbRecipeSecondaryCaption:
			return style.Of(style.FontSize(tok.Typography.Caption), style.TextColor(tok.Text.Secondary))
		case wbRecipePrimaryCaption:
			return style.Of(style.FontSize(tok.Typography.Caption), style.TextColor(tok.Text.Primary))
		case wbRecipeWarningCaption:
			return style.Of(style.FontSize(tok.Typography.Caption), style.TextColor(tok.Status.Warning.Text))
		case wbRecipeMicroCaption:
			return tok.Recipes.MicroCaption
		case wbRecipeMutedMicro:
			return style.Of(style.FontSize(tok.Typography.Micro), style.TextColor(tok.Text.Muted))
		case wbRecipeSecondaryMicro:
			return style.Of(style.FontSize(tok.Typography.Micro), style.TextColor(tok.Text.Secondary))
		case wbRecipeInfoMicro:
			return style.Of(style.FontSize(tok.Typography.Micro), style.TextColor(tok.Status.Info.Text))
		case wbRecipePrimaryLabel:
			return tok.Recipes.PrimaryLabel
		case wbRecipePrimaryBody:
			return style.Of(style.FontSize(tok.Typography.Body), style.TextColor(tok.Text.Primary))
		case wbRecipeSecondaryBody:
			return style.Of(style.FontSize(tok.Typography.Body), style.TextColor(tok.Text.Secondary))
		case wbRecipeLabelRolePrimary:
			return style.Of(tok.Typography.Attr(theme.TextLabel), style.TextColor(tok.Text.Primary))
		case wbRecipeLabelRoleSecondary:
			return style.Of(tok.Typography.Attr(theme.TextLabel), style.TextColor(tok.Text.Secondary))
		case wbRecipeCaptionRoleMuted:
			return style.Of(tok.Typography.Attr(theme.TextCaption), style.TextColor(tok.Text.Muted))
		case wbRecipeCaptionRoleDanger:
			return style.Of(tok.Typography.Attr(theme.TextCaption), style.TextColor(tok.Status.Danger.Text))
		case wbRecipePanel:
			return tok.Recipes.Panel
		case wbRecipeSurfaceCanvas:
			return tok.Recipes.SurfaceCanvas
		case wbRecipeSurfaceBase:
			return tok.Recipes.SurfaceBase
		case wbRecipeSubtleBox:
			return style.Of(style.Radius(tok.Radius.Control), style.Background(tok.Surface.Subtle), style.BorderWidth(theme.BorderWidthBase), style.BorderColor(tok.Border.Hairline))
		case wbRecipeBaseSmallBox:
			return style.Of(style.Radius(tok.Radius.Small), style.Background(tok.Surface.Base), style.BorderWidth(theme.BorderWidthBase), style.BorderColor(tok.Border.Hairline))
		case wbRecipeRaisedBox:
			return style.Of(style.Radius(tok.Radius.Control), style.Background(tok.Surface.Raised), style.BorderWidth(theme.BorderWidthBase), style.BorderColor(tok.Border.Subtle))
		case wbRecipeHairlineFrame:
			return style.Of(style.Radius(tok.Radius.Control), style.BorderWidth(theme.BorderWidthBase), style.BorderColor(tok.Border.Hairline))
		case wbRecipeCanvasFrame:
			return style.Of(style.Radius(tok.Radius.Control), style.Background(tok.Surface.Canvas), style.BorderWidth(theme.BorderWidthBase), style.BorderColor(tok.Border.Hairline))
		case wbRecipeSmallSubtleFrame:
			return style.Of(style.Radius(tok.Radius.Small), style.BorderWidth(theme.BorderWidthBase), style.BorderColor(tok.Border.Subtle))
		case wbRecipeHairlineBorder:
			return style.BorderColor(tok.Border.Hairline)
		case wbRecipePrimaryInk:
			return style.TextColor(tok.Text.Primary)
		case wbRecipeSecondaryInk:
			return style.TextColor(tok.Text.Secondary)
		case wbRecipeMutedInk:
			return style.TextColor(tok.Text.Muted)
		case wbRecipeMonoFont:
			return style.Font(tok.Typography.MonoFont)
		case wbRecipeControlRadius:
			return style.Radius(tok.Radius.Control)
		case wbRecipeCaptionSize:
			return style.FontSize(tok.Typography.Caption)
		case wbRecipeLabelSize:
			return style.FontSize(tok.Typography.Label)
		default:
			return style.Attr{}
		}
	})
}
