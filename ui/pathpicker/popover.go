package pathpicker

import (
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
	state *State,
	maxVis int,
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

	if maxVis <= 0 {
		maxVis = defaultMaxSuggest
	}
	estH := float32(38) + float32(maxVis)*34
	if estH > popoverMaxHeight {
		estH = popoverMaxHeight
	}
	hasQuickPlaces := sess.parts.Query == "" && (len(inputOpts.Favorites) > 0 || len(inputOpts.Recent) > 0)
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
		Appearance: inputOpts.Appearance,
	}, func() {
		ui.Column(c).FillWidth().MinWidth(0).Gap(0).Children(func() {
			// Compact scope header inside popover: current directory + dotfiles indicator.
			c.Key("popup-header")
			ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(6).
				Padding(7, 10).
				BorderWidth(0, 0, 1, 0).BorderColor(dividerColor(tok, highContrast)).
				Children(func() {
					ui.Icon(c, icons.FolderOpen()).Size(12.5, 12.5).TextColor(tok.Text.Muted).Shrink(0).AccessHidden(true)
					displayDir := pathcore.CompactHome(sess.parts.Dir, inputOpts.HomePath, sess.style)
					ui.Text(c, displayDir).Font(tok.Typography.MonoFont).FontSize(tok.Typography.Micro).FontWeight(600).
						TextColor(tok.Text.Secondary).SingleLine().MinWidth(0).Grow(1).Ellipsis("…")

					// Dotfiles quick toggle inside popover (unified icon + dot pill grammar).
					autoDot := !state.showHidden && pathcore.ShouldRevealHidden(false, sess.parts.Query)
					dotBtn := renderDotfilesToggle(c.Key("popup-dotfiles"), state, tok, autoDot, highContrast, false, true)
					onVisibleClick(dotBtn, func() {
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
						renderInlineKeyboardHelpCard(c, helpBtn, state, inputOpts, tok)
					}
				})

			// Quick-jump Favorites / Recent strip when query is empty and places exist.
			if hasQuickPlaces {
				renderPopoverQuickPlaces(c, state, inputOpts, tok, sess, popupAvailable, highContrast)
			}

			// Directory entry rows (reusing the exact shared viewport renderer).
			renderDirectoryViewport(c, state, inputOpts, tok, sess, reduced, true, listMaxH, popupAvailable)
		})
	})
	if panel != (ui.Element{}) {
		stylePickerFloating(panel, tok, inputOpts.Appearance)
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
			Clip()
		stylePickerFloating(card, tok, o.Appearance)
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
	state *State,
	o Options,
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
					c.Key(placeKey{"quick", i, place.Path})
					chip := ui.ButtonBase(c).Height(22).Padding(0, 7).Radius(tok.Radius.Small).Shrink(0).
						AlignItems(ui.Center).Gap(4).Label(label).Tooltip(place.Path).
						KeepFocus().TabStop(false).Cursor(ui.CursorPointer)
					if chip.Hovered() {
						chip.Background(neutralFace(tok, tok.Surface.Hover)).
							Border(theme.BorderWidthBase, tok.Border.Control)
					} else {
						chip.Background(neutralFace(tok, tok.Surface.Base)).
							Border(theme.BorderWidthBase, quietBorderColor(tok, highContrast))
					}
					oledControl(tok, chip, true, false, tok.Radius.Small)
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
						ui.Text(c, label).FontSize(tok.Typography.Micro).FontWeight(500).
							TextColor(tok.Text.Secondary).SingleLine().AccessHidden(true)
					})
					onVisibleClick(chip, func() {
						if !popupAvailable() {
							return
						}
						next := pathcore.WithTrailingSep(place.Path, sess.style)
						state.navigateTo(place.Path, sess.style, false, false, o.OnLoadDirectory)
						state.inputText = next
						state.lastInputText = next
						state.setCaretToEnd(next)
						state.inputHandle.Focus(c)
					})
				}
			})
		})
}

func stylePickerFloating(panel ui.Element, tok theme.Tokens, appearance *theme.Appearance) {
	if appearance != nil && appearance.Theme == nil {
		tok.ApplyFloating(panel, appearance)
		return
	}
	tok.ApplyFloating(panel)
}
