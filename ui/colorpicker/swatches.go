package colorpicker

import (
	"slices"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/colorcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type swatchItemKey struct {
	color ui.Color
	ord   int
}

var swatchItemSpring = ui.Animation{
	Spring: ui.SpringOptions{Duration: 240 * time.Millisecond, Bounce: 0.08},
}

func swatchesStrip(c *ui.Context, state *ColorPickerState, color *ui.Color, o ColorPickerOptions, reduced bool) {
	maxSwatches := o.MaxSwatches
	if maxSwatches <= 0 {
		maxSwatches = 7
	}
	if len(o.Swatches) == 0 && o.OnSwatchesChange == nil {
		return
	}

	t := c.Theme()
	rtl := c.Direction() == ui.RightToLeft
	editable := !o.Disabled && !o.ReadOnly
	canMutate := editable && o.OnSwatchesChange != nil

	c.Key("swatches-divider")
	ui.Box(c).FillWidth().Height(1).Background(t.Border.Alpha(0.65)).AccessHidden(true)

	c.Key("swatches-row")
	row := ui.Row(c).FillWidth().MinWidth(0).Wrap().Gap(6).AlignItems(ui.Center).
		Role(ui.RoleGroup).Label(i18n.Text(c, "colorPickerSwatchesLabel", nil))

	row.Children(func() {
		anyHeld := false
		const swatchSize float32 = 28
		const swatchPitch float32 = 34 // 28 + 6 gap

		for i, sw := range o.Swatches {
			ord := 0
			for j := range i {
				if o.Swatches[j] == sw {
					ord++
				}
			}
			c.Key(swatchItemKey{color: sw, ord: ord})
			hexName := FormatColor(sw, FormatHex)
			selected := sw.SRGB() == color.SRGB()

			btn := ui.ButtonBase(c).Size(swatchSize, swatchSize).Shrink(0).Radius(7).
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

			if state.focusSwatchIdx == i {
				btn.Focus()
				state.focusSwatchIdx = -1
			}

			if editable {
				swColor := sw
				btn.OnClick(func() {
					state.hsv = colorcore.FromRGBA8WithFallback(toCoreRGBA(swColor), state.hsv.H, state.hsv.S)
					state.applyHSV(state.hsv, color, o.OnChange)
				})
			}

			if canMutate {
				idx := i
				_, _, _ = btn.Dragged()
				px, _, _ := btn.PointerPosition()
				pBtn, held := btn.PressedButton()
				if held && pBtn == 0 {
					anyHeld = true
					if state.dragSwatchFrom < 0 {
						state.dragSwatchFrom = idx
					}
					if state.dragSwatchFrom == idx {
						delta := px - swatchSize/2
						if rtl {
							delta = -delta
						}
						shift := int(delta / swatchPitch)
						if delta > swatchPitch*0.55 && shift == 0 {
							shift = 1
						} else if delta < -swatchPitch*0.55 && shift == 0 {
							shift = -1
						}
						targetIdx := max(0, min(len(o.Swatches)-1, idx+shift))
						if targetIdx != idx {
							next := slices.Clone(o.Swatches)
							item := next[idx]
							copy(next[idx:], next[idx+1:])
							next = slices.Insert(next[:len(next)-1], targetIdx, item)
							state.dragSwatchFrom = targetIdx
							state.focusSwatchIdx = targetIdx
							o.OnSwatchesChange(next)
						}
					}
				}

				removeAt := func() {
					next := slices.Delete(slices.Clone(o.Swatches), idx, idx+1)
					if len(next) > 0 {
						state.focusSwatchIdx = min(idx, len(next)-1)
					} else {
						state.focusAddBtn = true
					}
					o.OnSwatchesChange(next)
				}
				stepOrder := func(delta int) {
					dst := idx + delta
					if dst < 0 || dst >= len(o.Swatches) {
						return
					}
					next := slices.Clone(o.Swatches)
					next[idx], next[dst] = next[dst], next[idx]
					state.focusSwatchIdx = dst
					o.OnSwatchesChange(next)
				}

				earlierKey, laterKey := ui.KeyLeft, ui.KeyRight
				earlierIcon, laterIcon := icons.ChevronLeft(), icons.ChevronRight()
				if rtl {
					earlierKey, laterKey = ui.KeyRight, ui.KeyLeft
					earlierIcon, laterIcon = icons.ChevronRight(), icons.ChevronLeft()
				}
				btn.OnShortcut(0, ui.KeyDelete, removeAt)
				btn.OnShortcut(0, ui.KeyBackspace, removeAt)
				btn.OnShortcut(ui.Alt, earlierKey, func() { stepOrder(-1) })
				btn.OnShortcut(ui.Alt, laterKey, func() { stepOrder(1) })

				menuOpen := ui.Local(btn, "swatch-ctx", func() bool { return false })
				cm := ui.ContextMenuBase(c, btn, menuOpen)
				cm.Popup(func(panel ui.Element) {
					surface.StyleFloating(c, panel, []*theme.Appearance{o.Appearance}).
						Column().MinWidth(164).Padding(4).Gap(2).Radius(8).Border(1, t.Border)
					swatchMenuItem(c, cm.Item(), i18n.Text(c, "colorPickerSwatchMoveLeft", nil), earlierIcon, idx == 0, false, func() {
						*menuOpen = false
						stepOrder(-1)
					})
					swatchMenuItem(c, cm.Item(), i18n.Text(c, "colorPickerSwatchMoveRight", nil), laterIcon, idx >= len(o.Swatches)-1, false, func() {
						*menuOpen = false
						stepOrder(1)
					})
					ui.Box(c).FillWidth().Height(1).Margin(2, 4).Background(t.Border.Alpha(0.6)).AccessHidden(true)
					swatchMenuItem(c, cm.Item(), i18n.Text(c, "colorPickerSwatchRemove", nil), icons.Trash(), false, true, func() {
						*menuOpen = false
						removeAt()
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

			swColor := sw
			focusVis := btn.FocusVisible()
			dark := t.Dark
			btn.Draw(func(p *ui.Painter, r ui.Rect) {
				paintColorWell(p, r, 7, swColor, dark)
				if selected {
					ring := ui.RGB(255, 255, 255)
					if colorcore.RelativeLuminance(toCoreRGBA(swColor)) > 0.45 && swColor.A > 140 {
						ring = ui.RGB(24, 24, 22)
					}
					inset := ui.Rect{X: r.X + 3.5, Y: r.Y + 3.5, W: r.W - 7, H: r.H - 7}
					p.Stroke(inset, ring, 4, 1.75)
				}
				if focusVis {
					p.FocusRing(r, [4]float32{7, 7, 7, 7})
				}
			})
		}

		if !anyHeld {
			state.dragSwatchFrom = -1
		}

		if o.OnSwatchesChange != nil && len(o.Swatches) < maxSwatches {
			c.Key("swatch-add")
			addLabel := i18n.Text(c, "colorPickerSwatchAdd", nil)
			addBtn := ui.ButtonBase(c).Size(swatchSize, swatchSize).Shrink(0).Radius(7).
				Center().Label(addLabel).
				Disabled(!canMutate).DimDisabled(o.Disabled).
				Background(theme.Colors(t.Dark).Inset).
				Border(1, t.Border)
			if state.focusAddBtn {
				addBtn.Focus()
				state.focusAddBtn = false
			}
			if canMutate {
				if addBtn.Pressed() {
					addBtn.Background(t.SurfacePressed)
				} else if addBtn.Hovered() {
					addBtn.Background(t.SurfaceHover).Tooltip(addLabel)
				}
				addBtn.OnClick(func() {
					next := append(slices.Clone(o.Swatches), *color)
					o.OnSwatchesChange(next)
				})
			}
			addBtn.Children(func() {
				ui.Icon(c, icons.Plus()).Size(14, 14).TextColor(t.TextMuted).AccessHidden(true)
			})
		}
	})
}

func swatchMenuItem(c *ui.Context, item ui.Element, label string, icon *ui.SVG, disabled, danger bool, action func()) {
	t := c.Theme()
	fg := t.Text
	if danger {
		fg = t.Danger
	}
	item.Row().FillWidth().MinHeight(30).Padding(0, 8).Gap(8).Radius(6).AlignItems(ui.Center).
		Label(label).Disabled(disabled).TextColor(fg)
	if item.Highlighted() && !item.IsDisabled() {
		if danger {
			pal := theme.Colors(t.Dark)
			item.Background(pal.DestructiveFill).TextColor(pal.OnDestructive)
			fg = pal.OnDestructive
		} else {
			item.Background(t.SurfaceHover)
		}
	}
	item.Children(func() {
		ui.Icon(c, icon).Size(14, 14).TextColor(fg).AccessHidden(true)
		ui.Text(c, label).FontSize(12.5).TextColor(fg).SingleLine().AccessHidden(true)
	})
	if !disabled && item.Clicked() {
		action()
	}
}
