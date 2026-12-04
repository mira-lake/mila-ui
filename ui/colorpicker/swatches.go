package colorpicker

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/colorcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

var swatchItemSpring = ui.Animation{
	Spring: ui.SpringOptions{Duration: 240 * time.Millisecond, Bounce: 0.08},
}

func swatchesStrip(c *ui.Context, layer ui.Element, state *State, color *ui.Color, o Options, reduced bool, tok *theme.Tokens, canEdit func() bool) {
	canMutate := !o.Disabled && !o.ReadOnly && o.OnSwatchesChange != nil
	maxSwatches := o.MaxSwatches
	if maxSwatches <= 0 {
		maxSwatches = 7
	}
	if len(o.Swatches) == 0 && o.OnSwatchesChange == nil {
		return
	}

	rtl := c.Direction() == ui.RightToLeft
	editable := !o.Disabled && !o.ReadOnly
	current := color.SRGB()
	c.Key("swatches-divider")
	ui.Box(c).FillWidth().Height(1).Background(tok.Border.Hairline).AccessHidden(true)

	c.Key("swatches-row")
	row := ui.Row(c).FillWidth().MinWidth(0).Wrap().Gap(swatchGap).AlignItems(ui.Center).
		Role(ui.RoleGroup).Label(i18n.Text(c, "colorPickerSwatchesLabel", nil))

	// Swatches is passed by value. Resolve input on the following build so a
	// host that replaced or resliced its list during this event supplies the
	// current slice header as well as its current contents.
	strip := ui.Local(row, "swatch-input", func() swatchStripState { return swatchStripState{} })
	focus := strip.takeFocus(o.Swatches)
	action := strip.takeAction(c, layer, canEdit)
	queue := func(action swatchAction) {
		if canEdit() {
			strip.pending = action
			strip.layoutReady = false
			c.Invalidate()
		}
	}

	row.Children(func() {
		anyHeld := false
		swatchRadius := tok.Radius.Control

		ordinals := make(map[ui.Color]int, len(o.Swatches))
		for i, sw := range o.Swatches {
			ord := ordinals[sw]
			ordinals[sw] = ord + 1
			key := swatchItemKey{color: sw, ord: ord}
			c.Key(key)
			projected := sw.SRGB()
			hexName := FormatColor(projected, FormatHex)
			selected := projected == current

			btn := ui.ButtonBase(c).Size(swatchSize, swatchSize).Shrink(0).Radius(swatchRadius).
				Label(i18n.Text(c, "colorPickerSwatchSelect", map[string]any{"color": hexName})).
				Selected(selected).
				Disabled(o.Disabled || o.ReadOnly).DimDisabled(o.Disabled).FocusRing(false)
			if btn.Hovered() {
				btn.Tooltip(hexName)
			}

			if !reduced {
				btn.Transition(ui.ElementTransition{
					Position:  true,
					Animation: &swatchItemSpring,
					Enter:     &ui.Motion{Opacity: 0, Scale: 0.72},
					Exit:      &ui.Motion{Opacity: 0, Scale: 0.72},
				})
			} else {
				btn.Transition(ui.ElementTransition{Duration: -1, ExitDuration: -1})
			}

			if editable && focus != nil && focus.index == i {
				btn.Focus()
			}

			if editable {
				btn.OnClick(func() {
					queue(swatchAction{kind: swatchSelect, source: key})
				})
			}

			if canMutate {
				dx, _, held := btn.Dragged()
				if held {
					anyHeld = true
					drop := strip.drag.track(row, btn, key, dx, rtl, o.Swatches)
					if drop.kind != swatchIdle {
						row.SetChanged().OnChange(func() { queue(drop) })
					}
				}

				remove := func() { queue(swatchAction{kind: swatchRemove, source: key}) }
				earlier := func() { queue(swatchAction{kind: swatchMove, source: key, step: -1}) }
				later := func() { queue(swatchAction{kind: swatchMove, source: key, step: 1}) }

				earlierKey, laterKey := ui.KeyLeft, ui.KeyRight
				earlierIcon, laterIcon := icons.ChevronLeft(), icons.ChevronRight()
				if rtl {
					earlierKey, laterKey = ui.KeyRight, ui.KeyLeft
					earlierIcon, laterIcon = icons.ChevronRight(), icons.ChevronLeft()
				}
				btn.OnShortcut(0, ui.KeyDelete, remove)
				btn.OnShortcut(0, ui.KeyBackspace, remove)
				btn.OnShortcut(ui.Alt, earlierKey, earlier)
				btn.OnShortcut(ui.Alt, laterKey, later)

				menuOpen := ui.Local(btn, "swatch-ctx", func() bool { return false })
				cm := ui.ContextMenuBase(c, btn, menuOpen)
				cm.Popup(func(panel ui.Element) {
					popupTok := theme.TokensOf(c)
					stylePickerPanel(panel, &popupTok).
						Column().MinWidth(164).Padding(4).Gap(2).Radius(popupTok.Radius.Card)
					swatchMenuItem(c, cm.Item(), i18n.Text(c, "colorPickerSwatchMoveLeft", nil), earlierIcon, i == 0, false, &popupTok, func() {
						*menuOpen = false
						earlier()
					})
					swatchMenuItem(c, cm.Item(), i18n.Text(c, "colorPickerSwatchMoveRight", nil), laterIcon, i >= len(o.Swatches)-1, false, &popupTok, func() {
						*menuOpen = false
						later()
					})
					ui.Box(c).FillWidth().Height(1).Margin(2, 4).Background(popupTok.Border.Hairline).AccessHidden(true)
					swatchMenuItem(c, cm.Item(), i18n.Text(c, "colorPickerSwatchRemove", nil), icons.Trash(), false, true, &popupTok, func() {
						*menuOpen = false
						remove()
					})
				})
			}

			hoverScale := float32(1)
			if editable && btn.Hovered() {
				hoverScale = 1.07
			}
			if editable && btn.Pressed() {
				hoverScale = 0.94
			}
			if !reduced {
				hoverScale = btn.AnimateTo("swatch-scale", hoverScale, ui.Animation{Duration: 90 * time.Millisecond})
			}
			btn.Scale(hoverScale, hoverScale)

			focusVis := btn.FocusVisible()
			swatchMode := tok.Mode
			swatchBorder := tok.Border.Subtle
			swatchFocus := tok.Focus
			btn.Draw(func(p *ui.Painter, r ui.Rect) {
				paintColorWell(p, r, swatchRadius, projected, swatchMode, swatchBorder)
				if selected {
					ring := sampleLightInk
					if projected.A > 140 && colorcore.RelativeLuminance(toCoreRGBA(projected)) > 0.45 {
						ring = sampleDarkInk
					}
					const selectInset float32 = 3
					inset := ui.Rect{X: r.X + selectInset, Y: r.Y + selectInset, W: r.W - 2*selectInset, H: r.H - 2*selectInset}
					p.Stroke(inset, ring, theme.NestedRadius(swatchRadius, selectInset), 1.75)
				}
				if focusVis {
					paintSampleFocus(p, r, swatchRadius, swatchFocus)
				}
			})
		}

		if !anyHeld {
			strip.drag = swatchDrag{}
		}

		if o.OnSwatchesChange != nil && len(o.Swatches) < maxSwatches {
			c.Key("swatch-add")
			addLabel := i18n.Text(c, "colorPickerSwatchAdd", nil)
			addBtn := ui.ButtonBase(c).Size(swatchSize, swatchSize).Shrink(0).Radius(swatchRadius).
				Center().Label(addLabel).
				Disabled(!canMutate).DimDisabled(o.Disabled)
			tok.ConfigureFocusRing(tok.ApplyControl(addBtn), false)
			if canMutate && focus != nil && focus.index == -1 {
				addBtn.Focus()
			}
			if canMutate {
				if addBtn.Pressed() {
					addBtn.Background(tok.Action.SecondaryPressed)
				} else if addBtn.Hovered() {
					addBtn.Background(tok.Action.SecondaryHover).Tooltip(addLabel)
				}
				addBtn.OnClick(func() {
					queue(swatchAction{kind: swatchAdd})
				})
			}
			addBtn.Children(func() {
				ui.Icon(c, icons.Plus()).Size(14, 14).TextColor(tok.Text.Muted).AccessHidden(true)
			})
		}
	})
	// Finish reading the displayed list, then commit while these options
	// still describe the host's current slice header and editing policy.
	if action.kind != swatchIdle {
		strip.focus = action.apply(state, color, o, maxSwatches)
		c.Invalidate()
	}
}

func swatchMenuItem(c *ui.Context, item ui.Element, label string, icon *ui.SVG, disabled, danger bool, tok *theme.Tokens, action func()) {
	fg := tok.Text.Primary
	if danger {
		fg = tok.Action.DangerText
	}
	item.Row().FillWidth().MinHeight(30).Padding(0, 8).Gap(8).Radius(tok.Radius.Control).AlignItems(ui.Center).
		Label(label).Disabled(disabled).TextColor(fg)
	if item.Highlighted() && !item.IsDisabled() {
		if danger {
			fg = tok.Action.OnDangerFill
			item.Background(tok.Action.DangerFill).TextColor(fg)
		} else {
			item.Background(tok.Action.GhostHover)
		}
	}
	item.Children(func() {
		ui.Icon(c, icon).Size(14, 14).TextColor(fg).AccessHidden(true)
		ui.Text(c, label).FontSize(tok.Typography.Caption + 0.5).TextColor(fg).SingleLine().AccessHidden(true)
	})
	item.OnClick(action)
}
