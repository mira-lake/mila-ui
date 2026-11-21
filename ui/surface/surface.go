package surface

import (
	"github.com/egoist/mygo/plugins/glass"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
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
	return ui.Row(c).Height(44).Shrink(0).Padding(0, 12).Gap(theme.SpaceMicro).AlignItems(ui.Center).
		BorderWidth(0, 0, 1, 0).BorderColor(c.Theme().Border).Children(func() {
		c.Key("panel-title")
		title := ui.ButtonBase(c).Grow(1).MinWidth(0).Height(32).Justify(ui.Start).
			Label(i18n.Text(c, "panelFullTitle", map[string]any{"title": o.Title}))
		show := ui.Local(title, "full-title", func() bool { return false })
		title.HasPopup(ui.PopupDialog).Expanded(*show).
			Children(func() { ui.Text(c, o.Title).SingleLine().MinWidth(0).FontWeight(600) }).
			OnClick(func() { *show = !*show })
		Popover(c, title, show, func() { ui.Text(c, o.Title).Selectable() }).Role(ui.RoleDialog).Label(o.Title)
		if o.Status != "" {
			ui.Text(c, o.Status).FontSize(theme.FontCaption).TextColor(theme.Colors(c.Theme().Dark).Secondary).SingleLine().MaxWidth(90)
		}
		if o.Actions != nil {
			o.Actions()
		}
		iconAction := func(key, label string, icon *ui.SVG, fn func()) {
			c.Key(key)
			b := button.StyleButton(c, ui.Button(c, ""), button.ButtonStyle{Variant: button.Quiet, Size: button.Small, IconOnly: true}).Label(label).Description(label)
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

func popoverBorderColor(t *ui.Theme) ui.Color {
	switch theme.ModeOf(t) {
	case theme.AppearanceBlack:
		return theme.FloatingBorderColor(t)
	case theme.AppearanceDark:
		return t.Border.Mix(ui.RGB(255, 255, 255), 0.08)
	default:
		return t.Border.Alpha(0.82)
	}
}

// StylePopover styles a native PopoverBase panel as a surface. Size the panel
// for the available room and build a ui.Scroll child for long content.
func StylePopover(c *ui.Context, panel ui.Element, appearance ...*theme.Appearance) ui.Element {
	w, h := c.Size()
	return StyleFloating(c, panel, appearance).Column().
		Width(min(340, max(0, w-2*popoverEdge))).MaxHeight(max(80, h-2*popoverEdge)).MinWidth(0).
		AttachEdgeMargin(popoverEdge).Margin(popoverGap, 0, 0, 0).Padding(popoverPadding).Gap(theme.SpaceControl).Radius(theme.RadiusPanel).
		Border(popoverBorder, popoverBorderColor(c.Theme()))
}

// SurfaceOptions selects local dialog/drawer geometry without changing identity.
// Narrow drawers and Expanded surfaces fill the viewport. Label names the dialog.
type SurfaceOptions struct {
	Label            string
	Drawer, Expanded bool
	Appearance       *theme.Appearance
}

type overlayKey uint64

// Surface uses native DialogBase for modal focus, top-layer dismissal and return
// focus. It only changes *open; submission, cancellation and persistence belong
// to the caller. Key before calling. Callbacks build while the panel is mounted.
func Surface(c *ui.Context, open *bool, o SurfaceOptions, header, body, footer func(), scroll *ui.ScrollState) ui.Element {
	// Consume the caller's key in its own scope whether the overlay is open or closed.
	identity := ui.Box(c).Hidden(true)
	if !*open {
		return ui.Element{}
	}
	w, h := c.Size()
	panel := ui.DialogBase(c.Key(overlayKey(identity.ID())), open, func(back, panel ui.Element) {
		back.Background(ui.RGBA(0, 0, 0, .4))
		pw, ph := min(float32(560), w-24), min(float32(620), h-24)
		full := o.Expanded || (o.Drawer && w < 720)
		if o.Drawer {
			pw, ph = min(float32(460), w), h
			back.AlignItems(ui.End).Justify(ui.Start)
		}
		if full {
			pw, ph = w, h
		}
		styleOverlaySurface(panel, panelSurfaceColor(c.Theme()), []*theme.Appearance{o.Appearance}).Column().Size(pw, ph).MinWidth(0).Label(o.Label).Border(1, c.Theme().Border).Radius(theme.RadiusPanel)
		if o.Drawer || full {
			panel.Radius(0)
		}
		if o.Drawer {
			styleDrawerEdge(c.Theme(), panel, DrawerRight, pw < w)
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
			ui.Column(c).Shrink(0).Padding(12, 20).BorderWidth(1, 0, 0, 0).BorderColor(c.Theme().Border).Children(footer)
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

// Card creates a themed column with padding for kind and a shared panel radius.
// Question cards omit the border; the caller adds content to this build's element.
func Card(c *ui.Context, kind CardKind) ui.Element {
	padding := theme.SpaceControl
	switch kind {
	case CardMedia:
		padding = 16
	case CardRequest, CardQuestion:
		padding = 20
	}
	e := ui.Column(c).Gap(theme.SpaceControl).Padding(padding).Radius(theme.RadiusPanel).Background(c.Theme().Surface)
	if kind != CardQuestion {
		e.Border(1, c.Theme().Border)
	}
	return e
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

type popoverTrack struct {
	size   [2]float32
	bounds ui.Rect
	anchor ui.Handle
	free   *[]ui.Handle
}

type popoverHandlesKey struct{}

// MyGo keeps each registered handle in the window's focus pass. Lend an open
// panel one anchor handle and reuse it when that panel's local state expires.
func newPopoverTrack(c *ui.Context) popoverTrack {
	free := ui.Local(c.Root(), popoverHandlesKey{}, func() []ui.Handle { return nil })
	track := popoverTrack{free: free}
	if n := len(*free); n > 0 {
		track.anchor = (*free)[n-1]
		*free = (*free)[:n-1]
	}
	return track
}

// Close returns the anchor handle after the panel leaves the window.
func (p *popoverTrack) Close() error {
	*p.free = append(*p.free, p.anchor)
	return nil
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
	if !*open {
		return ui.Element{}
	}
	w, h := c.Size()
	r := anchor.Bounds()
	room := popoverRoom(h, r, o.Placement, o.MaxHeight)
	width := popoverWidth(w, r, o)
	basePad := float32(popoverPadding)
	if o.NoPadding {
		basePad = 0
	} else if o.Padding > 0 {
		basePad = o.Padding
	}
	// Give a typical action room before spending any spare height on padding.
	const actionHeight = 32
	padV := min(basePad, max(0, (room-2*popoverBorder-actionHeight)/2))
	gap := theme.SpaceControl
	if o.Gap > 0 {
		gap = o.Gap
	}
	var appearance []*theme.Appearance
	if o.Appearance != nil {
		appearance = []*theme.Appearance{o.Appearance}
	}
	panel := ui.PopoverBase(c.Key(overlayKey(identity.ID())), anchor, open, func(panel ui.Element) {
		// Bounds reads the previous layout. Recompute after the anchor commits
		// new bounds when the popup opens, the window resizes, or the anchor moves.
		previous := ui.Local(panel, "surface-popover-geometry", func() popoverTrack { return newPopoverTrack(c) })
		size := [2]float32{w, h}
		if previous.size != size || previous.bounds != r {
			previous.size, previous.bounds = size, r
			c.Invalidate()
		}
		hasAnchor := anchor.Valid()
		if hasAnchor {
			anchor.Bind(&previous.anchor)
		}
		StylePopover(c, panel, appearance...).Width(width).Padding(padV, basePad).Gap(gap).MaxHeight(room)
		switch o.Placement {
		case PopoverBelowStart:
			panel.AttachTo(anchor, ui.AnchorBottomStart, ui.AnchorTopStart).Margin(popoverGap, 0, 0, 0)
		case PopoverBelowEnd:
			panel.AttachTo(anchor, ui.AnchorBottomEnd, ui.AnchorTopEnd).Margin(popoverGap, 0, 0, 0)
		case PopoverAboveStart:
			panel.AttachTo(anchor, ui.AnchorTopStart, ui.AnchorBottomStart).Margin(0, 0, popoverAboveGap, 0)
		case PopoverAboveEnd:
			panel.AttachTo(anchor, ui.AnchorTopEnd, ui.AnchorBottomEnd).Margin(0, 0, popoverAboveGap, 0)
		}
		panelLayout := panel.LayoutBounds()
		anchorLayout := anchor.LayoutBounds()
		services := c.Services()
		panel.DrawOver(func(_ *ui.Painter, pr ui.Rect) {
			if pr != panelLayout || (hasAnchor && previous.anchor.Bounds(c) != anchorLayout) {
				services.Invalidate()
			}
		})
	})
	// Build after PopoverBase saves the opener, as with Surface.
	return panel.Children(func() {
		ui.Scroll(c).MaxHeight(max(0, room-2*popoverBorder-2*padV)).MinHeight(0).Gap(gap).Children(body)
	})
}

func popoverRoom(h float32, r ui.Rect, placement PopoverPlacement, maxHeight float32) float32 {
	maxRoom := max(0, h-2*popoverEdge)
	var room float32
	switch placement {
	case PopoverAboveStart, PopoverAboveEnd:
		if r.W <= 0 && r.H <= 0 {
			room = maxRoom
		} else {
			up := r.Y - popoverEdge - popoverAboveGap
			down := h - r.Y - r.H - popoverEdge - popoverAboveGap
			if up >= 80 || up >= down {
				room = max(0, min(maxRoom, up))
			} else {
				room = max(0, min(maxRoom, down))
			}
		}
	case PopoverBelowStart, PopoverBelowEnd:
		if r.W <= 0 && r.H <= 0 {
			room = maxRoom
		} else {
			down := h - r.Y - r.H - popoverEdge - popoverGap
			up := r.Y - popoverEdge - popoverGap
			if down >= 80 || down >= up {
				room = max(0, min(maxRoom, down))
			} else {
				room = max(0, min(maxRoom, up))
			}
		}
	default:
		side := max(r.Y, h-r.Y-r.H)
		room = max(0, min(maxRoom, side-popoverEdge-popoverGap))
	}
	if maxHeight > 0 {
		room = min(room, maxHeight)
	}
	return room
}

func popoverWidth(w float32, r ui.Rect, o PopoverOptions) float32 {
	avail := max(0, w-2*popoverEdge)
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

// Frost translucent overlay backgrounds without blurring the child controls.
// This official material has both software and GPU renderer implementations.
func panelSurfaceColor(t *ui.Theme) ui.Color {
	if theme.ModeOf(t) == theme.AppearanceBlack {
		return theme.OverlaySurfaceColor(t)
	}
	return t.Background
}

type tintedBlur struct {
	radius float32
	tint   ui.Color
}

// PaintMaterial paints the backdrop blur and composites tint over box.
func (m tintedBlur) PaintMaterial(p *ui.Painter, box ui.Rect, radii [4]float32) {
	if p.Preferences().ReduceTransparency {
		p.FillRadii(box, radii, ui.RGB(m.tint.R, m.tint.G, m.tint.B))
		return
	}
	glass.Blur{Radius: m.radius}.PaintMaterial(p, box, radii)
	if m.tint.A > 0 {
		p.FillRadii(box, radii, m.tint)
	}
}

func styleOverlaySurface(panel ui.Element, fallback ui.Color, appearance []*theme.Appearance) ui.Element {
	color := theme.OverlayColor(fallback, appearance)
	if color.A < 255 {
		panel.Material(tintedBlur{radius: 12, tint: color})
	} else {
		panel.Background(color)
	}
	return panel
}

// StyleFloating applies shared floating material and elevation to this build's
// panel. Light mode layers a subtle contact shadow with an ambient drop shadow;
// dark mode adds a 1-DIP top inner highlight with a deep ambient shadow; OLED
// black stays shadow-free and relies on its perimeter border. Appearance
// overrides control translucency; placement and content remain with the caller.
func StyleFloating(c *ui.Context, panel ui.Element, appearance []*theme.Appearance) ui.Element {
	t := c.Theme()
	styleOverlaySurface(panel, theme.OverlaySurfaceColor(t), appearance)
	switch theme.ModeOf(t) {
	case theme.AppearanceBlack:
		return panel.NoShadow()
	case theme.AppearanceDark:
		return panel.
			InsetShadow(0, 1, 0, 0, ui.RGBA(255, 255, 255, 0.05)).
			Shadow(0, 12, 28, -4, ui.RGBA(0, 0, 0, 0.34))
	default:
		return panel.
			Shadow(0, 2, 6, 0, ui.RGBA(0, 0, 0, 0.04)).
			Shadow(0, 12, 28, -4, ui.RGBA(0, 0, 0, 0.09))
	}
}
