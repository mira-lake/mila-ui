package gallery

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/segmented"
	uitheme "github.com/mira-lake/mila-ui/ui/theme"
)

// --- DesignFoundation-04: States, Recipes & Governance ---

func (s *State) foundationGovernanceSections() []documentSection {
	return []documentSection{
		{ID: "state-matrix", Title: foundationCopy(s.locale, "StateMatrixTitle"), Body: func(c *ui.Context, width float32) {
			uitheme.TokensOf(c).Typography.Apply(ui.Text(c, foundationCopy(c.Locale(), "StateMatrixMeaning")), uitheme.TextBody)
			s.documentExample(c, documentExampleOptions{
				ID:    "foundation-state-matrix",
				Label: foundationCopy(c.Locale(), "StateMatrixTitle"),
				Code:  foundationStateMatrixCode,
				Preview: func() {
					tok := s.Appearance.Tokens()
					variants := []struct {
						id, key string
						variant button.Variant
					}{
						{"primary", "MainActionRole", button.Primary},
						{"neutral", "RegularActionRole", button.Neutral},
						{"quiet", "QuietActionRole", button.Quiet},
						{"danger", "RiskActionRole", button.Danger},
					}
					ui.Column(c).FillWidth().Gap(uitheme.SpaceControl).Children(func() {
						for _, v := range variants {
							c.Key(v.id)
							tok.ApplyPanel(ui.Row(c).FillWidth().Wrap().Padding(uitheme.SpaceTight, uitheme.SpaceControl).Gap(uitheme.SpaceControl).AlignItems(ui.Center)).Children(func() {
								uitheme.TokensOf(c).Typography.Apply(ui.Text(c, foundationCopy(c.Locale(), v.key)), uitheme.TextLabel).TextColor(tok.Text.Secondary).Width(92)
								c.Key("ready")
								button.Button(c, foundationCopy(c.Locale(), "Ready"), button.Options{
									Style: button.Style{Variant: v.variant, Size: button.Small},
								})
								c.Key("busy")
								button.LoadingButton(c, foundationCopy(c.Locale(), "Busy"), button.Options{
									Style: button.Style{Variant: v.variant, Size: button.Small, Busy: true, ReduceMotion: true},
								})
								c.Key("disabled")
								button.Button(c, foundationCopy(c.Locale(), "Unavailable"), button.Options{
									Style: button.Style{Variant: v.variant, Size: button.Small, Disabled: true},
								})
							})
						}
						// Clarify ReduceMotion static ring fallback vs normal animated busy indicator and keyboard focus.
						tok.ApplyInset(ui.Row(c).FillWidth().Padding(uitheme.SpaceTight, uitheme.SpaceControl).Gap(uitheme.SpaceTight).AlignItems(ui.Start)).Children(func() {
							ui.Icon(c, icons.Info()).Size(uitheme.IconSmall, uitheme.IconSmall).TextColor(tok.Text.Secondary).Margin(2, 0, 0, 0).Shrink(0)
							uitheme.TokensOf(c).Typography.Apply(ui.Text(c, foundationCopy(c.Locale(), "BusyReduceMotionNote")), uitheme.TextCaption).TextColor(tok.Text.Secondary).Grow(1).MinWidth(0)
						})
						// Deterministic interactive row state matrix (Rest/Hover/Pressed/Selected/Focused/Focused+Selected/Disabled)
						ui.Column(c).FillWidth().Gap(uitheme.SpaceInline).Children(func() {
							uitheme.TokensOf(c).Typography.Apply(ui.Text(c, foundationCopy(c.Locale(), "InteractiveMatrixTitle")), uitheme.TextCaption).FontWeight(600).TextColor(tok.Text.Tertiary)
							ui.Row(c).FillWidth().Wrap().Gap(uitheme.SpaceTight).Children(func() {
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
									c.Key("cell-" + cell.id)
									// Outer padding gives DrawOver outer focus rings room without clipping.
									ui.Box(c).Padding(uitheme.SpaceMicro).Children(func() {
										box := ui.Row(c).MinWidth(124).Padding(uitheme.SpaceTight, uitheme.SpaceControl).AlignItems(ui.Center)
										textColor := tok.Text.Primary
										if cell.disabled {
											tok.ApplyDisabled(box)
											textColor = tok.Disabled.Text
										} else {
											tok.ApplyInteractiveIn(c, box, cell.selected, cell.hovered, cell.pressed)
											if cell.selected {
												textColor = tok.Selection.Text
											}
											if cell.focused {
												tok.ApplyFocusRing(box, false)
											}
										}
										box.Children(func() {
											uitheme.TokensOf(c).Typography.Apply(ui.Text(c, foundationCopy(c.Locale(), cell.key)), uitheme.TextLabel).TextColor(textColor)
										})
									})
								}
							})
						})
						// Focus & Invalid ring pair on ApplyControl fields
						ui.Row(c).FillWidth().Wrap().Gap(uitheme.SpaceControl).Children(func() {
							ui.Box(c).Grow(1).MinWidth(180).Padding(uitheme.SpaceMicro).Children(func() {
								field := tok.ApplyControl(ui.Box(c).FillWidth().Padding(uitheme.SpaceTight, uitheme.SpaceControl))
								tok.ApplyFocusRing(field, false).Children(func() {
									uitheme.TokensOf(c).Typography.Apply(ui.Text(c, foundationCopy(c.Locale(), "FocusRingSpecimen")), uitheme.TextLabel).TextColor(tok.Text.Primary)
								})
							})
							ui.Box(c).Grow(1).MinWidth(180).Padding(uitheme.SpaceMicro).Children(func() {
								field := tok.ApplyControl(ui.Box(c).FillWidth().Padding(uitheme.SpaceTight, uitheme.SpaceControl))
								tok.ApplyFocusRing(field, true).Children(func() {
									uitheme.TokensOf(c).Typography.Apply(ui.Text(c, foundationCopy(c.Locale(), "InvalidRingSpecimen")), uitheme.TextLabel).TextColor(tok.Status.Danger.Text)
								})
							})
						})
					})
				},
			})
		}},
		{ID: "selection-markers", Title: foundationCopy(s.locale, "SelectionMarkersTitle"), Body: func(c *ui.Context, width float32) {
			uitheme.TokensOf(c).Typography.Apply(ui.Text(c, foundationCopy(c.Locale(), "SelectionMarkersMeaning")), uitheme.TextBody)
			owner := ui.Column(c).FillWidth()
			barChoice := ui.Local(owner, "foundation-sel-bar", func() string { return "tokens" })
			checkChoice := ui.Local(owner, "foundation-sel-check", func() string { return "standard" })
			segChoice := ui.Local(owner, "foundation-sel-seg", func() string { return "preview" })
			owner.Children(func() {
				s.documentExample(c, documentExampleOptions{
					ID:    "foundation-selection-markers",
					Label: foundationCopy(c.Locale(), "SelectionMarkersTitle"),
					Code:  foundationSelectionMarkersCode,
					Preview: func() {
						tok := s.Appearance.Tokens()
						black := tok.Mode == uitheme.AppearanceBlack
						ui.Row(c).FillWidth().Wrap().Gap(uitheme.SpaceControl).AlignItems(ui.Stretch).Children(func() {
							// 1. Leading indicator bar (navigation & list rows)
							tok.ApplyPanel(ui.Column(c.Key("marker-bar")).Grow(1).MinWidth(210).Padding(uitheme.SpaceControl).Gap(uitheme.SpaceTight)).Children(func() {
								barTitle := foundationCopy(c.Locale(), "SelectionMarkerBarTitle")
								uitheme.TokensOf(c).Typography.Apply(ui.Text(c, barTitle), uitheme.TextLabel).FontWeight(600).TextColor(tok.Text.Primary)
								uitheme.TokensOf(c).Typography.Apply(ui.Text(c, foundationCopy(c.Locale(), "SelectionMarkerBarDesc")), uitheme.TextCaption).TextColor(tok.Text.Secondary)
								ui.Column(c).FillWidth().Gap(uitheme.SpaceMicro).Role(ui.RoleListBox).Label(barTitle).Children(func() {
									for _, item := range []struct{ id, key string }{
										{"overview", "SelectionMarkerItemOverview"},
										{"tokens", "SelectionMarkerItemTokens"},
									} {
										c.Key(item.id)
										selected := *barChoice == item.id
										label := foundationCopy(c.Locale(), item.key)
										row := ui.Button(c, "").FillWidth().Padding(uitheme.SpaceInline, uitheme.SpaceControl).
											Role(ui.RoleOption).Selected(selected).Label(label).
											OnClick(func() { *barChoice = item.id })
										tok.ApplyInteractiveIn(c, row, selected, row.Hovered(), row.Pressed())
										tok.ConfigureFocusRing(row, false)
										fg, weight := tok.Text.Secondary, 400
										if selected {
											fg, weight = tok.Selection.Text, 500
										}
										row.Children(func() {
											ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
												uitheme.TokensOf(c).Typography.Apply(ui.Text(c, label), uitheme.TextCaption).FontWeight(weight).TextColor(fg)
											})
										})
									}
								})
							})
							// 2. Checkmark + subtle row fill (dropdown & select items)
							tok.ApplyPanel(ui.Column(c.Key("marker-check")).Grow(1).MinWidth(210).Padding(uitheme.SpaceControl).Gap(uitheme.SpaceTight)).Children(func() {
								checkTitle := foundationCopy(c.Locale(), "SelectionMarkerCheckTitle")
								uitheme.TokensOf(c).Typography.Apply(ui.Text(c, checkTitle), uitheme.TextLabel).FontWeight(600).TextColor(tok.Text.Primary)
								uitheme.TokensOf(c).Typography.Apply(ui.Text(c, foundationCopy(c.Locale(), "SelectionMarkerCheckDesc")), uitheme.TextCaption).TextColor(tok.Text.Secondary)
								ui.Column(c).FillWidth().Gap(uitheme.SpaceMicro).Role(ui.RoleListBox).Label(checkTitle).Children(func() {
									for _, item := range []struct{ id, key string }{
										{"compact", "SelectionMarkerOptionCompact"},
										{"standard", "SelectionMarkerOptionStandard"},
									} {
										c.Key(item.id)
										selected := *checkChoice == item.id
										label := foundationCopy(c.Locale(), item.key)
										row := ui.Button(c, "").FillWidth().Padding(uitheme.SpaceInline, uitheme.SpaceControl).
											Radius(uitheme.TokensOf(c).Radius.Small).Role(ui.RoleOption).Selected(selected).Label(label).
											OnClick(func() { *checkChoice = item.id })
										tok.ConfigureFocusRing(row, false)
										fg, weight := tok.Text.Secondary, 400
										switch {
										case selected && black:
											row.Background(tok.Surface.Canvas).Border(uitheme.BorderWidthBase, tok.Border.Base)
											fg, weight = tok.Selection.Text, 500
										case selected:
											row.Background(tok.Selection.Surface)
											fg, weight = tok.Selection.Text, 500
										case row.Pressed():
											row.Background(tok.Surface.Pressed)
											fg = tok.Text.Primary
										case row.Hovered():
											row.Background(tok.Surface.Hover)
											fg = tok.Text.Primary
										default:
											row.Background(ui.Transparent)
										}
										row.Children(func() {
											ui.Row(c).FillWidth().AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
												uitheme.TokensOf(c).Typography.Apply(ui.Text(c, label), uitheme.TextCaption).FontWeight(weight).TextColor(fg)
												if selected {
													ui.Icon(c, icons.Check()).Size(uitheme.IconSmall, uitheme.IconSmall).TextColor(tok.Selection.Mark)
												}
											})
										})
									}
								})
							})
							// 3. Outlined segment highlight (segmented controls)
							tok.ApplyPanel(ui.Column(c.Key("marker-segment")).Grow(1).MinWidth(210).Padding(uitheme.SpaceControl).Gap(uitheme.SpaceTight)).Children(func() {
								uitheme.TokensOf(c).Typography.Apply(ui.Text(c, foundationCopy(c.Locale(), "SelectionMarkerSegmentTitle")), uitheme.TextLabel).FontWeight(600).TextColor(tok.Text.Primary)
								uitheme.TokensOf(c).Typography.Apply(ui.Text(c, foundationCopy(c.Locale(), "SelectionMarkerSegmentDesc")), uitheme.TextCaption).TextColor(tok.Text.Secondary)
								c.Key("marker-segmented-control")
								segmented.Segmented(c, segChoice, []segmented.SegmentOption{
									{ID: "preview", Label: foundationCopy(c.Locale(), "SelectionMarkerSegPreview")},
									{ID: "code", Label: foundationCopy(c.Locale(), "SelectionMarkerSegCode")},
								}, segmented.Options{
									Label:        foundationCopy(c.Locale(), "SelectionMarkerSegmentTitle"),
									Size:         button.Small,
									ReduceMotion: true,
								})
							})
						})
					},
				})
			})
		}},
		{ID: "style-recipes", Title: foundationCopy(s.locale, "StyleRecipesTitle"), Body: func(c *ui.Context, width float32) {
			uitheme.TokensOf(c).Typography.Apply(ui.Text(c, foundationCopy(c.Locale(), "StyleRecipesMeaning")), uitheme.TextBody)
			s.documentExample(c, documentExampleOptions{
				ID:    "foundation-style-recipes",
				Label: foundationCopy(c.Locale(), "StyleRecipesTitle"),
				Code:  foundationRecipesCode,
				Preview: func() {
					tok := s.Appearance.Tokens()
					ui.Column(c).FillWidth().Gap(uitheme.SpaceControl).Children(func() {
						ui.Row(c).FillWidth().Wrap().Gap(uitheme.SpaceControl).AlignItems(ui.Stretch).Children(func() {
							tok.ApplyPanel(ui.Column(c).Grow(1).MinWidth(180).Padding(uitheme.SpaceControl).Gap(uitheme.SpaceMicro)).Children(func() {
								uitheme.TokensOf(c).Typography.Apply(ui.Text(c, "tok.ApplyPanel"), uitheme.TextMono).TextColor(tok.Brand.Text)
								uitheme.TokensOf(c).Typography.Apply(ui.Text(c, foundationCopy(c.Locale(), "RecipePanelDesc")), uitheme.TextCaption).TextColor(tok.Text.Secondary)
							})
							tok.ApplyInset(ui.Column(c).Grow(1).MinWidth(180).Padding(uitheme.SpaceControl).Gap(uitheme.SpaceMicro)).Children(func() {
								uitheme.TokensOf(c).Typography.Apply(ui.Text(c, "tok.ApplyInset"), uitheme.TextMono).TextColor(tok.Brand.Text)
								uitheme.TokensOf(c).Typography.Apply(ui.Text(c, foundationCopy(c.Locale(), "RecipeInsetDesc")), uitheme.TextCaption).TextColor(tok.Text.Secondary)
							})
							tok.ApplyControl(ui.Column(c).Grow(1).MinWidth(180).Padding(uitheme.SpaceControl).Gap(uitheme.SpaceMicro)).Children(func() {
								uitheme.TokensOf(c).Typography.Apply(ui.Text(c, "tok.ApplyControl"), uitheme.TextMono).TextColor(tok.Brand.Text)
								uitheme.TokensOf(c).Typography.Apply(ui.Text(c, foundationCopy(c.Locale(), "RecipeControlDesc")), uitheme.TextCaption).TextColor(tok.Text.Secondary)
							})
						})
						ui.Row(c).FillWidth().Wrap().Gap(uitheme.SpaceControl).AlignItems(ui.Stretch).Children(func() {
							tok.ApplyFloating(ui.Column(c).Grow(1).MinWidth(180).Padding(uitheme.SpaceControl).Gap(uitheme.SpaceMicro)).Children(func() {
								uitheme.TokensOf(c).Typography.Apply(ui.Text(c, "tok.ApplyFloating"), uitheme.TextMono).TextColor(tok.Brand.Text)
								uitheme.TokensOf(c).Typography.Apply(ui.Text(c, foundationCopy(c.Locale(), "RecipeFloatingDesc")), uitheme.TextCaption).TextColor(tok.Text.Secondary)
							})
							tok.ApplyInteractiveIn(c, ui.Column(c).Grow(1).MinWidth(180).Padding(uitheme.SpaceControl).Gap(uitheme.SpaceMicro), true, false, false).Children(func() {
								uitheme.TokensOf(c).Typography.Apply(ui.Text(c, "Tokens.ApplyInteractiveIn"), uitheme.TextMono).TextColor(tok.Brand.Text)
								uitheme.TokensOf(c).Typography.Apply(ui.Text(c, foundationCopy(c.Locale(), "RecipeInteractiveDesc")), uitheme.TextCaption).TextColor(tok.Text.Secondary)
							})
							tok.ApplyDisabled(ui.Column(c).Grow(1).MinWidth(180).Padding(uitheme.SpaceControl).Gap(uitheme.SpaceMicro)).Children(func() {
								uitheme.TokensOf(c).Typography.Apply(ui.Text(c, "tok.ApplyDisabled"), uitheme.TextMono).TextColor(tok.Disabled.Text)
								uitheme.TokensOf(c).Typography.Apply(ui.Text(c, foundationCopy(c.Locale(), "RecipeDisabledDesc")), uitheme.TextCaption).TextColor(tok.Disabled.Text)
							})
						})
					})
				},
			})
		}},
		{ID: "token-governance", Title: foundationCopy(s.locale, "GovernanceContractTitle"), Body: func(c *ui.Context, width float32) {
			tok := s.Appearance.Tokens()
			uitheme.TokensOf(c).Typography.Apply(ui.Text(c, foundationCopy(c.Locale(), "GovernanceContractMeaning")), uitheme.TextBody)
			rules := []struct{ titleKey, descKey string }{
				{"GovRuleSemanticTitle", "GovRuleSemanticDesc"},
				{"GovRuleExtendTitle", "GovRuleExtendDesc"},
				{"GovRuleWCAGTitle", "GovRuleWCAGDesc"},
				{"GovRuleRatchetTitle", "GovRuleRatchetDesc"},
			}
			ui.Column(c).FillWidth().Gap(uitheme.SpaceTight).Children(func() {
				for _, r := range rules {
					c.Key(r.titleKey)
					tok.ApplyPanel(ui.Column(c).FillWidth().Padding(uitheme.SpaceControl).Gap(uitheme.SpaceMicro)).Children(func() {
						uitheme.TokensOf(c).Typography.Apply(ui.Text(c, foundationCopy(c.Locale(), r.titleKey)), uitheme.TextLabel).FontWeight(600).TextColor(tok.Text.Primary)
						uitheme.TokensOf(c).Typography.Apply(ui.Text(c, foundationCopy(c.Locale(), r.descKey)), uitheme.TextCaption).TextColor(tok.Text.Secondary)
					})
				}
			})
		}},
	}
}

const foundationStateMatrixCode = `// Combine ApplyInteractiveIn (Draw leading mark) with ApplyFocusRing (DrawOver outer ring)
// without losing selection or overwriting control borders.
tok := appearance.Tokens()
row := tok.ApplyInteractiveIn(c, ui.Row(c).Padding(theme.SpaceTight, theme.SpaceControl), true, false, false)
tok.ApplyFocusRing(row, false)
field := tok.ApplyControl(ui.Box(c).Padding(theme.SpaceTight, theme.SpaceControl))
tok.ApplyFocusRing(field, true)`

const foundationSelectionMarkersCode = `// Three selection marker conventions aligned across Light, Dark, and OLED Pure Black:
// 1. Navigation & list rows: leading indicator bar via ApplyInteractiveIn.
tok.ApplyInteractiveIn(c, ui.Row(c).Padding(theme.SpaceInline, theme.SpaceControl), true, false, false)
// 2. Dropdown & select items: checkmark paired with subtle row fill (or border in OLED).
ui.Icon(c, icons.Check()).Size(theme.IconSmall, theme.IconSmall).TextColor(tok.Selection.Mark)
// 3. Segmented controls: outlined active segment thumb.
segmented.Segmented(c, &mode, options, segmented.Options{Label: "View", Size: button.Small})`

const foundationRecipesCode = `// Shared recipes replace repeated surface, border, radius and elevation chains.
tok := appearance.Tokens()
tok.ApplyPanel(ui.Column(c).Padding(theme.SpaceControl))
tok.ApplyInset(ui.Column(c).Padding(theme.SpaceControl))
tok.ApplyControl(ui.Column(c).Padding(theme.SpaceControl))
tok.ApplyFloating(ui.Column(c).Padding(theme.SpaceControl))
tok.ApplyInteractiveIn(c, ui.Row(c).Padding(theme.SpaceTight), selected, hovered, pressed)
tok.ConfigureFocusRing(ui.Button(c, "Action"), false)
tok.ApplyDisabled(ui.Box(c).Padding(theme.SpaceTight))`
