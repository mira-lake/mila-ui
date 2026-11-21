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
// when closed, and give each instance a stable key before construction and its own
// stable open field. Keep open, draft and scroll on the host model. Callbacks
// build synchronously, including during exit; never retain Elements or Context.
// Closing only changes *open.
//
// Native DialogBase owns modal focus and focus return. The panel remains modal
// and hit-testable until its exit finishes, then returns focus. Reopening during
// exit retargets the native animation from its current position. Removing this
// call discards presentation immediately. ReduceMotion makes changes immediate.
func Drawer(c *ui.Context, open *bool, o DrawerOptions, body, actions func(), scroll *ui.ScrollState) ui.Element {
	anchor := modalOwner(c)
	type drawerMotion struct {
		open    *bool
		present bool
	}
	motion := ui.Local(anchor, "drawer-motion", func() drawerMotion { return drawerMotion{} })
	if motion.open != open {
		anchor.Jump("drawer-progress", 0)
		motion.open, motion.present = open, false
	}
	if !*open && !motion.present {
		return ui.Element{}
	}
	available := modalAvailable(c, anchor)
	target := float32(0)
	if *open {
		target = 1
	}
	var progress float32
	if c.WindowHidden() || !available {
		progress = anchor.Jump("drawer-progress", target)
	} else {
		progress = anchor.Spring("drawer-progress", target, ui.SpringOptions{Duration: 300 * time.Millisecond})
	}
	motion.present = *open || progress > 0
	if !available || !motion.present {
		return ui.Element{}
	}
	w, h := c.Size()
	width := o.Width
	if !(width > 0) {
		width = 460
	}
	width = min(width, w)
	if w < 720 {
		width = w
	}
	align, sign := ui.End, float32(1)
	if o.Side == DrawerLeft {
		align, sign = ui.Start, -1
	}
	if c.Direction() == ui.RightToLeft {
		sign = -sign
	}

	// DialogBase builds in the shared overlay root. Use a stable key there too,
	// so another overlay appearing or leaving cannot change this modal's focus.
	appearance := []*theme.Appearance{o.Appearance}
	tok := overlayTokens(c, appearance)
	present := true
	panel := ownedDialog(c, anchor, open, &present, func(back, panel ui.Element) {
		back.Background(tok.Surface.Scrim.Alpha(progress)).Justify(ui.Start).AlignItems(align)
		styleOverlaySurface(panel, tok, theme.OverlayColor(tok.Surface.Canvas, appearance)).
			Column().Size(width, h).MinWidth(0).Label(o.Title).Description(o.Description).
			Translate(sign*width*(1-progress), 0)
		tok.Shadow.None.Apply(panel)
		styleDrawerEdge(tok, panel, o.Side, width < w)
	})
	if panel.Dismissed() {
		*open = false
	}

	// Reserve room for the close control before dividing the space among the
	// shared gutters, header gap and title on very narrow windows.
	closeHeight := button.Small.Height()
	closeWidth := min(width, closeHeight)
	room := (width - closeWidth) / 4
	gutter := min(20, room)
	headerHeight := max(h*.4, min(h, closeHeight+1))
	headerPad := max(0, (headerHeight-closeHeight-1)/2)
	footerHeight := float32(0)
	if actions != nil {
		footerHeight = min(h/2, h-headerHeight)
	}
	bodyRoom := h - headerHeight - footerHeight
	return panel.Children(func() {
		ui.Row(c).Shrink(0).MaxHeight(headerHeight).Clip().
			Padding(min(18, headerPad), gutter, min(14, headerPad), gutter).Gap(min(12, room)).AlignItems(ui.Start).
			BorderWidth(0, 0, 1, 0).BorderColor(tok.Border.Base).Children(func() {
			ui.Column(c).Grow(1).MinWidth(0).Gap(6).Children(func() {
				ui.Text(c, o.Title).FontSize(theme.FontSection).FontWeight(600).MaxHeight(max(28, h*.2)).Clip()
				if o.Description != "" {
					ui.Text(c, o.Description).FontSize(theme.FontBody).TextColor(tok.Text.Muted).MaxHeight(h * .15).Clip()
				}
			})
			c.Key("drawer-close")
			button.StyleButton(c, ui.Button(c, ""), button.ButtonStyle{Variant: button.Quiet, Size: button.Small, IconOnly: true}).
				Width(closeWidth).Label(i18n.Text(c, "drawerClose", nil)).
				Children(func() { ui.Icon(c, panelClose).Size(16, 16) }).OnClick(func() { *open = false })
		})
		c.Key("drawer-body")
		ui.Scroll(c).TrackScroll(scroll).Grow(1).MinHeight(0).
			Padding(min(8, bodyRoom/4), gutter, min(20, bodyRoom*.75), gutter).Gap(16).Children(body)
		if actions != nil {
			footerPad := max(0, (footerHeight-33)/2)
			c.Key("drawer-actions")
			ui.Scroll(c).Shrink(0).MaxHeight(footerHeight).BorderWidth(1, 0, 0, 0).BorderColor(tok.Border.Base).Children(func() {
				ui.Row(c).Wrap().Justify(ui.End).Gap(8).
					Padding(min(12, footerPad), gutter, min(16, footerPad), gutter).Children(actions)
			})
		}
	})
}

// A black drawer needs a seam only where the underlying page remains visible.
func styleDrawerEdge(tok theme.Tokens, panel ui.Element, side DrawerSide, partial bool) {
	if tok.Mode != theme.AppearanceBlack {
		return
	}
	panel.BorderWidth(0)
	if partial {
		panel.BorderColor(tok.Border.Base)
		if side == DrawerLeft {
			panel.BorderEndWidth(1)
		} else {
			panel.BorderStartWidth(1)
		}
	}
}
