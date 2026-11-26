package colorpicker

import (
	"fmt"
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/colorcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type pickerOverlayKey uint64

var panelExpandSpring = ui.Animation{
	Spring: ui.SpringOptions{Duration: 240 * time.Millisecond, Bounce: 0.04},
}

// Options configures one ColorPicker trigger and floating panel.
// Color values, contrast backgrounds, and saved swatches remain owned by the
// host; ColorPicker never persists preferences or fabricates contrast grades.
// The trigger, popup and swatch menu use Appearance when its Theme matches
// the current window theme. Otherwise they use the window theme directly.
type Options struct {
	Label            string
	Background       *ui.Color
	ShowContrast     bool
	Swatches         []ui.Color
	MaxSwatches      int
	Appearance       *theme.Appearance
	Disabled         bool
	ReadOnly         bool
	ReduceMotion     bool
	OnChange         func(ui.Color)
	OnSwatchesChange func([]ui.Color)
	OnOpenChange     func(bool)
	OnFormatChange   func(Format)
}

// ColorPicker builds a 44-DIP RoleColorWell trigger that expands flush from its
// leading swatch into a floating spectrum, channel slider, multi-format CSS
// editor, background-composited WCAG contrast readout, and saved-swatch strip.
// Set c.Key before calling and retain state and color on the window/object
// model so label, value, working hue, and active draft survive appearance,
// locale, and viewport width changes. OnChange reports interactive changes
// to the 8-bit sRGB value after writing them to color. Passing a different
// color pointer discards the previous binding's draft and active input.
func ColorPicker(c *ui.Context, state *State, color *ui.Color, o Options) ui.Element {
	if state == nil || color == nil {
		panic("mila: colorpicker requires non-nil state and color")
	}
	state.bind(color)

	reduced := o.ReduceMotion || c.Preferences().ReduceMotion
	var tok theme.Tokens
	if o.Appearance != nil && o.Appearance.Theme == c.Theme() {
		tok = theme.TokensForAppearance(o.Appearance)
	} else {
		o.Appearance = nil
		tok = theme.TokensFor(c.Theme())
	}
	label := o.Label
	if label == "" {
		label = i18n.Text(c, "colorPickerLabel", nil)
	}
	current := color.SRGB()
	hexCode := FormatColor(current, FormatHex)
	formatted := hexCode
	if state.Format != FormatHex {
		formatted = FormatColor(current, state.Format)
	}

	trigger := ui.ButtonBase(c).
		Row().Height(44).MinWidth(184).Shrink(1).
		Padding(5, 12, 5, 5).Gap(10).AlignItems(ui.Center).
		Radius(theme.RadiusPanel).
		Background(tok.Action.Secondary).Border(1, tok.Border.Control).
		Role(ui.RoleColorWell).
		Label(label).
		Value(formatted).
		HasPopup(ui.PopupDialog).
		Expanded(false).
		Disabled(o.Disabled).DimDisabled(false)

	tok.ConfigureFocusRing(trigger, false)
	if tok.Mode == theme.AppearanceLight {
		tok.Shadow.Subtle.Apply(trigger)
	}
	disabled := trigger.IsDisabled()
	labelInk, valueInk := tok.Text.Primary, tok.Text.Muted
	if disabled {
		trigger.Background(tok.Disabled.Surface).BorderColor(tok.Disabled.Border)
		labelInk, valueInk = tok.Disabled.Text, tok.Disabled.Text
	}
	if !disabled {
		if trigger.Pressed() {
			trigger.Background(tok.Action.SecondaryPressed)
		} else if trigger.Hovered() {
			trigger.Background(tok.Action.SecondaryHover)
		}
		trigger.OnClick(func() {
			if !c.WindowHidden() {
				state.Open = !state.Open
			}
		})
	}

	trigger.Children(func() {
		c.Key("well")
		const wellRadius = theme.RadiusControl
		ui.Box(c).Size(32, 32).Shrink(0).Radius(wellRadius).AccessHidden(true).Draw(func(p *ui.Painter, r ui.Rect) {
			paintColorWell(p, r, wellRadius, current, tok.Mode, tok.Border.Subtle)
		})
		c.Key("meta")
		ui.Column(c).Grow(1).MinWidth(0).Gap(1).AlignItems(ui.Start).AccessHidden(true).Children(func() {
			ui.Text(c, label).FontSize(theme.FontLabel).FontWeight(600).LineHeight(1.2).TextColor(labelInk).SingleLine().MinWidth(0)
			ui.Text(c, hexCode).FontSize(11.5).FontFeatures("tnum").LineHeight(1.2).TextColor(valueInk).SingleLine().MinWidth(0)
		})
	})

	retired := ui.Local(trigger, "mila-cp-retired", func() bool { return false })
	var act func() bool
	if state.Open {
		act = overlay.WatchAnchor(c, trigger, &state.Open, func() {
			*retired = true
			state.clearInteraction()
		})
		if act != nil {
			*retired = false
		}
	}
	canAct := func() bool { return !disabled && act != nil && act() }
	canEdit := func() bool { return !disabled && !o.ReadOnly && act != nil && act() }

	buildPanel := func(panel, layer ui.Element) {
		const edgeMargin float32 = 12
		const idealPanelH float32 = 416
		w, h := c.Size()
		pw := min(float32(292), max(float32(216), w-2*edgeMargin))

		tb := trigger.Bounds()
		downRoom := (h - edgeMargin) - tb.Y
		upRoom := (tb.Y + tb.H) - edgeMargin
		openUp := tb.H > 0 && downRoom < idealPanelH && upRoom > downRoom

		anchor := ui.AnchorTopStart
		maxH := max(float32(88), h-2*edgeMargin)
		if tb.H > 0 {
			if openUp {
				anchor = ui.AnchorBottomStart
				maxH = max(float32(88), upRoom)
			} else {
				maxH = max(float32(88), downRoom)
			}
		}

		stylePickerPanel(panel, &tok, o.Appearance).
			Column().Width(pw).MaxHeight(maxH).MinWidth(0).
			AttachTo(trigger, anchor, anchor).
			AttachEdgeMargin(edgeMargin).AttachedOrigin().
			Label(label)
		if !reduced {
			panel.Transition(ui.ElementTransition{
				Animation:    &panelExpandSpring,
				ExitDuration: overlay.ExitDuration,
				ExitEase:     ui.EaseIn,
				Enter:        &ui.Motion{Opacity: 0, Scale: 0.94},
				Exit:         &ui.Motion{Opacity: 0, Scale: 0.96},
			})
		} else {
			panel.Transition(ui.ElementTransition{Duration: -1, ExitDuration: -1})
		}

		if (state.invalid || state.draft != formatted) && panel.Shortcut(0, ui.KeyEscape) {
			// Cancel an unnormalized or invalid draft anywhere in the panel
			// before the overlay's Escape shortcut dismisses it.
			state.ResetDraft(*color)
		}

		buildHeader := func() {
			// Header mirrors trigger swatch/title geometry pixel-for-pixel at
			// (5, 5) inside the 1-DIP border at whichever edge sits over trigger.
			c.Key("header")
			collapseLabel := i18n.Text(c, "colorPickerClose", nil)
			hdr := ui.ButtonBase(c).
				Row().FillWidth().MinWidth(0).Height(42).
				Padding(5, 9, 5, 5).Gap(10).AlignItems(ui.Center).
				Radius(theme.RadiusCard).Background(ui.Transparent).
				Label(collapseLabel)
			tok.ConfigureFocusRing(hdr, false)
			if hdr.Pressed() {
				hdr.Background(tok.Action.GhostPressed)
			} else if hdr.Hovered() {
				hdr.Background(tok.Action.GhostHover).Tooltip(collapseLabel)
			}
			hdr.OnClick(func() {
				focusTrigger := act != nil && act()
				state.Open = false
				if focusTrigger {
					trigger.Focus()
				}
			})
			chevron := icons.ChevronUp()
			if openUp {
				chevron = icons.ChevronDown()
			}
			hdr.Children(func() {
				c.Key("hdr-well")
				const wellRadius = theme.RadiusControl
				ui.Box(c).Size(32, 32).Shrink(0).Radius(wellRadius).AccessHidden(true).Draw(func(p *ui.Painter, r ui.Rect) {
					paintColorWell(p, r, wellRadius, current, tok.Mode, tok.Border.Subtle)
				})
				c.Key("hdr-meta")
				ui.Column(c).Grow(1).MinWidth(0).Gap(1).AlignItems(ui.Start).AccessHidden(true).Children(func() {
					ui.Text(c, label).FontSize(theme.FontLabel).FontWeight(600).LineHeight(1.2).TextColor(tok.Text.Primary).SingleLine().MinWidth(0)
					ui.Text(c, hexCode).FontSize(11.5).FontFeatures("tnum").LineHeight(1.2).TextColor(tok.Text.Muted).SingleLine().MinWidth(0)
				})
				ui.Icon(c, chevron).Size(14, 14).TextColor(tok.Text.Muted).AccessHidden(true)
			})
		}

		buildScrollableBody := func() {
			scrollMaxH := max(float32(44), maxH-44)
			padTop, padBottom := float32(4), float32(10)
			if openUp {
				padTop, padBottom = 10, 4
			}
			c.Key("panel-scroll")
			ui.Scroll(c).FillWidth().MaxHeight(scrollMaxH).MinHeight(0).Children(func() {
				// A new binding starts with fresh native capture, focus and text buffers.
				c.Key(state.binding)
				ui.Column(c).FillWidth().MinWidth(0).Padding(padTop, 10, padBottom, 10).Gap(10).Children(func() {
					spectrumCanvas(c, state, color, o, reduced, &tok, canEdit)

					c.Key("sliders")
					ui.Column(c).FillWidth().MinWidth(0).Gap(6).Children(func() {
						channelSlider(c, hueChannel, state, color, o, reduced, &tok, canEdit)
						channelSlider(c, opacityChannel, state, color, o, reduced, &tok, canEdit)
					})

					formatAndInputSection(c, state, color, o, reduced, &tok, canAct, canEdit)
					contrastSection(c, *color, o, &tok)
					swatchesStrip(c, layer, state, color, o, reduced, &tok, canEdit)
				})
			})
		}

		if openUp {
			buildScrollableBody()
			buildHeader()
		} else {
			buildHeader()
			buildScrollableBody()
		}
	}

	if !*retired && !disabled && !c.WindowHidden() {
		layer := overlay.Owner(c, pickerOverlayKey(trigger.ID()))
		if !state.Open {
			if state.wasOpen && layer.FocusWithin() {
				trigger.Focus()
			}
		} else {
			layer.Children(func() {
				panel := ui.Box(c.Key("panel")).Role(ui.RolePopup)
				_ = panel.Clicked() // Presses on the panel stay inside it.
				panel.Children(func() { buildPanel(panel, layer) })
				if panel.OverlayShortcut(0, ui.KeyEscape) {
					focusTrigger := !panel.PressedOutside() && act != nil && act()
					state.Open = false
					if focusTrigger {
						trigger.Focus()
					}
				} else if panel.PressedOutside() {
					state.Open = false
				}
			})
		}
	}
	trigger.Expanded(state.Open)
	if state.Open != state.wasOpen {
		if !state.Open {
			state.clearInteraction()
			if !*retired && !disabled && !o.ReadOnly && !state.invalid && state.manualDraft {
				state.normalizeDraft(*color)
			}
		}
		state.wasOpen = state.Open
		if o.OnOpenChange != nil {
			o.OnOpenChange(state.Open)
		}
	}
	return trigger
}

func stylePickerPanel(panel ui.Element, tok *theme.Tokens, appearance *theme.Appearance) ui.Element {
	tok.ApplyFloating(panel, appearance)
	if tok.HighContrast {
		panel.BorderColor(tok.Border.Control)
	}
	return panel
}

func formatAndInputSection(c *ui.Context, state *State, color *ui.Color, o Options, reduced bool, tok *theme.Tokens, canAct, canEdit func() bool) {
	radius := c.Theme().Radius
	editable := !o.Disabled && !o.ReadOnly

	c.Key("input-section")
	ui.Column(c).FillWidth().MinWidth(0).Gap(4).Children(func() {
		var editor ui.Element

		c.Key("input-row")
		ui.Row(c).FillWidth().MinWidth(0).Gap(6).AlignItems(ui.Center).Children(func() {
			c.Key("format-btn")
			fmtName := state.Format.String()
			fmtBtn := ui.ButtonBase(c).
				Row().MinWidth(68).Height(32).Shrink(0).Padding(0, 8).Gap(4).
				AlignItems(ui.Center).Justify(ui.SpaceBetween).
				Label(i18n.Text(c, "colorPickerFormatLabel", nil)).
				Description(fmtName).
				Disabled(o.Disabled)
			tok.ConfigureFocusRing(tok.ApplyControl(fmtBtn).Radius(radius), false)
			if !o.Disabled {
				if fmtBtn.Pressed() {
					fmtBtn.Background(tok.Action.SecondaryPressed)
				} else if fmtBtn.Hovered() {
					fmtBtn.Background(tok.Action.SecondaryHover)
				}
				fmtBtn.OnClick(func() {
					if !canAct() {
						return
					}
					next := state.Format.Next()
					state.Format = next
					state.lastFormat = next
					state.normalizeDraft(*color)
					if o.OnFormatChange != nil {
						o.OnFormatChange(next)
					}
				})
			}
			fmtBtn.Children(func() {
				txt := ui.Text(c, fmtName).FontSize(theme.FontCaption).FontWeight(600).TextColor(tok.Text.Primary).SingleLine().AccessHidden(true)
				if !reduced {
					txt.ContentTransition(ui.ContentTransition{Morph: true})
				}
				ui.Icon(c, icons.ChevronsUpDown()).Size(12, 12).TextColor(tok.Text.Muted).AccessHidden(true)
			})

			c.Key("draft-frame")
			frame := ui.Row(c).Grow(1).MinWidth(0).Height(32).AlignItems(ui.Center).
				Disabled(o.Disabled)
			tok.ApplyControl(frame).Radius(radius)
			if o.ReadOnly {
				frame.Background(ui.Transparent)
			}

			inputFontSize := theme.FontCaption
			if state.Format == FormatOKLCH {
				inputFontSize = 11.5
			}
			frame.Children(func() {
				c.Key("draft-editor")
				editor = ui.TextInputBase(c, &state.draft).
					Grow(1).MinWidth(0).Height(30).Padding(0, 7).
					FontSize(inputFontSize).FontFeatures("tnum").TextColor(tok.Text.Primary).
					Label(i18n.Text(c, "colorPickerInputLabel", nil)).
					ReadOnly(o.ReadOnly).Disabled(o.Disabled).
					Invalid(state.invalid).FocusRing(false).MaxLength(64)

				focused := editor.Focused()
				if state.editorFocused && !focused && editable && !state.invalid && state.manualDraft {
					prevDraft := state.draft
					state.normalizeDraft(*color)
					if state.draft != prevDraft {
						c.Invalidate()
					}
				}
				state.editorFocused = focused

				editor.OnTextKey(func(k ui.TextKey) bool {
					if k.Key == ui.KeyEscape && k.Mods == 0 {
						if state.invalid || k.Text() != FormatColor(*color, state.Format) {
							state.ResetDraft(*color)
							k.SetText(state.Draft())
							return true
						}
					}
					return false
				})

				if editable {
					editor.OnChange(func() {
						if !canEdit() {
							return
						}
						state.manualDraft = true
						parsed, err := colorcore.Parse(state.draft)
						if err != nil {
							state.invalid = true
							state.gamutClamped = false
							return
						}
						state.invalid = false
						state.gamutClamped = parsed.Clamped

						prevRGBA := toCoreRGBA(*color)
						prevAchromatic := prevRGBA.R == prevRGBA.G && prevRGBA.G == prevRGBA.B
						nextAchromatic := parsed.RGBA.R == parsed.RGBA.G && parsed.RGBA.G == parsed.RGBA.B
						if parsed.HasHue && !(prevAchromatic && nextAchromatic && parsed.ExplicitHue == 0) {
							nextHSV := clampWorkingHSV(parsed.HSV)
							if parsed.RGBA.R == 0 && parsed.RGBA.G == 0 && parsed.RGBA.B == 0 &&
								prevRGBA.R == 0 && prevRGBA.G == 0 && prevRGBA.B == 0 && nextHSV.S == 0 {
								nextHSV.S = state.hsv.S
							}
							state.hsv = nextHSV
						} else {
							state.hsv = colorcore.FromRGBA8WithFallback(parsed.RGBA, state.hsv.H, state.hsv.S)
						}
						state.adoptColor(color, fromCoreRGBA(parsed.RGBA), o.OnChange)
					})
					editor.OnSubmit(func() {
						if !canEdit() {
							return
						}
						if !state.invalid {
							state.normalizeDraft(*color)
						}
					})
				}
			})

			if frame.FocusWithin() && !frame.IsDisabled() {
				tok.ApplyFocusRing(frame, state.invalid).ZIndex(1)
			}
			if state.invalid {
				frame.BorderColor(tok.Focus.InvalidRing)
			}
		})

		if state.invalid {
			c.Key("draft-error")
			errNode := ui.Text(c, i18n.Text(c, "colorPickerInvalid", nil)).
				FontSize(11.5).LineHeight(1.35).TextColor(tok.Status.Danger.Text)
			editor.ErrorMessage(errNode)
		} else if state.gamutClamped {
			c.Key("draft-clamped")
			noteNode := ui.Text(c, i18n.Text(c, "colorPickerGamutClamped", nil)).
				FontSize(11.5).LineHeight(1.35).TextColor(tok.Text.Muted)
			editor.DescribedBy(noteNode)
		}
	})
}

func contrastSection(c *ui.Context, foreground ui.Color, o Options, tok *theme.Tokens) {
	if !o.ShowContrast && o.Background == nil {
		return
	}
	var reading ContrastReading
	if o.Background != nil {
		reading = Contrast(foreground, *o.Background)
	}

	c.Key("contrast-row")
	ui.Row(c).FillWidth().MinWidth(0).MinHeight(24).Gap(8).
		AlignItems(ui.Center).Justify(ui.SpaceBetween).
		Role(ui.RoleGroup).Label(i18n.Text(c, "colorPickerContrastLabel", nil)).
		Children(func() {
			ui.Row(c).MinWidth(0).Gap(6).AlignItems(ui.Center).Children(func() {
				if reading.Grade != ContrastUnknown && o.Background != nil {
					bg := o.Background.SRGB()
					comp := reading.Composited
					const wellRadius = theme.RadiusControl
					ui.Box(c).Size(14, 14).Shrink(0).Radius(wellRadius).AccessHidden(true).Draw(func(p *ui.Painter, r ui.Rect) {
						p.Clip(r, wellRadius, func() {
							p.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W / 2, H: r.H}, bg, 0)
							p.Fill(ui.Rect{X: r.X + r.W/2, Y: r.Y, W: r.W / 2, H: r.H}, comp, 0)
						})
						p.Stroke(r, tok.Border.Subtle, wellRadius, 1)
					})
				}
				ui.Text(c, i18n.Text(c, "colorPickerContrastLabel", nil)).
					FontSize(theme.FontCaption).TextColor(tok.Text.Muted).SingleLine()
			})

			if reading.Grade == ContrastUnknown {
				ui.Text(c, i18n.Text(c, "colorPickerContrastUnknown", nil)).
					FontSize(theme.FontCaption).TextColor(tok.Text.Muted).SingleLine()
				return
			}

			gradeText, tone := contrastBadge(c, reading.Grade, tok)
			displayRatio := math.Floor(reading.Ratio*100+1e-9) / 100
			ui.Row(c).Shrink(0).Gap(6).AlignItems(ui.Center).Children(func() {
				ui.Text(c, fmt.Sprintf("%.2f:1", displayRatio)).
					FontSize(theme.FontCaption).FontWeight(600).FontFeatures("tnum").TextColor(tok.Text.Primary).SingleLine()
				ui.Row(c).Height(20).Padding(0, 6).Radius(theme.RadiusSmall).AlignItems(ui.Center).
					Background(tone.Surface).Border(1, tone.Border).Children(func() {
					ui.Text(c, gradeText).FontSize(11).FontWeight(600).TextColor(tone.Text).SingleLine()
				})
			})
		})
}

func contrastBadge(c *ui.Context, grade ContrastGrade, tok *theme.Tokens) (string, theme.Tone) {
	switch grade {
	case ContrastAAA:
		return i18n.Text(c, "colorPickerGradeAAA", nil), tok.Status.Success
	case ContrastAA:
		return i18n.Text(c, "colorPickerGradeAA", nil), tok.Status.Success
	case ContrastAALarge:
		return i18n.Text(c, "colorPickerGradeAALarge", nil), tok.Status.Warning
	default:
		return i18n.Text(c, "colorPickerGradeFail", nil), tok.Status.Danger
	}
}
