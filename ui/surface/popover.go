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
	// OnDismiss runs after dismissal sets open to false.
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
// Switching directly between valid anchors clears panel focus until the
// new panel opens. If a focused panel was suspended and another control
// outside the current anchor has focus on return, the popover requests
// dismissal before rebuilding.
// When the declaration and anchor are in separate subtrees, hiding only
// the declaration takes effect after layout. To suspend input immediately,
// disable the declaration's container or close the popover as well.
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

	anchorSrc := o.AnchorReader
	if !hasAnchorReader {
		anchorSrc = ui.NewSignal(anchor)
	}

	// The declaration can share a scroller with an anchor far from its origin.
	owner := paintutil.InertOwner().Style(paintutil.ProbeStyle, s.Size(s.Auto))
	tokens, ownerDis := observeOwner(owner)
	// A popup follows both its anchor and the declaring subtree.
	ownerDis.requireView = true
	dirReader := mount.WatchDirection(c, owner)
	// Keep geometry ready for opening, including for leaf anchors. The
	// presentation gate checks ownerDis only while the popup is requested.
	layout := overlay.WatchAnchorLayoutWith(anchorSrc, readers.FlagOf(nil))

	// Window size changes before the anchor has its new bounds. Use
	// dimensions from the same layout when deciding whether to unmount.
	layoutSize := ui.NewSignal(winSize.Peek()).OwnedWrite()
	ui.AfterFrame(func() { layoutSize.Set(winSize.Peek()) })

	var (
		focusPanel     ui.Element
		returnSentinel ui.Element
		returnHold     *ui.Signal[bool]
		returnReady    *ui.Signal[bool]
	)
	returnFocus := func() {
		hadFocus := focusPanel != (ui.Element{}) && (focusPanel.FocusWithin() || (!c.Root().FocusWithin() && !c.FocusInOverlay()))
		focusPanel = ui.Element{}
		if hadFocus && returnSentinel.Valid() {
			returnSentinel.Focus(ui.FocusOptions{PreventScroll: true})
		}
	}
	if hasAnchorReader {
		returnHold = ui.NewSignal(false).OwnedWrite()
		returnReady = ui.NewSignal(false).OwnedWrite()
		readers.WatchBool(returnHold.Get, func(on, _ bool) {
			if !on {
				returnReady.Set(false)
				return
			}
			// Keep a passive native overlay open from first presentation across
			// anchor swaps, remounts, and temporary clears.
			c.Root().Children(func() {
				overlay.Owner(nil, func(ui.Element) {
					returnSentinel = ui.Box().
						Focusable().
						TabStop(false).
						AccessHidden(true).
						Style(s.Position(s.Absolute), s.Size(0))
					ui.OnCleanup(func() { returnSentinel = ui.Element{} })
				})
			})
			returnReady.Set(true)
			// Disposed before the overlay above in reverse child order, covering
			// both open=false and declaring-owner unmount.
			readers.WatchBool(returnHold.Get, func(bool, bool) {
				ui.OnCleanup(returnFocus)
			})
		})
	}
	readers.WatchBool(open.Get, func(on, _ bool) {
		if !on {
			if returnHold != nil && returnHold.Peek() {
				returnHold.Set(false)
			} else {
				focusPanel = ui.Element{}
			}
		}
	})
	first, preopen := true, open.Peek()
	mountPopover := func(el ui.Element) {
		initial := first
		first = false
		if !el.Valid() {
			return
		}

		gate := overlay.TrackAvailability(el, ownerDis, nil)
		probe := paintutil.DisabledProbe(el)
		ui.OnCleanup(func() {
			probe.Remove()
			if el.Valid() {
				el.Expanded(false)
			}
		})
		// A rebound anchor may already have an InView sample but a fresh
		// paint probe. Finish the opening input batch before its key release
		// can reach a newly focused panel with an unpainted probe.
		deferOpen := !initial && gate.Peek().Unpainted
		blocked := ui.NewSignal(deferOpen).OwnedWrite()
		if deferOpen {
			c.Post(func() { blocked.Set(false) })
		}
		canShow := func() bool {
			if !open.Get() || blocked.Get() {
				return false
			}
			a := gate.Get()
			if a.Hidden || a.Disabled || anchorSrc.Get() != el || mount.DisabledSync(el, probe) {
				return false
			}
			if !layout.Ready().Get() || !a.InView {
				return preopen && initial && a.BeforeLayout
			}
			// The viewport must leave space inside the border. A caller
			// may cap height separately and manage it in Configure.
			sz, bounds := layoutSize.Get(), layout.Bounds().Get()
			edge := popoverMargin(sz.Width, sz.Height)
			room := popoverRoom(sz.Height, bounds, o.Placement, 0, edge)
			width, maxWidth, auto := popoverSizing(sz.Width, bounds, o, edge)
			if auto {
				width = maxWidth
			}
			return room > 2*popoverBorder && width > 2*popoverBorder
		}
		available := canShow
		if hasAnchorReader {
			readers.WatchBool(canShow, func(ready, _ bool) {
				if ready && !returnHold.Peek() {
					returnHold.Set(true)
				}
			})
			available = func() bool {
				return canShow() && returnReady.Get()
			}
		}
		presence := overlay.NewPresence(open, available, o.OnDismiss)
		// Decide before PopoverBase builds a new panel and runs AutoFocus.
		readers.WatchBool(presence.Signal().Get, func(show, _ bool) {
			if show && focusPanel != (ui.Element{}) {
				focusPanel = ui.Element{}
				if !el.FocusWithin() && (c.Root().FocusWithin() || c.FocusInOverlay()) {
					presence.RequestDismiss()
				}
			}
		})
		el.Expanded(presence.Signal())
		buildPanel := func(panel ui.Element) {
			// OnFocusLeave includes attached menus. Hiding the anchor can
			// clear native focus before the panel's cleanup runs.
			readers.WatchBool(panel.FocusWithin, func(inside, _ bool) {
				if inside {
					focusPanel = panel
				}
			})
			panel.OnFocusLeave(func() {
				if c.Root().FocusWithin() || c.FocusInOverlay() {
					focusPanel = ui.Element{}
				}
			})
			guardInput(panel, blocked, func() bool {
				a := gate.Peek()
				// Like available, keep the panel mounted when the window loses focus.
				a.Inactive = false
				return anchorSrc.Peek() != el || !a.CanAct() || mount.DisabledSync(el, probe)
			})
			mount.MirrorDirection(panel, dirReader)
			if o.Role != 0 {
				panel.Role(o.Role)
			}
			mount.BindLabel(panel, o.Label)

			panel.MaterialFunc(func() ui.Material {
				return tokens.Get().FloatingMaterial()
			})

			geom := readers.MemoFunc(func() *popoverGeom {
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
		}
		// Hiding the native layer's origin mutes its input before layout.
		el.Children(func() { ui.PopoverBase(el, presence.Signal(), buildPanel, popoverNativePlacement(o.Placement)) })
	}

	if hasAnchorReader {
		// Blur before anchor teardown or swap while open so the native layer
		// does not restore focus to an external opener and trigger dismissal.
		ui.Watch(anchorSrc.Get, func(next, prev ui.Element) {
			if open.Peek() && owner.Valid() && focusPanel.FocusWithin() {
				c.Blur()
			}
		})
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
	place := ui.Placement{Side: ui.SideBottom, Align: s.Start, Offset: popoverGap, EdgeMargin: popoverEdge}
	if placement == PlacementAboveStart || placement == PlacementAboveEnd {
		place.Side, place.Offset = ui.SideTop, popoverAboveGap
	}
	if placement == PlacementBelowEnd || placement == PlacementAboveEnd {
		place.Align = s.End
	}
	return place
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
