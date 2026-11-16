package surface

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// DrawerSide selects the window edge from which a Drawer enters.
type DrawerSide uint8

const (
	// DrawerRight is the default trailing-edge panel.
	DrawerRight DrawerSide = iota
	// DrawerLeft opens from the leading edge.
	DrawerLeft
)

// DrawerOptions configures a window-edge modal. Width defaults to 460 DIP and
// clamps to the viewport. Below 720 DIP the panel fills the window. Title and
// Description name the native dialog; Appearance uses the shared overlay material.
type DrawerOptions struct {
	Title, Description string
	Side               DrawerSide
	Width              float32
	Appearance         *theme.Appearance
}

// Drawer builds a full-height panel with a fixed title/close control, independently
// scrolling body and optional fixed wrapping actions. Call every build, including
// when closed, and give each instance a stable key before construction. Keep open,
// draft and scroll on the host model. Callbacks build synchronously, including
// during exit; never retain Elements or Context. Closing only changes *open.
//
// Native DialogBase owns modal focus and focus return. The panel remains modal
// and hit-testable until its exit finishes, then returns focus. Reopening during
// exit retargets the native animation from its current position. Removing this
// call discards presentation immediately. ReduceMotion makes changes immediate.
func Drawer(c *ui.Context, open *bool, o DrawerOptions, body, actions func(), scroll *ui.ScrollState) ui.Element {
	anchor := ui.Box(c).Size(0, 0)
	seeded := ui.Local(anchor, "drawer-seeded", func() bool { return false })
	animation := ui.Animation{Spring: ui.SpringOptions{Duration: 300 * time.Millisecond}}
	if !*seeded {
		anchor.AnimateTo("drawer-progress", 0, animation)
		*seeded = true
	}
	target := float32(0)
	if *open {
		target = 1
	}
	progress := anchor.AnimateTo("drawer-progress", target, animation)
	present := *open || progress > 0
	w, h := c.Size()
	width := o.Width
	if width <= 0 {
		width = 460
	}
	width = min(width, w)
	if w < 720 {
		width = w
	}
	sign := float32(1)
	if o.Side == DrawerLeft {
		sign = -1
	}
	var panel ui.Element
	anchor.Children(func() {
		panel = ui.DialogBase(c, &present, func(back, panel ui.Element) {
			if !present {
				*open = false
			}
			back.Background(ui.RGBA(0, 0, 0, .4*progress)).Justify(ui.Start).AlignItems(ui.End)
			if o.Side == DrawerLeft {
				back.AlignItems(ui.Start)
			}
			styleOverlaySurface(panel, c.Theme().Background, []*theme.Appearance{o.Appearance}).
				Column().Size(width, h).MinWidth(0).Label(o.Title).Description(o.Description).
				Translate(sign*width*(1-progress), 0)
		})
	})
	return panel.Children(func() {
		ui.Row(c).Shrink(0).Padding(18, 20, 14, 20).Gap(12).AlignItems(ui.Start).
			BorderWidth(0, 0, 1, 0).BorderColor(c.Theme().Border).Children(func() {
			ui.Column(c).Grow(1).MinWidth(0).Gap(6).Children(func() {
				ui.Text(c, o.Title).FontSize(theme.FontSection).FontWeight(600).MaxHeight(max(28, h*.2)).Clip()
				if o.Description != "" {
					ui.Text(c, o.Description).FontSize(theme.FontBody).TextColor(c.Theme().TextMuted).MaxHeight(h * .15).Clip()
				}
			})
			c.Key("drawer-close")
			button.StyleButton(c, ui.Button(c, ""), button.ButtonStyle{Variant: button.Quiet, Size: button.Small, IconOnly: true}).Shrink(0).
				Label(i18n.Text(c, "drawerClose", nil)).Children(func() { ui.Icon(c, panelClose).Size(16, 16) }).OnClick(func() { *open = false })
		})
		c.Key("drawer-body")
		ui.Scroll(c).TrackScroll(scroll).Grow(1).MinHeight(0).Padding(8, 20, 20, 20).Gap(16).Children(body)
		if actions != nil {
			ui.Row(c).Shrink(0).Wrap().Justify(ui.End).Gap(8).Padding(12, 20, 16, 20).
				BorderWidth(1, 0, 0, 0).BorderColor(c.Theme().Border).Children(actions)
		}
	})
}
