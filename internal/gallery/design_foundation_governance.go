package gallery

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/segmented"
	uitheme "github.com/mira-lake/mila-ui/ui/theme"
)

// --- DesignFoundation-04: States, Recipes & Governance ---

func (s *State) foundationGovernanceSections() []documentReadingSection {
	return []documentReadingSection{
		{ID: "state-matrix", Title: foundationCopy(s.locale, "StateMatrixTitle"), Body: func(width float32) {
			locale := ui.Current().Locale()
			ui.Text(foundationCopy(locale, "StateMatrixMeaning")).Style(uitheme.TextRoleStyle(uitheme.TextBody))
			s.documentExample(documentExampleOptions{
				ID:    "foundation-state-matrix",
				Label: foundationCopy(locale, "StateMatrixTitle"),
				Code:  foundationStateMatrixCode,
				Preview: func() {
					variants := []struct {
						id, key string
						variant button.Variant
					}{
						{"primary", "MainActionRole", button.Primary},
						{"neutral", "RegularActionRole", button.Neutral},
						{"quiet", "QuietActionRole", button.Quiet},
						{"danger", "RiskActionRole", button.Danger},
					}
					ui.Column().Style(style.Width(style.Fill), style.Gap(uitheme.SpaceControl)).Children(func() {
						for _, v := range variants {
							ui.Row().Key(v.id).Style(style.Width(style.Fill), style.Wrap(true), style.Padding(uitheme.SpaceTight, uitheme.SpaceControl), style.Gap(uitheme.SpaceControl), style.Align(style.Center), foundationPanel()).Children(func() {
								foundationText(foundationCopy(locale, v.key), uitheme.TextLabel, foundationSecondary).Style(style.Width(92))
								button.Button(foundationCopy(locale, "Ready"), button.Options{
									Style: button.Style{Variant: v.variant, Size: button.Small},
								}).Key("ready")
								uitheme.WithReducedMotion(ui.NewSignal(true), func() {
									button.LoadingButton(foundationCopy(locale, "Busy"), button.Options{
										Style: button.Style{Variant: v.variant, Size: button.Small, Busy: prop.True},
									}).Key("busy")
								})
								button.Button(foundationCopy(locale, "Unavailable"), button.Options{
									Style: button.Style{Variant: v.variant, Size: button.Small},
								}).Disabled(true).Key("disabled")
							})
						}
						// Clarify ReduceMotion static ring fallback vs normal animated busy indicator and keyboard focus.
						ui.Row().Style(style.Width(style.Fill), style.Padding(uitheme.SpaceTight, uitheme.SpaceControl), style.Gap(uitheme.SpaceTight), style.Align(style.Start), foundationInset()).Children(func() {
							ui.Icon(icons.Info()).Style(style.Width(uitheme.IconSmall), style.Height(uitheme.IconSmall), style.TextColor(uitheme.Color(foundationSecondary)), style.Margin(2, 0, 0, 0), style.NoShrink(true))
							foundationText(foundationCopy(locale, "BusyReduceMotionNote"), uitheme.TextCaption, foundationSecondary).Style(style.Grow(1), style.MinWidth(0))
						})
						// Deterministic interactive row state matrix (Rest/Hover/Pressed/Selected/Focused/Focused+Selected/Disabled)
						ui.Column().Style(style.Width(style.Fill), style.Gap(uitheme.SpaceInline)).Children(func() {
							foundationText(foundationCopy(locale, "InteractiveMatrixTitle"), uitheme.TextCaption, foundationTertiary).Style(style.FontWeight(600))
							ui.Row().Style(style.Width(style.Fill), style.Wrap(true), style.Gap(uitheme.SpaceTight)).Children(func() {
								cells := []struct {
									id       string
									key      string
									selected bool
									hovered  bool
									pressed  bool
									focused  bool
									disabled bool
								}{
									{"rest", "StateRest", false, false, false, false, false},
									{"hover", "StateHover", false, true, false, false, false},
									{"pressed", "StatePressed", false, false, true, false, false},
									{"selected", "StateSelected", true, false, false, false, false},
									{"sel-hover", "StateSelHover", true, true, false, false, false},
									{"sel-press", "StateSelPressed", true, false, true, false, false},
									{"focused", "StateFocused", false, false, false, true, false},
									{"focused-sel", "StateFocusedSelected", true, false, false, true, false},
									{"disabled", "StateDisabled", false, false, false, false, true},
								}
								for _, cell := range cells {
									// Outer padding gives DrawOver outer focus rings room without clipping.
									ui.Box().Key("cell-" + cell.id).Style(style.Padding(uitheme.SpaceMicro)).Children(func() {
										box := ui.Row().Style(style.MinWidth(124), style.Padding(uitheme.SpaceTight, uitheme.SpaceControl), style.Align(style.Center))
										ink := foundationPrimary
										if cell.disabled {
											box.Style(uitheme.Style(func(tok *uitheme.Tokens) style.Attr { return tok.Recipes.Disabled }))
											ink = foundationDisabled
										} else {
											foundationInteractive(box, cell.selected, cell.hovered, cell.pressed)
											if cell.selected {
												ink = func(tok *uitheme.Tokens) style.Color { return tok.Selection.Text }
											}
											if cell.focused {
												foundationRing(box, false)
											}
										}
										box.Children(func() {
											foundationText(foundationCopy(locale, cell.key), uitheme.TextLabel, ink)
										})
									})
								}
							})
						})
						// Focus & Invalid ring pair on control fields
						ui.Row().Style(style.Width(style.Fill), style.Wrap(true), style.Gap(uitheme.SpaceControl)).Children(func() {
							ui.Box().Style(style.Grow(1), style.MinWidth(180), style.Padding(uitheme.SpaceMicro)).Children(func() {
								field := ui.Box().Style(style.Width(style.Fill), style.Padding(uitheme.SpaceTight, uitheme.SpaceControl), uitheme.Style(func(tok *uitheme.Tokens) style.Attr { return tok.Recipes.Control }))
								foundationRing(field, false).Children(func() {
									foundationText(foundationCopy(locale, "FocusRingSpecimen"), uitheme.TextLabel, foundationPrimary)
								})
							})
							ui.Box().Style(style.Grow(1), style.MinWidth(180), style.Padding(uitheme.SpaceMicro)).Children(func() {
								field := ui.Box().Style(style.Width(style.Fill), style.Padding(uitheme.SpaceTight, uitheme.SpaceControl), uitheme.Style(func(tok *uitheme.Tokens) style.Attr { return tok.Recipes.Control }))
								foundationRing(field, true).Children(func() {
									foundationText(foundationCopy(locale, "InvalidRingSpecimen"), uitheme.TextLabel, func(tok *uitheme.Tokens) style.Color { return tok.Status.Danger.Text })
								})
							})
						})
					})
				},
			})
		}},
		{ID: "selection-markers", Title: foundationCopy(s.locale, "SelectionMarkersTitle"), Body: func(width float32) {
			locale := ui.Current().Locale()
			ui.Text(foundationCopy(locale, "SelectionMarkersMeaning")).Style(uitheme.TextRoleStyle(uitheme.TextBody))
			owner := ui.Column().Style(style.Width(style.Fill))
			barChoice, checkChoice, segChoice := s.designFoundationDemo().ensureSelectionMarkers()
			owner.Children(func() {
				s.documentExample(documentExampleOptions{
					ID:    "foundation-selection-markers",
					Label: foundationCopy(locale, "SelectionMarkersTitle"),
					Code:  foundationSelectionMarkersCode,
					Preview: func() {
						ui.Row().Style(style.Width(style.Fill), style.Wrap(true), style.Gap(uitheme.SpaceControl), style.Align(style.Stretch)).Children(func() {
							// 1. Leading indicator bar (navigation & list rows)
							ui.Column().Key("marker-bar").Style(style.Grow(1), style.MinWidth(210), style.Padding(uitheme.SpaceControl), style.Gap(uitheme.SpaceTight), foundationPanel()).Children(func() {
								barTitle := foundationCopy(locale, "SelectionMarkerBarTitle")
								foundationText(barTitle, uitheme.TextLabel, foundationPrimary).Style(style.FontWeight(600))
								foundationText(foundationCopy(locale, "SelectionMarkerBarDesc"), uitheme.TextCaption, foundationSecondary)
								ui.Column().Style(style.Width(style.Fill), style.Gap(uitheme.SpaceMicro)).Role(ui.RoleListBox).Label(barTitle).Children(func() {
									for _, item := range []struct{ id, key string }{
										{"overview", "SelectionMarkerItemOverview"},
										{"tokens", "SelectionMarkerItemTokens"},
									} {
										foundationOption(barChoice, item.id, foundationCopy(locale, item.key), false)
									}
								})
							})
							// 2. Checkmark + subtle row fill (dropdown & select items)
							ui.Column().Key("marker-check").Style(style.Grow(1), style.MinWidth(210), style.Padding(uitheme.SpaceControl), style.Gap(uitheme.SpaceTight), foundationPanel()).Children(func() {
								checkTitle := foundationCopy(locale, "SelectionMarkerCheckTitle")
								foundationText(checkTitle, uitheme.TextLabel, foundationPrimary).Style(style.FontWeight(600))
								foundationText(foundationCopy(locale, "SelectionMarkerCheckDesc"), uitheme.TextCaption, foundationSecondary)
								ui.Column().Style(style.Width(style.Fill), style.Gap(uitheme.SpaceMicro)).Role(ui.RoleListBox).Label(checkTitle).Children(func() {
									for _, item := range []struct{ id, key string }{
										{"compact", "SelectionMarkerOptionCompact"},
										{"standard", "SelectionMarkerOptionStandard"},
									} {
										foundationOption(checkChoice, item.id, foundationCopy(locale, item.key), true)
									}
								})
							})
							// 3. Outlined segment highlight (segmented controls)
							ui.Column().Key("marker-segment").Style(style.Grow(1), style.MinWidth(210), style.Padding(uitheme.SpaceControl), style.Gap(uitheme.SpaceTight), foundationPanel()).Children(func() {
								foundationText(foundationCopy(locale, "SelectionMarkerSegmentTitle"), uitheme.TextLabel, foundationPrimary).Style(style.FontWeight(600))
								foundationText(foundationCopy(locale, "SelectionMarkerSegmentDesc"), uitheme.TextCaption, foundationSecondary)
								galleryReduced(true, func() {
									segmented.Segmented(segChoice, []segmented.SegmentOption{
										{ID: "preview", Label: foundationCopy(locale, "SelectionMarkerSegPreview")},
										{ID: "code", Label: foundationCopy(locale, "SelectionMarkerSegCode")},
									}, segmented.Options{
										Label: prop.Str(foundationCopy(locale, "SelectionMarkerSegmentTitle")),
										Size:  button.Small,
									}).Key("marker-segmented-control")
								})
							})
						})
					},
				})
			})
		}},
		{ID: "style-recipes", Title: foundationCopy(s.locale, "StyleRecipesTitle"), Body: func(width float32) {
			locale := ui.Current().Locale()
			ui.Text(foundationCopy(locale, "StyleRecipesMeaning")).Style(uitheme.TextRoleStyle(uitheme.TextBody))
			s.documentExample(documentExampleOptions{
				ID:    "foundation-style-recipes",
				Label: foundationCopy(locale, "StyleRecipesTitle"),
				Code:  foundationRecipesCode,
				Preview: func() {
					tokens := uitheme.TokensOf()
					ui.Column().Style(style.Width(style.Fill), style.Gap(uitheme.SpaceControl)).Children(func() {
						card := func() ui.Element {
							return ui.Column().Style(style.Grow(1), style.MinWidth(180), style.Padding(uitheme.SpaceControl), style.Gap(uitheme.SpaceMicro))
						}
						recipe := func(el ui.Element, name, key string) {
							el.Children(func() {
								title, desc := foundationBrand, foundationSecondary
								if key == "RecipeDisabledDesc" {
									title, desc = foundationDisabled, foundationDisabled
								}
								foundationText(name, uitheme.TextMono, title)
								foundationText(foundationCopy(locale, key), uitheme.TextCaption, desc)
							})
						}
						row := style.Of(style.Width(style.Fill), style.Wrap(true), style.Gap(uitheme.SpaceControl), style.Align(style.Stretch))
						ui.Row().Style(row).Children(func() {
							recipe(card().Style(foundationPanel()), "tok.PanelStyle", "RecipePanelDesc")
							recipe(card().Style(foundationInset()), "tok.InsetStyle", "RecipeInsetDesc")
							recipe(card().Style(uitheme.Style(func(tok *uitheme.Tokens) style.Attr { return tok.Recipes.Control })), "tok.ControlStyle", "RecipeControlDesc")
						})
						ui.Row().Style(row).Children(func() {
							floating := card().Style(uitheme.Style(func(tok *uitheme.Tokens) style.Attr { return tok.Recipes.Floating })).
								MaterialFunc(func() ui.Material { return tokens.Get().FloatingMaterial() })
							recipe(floating, "tok.FloatingStyle", "RecipeFloatingDesc")
							recipe(foundationInteractive(card(), true, false, false), "tok.InteractiveStyle", "RecipeInteractiveDesc")
							recipe(card().Style(uitheme.Style(func(tok *uitheme.Tokens) style.Attr { return tok.Recipes.Disabled })), "tok.DisabledStyle", "RecipeDisabledDesc")
						})
					})
				},
			})
		}},
		{ID: "token-governance", Title: foundationCopy(s.locale, "GovernanceContractTitle"), Body: func(width float32) {
			locale := ui.Current().Locale()

			ui.Text(foundationCopy(locale, "GovernanceContractMeaning")).Style(uitheme.TextRoleStyle(uitheme.TextBody))
			rules := []struct{ titleKey, descKey string }{
				{"GovRuleSemanticTitle", "GovRuleSemanticDesc"},
				{"GovRuleExtendTitle", "GovRuleExtendDesc"},
				{"GovRuleWCAGTitle", "GovRuleWCAGDesc"},
				{"GovRuleRatchetTitle", "GovRuleRatchetDesc"},
			}
			ui.Column().Style(style.Width(style.Fill), style.Gap(uitheme.SpaceTight)).Children(func() {
				for _, r := range rules {
					ui.Column().Key(r.titleKey).Style(style.Width(style.Fill), style.Padding(uitheme.SpaceControl), style.Gap(uitheme.SpaceMicro), foundationPanel()).Children(func() {
						foundationText(foundationCopy(locale, r.titleKey), uitheme.TextLabel, foundationPrimary).Style(style.FontWeight(600))
						foundationText(foundationCopy(locale, r.descKey), uitheme.TextCaption, foundationSecondary)
					})
				}
			})
		}},
	}
}

func foundationMark(row ui.Element, selected func() bool) {
	tokens := uitheme.TokensOf()
	c := ui.Current()
	dir := ui.NewMemo(func() int {
		d := c.Direction()
		if row.Valid() {
			row.Children(func() { d = readers.UntrackValue(c.Direction) })
		}
		return int(d)
	})
	row.Draw(func(p *ui.Painter, r ui.Rect) {
		if selected == nil || selected() {
			tokens.Peek().PaintSelectionMark(p, r, ui.Direction(dir.Peek()))
		}
	})
}

func foundationInteractive(row ui.Element, selected, hovered, pressed bool) ui.Element {
	if selected {
		foundationMark(row, nil)
	}
	return row.Style(uitheme.Style(func(tok *uitheme.Tokens) style.Attr {
		return tok.InteractiveStyle(selected, hovered, pressed)
	}))
}

func foundationRing(box ui.Element, invalid bool) ui.Element {
	tokens := uitheme.TokensOf()
	return box.DrawOver(func(p *ui.Painter, r ui.Rect) {
		tok := tokens.Peek()
		tok.PaintFocusRing(p, r, tok.Radius.Control, invalid)
	})
}

func foundationOption(choice *ui.Signal[string], id, label string, check bool) {
	selected := func() bool { return choice.Get() == id }
	row := button.Button(label, button.Options{
		Style: button.Style{Variant: button.Quiet},
		Content: func() {
			ui.Row().Style(style.Width(style.Fill), style.Align(style.Center), style.Justify(style.SpaceBetween)).Children(func() {
				ui.Text(label).Style(uitheme.Style(func(tok *uitheme.Tokens) style.Attr {
					weight := style.Regular
					if selected() {
						weight = style.Medium
					}
					return style.Of(tok.Typography.Attr(uitheme.TextCaption), style.FontWeight(weight))
				}))
				if check {
					ui.Show(selected, func() {
						ui.Icon(icons.Check()).Style(style.Width(uitheme.IconSmall), style.Height(uitheme.IconSmall),
							style.TextColor(uitheme.Color(func(tok *uitheme.Tokens) style.Color { return tok.Selection.Mark })))
					})
				}
			})
		},
	}).Key(id).Role(ui.RoleOption).AccessSelected(selected).OnClick(func() { choice.Set(id) })
	row.Style(style.Width(style.Fill), style.Height(style.Auto), style.Padding(uitheme.SpaceInline, uitheme.SpaceControl),
		uitheme.Style(func(tok *uitheme.Tokens) style.Attr {
			on := selected()
			fg := tok.Text.Secondary
			if on {
				fg = tok.Selection.Text
			}
			if !check {
				return style.Of(tok.InteractiveStyle(on, false, false), style.TextColor(fg),
					style.Hover(style.Background(tok.InteractiveSurface(on, true, false))), style.Pressed(style.Background(tok.InteractiveSurface(on, false, true))))
			}
			bg, edge, hover, pressed, hot := style.Transparent, style.Transparent, tok.Surface.Hover, tok.Surface.Pressed, tok.Text.Primary
			if on {
				bg = tok.Selection.Surface
				if tok.Mode == uitheme.AppearanceBlack {
					bg, edge = tok.Surface.Canvas, tok.Border.Base
				}
				hover, pressed, hot = bg, bg, fg
			}
			return style.Of(style.Radius(tok.Radius.Small), style.Background(bg), style.BorderWidth(uitheme.BorderWidthBase),
				style.BorderColor(edge), style.TextColor(fg),
				style.Hover(style.Background(hover), style.BorderColor(edge), style.TextColor(hot)),
				style.Pressed(style.Background(pressed), style.BorderColor(edge), style.TextColor(hot)))
		}))
	if !check {
		foundationMark(row, func() bool { return choice.Peek() == id })
	}
}

const foundationStateMatrixCode = `// Draw the leading selection mark and outer ring independently.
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
    })`

const foundationSelectionMarkersCode = `// Navigation rows use a leading selection mark.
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
segmented.Segmented(mode, options, segmented.Options{Label: prop.Str("View"), Size: button.Small})`

const foundationRecipesCode = `tokens := theme.TokensOf()
ui.Column().Style(style.Padding(theme.SpaceControl), theme.Style(func(tok *theme.Tokens) style.Attr { return tok.Recipes.Panel }))
ui.Column().Style(style.Padding(theme.SpaceControl), theme.Style(func(tok *theme.Tokens) style.Attr { return tok.Recipes.Inset }))
ui.Column().Style(style.Padding(theme.SpaceControl), theme.Style(func(tok *theme.Tokens) style.Attr { return tok.Recipes.Control }))
ui.Column().Style(style.Padding(theme.SpaceControl), theme.Style(func(tok *theme.Tokens) style.Attr { return tok.Recipes.Floating })).
    MaterialFunc(func() ui.Material { return tokens.Get().FloatingMaterial() })
ui.Row().Style(style.Padding(theme.SpaceTight), theme.Style(func(tok *theme.Tokens) style.Attr {
    return tok.InteractiveStyle(true, false, false)
}))
button.Button("Action", button.Options{})
ui.Box().Style(style.Padding(theme.SpaceTight), theme.Style(func(tok *theme.Tokens) style.Attr { return tok.Recipes.Disabled }))`
