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
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type pickerOverlayKey uint64

var panelExpandSpring = ui.Animation{
	Spring: ui.SpringOptions{Duration: 240 * time.Millisecond, Bounce: 0.04},
}

// ColorPickerOptions configures one ColorPicker trigger and floating panel.
// Color values, contrast backgrounds, and saved swatches remain owned by the
// host; ColorPicker never persists preferences or fabricates contrast grades.
type ColorPickerOptions struct {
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
// to the 8-bit sRGB value after writing them to color.
func ColorPicker(c *ui.Context, state *ColorPickerState, color *ui.Color, o ColorPickerOptions) ui.Element {
	if state == nil || color == nil {
		panic("mila: colorpicker requires non-nil state and color")
	}
	state.sync(*color)
	if o.Disabled && state.Open {
		state.Open = false
	}

	reduced := o.ReduceMotion || c.Preferences().ReduceMotion
	t := c.Theme()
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
		Background(t.Surface).Border(1, t.Border).
		Role(ui.RoleColorWell).
		Label(label).
		Value(formatted).
		HasPopup(ui.PopupDialog).
		Expanded(state.Open).
		Disabled(o.Disabled)

	if !t.Dark {
		trigger.Shadow(0, 1, 3, 0, ui.RGBA(0, 0, 0, 0.05))
	}
	if !o.Disabled {
		if trigger.Pressed() {
			trigger.Background(t.SurfacePressed)
		} else if trigger.Hovered() {
			trigger.Background(t.SurfaceHover)
		}
		trigger.OnClick(func() {
			state.Open = !state.Open
		})
	}

	dark := t.Dark
	trigger.Children(func() {
		c.Key("well")
		ui.Box(c).Size(32, 32).Shrink(0).Radius(8).AccessHidden(true).Draw(func(p *ui.Painter, r ui.Rect) {
			paintColorWell(p, r, 8, current, dark)
		})
		c.Key("meta")
		ui.Column(c).Grow(1).MinWidth(0).Gap(1).AlignItems(ui.Start).AccessHidden(true).Children(func() {
			ui.Text(c, label).FontSize(13).FontWeight(600).LineHeight(1.2).TextColor(t.Text).SingleLine().MinWidth(0)
			ui.Text(c, hexCode).FontSize(11.5).FontFeatures("tnum").LineHeight(1.2).TextColor(t.TextMuted).SingleLine().MinWidth(0)
		})
	})

	buildPanel := func(panel ui.Element) {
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

		surface.StyleFloating(c, panel, []*theme.Appearance{o.Appearance}).
			Column().Width(pw).MaxHeight(maxH).MinWidth(0).
			AttachTo(trigger, anchor, anchor).
			AttachEdgeMargin(edgeMargin).AttachedOrigin().
			Radius(theme.RadiusPanel).Border(1, t.Border).
			Label(label)
		if !reduced {
			panel.Transition(ui.ElementTransition{
				Animation:    &panelExpandSpring,
				ExitDuration: 130 * time.Millisecond,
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
				Radius(10).Background(ui.Transparent).
				Label(collapseLabel)
			if hdr.Pressed() {
				hdr.Background(t.SurfacePressed)
			} else if hdr.Hovered() {
				hdr.Background(t.SurfaceHover.Alpha(0.65)).Tooltip(collapseLabel)
			}
			hdr.OnClick(func() {
				state.Open = false
				trigger.Focus()
			})
			chevron := icons.ChevronUp()
			if openUp {
				chevron = icons.ChevronDown()
			}
			hdr.Children(func() {
				c.Key("hdr-well")
				ui.Box(c).Size(32, 32).Shrink(0).Radius(8).AccessHidden(true).Draw(func(p *ui.Painter, r ui.Rect) {
					paintColorWell(p, r, 8, current, dark)
				})
				c.Key("hdr-meta")
				ui.Column(c).Grow(1).MinWidth(0).Gap(1).AlignItems(ui.Start).AccessHidden(true).Children(func() {
					ui.Text(c, label).FontSize(13).FontWeight(600).LineHeight(1.2).TextColor(t.Text).SingleLine().MinWidth(0)
					ui.Text(c, hexCode).FontSize(11.5).FontFeatures("tnum").LineHeight(1.2).TextColor(t.TextMuted).SingleLine().MinWidth(0)
				})
				ui.Icon(c, chevron).Size(14, 14).TextColor(t.TextMuted).AccessHidden(true)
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
				c.Key("body")
				ui.Column(c).FillWidth().MinWidth(0).Padding(padTop, 10, padBottom, 10).Gap(10).Children(func() {
					spectrumCanvas(c, state, color, o, reduced)

					c.Key("sliders")
					ui.Column(c).FillWidth().MinWidth(0).Gap(6).Children(func() {
						hueSlider(c, state, color, o, reduced)
						opacitySlider(c, state, color, o, reduced)
					})

					formatAndInputSection(c, state, color, o, reduced)
					contrastSection(c, *color, o)
					swatchesStrip(c, state, color, o, reduced)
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

	layer := overlay.Owner(c, pickerOverlayKey(trigger.ID()))
	if !state.Open {
		if state.wasOpen && !o.Disabled && layer.FocusWithin() {
			trigger.Focus()
		}
	} else {
		layer.Children(func() {
			panel := ui.Box(c.Key("panel")).Role(ui.RolePopup)
			_ = panel.Clicked() // Presses on the panel stay inside it.
			panel.Children(func() { buildPanel(panel) })
			if panel.OverlayShortcut(0, ui.KeyEscape) {
				state.Open = false
				if !panel.PressedOutside() {
					trigger.Focus()
				}
			} else if panel.PressedOutside() {
				state.Open = false
			}
		})
	}
	if state.Open != state.wasOpen {
		if !state.Open {
			state.editorFocused = false
			state.spectrumPress = spectrumPress{}
			state.hueInput = railInput{}
			state.opacityInput = railInput{}
			state.dragSwatchTo = 0
			state.swatchFocus = nil
			if !o.Disabled && !o.ReadOnly && !state.invalid && state.manualDraft {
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

func formatAndInputSection(c *ui.Context, state *ColorPickerState, color *ui.Color, o ColorPickerOptions, reduced bool) {
	t := c.Theme()
	pal := theme.Colors(t.Dark)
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
				Radius(t.Radius).Background(pal.Inset).Border(1, t.Border).
				Label(i18n.Text(c, "colorPickerFormatLabel", nil)).
				Description(fmtName).
				Disabled(o.Disabled)
			if !o.Disabled {
				if fmtBtn.Pressed() {
					fmtBtn.Background(t.SurfacePressed)
				} else if fmtBtn.Hovered() {
					fmtBtn.Background(t.SurfaceHover)
				}
				fmtBtn.OnClick(func() {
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
				txt := ui.Text(c, fmtName).FontSize(12).FontWeight(600).TextColor(t.Text).SingleLine().AccessHidden(true)
				if !reduced {
					txt.ContentTransition(ui.ContentTransition{Morph: true})
				}
				ui.Icon(c, icons.ChevronsUpDown()).Size(12, 12).TextColor(t.TextMuted).AccessHidden(true)
			})

			c.Key("draft-frame")
			frame := ui.Row(c).Grow(1).MinWidth(0).Height(32).AlignItems(ui.Center).
				Background(pal.Inset).Radius(t.Radius).Border(1, t.Border).Disabled(o.Disabled)
			if o.ReadOnly {
				frame.Background(ui.Transparent)
			}

			inputFontSize := float32(12)
			if state.Format == FormatOKLCH {
				inputFontSize = 11.5
			}
			frame.Children(func() {
				c.Key("draft-editor")
				editor = ui.TextInputBase(c, &state.draft).
					Grow(1).MinWidth(0).Height(30).Padding(0, 7).
					FontSize(inputFontSize).FontFeatures("tnum").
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
						if !state.invalid {
							state.normalizeDraft(*color)
						}
					})
				}
			})

			if frame.FocusWithin() && !frame.IsDisabled() {
				frame.BorderColor(t.Focus).Shadow(0, 0, 0, 2, t.Focus.Alpha(0.22)).ZIndex(1)
			}
			if state.invalid {
				frame.BorderColor(t.Danger)
			}
		})

		if state.invalid {
			c.Key("draft-error")
			errNode := ui.Text(c, i18n.Text(c, "colorPickerInvalid", nil)).
				FontSize(11.5).LineHeight(1.35).TextColor(t.Danger)
			editor.ErrorMessage(errNode)
		} else if state.gamutClamped {
			c.Key("draft-clamped")
			noteNode := ui.Text(c, i18n.Text(c, "colorPickerGamutClamped", nil)).
				FontSize(11.5).LineHeight(1.35).TextColor(t.TextMuted)
			editor.DescribedBy(noteNode)
		}
	})
}

func contrastSection(c *ui.Context, foreground ui.Color, o ColorPickerOptions) {
	if !o.ShowContrast && o.Background == nil {
		return
	}
	t := c.Theme()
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
					dark := t.Dark
					ui.Box(c).Size(14, 14).Shrink(0).Radius(4).AccessHidden(true).Draw(func(p *ui.Painter, r ui.Rect) {
						p.Clip(r, 4, func() {
							p.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W / 2, H: r.H}, bg, 0)
							p.Fill(ui.Rect{X: r.X + r.W/2, Y: r.Y, W: r.W / 2, H: r.H}, comp, 0)
						})
						rim := ui.RGBA(0, 0, 0, 0.14)
						if dark {
							rim = ui.RGBA(255, 255, 255, 0.18)
						}
						p.Stroke(r, rim, 4, 1)
					})
				}
				ui.Text(c, i18n.Text(c, "colorPickerContrastLabel", nil)).
					FontSize(12).TextColor(t.TextMuted).SingleLine()
			})

			if reading.Grade == ContrastUnknown {
				ui.Text(c, i18n.Text(c, "colorPickerContrastUnknown", nil)).
					FontSize(12).TextColor(t.TextMuted).SingleLine()
				return
			}

			gradeText, badgeBg, badgeFg := contrastBadgeTokens(c, reading.Grade)
			displayRatio := math.Floor(reading.Ratio*100+1e-9) / 100
			ui.Row(c).Shrink(0).Gap(6).AlignItems(ui.Center).Children(func() {
				ui.Text(c, fmt.Sprintf("%.2f:1", displayRatio)).
					FontSize(12).FontWeight(600).FontFeatures("tnum").TextColor(t.Text).SingleLine()
				ui.Row(c).Height(20).Padding(0, 6).Radius(5).AlignItems(ui.Center).
					Background(badgeBg).Border(1, badgeFg.Alpha(0.24)).Children(func() {
					ui.Text(c, gradeText).FontSize(11).FontWeight(600).TextColor(badgeFg).SingleLine()
				})
			})
		})
}

func contrastBadgeTokens(c *ui.Context, grade ContrastGrade) (text string, bg, fg ui.Color) {
	t := c.Theme()
	switch grade {
	case ContrastAAA:
		return i18n.Text(c, "colorPickerGradeAAA", nil), t.Success.Alpha(0.14), t.Success
	case ContrastAA:
		return i18n.Text(c, "colorPickerGradeAA", nil), t.Success.Alpha(0.14), t.Success
	case ContrastAALarge:
		return i18n.Text(c, "colorPickerGradeAALarge", nil), t.Warning.Alpha(0.15), t.Warning
	default:
		return i18n.Text(c, "colorPickerGradeFail", nil), t.Danger.Alpha(0.13), t.Danger
	}
}
