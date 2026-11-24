package surface

import (
	"github.com/egoist/mygo/plugins/glass"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// PanelHeaderOptions supplies optional actions. Nil actions render no control.
// Expand must change the consumer's local presentation; Close only dismisses it.
type PanelHeaderOptions struct {
	Title, Status    string
	Narrow, Expanded bool
	Actions          func()
	Expand, Close    func()
}

var panelClose = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7"><path d="m6 6 12 12M18 6 6 18"/></svg>`))
var panelExpand = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7"><path d="M14 4h6v6M20 4l-7 7M10 20H4v-6M4 20l7-7"/></svg>`))
var panelRestore = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7"><path d="M20 10h-6V4M14 10l7-7M4 14h6v6M10 14l-7 7"/></svg>`))

// PanelHeader builds the shared 44 DIP header. Titles truncate visually; activating the title
// opens the full text for pointer and keyboard users. Actions precede expand/close.
// Actions are built now; do not retain Elements or Parts in a callback.
func PanelHeader(c *ui.Context, o PanelHeaderOptions) ui.Element {
	tok := theme.TokensFor(c.Theme())
	return ui.Row(c).Height(44).Shrink(0).Padding(0, 12).Gap(theme.SpaceMicro).AlignItems(ui.Center).
		BorderWidth(0, 0, 1, 0).BorderColor(tok.Border.Base).Children(func() {
		c.Key("panel-title")
		title := ui.ButtonBase(c).Grow(1).MinWidth(0).Height(32).Justify(ui.Start).
			Label(i18n.Text(c, "panelFullTitle", map[string]any{"title": o.Title}))
		show := ui.Local(title, "full-title", func() bool { return false })
		title.HasPopup(ui.PopupDialog).Expanded(*show).
			Children(func() { ui.Text(c, o.Title).SingleLine().MinWidth(0).FontWeight(600) }).
			OnClick(func() { *show = !*show })
		Popover(c, title, show, func() { ui.Text(c, o.Title).Selectable() }).Role(ui.RoleDialog).Label(o.Title)
		if o.Status != "" {
			ui.Text(c, o.Status).FontSize(theme.FontCaption).TextColor(tok.Text.Secondary).SingleLine().MaxWidth(90)
		}
		if o.Actions != nil {
			o.Actions()
		}
		iconAction := func(key, label string, icon *ui.SVG, fn func()) {
			c.Key(key)
			b := button.StyleButton(c, ui.Button(c, ""), button.Style{Variant: button.Quiet, Size: button.Small, IconOnly: true}).Label(label).Description(label)
			if o.Narrow {
				b.Size(32, 32)
			}
			b.Children(func() { ui.Icon(c, icon).Size(16, 16) }).OnClick(fn)
		}
		if o.Expand != nil {
			message, icon := "panelExpand", panelExpand
			if o.Expanded {
				message, icon = "panelRestore", panelRestore
			}
			iconAction("panel-expand", i18n.Text(c, message, nil), icon, o.Expand)
		}
		if o.Close != nil {
			iconAction("panel-close", i18n.Text(c, "drawerClose", nil), panelClose, o.Close)
		}
	})
}

const (
	popoverEdge     = 12
	popoverGap      = 6
	popoverAboveGap = 4
	popoverPadding  = 16
	popoverBorder   = 1
)

// StylePopover styles a native PopoverBase panel as a surface. Size the panel
// for the available room and build a ui.Scroll child for long content.
func StylePopover(c *ui.Context, panel ui.Element, appearance ...*theme.Appearance) ui.Element {
	w, h := c.Size()
	edge := popoverMargin(w, h)
	width, height := min(340, max(0, w-2*edge)), max(0, h-2*edge)
	border, padV, padH := popoverInsets(width, height, popoverPadding)
	return stylePopover(c, panel, appearance, edge, border).
		Width(width).MaxHeight(height).Padding(padV, padH).Gap(theme.SpaceControl)
}

func stylePopover(c *ui.Context, panel ui.Element, appearance []*theme.Appearance, edge, border float32) ui.Element {
	tok := overlayTokens(c, appearance)
	styled := styleFloating(panel, tok, appearance).Column().MinWidth(0).
		AttachEdgeMargin(edge).Margin(popoverGap, 0, 0, 0).Radius(theme.RadiusPanel)
	if tok.Mode == theme.AppearanceBlack {
		spec := tok.OLEDCornerSpec(true, theme.CornerBracketRest)
		return styled.Border(border, spec.MidBorder).DrawOver(func(p *ui.Painter, r ui.Rect) {
			theme.PaintCornerBrackets(p, r, theme.RadiusPanel, spec)
		})
	}
	borderColor := tok.Border.Floating
	if tok.HighContrast {
		borderColor = tok.Border.Base
	}
	return styled.Border(border, borderColor)
}

func popoverMargin(w, h float32) float32 {
	return min(popoverEdge, max(0, min(w, h)/4))
}

func popoverInsets(w, h, padding float32) (border, vertical, horizontal float32) {
	border = min(popoverBorder, w/2, h/2)
	// Leave room for a typical action before spending spare space on padding.
	const actionSize = 32
	return border, min(padding, max(0, (h-2*border-actionSize)/2)),
		min(padding, max(0, (w-2*border-actionSize)/2))
}

// Options selects local dialog/drawer geometry without changing identity.
// Narrow drawers and Expanded surfaces fill the viewport. Label names the dialog.
type Options struct {
	Label            string
	Drawer, Expanded bool
	Appearance       *theme.Appearance
}

type popoverKey struct {
	owner, anchor uint64
}

type modalKey struct {
	owner uint64
	open  *bool
}

func modalOwner(c *ui.Context) ui.Element {
	return ui.Box(c).Absolute().Top(0).Left(0).Size(1, 0).PassThrough().AccessHidden(true)
}

type anchorWatchKey uint64

func modalAvailable(c *ui.Context, owner ui.Element) bool {
	return !owner.IsDisabled() && watchAnchor(c, owner, owner, ui.Rect{}, false)
}

// watchAnchor follows committed layout without retaining an Element. A
// window-layer probe runs even when the source is hidden or clipped, so a
// suspended overlay can return without polling or drawing over its source.
func watchAnchor(c *ui.Context, owner, source ui.Element, bounds ui.Rect, trackBounds bool) bool {
	probe := overlay.Owner(c, anchorWatchKey(owner.ID())).AccessHidden(true)
	anchor := handlepool.Local(c, probe, "overlay-anchor")
	source.Bind(anchor)
	ready := ui.Local(probe, "overlay-visible", func() bool { return true })
	services := c.Services()
	probe.DrawOver(func(_ *ui.Painter, _ ui.Rect) {
		target := c.Resolve(*anchor)
		if !target.Valid() {
			return
		}
		layout := target.LayoutBounds()
		available := (layout.W > 0 || layout.H > 0) && !target.IsDisabled()
		if *ready != available {
			*ready = available
			services.Invalidate()
		} else if available && trackBounds && target.Bounds() != bounds {
			// Match the visual anchor used by native AttachTo, including
			// changes to its transform with the same layout rectangle.
			services.Invalidate()
		}
	})
	return *ready
}

func ownedDialog(c *ui.Context, owner ui.Element, binding, present *bool, style func(back, panel ui.Element)) ui.Element {
	return ui.DialogBase(c.Key(modalKey{owner.ID(), binding}), present, func(back, panel ui.Element) {
		w, h := c.Size()
		// A viewport-sized attachment clamps to the whole window and also
		// inherits Hidden from its original owner in the same layout pass.
		back.AttachTo(owner, ui.AnchorTopLeft, ui.AnchorTopLeft).AttachEdgeMargin(0).Size(w, h)
		// The attachment inherits its anchor's scope. Establish the native
		// modal focus scope inside it, on the panel itself.
		panel.Modal()
		style(back, panel)
	})
}

// Surface uses native DialogBase for modal focus, top-layer dismissal and return
// focus. It only changes *open; submission, cancellation and persistence belong
// to the caller. Key before calling. Callbacks build while the panel is mounted.
func Surface(c *ui.Context, open *bool, o Options, header, body, footer func(), scroll *ui.ScrollState) ui.Element {
	// Consume the caller's key in its own scope whether the overlay is open or closed.
	owner := modalOwner(c)
	if !*open || !modalAvailable(c, owner) {
		return ui.Element{}
	}
	w, h := c.Size()
	appearance := []*theme.Appearance{o.Appearance}
	tok := overlayTokens(c, appearance)
	panel := ownedDialog(c, owner, nil, open, func(back, panel ui.Element) {
		back.Background(tok.Surface.Scrim)
		pw, ph := min(float32(560), max(0, w-24)), min(float32(620), max(0, h-24))
		full := o.Expanded || (o.Drawer && w < 720)
		if o.Drawer {
			pw, ph = min(float32(460), w), h
			back.AlignItems(ui.End).Justify(ui.Start)
		}
		if full {
			pw, ph = w, h
		}
		styleOverlaySurface(panel, tok, theme.OverlayColor(tok.Surface.Canvas, appearance)).
			Column().Size(pw, ph).MinWidth(0).Label(o.Label).
			Border(min(theme.BorderWidthBase, pw/2, ph/2), tok.Border.Base).Radius(theme.RadiusPanel)
		tok.Shadow.None.Apply(panel)
		if o.Drawer || full {
			panel.Radius(0)
		}
		if o.Drawer {
			styleDrawerEdge(tok, panel, DrawerRight, pw < w)
		}
	})
	// DialogBase records the opener before an AutoFocus descendant is built.
	return panel.Children(func() {
		if header != nil {
			header()
		}
		c.Key("surface-body")
		ui.Scroll(c).TrackScroll(scroll).Grow(1).MinHeight(0).Padding(20).Gap(theme.SpaceControl).Children(body)
		if footer != nil {
			ui.Column(c).Shrink(0).Padding(12, 20).BorderWidth(1, 0, 0, 0).BorderColor(tok.Border.Base).Children(footer)
		}
	})
}

// InfoCard is a neutral local disclosure container. Supply a native Collapsible
// or Accordion inside it; open, loading/error and body data remain independent.
func InfoCard(c *ui.Context) ui.Element {
	return Card(c, CardInfo)
}

// CardKind selects the shared padding and border treatment of a Card.
// The zero value is CardInfo.
// These are the library's existing card roles, not arbitrary styling options.
// Keep their shared surface here and retain each role's established density.
type CardKind uint8

const (
	CardInfo CardKind = iota
	CardMedia
	CardRequest
	CardQuestion
)

// Card creates a themed column with padding for kind and a shared card radius.
// Question cards omit the border; the caller adds content to this build's element.
func Card(c *ui.Context, kind CardKind) ui.Element {
	padding := theme.SpaceControl
	switch kind {
	case CardMedia:
		padding = 16
	case CardRequest, CardQuestion:
		padding = 20
	}
	tok := theme.TokensFor(c.Theme())
	e := ui.Column(c).Gap(theme.SpaceControl).Padding(padding).Radius(theme.RadiusCard).Background(tok.Surface.Base)
	if kind != CardQuestion {
		if tok.Mode == theme.AppearanceBlack {
			spec := tok.OLEDCornerSpec(false, theme.CornerBracketRest)
			return theme.ApplyCornerBrackets(e, theme.RadiusCard, spec)
		}
		edge := tok.Border.Subtle
		if tok.HighContrast {
			edge = tok.Border.Base
		}
		e.Border(theme.BorderWidthBase, edge)
	}
	return tok.Shadow.None.Apply(e)
}

// PopoverPlacement selects the preferred anchor alignment for PopoverWith.
// The zero value is PopoverAuto.
type PopoverPlacement uint8

const (
	// PopoverAuto anchors below the trigger's leading edge and flips when needed.
	PopoverAuto PopoverPlacement = iota
	// PopoverBelowStart anchors below the trigger, aligned to its leading edge.
	PopoverBelowStart
	// PopoverBelowEnd anchors below the trigger, aligned to its trailing edge.
	PopoverBelowEnd
	// PopoverAboveStart anchors above the trigger, aligned to its leading edge.
	PopoverAboveStart
	// PopoverAboveEnd anchors above the trigger, aligned to its trailing edge.
	PopoverAboveEnd
)

// PopoverOptions configures placement, dimensions, spacing and surface
// appearance for PopoverWith. Zero values use the shared Popover defaults:
// Padding defaults to 16 DIP unless NoPadding is set, and Gap defaults to
// theme.SpaceControl (12 DIP).
type PopoverOptions struct {
	Placement        PopoverPlacement
	MatchAnchorWidth bool
	Width            float32
	MaxWidth         float32
	MaxHeight        float32
	Padding          float32
	NoPadding        bool
	Gap              float32
	Appearance       *theme.Appearance
}

// Popover builds interactive content in a native anchored popover with a
// scrolling body limited to the larger available side of the anchor.
// Key the anchor before building it. Also key the popover if its position
// among siblings can change. Keep open/draft data on the window model.
func Popover(c *ui.Context, anchor ui.Element, open *bool, body func(), appearance ...*theme.Appearance) ui.Element {
	var app *theme.Appearance
	if len(appearance) > 0 {
		app = appearance[0]
	}
	return PopoverWith(c, anchor, open, PopoverOptions{Appearance: app}, body)
}

// PopoverWith builds interactive content in a native anchored popover
// configured by o. Key the anchor before building it. Also key the popover if
// its position among siblings can change. Keep open/draft data on the window model.
func PopoverWith(c *ui.Context, anchor ui.Element, open *bool, o PopoverOptions, body func()) ui.Element {
	// Scope the popup's identity to its call site so another overlay can open
	// or close without moving this popup's focus and scroll state.
	identity := ui.Box(c).Hidden(true)
	if !*open || !anchor.Valid() || anchor.IsDisabled() {
		return ui.Element{}
	}
	r := anchor.Bounds()
	if !watchAnchor(c, identity, anchor, r, true) {
		return ui.Element{}
	}
	w, h := c.Size()
	edge := popoverMargin(w, h)
	room := popoverRoom(h, r, o.Placement, o.MaxHeight, edge)
	width := popoverWidth(w, r, o, edge)
	padding := float32(popoverPadding)
	if o.NoPadding {
		padding = 0
	} else if o.Padding > 0 {
		padding = o.Padding
	}
	border, padV, padH := popoverInsets(width, room, padding)
	gap := theme.SpaceControl
	if o.Gap > 0 {
		gap = min(o.Gap, h)
	}
	var appearance []*theme.Appearance
	if o.Appearance != nil {
		appearance = []*theme.Appearance{o.Appearance}
	}
	panel := ui.PopoverBase(c.Key(popoverKey{identity.ID(), anchor.ID()}), anchor, open, func(panel ui.Element) {
		stylePopover(c, panel, appearance, edge, border).Width(width).Padding(padV, padH).Gap(gap).MaxHeight(room).Clip()
		switch o.Placement {
		case PopoverBelowStart:
			panel.AttachTo(anchor, ui.AnchorBottomStart, ui.AnchorTopStart)
		case PopoverBelowEnd:
			panel.AttachTo(anchor, ui.AnchorBottomEnd, ui.AnchorTopEnd)
		case PopoverAboveStart:
			panel.AttachTo(anchor, ui.AnchorTopStart, ui.AnchorBottomStart).Margin(0, 0, popoverAboveGap, 0)
		case PopoverAboveEnd:
			panel.AttachTo(anchor, ui.AnchorTopEnd, ui.AnchorBottomEnd).Margin(0, 0, popoverAboveGap, 0)
		}
	})
	// Build after PopoverBase saves the opener, as with Surface.
	return panel.Children(func() {
		ui.Scroll(c).MaxHeight(max(0, room-2*border-2*padV)).MinHeight(0).Gap(gap).Children(body)
	})
}

func popoverRoom(h float32, r ui.Rect, placement PopoverPlacement, maxHeight, edge float32) float32 {
	limit := max(0, h-2*edge)
	if maxHeight > 0 {
		limit = min(limit, maxHeight)
	}
	if r.W <= 0 && r.H <= 0 {
		return limit
	}
	up, down := r.Y, h-r.Y-r.H
	side, gap := max(up, down), float32(popoverGap)
	switch placement {
	case PopoverAboveStart, PopoverAboveEnd:
		gap = popoverAboveGap
		if up-edge-gap >= 80 {
			side = up
		}
	case PopoverBelowStart, PopoverBelowEnd:
		if down-edge-gap >= 80 {
			side = down
		}
	}
	return max(0, min(limit, side-edge-gap))
}

func popoverWidth(w float32, r ui.Rect, o PopoverOptions, edge float32) float32 {
	avail := max(0, w-2*edge)
	width := float32(340)
	if o.Width > 0 {
		width = o.Width
	}
	if o.MatchAnchorWidth && r.W > 0 {
		width = r.W
	}
	if o.MaxWidth > 0 {
		width = min(width, o.MaxWidth)
	}
	return min(width, avail)
}

func overlayTokens(c *ui.Context, appearances []*theme.Appearance) theme.Tokens {
	t := c.Theme()
	// An overlay-only override leaves the surrounding native theme in charge
	// of mode and contrast. An adopted appearance carries both explicitly.
	if len(appearances) > 0 && appearances[0] != nil && appearances[0].Theme == t {
		return theme.TokensForAppearance(appearances[0])
	}
	return theme.TokensFor(t)
}

type tintedBlur struct {
	radius float32
	tint   ui.Color
}

// PaintMaterial paints the backdrop blur and composites tint over box.
func (m tintedBlur) PaintMaterial(p *ui.Painter, box ui.Rect, radii [4]float32) {
	if p.Preferences().ReduceTransparency {
		opaque := m.tint
		opaque.A = 255
		p.FillRadii(box, radii, opaque)
		return
	}
	glass.Blur{Radius: m.radius}.PaintMaterial(p, box, radii)
	if m.tint.A > 0 {
		p.FillRadii(box, radii, m.tint)
	}
}

func styleOverlaySurface(panel ui.Element, tok theme.Tokens, color ui.Color) ui.Element {
	if tok.Mode == theme.AppearanceBlack {
		return panel.LinearGradient(ui.LinearGradient{}).Background(tok.Surface.Canvas)
	}
	if color.A < 255 {
		return panel.Material(tintedBlur{radius: 12, tint: color})
	}
	return panel.LinearGradient(ui.LinearGradient{}).Background(color)
}

// StyleFloating applies shared floating material and elevation to this build's
// panel. Light mode layers a contact and ambient drop shadow; dark mode adds a
// 1-DIP top inner highlight above a directional drop shadow; OLED black stays
// opaque and shadow-free. Appearance overrides control Light and Dark
// translucency. Border, radius, placement, and content remain with the caller.
func StyleFloating(c *ui.Context, panel ui.Element, appearance []*theme.Appearance) ui.Element {
	return styleFloating(panel, overlayTokens(c, appearance), appearance)
}

func styleFloating(panel ui.Element, tok theme.Tokens, appearance []*theme.Appearance) ui.Element {
	styleOverlaySurface(panel, tok, theme.OverlayColor(tok.Surface.Overlay, appearance))
	return tok.ApplyFloatingElevation(panel)
}
