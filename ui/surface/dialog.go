package surface

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// DialogOptions describes a short, focused task. Width defaults to 440 DIP and
// is clamped to the viewport. Title names the native dialog; Description is
// optional supporting text. Icon is decorative. Appearance follows the host.
type DialogOptions struct {
	Title, Description string
	Icon               *ui.SVG
	Width              float32
	Appearance         *theme.Appearance
}

// Dialog presents a content-sized modal with a scrolling body and a stationary,
// wrapping action row. Body and actions may be nil. Key before calling.
// Keep open, draft and scroll on the original window model. Callbacks build
// synchronously and must not retain elements. Give the intended initial control
// AutoFocus.
//
// Close, Escape and backdrop presses only change *open. The caller supplies
// explicit submit/cancel actions, validation, pending work and confirmed results.
// Native DialogBase owns modal focus, dismissal and focus return. The returned
// panel is build-scoped and reports native Dismissed for host dismissal policy.
func Dialog(c *ui.Context, open *bool, o DialogOptions, body, actions func(), scroll *ui.ScrollState) ui.Element {
	return dialog(c, open, o, body, actions, scroll, false)
}

// AlertDialog presents a confirmation using the same layout as Dialog. Backdrop
// presses leave it open; Escape dismisses without choosing an action. It exposes
// the native alert-dialog role and omits the header close control. Supply an
// explicit cancel action with AutoFocus, and keep effects in action callbacks.
func AlertDialog(c *ui.Context, open *bool, o DialogOptions, body, actions func(), scroll *ui.ScrollState) ui.Element {
	return dialog(c, open, o, body, actions, scroll, true)
}

func dialog(c *ui.Context, open *bool, o DialogOptions, body, actions func(), scroll *ui.ScrollState, alert bool) ui.Element {
	owner := modalOwner(c)
	if !*open || !modalAvailable(c, owner) {
		return ui.Element{}
	}
	const dialogRadius float32 = 14
	w, h := c.Size()
	width := o.Width
	if !(width > 0) {
		width = 440
	}
	// Let the inset give way before the close control in very narrow windows.
	const closeSize = 28
	width = min(width, w-2*min(12, max(0, (w-closeSize-2)/2)))
	height := h - 2*min(12, h/4)
	border := min(1, width/2, height/2)
	innerWidth, innerHeight := width-2*border, height-2*border
	t := c.Theme()
	mode := theme.ModeOf(t)
	highContrast := t.FocusRingWidth >= 3 || c.Preferences().HighContrast

	scrim := ui.RGB(14, 13, 11).Alpha(0.22)
	borderColor := theme.FloatingBorderColor(t)
	if highContrast {
		borderColor = t.Border
	}
	shadowY, shadowBlur, shadowSpread, shadowAlpha := float32(20), float32(48), float32(-8), float32(0.16)
	switch mode {
	case theme.AppearanceDark:
		scrim = ui.RGB(14, 13, 11).Alpha(0.52)
		borderColor = t.Border
		shadowY, shadowBlur, shadowSpread, shadowAlpha = 24, 56, -8, 0.56
	case theme.AppearanceBlack:
		scrim = t.Background.Alpha(0.72)
		borderColor = t.Border
		shadowY, shadowBlur, shadowSpread, shadowAlpha = 24, 56, -8, 0.56
	}

	panel := ownedDialog(c, owner, open, open, func(back, panel ui.Element) {
		if alert {
			// Catch backdrop presses before DialogBase sees them. Keep its
			// native Escape dismissal and focus return.
			back.Children(func() {
				ui.Box(c).Absolute().Top(0).Right(0).Bottom(0).Left(0).ZIndex(-1).
					KeepFocus().AccessHidden(true).OnClick(func() {})
			})
			// Hold focus in the alert even when every action is disabled.
			panel.Role(ui.RoleAlertDialog).TabStop(false)
		}
		back.Background(scrim)
		styleOverlaySurface(panel, theme.OverlaySurfaceColor(t), []*theme.Appearance{o.Appearance}).
			Column().Width(width).MaxHeight(height).MinWidth(0).
			Label(o.Title).Description(o.Description).Radius(dialogRadius).
			Border(border, borderColor).
			Shadow(0, shadowY, shadowBlur, shadowSpread, ui.RGBA(0, 0, 0, shadowAlpha)).
			Clip()
		if mode == theme.AppearanceDark {
			panel.DrawOver(func(p *ui.Painter, r ui.Rect) {
				if r.W > dialogRadius*2 {
					p.Line(r.X+dialogRadius, r.Y+1.5, r.X+r.W-dialogRadius, r.Y+1.5, 1, ui.RGBA(255, 255, 255, 0.06))
				}
			})
		}
	})

	activeScroll := scroll
	if activeScroll == nil && panel.Valid() {
		activeScroll = ui.Local(panel, "dialog-scroll", func() ui.ScrollState { return ui.ScrollState{} })
	}

	gutter := float32(24)
	if w < 360 {
		gutter = 18
	}
	if w < 300 {
		gutter = 16
	}
	gutter = min(gutter, innerWidth/2)
	headerGutter := gutter
	headerHeight := innerHeight * .4
	free := innerWidth
	closeWidth := float32(0)
	if !alert {
		closeWidth = min(closeSize, innerWidth)
		free -= closeWidth
		headerGutter = min(gutter, free/4)
		headerHeight = max(headerHeight, min(closeSize, innerHeight))
	}
	free -= 2 * headerGutter
	headerGap := min(14, free/2)
	showIcon := o.Icon != nil && free >= 36+2*headerGap
	sepColor := t.Border.Alpha(0.45)
	if mode == theme.AppearanceBlack || highContrast {
		sepColor = t.Border
	}

	// MyGo records the opener when DialogBase returns. Build descendants after
	// that boundary so their AutoFocus cannot replace the saved return target.
	return panel.Children(func() {
		// Oversized chrome scrolls independently, leaving space for the body
		// in short windows. Ordinary headers and footers keep their natural size.
		c.Key("dialog-header")
		header := ui.Scroll(c).Shrink(0).MaxHeight(headerHeight)
		if activeScroll != nil && activeScroll.Y > 0 {
			header.DrawOver(func(p *ui.Painter, r ui.Rect) {
				p.Line(r.X, r.Y+r.H-0.5, r.X+r.W, r.Y+r.H-0.5, 1, sepColor)
			})
		}
		header.Children(func() {
			align := ui.Start
			if o.Description == "" {
				align = ui.Center
			}
			ui.Row(c).Padding(min(20, max(0, headerHeight-closeSize)), headerGutter, 12, headerGutter).Gap(headerGap).AlignItems(align).Children(func() {
				if showIcon {
					tile := ui.Box(c).Size(36, 36).Shrink(0).Center().Radius(10).AccessHidden(true)
					if o.Description != "" {
						tile.Margin(1, 0, 0, 0)
					}
					iconColor := theme.PaletteFor(t).Secondary
					switch {
					case alert && mode == theme.AppearanceBlack:
						tile.Border(1, t.Danger)
						iconColor = t.Danger
					case alert:
						edge := t.Danger.Alpha(0.28)
						if highContrast {
							edge = t.Danger
						}
						tile.Background(t.Danger.Alpha(0.12)).Border(1, edge)
						iconColor = t.Danger
					case mode == theme.AppearanceBlack:
						tile.Border(1, t.Border)
					case mode == theme.AppearanceDark:
						edge := t.Border.Alpha(0.65)
						if highContrast {
							edge = t.Border
						}
						tile.Background(t.Text.Alpha(0.06)).Border(1, edge)
					default:
						edge := t.Border.Alpha(0.55)
						if highContrast {
							edge = t.Border
						}
						tile.Background(t.Surface).Border(1, edge)
					}
					tile.Children(func() { ui.Icon(c, o.Icon).Size(18, 18).TextColor(iconColor) })
				}
				if free > 0 {
					ui.Column(c).Grow(1).MinWidth(0).Gap(5).Children(func() {
						ui.Text(c, o.Title).FontSize(17).FontWeight(600).LineHeight(1.35)
						if o.Description != "" {
							ui.Text(c, o.Description).FontSize(13).TextColor(t.TextMuted).LineHeight(1.5)
						}
					})
				}
				if !alert {
					c.Key("dialog-close")
					button.StyleButton(c, ui.Button(c, ""), button.ButtonStyle{Variant: button.Quiet, Size: button.Small, IconOnly: true}).
						Size(closeWidth, closeSize).AlignSelf(ui.Start).Radius(8).
						Label(i18n.Text(c, "dialogClose", nil)).Children(func() { ui.Icon(c, panelClose).Size(15, 15) }).
						OnClick(func() { *open = false })
				}
			})
		})
		if body != nil {
			c.Key("dialog-body")
			ui.Scroll(c).TrackScroll(activeScroll).MinHeight(0).Shrink(1).Children(func() {
				ui.Column(c).Padding(10, gutter, 20, gutter).Gap(16).Children(body)
			})
		}
		if actions != nil {
			c.Key("dialog-actions")
			footer := ui.Scroll(c).Shrink(0).MaxHeight(min(height/2, max(0, innerHeight-headerHeight))).
				BorderWidth(1, 0, 0, 0).BorderColor(sepColor)
			switch mode {
			case theme.AppearanceLight:
				footer.Background(t.Surface.Alpha(0.55))
			case theme.AppearanceDark:
				footer.Background(ui.RGBA(0, 0, 0, 0.14))
			}
			footer.Children(func() {
				ui.Row(c).Wrap().Justify(ui.End).AlignItems(ui.Center).Gap(8).
					Padding(13, gutter).Children(actions)
			})
		}
	})
}
