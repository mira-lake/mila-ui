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
	w, h := c.Size()
	width := o.Width
	if width <= 0 {
		width = 440
	}
	height := max(0, h-24)
	panel := ui.DialogBase(c, open, func(back, panel ui.Element) {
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
		back.Background(ui.RGBA(0, 0, 0, .4))
		styleOverlaySurface(panel, panelSurfaceColor(c.Theme()), []*theme.Appearance{o.Appearance}).
			Column().Width(min(width, max(0, w-24))).MaxHeight(height).MinWidth(0).
			Label(o.Title).Description(o.Description).Radius(theme.RadiusPanel).
			Border(1, c.Theme().Border).Shadow(0, 12, 40, 0, ui.RGBA(0, 0, 0, .16))
	})
	// MyGo records the opener when DialogBase returns. Build descendants after
	// that boundary so their AutoFocus cannot replace the saved return target.
	return panel.Children(func() {
		// Oversized chrome scrolls independently, leaving space for the body
		// in short windows. Ordinary headers and footers keep their natural size.
		c.Key("dialog-header")
		ui.Scroll(c).Shrink(0).MaxHeight(height * .4).Children(func() {
			ui.Row(c).Padding(20, 20, 12, 20).Gap(12).AlignItems(ui.Start).Children(func() {
				if o.Icon != nil {
					ui.Box(c).Size(36, 36).Shrink(0).Center().Radius(10).Background(c.Theme().Surface).AccessHidden(true).
						Children(func() { ui.Icon(c, o.Icon).Size(18, 18).TextColor(c.Theme().TextMuted) })
				}
				ui.Column(c).Grow(1).MinWidth(0).Gap(6).Children(func() {
					ui.Text(c, o.Title).FontSize(theme.FontSection).FontWeight(600).LineHeight(1.3)
					if o.Description != "" {
						ui.Text(c, o.Description).FontSize(theme.FontBody).TextColor(c.Theme().TextMuted).LineHeight(1.55)
					}
				})
				if !alert {
					c.Key("dialog-close")
					button.StyleButton(c, ui.Button(c, ""), button.ButtonStyle{Variant: button.Quiet, Size: button.Small, IconOnly: true}).
						Label(i18n.Text(c, "dialogClose", nil)).Children(func() { ui.Icon(c, panelClose).Size(16, 16) }).
						OnClick(func() { *open = false })
				}
			})
		})
		if body != nil {
			c.Key("dialog-body")
			ui.Scroll(c).TrackScroll(scroll).MinHeight(0).Shrink(1).Children(func() {
				ui.Column(c).Padding(8, 20, 20, 20).Gap(16).Children(body)
			})
		}
		if actions != nil {
			c.Key("dialog-actions")
			ui.Scroll(c).Shrink(0).MaxHeight(height/2).
				BorderWidth(1, 0, 0, 0).BorderColor(c.Theme().Border).Children(func() {
				ui.Row(c).Wrap().Justify(ui.End).AlignItems(ui.Center).Gap(8).
					Padding(12, 20, 16, 20).Children(actions)
			})
		}
	})
}
