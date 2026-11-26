package pathpicker

import (
	"fmt"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/pathcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/helptip"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func renderPathCompletionPopover(
	c *ui.Context,
	anchor ui.Element,
	value *string,
	state *State,
	o InputOptions,
	inputOpts Options,
	tok theme.Tokens,
	sess *pickerSession,
	reduced bool,
	highContrast bool,
) {
	popupAvailable := overlay.WatchAnchor(c, anchor, &state.popupOpen, nil)
	if popupAvailable == nil {
		return
	}

	maxVis := o.MaxSuggestions
	if maxVis <= 0 {
		maxVis = defaultMaxSuggest
	}
	estH := float32(38) + float32(maxVis)*34
	if estH > popoverMaxHeight {
		estH = popoverMaxHeight
	}
	hasQuickPlaces := sess.parts.Query == "" && (len(o.Favorites) > 0 || len(o.Recent) > 0)
	chromeH := float32(38)
	if hasQuickPlaces {
		chromeH += 34
	}
	listMaxH := max(float32(120), estH-chromeH)

	popupW := anchor.Bounds().W
	if popupW < popoverMinWidth {
		winW, _ := c.Size()
		popupW = min(popoverMinWidth, max(0, winW-24))
	}

	c.Key(&state.popupOpen)
	panel := surface.PopoverWith(c, anchor, &state.popupOpen, surface.PopoverOptions{
		Placement:  surface.PopoverAuto,
		Width:      popupW,
		MaxHeight:  estH,
		NoPadding:  true,
		Appearance: o.Appearance,
	}, func() {
		ui.Column(c).FillWidth().MinWidth(0).Gap(0).Children(func() {
			// Compact scope header inside popover: current directory + dotfiles indicator.
			c.Key("popup-header")
			ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(6).
				Padding(7, 10).
				BorderWidth(0, 0, 1, 0).BorderColor(dividerColor(tok, highContrast)).
				Children(func() {
					ui.Icon(c, icons.FolderOpen()).Size(12.5, 12.5).TextColor(tok.Text.Muted).Shrink(0).AccessHidden(true)
					displayDir := pathcore.CompactHome(sess.parts.Dir, o.HomePath, sess.style)
					ui.Text(c, displayDir).Font("monospace").FontSize(theme.FontMicro).FontWeight(600).
						TextColor(tok.Text.Secondary).SingleLine().MinWidth(0).Grow(1).Ellipsis("…")

					// Dotfiles quick toggle inside popover (unified icon + dot pill grammar).
					autoDot := !state.showHidden && pathcore.ShouldRevealHidden(false, sess.parts.Query)
					dotIcon := icons.EyeOff()
					dotTip := i18n.Text(c, "pathPickerShowHidden", nil)
					if state.showHidden {
						dotIcon = icons.Eye()
						dotTip = i18n.Text(c, "pathPickerHideHidden", nil)
					} else if autoDot {
						dotIcon = icons.Eye()
						dotTip = i18n.Text(c, "pathPickerHiddenAuto", nil)
					}
					c.Key("popup-dotfiles")
					dotBtn := ui.ButtonBase(c).Height(20).Padding(0, 6).Radius(theme.RadiusSmall).Shrink(0).
						AlignItems(ui.Center).Gap(3).
						Label(dotTip).Tooltip(dotTip).
						AccessSelected(state.showHidden).KeepFocus().TabStop(false).Cursor(ui.CursorPointer)
					dotInk := tok.Text.Muted
					if state.showHidden {
						dotBtn.Background(neutralFace(tok, tok.Selection.Surface)).Border(theme.BorderWidthBase, tok.Selection.Border)
						dotInk = tok.Selection.Text
					} else if autoDot {
						dotBtn.Background(neutralFace(tok, tok.Status.Info.Surface)).Border(theme.BorderWidthBase, tok.Status.Info.Border)
						dotInk = tok.Status.Info.Text
					} else if dotBtn.Hovered() {
						dotBtn.Background(neutralFace(tok, tok.Surface.Hover)).Border(theme.BorderWidthBase, quietBorderColor(tok, highContrast))
						dotInk = tok.Text.Primary
					} else {
						dotBtn.Border(theme.BorderWidthBase, quietBorderColor(tok, highContrast))
					}
					oledControl(tok, dotBtn, true, state.showHidden || autoDot, theme.RadiusSmall)
					dotBtn.Children(func() {
						ui.Icon(c, dotIcon).Size(11, 11).TextColor(dotInk).Shrink(0).AccessHidden(true)
						ui.Text(c, ".").Font("monospace").FontSize(theme.FontMicro).FontWeight(700).
							TextColor(dotInk).SingleLine().AccessHidden(true)
					})
					dotBtn.OnClick(func() {
						if !popupAvailable() {
							return
						}
						state.showHidden = !state.showHidden
						state.inputHandle.Focus(c)
					})

					// Compact read-only hover help trigger keeps the popover crisp
					// without dismissing the enclosing completion popover.
					helpBtn := renderPathPickerHelpTip(c, state, inputOpts, reduced, 20, helptip.TriggerHover, helptip.PlacementBelowEnd)
					if state.keyboardHelpOpen {
						renderInlineKeyboardHelpCard(c, helpBtn, state, inputOpts, tok, highContrast)
					}
				})

			// Quick-jump Favorites / Recent strip when query is empty and places exist.
			if hasQuickPlaces {
				renderPopoverQuickPlaces(c, value, state, o, tok, sess, popupAvailable, highContrast)
			}

			// Directory entry rows (reusing the exact shared viewport renderer).
			renderDirectoryViewport(c, state, inputOpts, tok, sess, reduced, true, listMaxH, popupAvailable, func(next string) {
				*value = next
				state.externalValue = next
				if o.OnChange != nil {
					o.OnChange(next)
				}
			})
		})
	})
	if panel != (ui.Element{}) {
		panel.Role(ui.RolePopup).Label(i18n.Text(c, "pathPickerPopupLabel", nil)).KeepFocus()
	}
}

type inlineHelpLayerKey uint64

func renderInlineKeyboardHelpCard(
	c *ui.Context,
	anchor ui.Element,
	state *State,
	o Options,
	tok theme.Tokens,
	highContrast bool,
) {
	if !anchor.Valid() || o.Disabled || c.WindowHidden() {
		state.keyboardHelpOpen = false
		state.helpOpen = false
		return
	}
	state.ensureHelpContent(c)
	winW, _ := c.Size()
	cardW := float32(268)
	if winW > 0 {
		cardW = min(cardW, max(float32(180), winW-24))
	}
	var appearances []*theme.Appearance
	if o.Appearance != nil {
		appearances = []*theme.Appearance{o.Appearance}
	}
	face := tok.Surface.Canvas
	if tok.Mode != theme.AppearanceBlack {
		face = theme.OverlayColor(tok.Surface.Overlay, appearances)
		face.A = 255
	}
	border := tok.Border.Floating
	if highContrast || tok.Mode == theme.AppearanceBlack {
		border = tok.Border.Base
	}

	layer := overlay.Owner(c, inlineHelpLayerKey(anchor.ID()))
	layer.Children(func() {
		card := ui.Scroll(c).
			Role(ui.RoleTooltip).
			Label(state.helpTitle).
			KeepFocus().
			Width(cardW).MaxHeight(360).MinWidth(0).MinHeight(0).
			AttachTo(anchor, ui.AnchorBottomEnd, ui.AnchorTopEnd).
			AttachEdgeMargin(12).
			Margin(6, 0, 0, 0).
			Background(face).
			Border(theme.BorderWidthBase, border).
			Radius(theme.RadiusPanel).
			Clip()
		surface.StyleFloating(c, card, appearances)
		card.Children(func() {
			helptip.RenderContent(c, helptip.Options{
				Trigger:    helptip.TriggerHover,
				Title:      state.helpTitle,
				Markdown:   state.helpSummary,
				Sections:   state.helpSections,
				Appearance: o.Appearance,
			})
		})
		if card.OverlayShortcut(0, ui.KeyEscape) || card.PressedOutside() {
			state.keyboardHelpOpen = false
			state.helpOpen = false
			c.Invalidate()
		}
	})
}

func renderPopoverQuickPlaces(
	c *ui.Context,
	value *string,
	state *State,
	o InputOptions,
	tok theme.Tokens,
	sess *pickerSession,
	popupAvailable func() bool,
	highContrast bool,
) {
	type quickEntry struct {
		place Place
		isFav bool
	}
	var quick []quickEntry
	for _, f := range o.Favorites {
		quick = append(quick, quickEntry{f, true})
		if len(quick) >= 4 {
			break
		}
	}
	for _, r := range o.Recent {
		if len(quick) >= 6 {
			break
		}
		dup := false
		for _, q := range quick {
			if pathcore.EqualPath(q.place.Path, r.Path, sess.style) {
				dup = true
				break
			}
		}
		if !dup {
			quick = append(quick, quickEntry{r, false})
		}
	}
	if len(quick) == 0 {
		return
	}
	c.Key("popup-quick-places")
	ui.ScrollHorizontal(c).FillWidth().MinWidth(0).Scrollbars(false).
		Padding(5, 8).BorderWidth(0, 0, 1, 0).BorderColor(dividerColor(tok, highContrast)).
		Children(func() {
			ui.Row(c).AlignItems(ui.Center).Gap(5).Children(func() {
				for i, q := range quick {
					place := q.place
					label := place.Label
					if label == "" {
						label = pathcore.BaseName(place.Path, sess.style)
					}
					c.Key(fmt.Sprintf("qp-%d-%s", i, place.Path))
					chip := ui.ButtonBase(c).Height(22).Padding(0, 7).Radius(theme.RadiusSmall).Shrink(0).
						AlignItems(ui.Center).Gap(4).Label(label).Tooltip(place.Path).
						KeepFocus().TabStop(false).Cursor(ui.CursorPointer)
					if chip.Hovered() {
						chip.Background(neutralFace(tok, tok.Surface.Hover)).
							Border(theme.BorderWidthBase, tok.Border.Control)
					} else {
						chip.Background(neutralFace(tok, tok.Surface.Base)).
							Border(theme.BorderWidthBase, quietBorderColor(tok, highContrast))
					}
					oledControl(tok, chip, true, false, theme.RadiusSmall)
					chip.Children(func() {
						glyph := icons.Clock()
						ink := tok.Text.Muted
						if q.isFav {
							glyph = icons.Star()
							ink = tok.Accent.Amber.Mark
						}
						if place.Icon != nil {
							glyph = place.Icon
						}
						ui.Icon(c, glyph).Size(11, 11).TextColor(ink).Shrink(0).AccessHidden(true)
						ui.Text(c, label).FontSize(theme.FontMicro).FontWeight(500).
							TextColor(tok.Text.Secondary).SingleLine().AccessHidden(true)
					})
					chip.OnClick(func() {
						if !popupAvailable() {
							return
						}
						next := pathcore.WithTrailingSep(place.Path, sess.style)
						state.navigateTo(place.Path, sess.style, false, false, o.OnLoadDirectory)
						state.inputText = next
						state.lastInputText = next
						*value = next
						state.externalValue = next
						state.setCaretToEnd(next)
						if o.OnChange != nil {
							o.OnChange(next)
						}
						state.inputHandle.Focus(c)
					})
				}
			})
		})
}
