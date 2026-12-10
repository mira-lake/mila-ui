package surface

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/motion"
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

// DrawerScrim selects the backdrop tint behind an open Drawer.
type DrawerScrim uint8

const (
	// DrawerScrimDefault dims the underlying page with the theme's modal scrim.
	DrawerScrimDefault DrawerScrim = iota
	// DrawerScrimSubtle uses a lighter scrim that preserves underlying color
	// fidelity while signaling modal focus.
	DrawerScrimSubtle
	// DrawerScrimTransparent leaves the underlying page untinted while still
	// intercepting outside clicks to dismiss the drawer.
	DrawerScrimTransparent
)

// DrawerOptions configures a window-edge modal. Width defaults to 460 DIP and
// clamps to the viewport. Below 720 DIP the panel fills the window. Title and
// Description name the native dialog. Zero Scrim preserves the default modal
// scrim. ReduceMotion makes enter and exit transitions immediate in addition
// to system reduced-motion preferences.
type DrawerOptions struct {
	Title, Description string
	Side               DrawerSide
	Scrim              DrawerScrim
	Width              float32
	ReduceMotion       bool
}

// Drawer builds a full-height panel with a title and close control, a scrolling
// body and optional wrapping actions. Oversized headers and action rows scroll
// independently. Call every build, including when closed, and give each instance
// a stable key before construction and its own stable open field. Keep open,
// draft and scroll on the host model. Callbacks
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
	state := ui.Local(anchor, "drawer-motion", func() drawerMotion { return drawerMotion{} })
	if state.open != open {
		anchor.Jump("drawer-progress", 0)
		state.open, state.present = open, false
	}
	if open == nil || !*open && !state.present {
		return ui.Element{}
	}
	available := modalAvailable(c, anchor)
	target := float32(0)
	if *open {
		target = 1
	}
	var progress float32
	if c.WindowHidden() || !available || motion.Reduced(c, o.ReduceMotion) {
		progress = anchor.Jump("drawer-progress", target)
	} else {
		progress = anchor.Spring("drawer-progress", target, ui.SpringOptions{Duration: 300 * time.Millisecond})
	}
	state.present = *open || progress > 0
	if !available || !state.present {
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
	tok := theme.TokensOf(c)
	present := true
	panel := ownedDialog(c, anchor, open, &present, func(back, panel ui.Element) {
		back.Background(drawerScrimColor(tok, o.Scrim, progress)).Justify(ui.Start).AlignItems(align)
		tok.ApplyFloatingFill(panel, tok.Surface.Overlay).
			Column().Size(width, h).MinWidth(0).Label(o.Title).Description(o.Description).
			Translate(sign*width*(1-progress), 0)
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
	headerHeight, footerHeight, bodyRoom := modalHeightBudget(h, closeHeight+1, body != nil, actions != nil)
	headerPad := max(0, (headerHeight-closeHeight-1)/2)
	return panel.Children(func() {
		c.Key("drawer-header")
		ui.Scroll(c).Shrink(0).MaxHeight(headerHeight).
			BorderWidth(0, 0, 1, 0).BorderColor(tok.Border.Base).Children(func() {
			ui.Row(c).Padding(min(18, headerPad), gutter, min(14, headerPad), gutter).
				Gap(min(12, room)).AlignItems(ui.Start).Children(func() {
				ui.Column(c).Grow(1).MinWidth(0).Gap(6).Children(func() {
					ui.Text(c, o.Title).FontSize(tok.Typography.Section).FontWeight(600)
					if o.Description != "" {
						ui.Text(c, o.Description).FontSize(tok.Typography.Body).TextColor(tok.Text.Muted)
					}
				})
				c.Key("drawer-close")
				button.IconButton(c, i18n.Text(c, "drawerClose", nil), icons.X(), button.Style{Variant: button.Quiet, Size: button.Small}).
					Width(closeWidth).OnClick(func() { *open = false })
			})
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

func drawerScrimColor(tok theme.Tokens, scrim DrawerScrim, progress float32) ui.Color {
	switch scrim {
	case DrawerScrimSubtle:
		return tok.Surface.ScrimSubtle.Alpha(progress)
	case DrawerScrimTransparent:
		return ui.Transparent
	default:
		return tok.Surface.Scrim.Alpha(progress)
	}
}

// A drawer needs a seam (and floating lift on non-OLED modes) only where the
// underlying page remains visible.
func styleDrawerEdge(tok theme.Tokens, panel ui.Element, side DrawerSide, partial bool) {
	panel.BorderWidth(0)
	if !partial {
		tok.Shadow.None.Apply(panel)
		return
	}
	edge := tok.Border.Subtle
	switch {
	case tok.Traits.StrokeElevation:
		edge = tok.Border.Base
	case tok.Mode == theme.AppearanceDark:
		edge = tok.Border.Floating
	}
	if tok.Traits.SuppressShadows {
		tok.Shadow.None.Apply(panel)
	} else {
		tok.Shadow.Floating.Apply(panel)
	}
	panel.BorderColor(edge)
	if side == DrawerLeft {
		panel.BorderEndWidth(1)
	} else {
		panel.BorderStartWidth(1)
	}
}
