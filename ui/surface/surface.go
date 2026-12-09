package surface

import (
	"strconv"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// PanelHeaderOptions supplies optional actions. Nil actions render no control.
// OnExpand must change the consumer's local presentation; OnClose only dismisses it.
type PanelHeaderOptions struct {
	Title, Status     string
	Narrow, Expanded  bool
	Actions           func()
	OnExpand, OnClose func()
}

// PanelHeader builds the shared 44 DIP header. Titles truncate visually; activating the title
// opens the full text for pointer and keyboard users. Actions precede expand/close.
// Actions are built now; do not retain Elements or Parts in a callback.
func PanelHeader(c *ui.Context, o PanelHeaderOptions) ui.Element {
	tok := theme.TokensOf(c)
	return ui.Row(c).Height(44).Shrink(0).Padding(0, 12).Gap(theme.SpaceMicro).AlignItems(ui.Center).
		BorderWidth(0, 0, 1, 0).BorderColor(tok.Border.Base).Children(func() {
		c.Key("panel-title")
		title := button.Button(c, i18n.Text(c, "panelFullTitle", map[string]any{"title": o.Title}), button.Options{
			Style: button.Style{Variant: button.Quiet, Size: button.Small},
			Content: func() {
				ui.Text(c, o.Title).SingleLine().MinWidth(0).FontWeight(600)
			},
		}).Grow(1).MinWidth(0).Height(32).Padding(0).Justify(ui.Start)
		show := ui.Local(title, "full-title", func() bool { return false })
		title.HasPopup(ui.PopupDialog).Expanded(*show).
			OnClick(func() { *show = !*show })
		Popover(c, title, show, func() { ui.Text(c, o.Title).Selectable() }).Role(ui.RoleDialog).Label(o.Title)
		if o.Status != "" {
			ui.Text(c, o.Status).FontSize(tok.Typography.Caption).TextColor(tok.Text.Secondary).SingleLine().MaxWidth(90)
		}
		if o.Actions != nil {
			o.Actions()
		}
		iconAction := func(key, label string, icon *ui.SVG, fn func()) {
			c.Key(key)
			b := button.IconButton(c, label, icon, button.Style{Variant: button.Quiet, Size: button.Small}).Description(label)
			if o.Narrow {
				b.Size(32, 32)
			}
			b.OnClick(fn)
		}
		if o.OnExpand != nil {
			message, icon := "panelExpand", icons.Maximize2()
			if o.Expanded {
				message, icon = "panelRestore", icons.Minimize2()
			}
			iconAction("panel-expand", i18n.Text(c, message, nil), icon, o.OnExpand)
		}
		if o.OnClose != nil {
			iconAction("panel-close", i18n.Text(c, "drawerClose", nil), icons.X(), o.OnClose)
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
func StylePopover(c *ui.Context, panel ui.Element) ui.Element {
	w, h := c.Size()
	edge := popoverMargin(w, h)
	width, height := min(340, max(0, w-2*edge)), max(0, h-2*edge)
	border, padV, padH := popoverInsets(width, height, popoverPadding)
	return stylePopover(c, panel, edge, border).
		Width(width).MaxHeight(height).Padding(padV, padH).Gap(theme.SpaceControl)
}

func stylePopover(c *ui.Context, panel ui.Element, edge, border float32) ui.Element {
	tok := theme.TokensOf(c)
	styled := tok.ApplyFloating(panel).Column().MinWidth(0).
		AttachEdgeMargin(edge).Margin(popoverGap, 0, 0, 0)
	return styled.BorderWidth(border)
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
}

type modalBindingState struct {
	open  *bool
	epoch uint64
}

func modalOwner(c *ui.Context) ui.Element {
	return ui.Box(c).Absolute().Top(0).Left(0).Size(1, 0).PassThrough().AccessHidden(true)
}

func modalAvailable(c *ui.Context, owner ui.Element) bool {
	return !owner.IsDisabled() && overlay.WatchAnchorLayout(c, owner, owner, nil)
}

func ownedDialog(c *ui.Context, owner ui.Element, binding, present *bool, style func(back, panel ui.Element)) ui.Element {
	mb := ui.Local(owner, "modal-binding", func() modalBindingState { return modalBindingState{open: binding} })
	if mb.open != binding {
		mb.open = binding
		mb.epoch++
	}
	dialogKey := "surface-modal-" + strconv.FormatUint(owner.ID(), 10) + "-" + strconv.FormatUint(mb.epoch, 10)
	return ui.DialogBase(c.Key(dialogKey), present, func(back, panel ui.Element) {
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
	if open == nil || !*open || !modalAvailable(c, owner) {
		return ui.Element{}
	}
	w, h := c.Size()
	tok := theme.TokensOf(c)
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
		tok.ApplyFloatingFill(panel, tok.Surface.Overlay).
			Column().Size(pw, ph).MinWidth(0).Label(o.Label).
			Border(min(theme.BorderWidthBase, pw/2, ph/2), tok.Border.Base).Radius(tok.Radius.Panel)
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
	tok := theme.TokensOf(c)
	e := ui.Column(c).Gap(theme.SpaceControl).Padding(padding).Radius(tok.Radius.Card).Background(tok.Surface.Base)
	if kind != CardQuestion {
		if tok.Mode == theme.AppearanceBlack {
			return tok.ApplyOLEDFrame(e, tok.Radius.Card, theme.OLEDFrameRest)
		}
		edge := tok.Border.Subtle
		if tok.HighContrast {
			edge = tok.Border.Base
		}
		e.Border(theme.BorderWidthBase, edge)
	}
	return tok.Shadow.None.Apply(e)
}

// Placement selects the preferred anchor alignment for PopoverWith.
// The zero value is PlacementAuto.
type Placement uint8

const (
	// PlacementAuto anchors below the trigger's leading edge and flips when needed.
	PlacementAuto Placement = iota
	// PlacementBelowStart anchors below the trigger, aligned to its leading edge.
	PlacementBelowStart
	// PlacementBelowEnd anchors below the trigger, aligned to its trailing edge.
	PlacementBelowEnd
	// PlacementAboveStart anchors above the trigger, aligned to its leading edge.
	PlacementAboveStart
	// PlacementAboveEnd anchors above the trigger, aligned to its trailing edge.
	PlacementAboveEnd
)

// PopoverOptions configures placement, dimensions, spacing and surface
// appearance for PopoverWith. Zero values use the shared Popover defaults:
// Padding defaults to 16 DIP unless NoPadding is set, and Gap defaults to
// theme.SpaceControl (12 DIP). Width resolution follows MatchAnchorWidth >
// Width > AutoWidth, defaulting to 340 DIP clamped to MaxWidth and viewport.
// NoScroll skips the default outer ui.Scroll wrapper so callers with fixed
// headers/footers and inner scrolling regions still stay within MaxHeight.
type PopoverOptions struct {
	Placement        Placement
	MatchAnchorWidth bool
	AutoWidth        bool
	Width            float32
	MaxWidth         float32
	MaxHeight        float32
	Padding          float32
	NoPadding        bool
	NoScroll         bool
	Gap              float32
}

// Popover builds interactive content in a native anchored popover with a
// scrolling body limited to the larger available side of the anchor.
// Key the anchor before building it. Also key the popover if its position
// among siblings can change. Keep open/draft data on the window model.
func Popover(c *ui.Context, anchor ui.Element, open *bool, body func()) ui.Element {
	return PopoverWith(c, anchor, open, PopoverOptions{}, body)
}

// PopoverWith builds interactive content in a native anchored popover
// configured by o. Key the anchor before building it. Also key the popover if
// its position among siblings can change. Keep open/draft data on the window model.
func PopoverWith(c *ui.Context, anchor ui.Element, open *bool, o PopoverOptions, body func()) ui.Element {
	// Scope the popup's identity to its call site so another overlay can open
	// or close without moving this popup's focus and scroll state.
	identity := ui.Box(c).Hidden(true)
	if open == nil || !*open || !anchor.Valid() || anchor.IsDisabled() {
		return ui.Element{}
	}
	r := anchor.Bounds()
	if !overlay.WatchAnchorLayout(c, identity, anchor, &r) {
		return ui.Element{}
	}
	w, h := c.Size()
	edge := popoverMargin(w, h)
	room := popoverRoom(h, r, o.Placement, o.MaxHeight, edge)
	width, maxWidth, autoWidth := popoverSizing(w, r, o, edge)
	padding := float32(popoverPadding)
	if o.NoPadding {
		padding = 0
	} else if o.Padding > 0 {
		padding = o.Padding
	}
	insetWidth := width
	if autoWidth {
		insetWidth = maxWidth
	}
	border, padV, padH := popoverInsets(insetWidth, room, padding)
	gap := theme.SpaceControl
	if o.Gap > 0 {
		gap = min(o.Gap, h)
	}
	popoverKeyStr := "surface-popover-" + strconv.FormatUint(identity.ID(), 10) + "-" + strconv.FormatUint(anchor.ID(), 10)
	panel := ui.PopoverBase(c.Key(popoverKeyStr), anchor, open, func(panel ui.Element) {
		styled := stylePopover(c, panel, edge, border)
		if autoWidth {
			styled.MaxWidth(maxWidth)
		} else {
			styled.Width(width)
		}
		styled.Padding(padV, padH).Gap(gap).MaxHeight(room).Clip()
		switch o.Placement {
		case PlacementBelowStart:
			panel.AttachTo(anchor, ui.AnchorBottomStart, ui.AnchorTopStart)
		case PlacementBelowEnd:
			panel.AttachTo(anchor, ui.AnchorBottomEnd, ui.AnchorTopEnd)
		case PlacementAboveStart:
			panel.AttachTo(anchor, ui.AnchorTopStart, ui.AnchorBottomStart).Margin(0, 0, popoverAboveGap, 0)
		case PlacementAboveEnd:
			panel.AttachTo(anchor, ui.AnchorTopEnd, ui.AnchorBottomEnd).Margin(0, 0, popoverAboveGap, 0)
		}
	})
	// Build after PopoverBase saves the opener, as with Surface.
	if o.NoScroll {
		if body != nil {
			return panel.Children(body)
		}
		return panel
	}
	return panel.Children(func() {
		ui.Scroll(c).MaxHeight(max(0, room-2*border-2*padV)).MinHeight(0).Gap(gap).Children(body)
	})
}

func popoverRoom(h float32, r ui.Rect, placement Placement, maxHeight, edge float32) float32 {
	gap := float32(popoverGap)
	pref := overlay.PreferRoomier
	switch placement {
	case PlacementAboveStart, PlacementAboveEnd:
		gap = popoverAboveGap
		pref = overlay.PreferAbove
	case PlacementBelowStart, PlacementBelowEnd:
		pref = overlay.PreferBelow
	}
	return overlay.AnchoredVerticalRoom(h, r, pref, maxHeight, edge, gap)
}

func popoverSizing(w float32, r ui.Rect, o PopoverOptions, edge float32) (width, maxWidth float32, auto bool) {
	avail := max(0, w-2*edge)
	maxW := avail
	if o.MaxWidth > 0 {
		maxW = min(maxW, o.MaxWidth)
	}
	switch {
	case o.MatchAnchorWidth && r.W > 0:
		return min(r.W, maxW), maxW, false
	case o.Width > 0:
		return min(o.Width, maxW), maxW, false
	case o.AutoWidth:
		return 0, maxW, true
	default:
		return min(float32(340), maxW), maxW, false
	}
}
