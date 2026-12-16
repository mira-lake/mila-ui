package surface

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	popoverEdge     = 12
	popoverGap      = 6
	popoverAboveGap = 4
	popoverPadding  = 16
	popoverBorder   = 1
)

// StylePopover styles a native PopoverBase panel as a floating surface.
// Size the panel for the available room and build a ui.ScrollView child for
// long content.
func StylePopover(panel ui.Element) ui.Element {
	if !panel.Valid() {
		return panel
	}
	c := ui.Current()
	winSize := c.Size()
	tokens := paintutil.ObserveTheme(panel)
	panel.MaterialFunc(func() ui.Material {
		return tokens.Get().FloatingMaterial()
	})
	panel.Style(s.Dynamic(func() s.Attr {
		tok := tokens.Get()
		sz := winSize.Get()
		edge := popoverMargin(sz.Width, sz.Height)
		width, height := min(340, max(0, sz.Width-2*edge)), max(0, sz.Height-2*edge)
		border, padV, padH := popoverInsets(width, height, popoverPadding)
		return s.Of(
			tok.FloatingStyle(),
			s.Direction(s.Vertical),
			s.MinWidth(0),
			s.BorderWidth(border),
			s.Width(width),
			s.MaxHeight(height),
			s.Padding(padV, padH),
			s.Gap(theme.SpaceControl),
		)
	}))
	return panel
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

// PopoverOptions configures placement, dimensions, spacing, and surface
// appearance for PopoverWith. Zero values use the shared Popover defaults:
// Padding defaults to 16 DIP unless NoPadding is set, and Gap defaults to
// theme.SpaceControl (12 DIP). Width resolution follows MatchAnchorWidth >
// Width > AutoWidth, defaulting to 340 DIP clamped to MaxWidth and viewport.
// NoScroll skips the default outer ui.ScrollView wrapper so callers with fixed
// headers/footers and inner scrolling regions still stay within MaxHeight.
type PopoverOptions struct {
	// Placement requests the preferred anchor alignment; zero defaults to PlacementAuto.
	Placement Placement
	// MatchAnchorWidth sizes the popover width to match its anchor element, taking precedence over Width and AutoWidth.
	MatchAnchorWidth bool
	// AutoWidth sizes the popover width to its content (clamped to MaxWidth and viewport) when MatchAnchorWidth and Width are unset.
	AutoWidth bool
	// Width sets an explicit popover width in DIP when positive; zero defaults to 340 DIP unless MatchAnchorWidth or AutoWidth is set.
	Width float32
	// MaxWidth caps the resolved popover width in DIP when positive.
	MaxWidth float32
	// MaxHeight caps the popover height in DIP when positive; zero uses the available space on the larger side of the anchor.
	MaxHeight float32
	// Padding sets inner body padding in DIP when positive; zero defaults to 16 DIP unless NoPadding is true.
	Padding float32
	// NoPadding removes the default 16-DIP inner body padding.
	NoPadding bool
	// NoScroll omits the default outer ui.ScrollView wrapper so callers can manage fixed headers, footers, and inner scroll regions.
	NoScroll bool
	// Gap sets vertical spacing between body children in DIP when positive; zero defaults to theme.SpaceControl (12 DIP).
	Gap float32
	// Label sets the accessible name of the popover panel.
	Label prop.Text
	// Role overrides the default native popover accessibility role when non-zero.
	Role ui.AccessRole
	// AnchorReader optionally supplies a reactive anchor element when the anchor may be remounted while the popover is bound.
	AnchorReader ui.Reader[ui.Element]
	// Configure optionally customizes the mounted popover panel element at each opening.
	Configure func(panel ui.Element)
	// OnDismiss runs after user-initiated dismissal (Escape or outside press) sets open to false.
	OnDismiss func()
}

// Popover builds interactive content in a native anchored popover with a
// scrolling body limited to the larger available side of the anchor.
// Ancestor disabled state is tracked automatically from the call site and from
// container anchors; leaf anchors disabled independently should be wrapped in a
// disabled container or close open directly. Passing a nil open signal or
// invalid anchor renders nothing safely.
func Popover(anchor ui.Element, open *ui.Signal[bool], body func()) {
	PopoverWith(anchor, open, PopoverOptions{}, body)
}

// PopoverWith builds interactive content in a native anchored popover
// configured by o. Passing a nil open signal renders nothing safely.
func PopoverWith(anchor ui.Element, open *ui.Signal[bool], o PopoverOptions, body func()) {
	if open == nil {
		return
	}
	hasAnchorReader := !readers.IsNil(o.AnchorReader)
	if !hasAnchorReader && !anchor.Valid() {
		return
	}

	c := ui.Current()
	winSize := c.Size()

	var anchorSrc ui.Reader[ui.Element]
	if hasAnchorReader {
		anchorSrc = o.AnchorReader
	} else {
		anchorSrc = ui.NewSignal(anchor)
	}

	owner := paintutil.InertOwner()
	tokens, ownerDis := observeOwner(owner)
	dirReader := mount.WatchDirection(c, owner)
	// Pass ownerDis so leaf anchors (ui.Text/ui.Link) have a verified ancestor
	// disabled source while container anchors continue probing their own
	// disabled state as well.
	layout := overlay.WatchAnchorLayoutWith(anchorSrc, ownerDis)

	alive := mount.Alive()

	anchorReady := ui.NewMemo(func() bool {
		if ownerDis.Get() {
			return false
		}
		el := anchorSrc.Get()
		if !el.Valid() {
			return false
		}
		if !layout.Ready().Get() {
			return false
		}
		return el.InView(ui.InViewOptions{}).Get()
	})

	// Initial availability: if open is already true on Frame 1 before the first
	// layout/InView cycle commits, mount immediately when anchor is valid so
	// initial-open popovers appear on Frame 1 without waiting a frame. Verify
	// availability after Frame 1 completes so initially disabled/hidden anchors
	// close cleanly without mutating host open.
	seenReadySig := ui.NewSignal(false).OwnedWrite()
	readers.WatchBool(anchorReady.Get, func(rdy, _ bool) {
		if *alive && rdy && !seenReadySig.Peek() {
			seenReadySig.Set(true)
		}
	})

	available := func() bool {
		if ownerDis.Get() {
			return false
		}
		el := anchorSrc.Get()
		if !el.Valid() {
			return false
		}
		rdy := anchorReady.Get()
		return rdy || !seenReadySig.Get()
	}

	presence := overlay.NewPresence(open, available, o.OnDismiss)

	mountPopover := func(el ui.Element) {
		if !el.Valid() {
			return
		}
		ui.PopoverBase(el, presence.Signal(), func(panel ui.Element) {
			if !seenReadySig.Peek() {
				mount.AfterFirstLayout(func() {
					if *alive && !seenReadySig.Peek() {
						seenReadySig.Set(true)
					}
				})
			}
			mount.MirrorDirection(panel, dirReader)
			if o.Role != 0 {
				panel.Role(o.Role)
			}
			mount.BindLabel(panel, o.Label)

			panel.MaterialFunc(func() ui.Material {
				return tokens.Get().FloatingMaterial()
			})

			geom := ui.NewMemoFunc(func() *popoverGeom {
				sz := winSize.Get()
				w, h := sz.Width, sz.Height
				r := layout.Bounds().Get()
				if r.W == 0 && r.H == 0 && el.Valid() {
					r = el.Bounds()
				}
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
				return &popoverGeom{
					width:     width,
					maxWidth:  maxWidth,
					autoWidth: autoWidth,
					room:      room,
					border:    border,
					padV:      padV,
					padH:      padH,
					gap:       gap,
				}
			}, func(a, b *popoverGeom) bool {
				return a != nil && b != nil && *a == *b
			})

			panel.Style(s.Dynamic(func() s.Attr {
				tok := tokens.Get()
				g := geom.Get()
				var widthAttr s.Attr
				if g.autoWidth {
					widthAttr = s.MaxWidth(g.maxWidth)
				} else {
					widthAttr = s.Width(g.width)
				}
				return s.Of(
					tok.FloatingStyle(),
					s.Direction(s.Vertical),
					s.MinWidth(0),
					s.BorderWidth(g.border),
					widthAttr,
					s.Padding(g.padV, g.padH),
					s.Gap(g.gap),
					s.MaxHeight(g.room),
					s.Overflow(s.Clip),
				)
			}))

			if o.Configure != nil {
				o.Configure(panel)
			}

			if o.NoScroll {
				if body != nil {
					body()
				}
				return
			}
			ui.ScrollView().Style(s.Dynamic(func() s.Attr {
				g := geom.Get()
				return s.Of(
					s.MaxHeight(max(0, g.room-2*g.border-2*g.padV)),
					s.MinHeight(0),
					s.Gap(g.gap),
				)
			})).Children(func() {
				if body != nil {
					body()
				}
			})
		}, popoverNativePlacement(o.Placement))
	}

	if hasAnchorReader {
		mount.KeyedUint64(func() uint64 {
			return anchorSrc.Get().ID()
		}, func(uint64) {
			mountPopover(anchorSrc.Peek())
		})
	} else {
		mountPopover(anchor)
	}
}

type popoverGeom struct {
	width     float32
	maxWidth  float32
	autoWidth bool
	room      float32
	border    float32
	padV      float32
	padH      float32
	gap       float32
}

func popoverNativePlacement(placement Placement) ui.Placement {
	switch placement {
	case PlacementBelowStart:
		return ui.Placement{Side: ui.SideBottom, Align: s.Start, Offset: popoverGap, EdgeMargin: popoverEdge}
	case PlacementBelowEnd:
		return ui.Placement{Side: ui.SideBottom, Align: s.End, Offset: popoverGap, EdgeMargin: popoverEdge}
	case PlacementAboveStart:
		return ui.Placement{Side: ui.SideTop, Align: s.Start, Offset: popoverAboveGap, EdgeMargin: popoverEdge}
	case PlacementAboveEnd:
		return ui.Placement{Side: ui.SideTop, Align: s.End, Offset: popoverAboveGap, EdgeMargin: popoverEdge}
	default:
		return ui.Placement{Side: ui.SideBottom, Align: s.Start, Offset: popoverGap, EdgeMargin: popoverEdge}
	}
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
