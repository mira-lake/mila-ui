package surface

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// PanelHeaderOptions supplies optional actions for PanelHeader. Nil actions
// render no control. OnExpand must change the consumer's local presentation;
// OnClose only dismisses it. Optional *Func fields override their static
// counterparts reactively when non-nil.
type PanelHeaderOptions struct {
	Title        string
	TitleFunc    func() string
	Status       string
	StatusFunc   func() string
	Narrow       bool
	NarrowFunc   func() bool
	Expanded     bool
	ExpandedFunc func() bool
	Actions      func()
	OnExpand     func()
	OnClose      func()
}

// PanelHeader builds the shared 44 DIP header. Titles truncate visually;
// activating the title opens the full text for pointer and keyboard users.
// Actions precede expand/close.
func PanelHeader(o PanelHeaderOptions) ui.Element {
	c := ui.Current()
	readTitle, titleDyn, initTitle := readers.InitialString(o.Title, o.TitleFunc)
	readStatus, statusDyn, initStatus := readers.InitialString(o.Status, o.StatusFunc)
	readNarrow, narrowDyn, initNarrow := readers.InitialBool(o.Narrow, o.NarrowFunc)
	readExpanded, expandedDyn, initExpanded := readers.InitialBool(o.Expanded, o.ExpandedFunc)

	row := ui.Row().Style(
		s.Height(44),
		s.NoShrink(true),
		s.Padding(0, 12),
		s.Gap(theme.SpaceMicro),
		s.Align(s.Center),
		s.BorderWidth(0, 0, 1, 0),
	)
	probe := attachHostProbe(row, false)
	tokens := probe.Tokens()
	row.Style(s.Dynamic(func() s.Attr {
		return s.BorderColor(tokens.Get().Border.Base)
	}))

	row.Children(func() {
		show := ui.NewSignal(false)
		fullTitleLabel := func() string {
			return i18n.TextFor(i18n.ResolveLocaleIn(c), "panelFullTitle", map[string]any{"title": readTitle()})
		}
		titleBtn := button.Button(fullTitleLabel, button.Options{
			Style: button.Style{Variant: button.Quiet, Size: button.Small},
			Content: func() {
				if titleDyn {
					ui.Text(readTitle).Style(s.SingleLine(true), s.MinWidth(0), s.FontWeight(s.Semibold))
				} else {
					ui.Text(initTitle).Style(s.SingleLine(true), s.MinWidth(0), s.FontWeight(s.Semibold))
				}
			},
		}).Style(s.Grow(1), s.MinWidth(0), s.Height(32), s.Padding(0), s.Justify(s.Start)).
			HasPopup(ui.PopupDialog).Expanded(show)
		titleGuard := attachReleaseGuard(titleBtn, probe.DisabledPeek)
		titleBtn.OnClick(func() {
			if titleGuard.consumeBlocked() {
				return
			}
			show.Set(!show.Peek())
		})

		popOpts := PopoverOptions{Role: ui.RoleDialog}
		if titleDyn {
			popOpts.LabelFunc = readTitle
		} else {
			popOpts.Label = initTitle
		}
		PopoverWith(titleBtn, show, popOpts, func() {
			if titleDyn {
				ui.Text(readTitle).Selectable()
			} else {
				ui.Text(initTitle).Selectable()
			}
		})

		statusStyle := s.Dynamic(func() s.Attr {
			tok := tokens.Get()
			return s.Of(
				s.FontSize(tok.Typography.Caption),
				s.TextColor(tok.Text.Secondary),
				s.SingleLine(true),
				s.MaxWidth(90),
			)
		})
		if statusDyn {
			hasStatus := ui.NewMemo(func() bool { return readStatus() != "" })
			ui.Show(hasStatus, func() {
				ui.Text(readStatus).Style(statusStyle)
			})
		} else if initStatus != "" {
			ui.Text(initStatus).Style(statusStyle)
		}

		if o.Actions != nil {
			o.Actions()
		}

		narrowStyle := func(b ui.Element) {
			if narrowDyn {
				b.Style(s.Dynamic(func() s.Attr {
					if readNarrow() {
						return s.Size(32, 32)
					}
					return s.Attr{}
				}))
			} else if initNarrow {
				b.Style(s.Size(32, 32))
			}
		}

		if o.OnExpand != nil {
			expandLabel := func() string {
				key := "panelExpand"
				if readExpanded() {
					key = "panelRestore"
				}
				return i18n.TextFor(i18n.ResolveLocaleIn(c), key, nil)
			}
			var b ui.Element
			if expandedDyn {
				b = button.Button(expandLabel, button.Options{
					IconFunc: func() *ui.SVG {
						if readExpanded() {
							return icons.Minimize2()
						}
						return icons.Maximize2()
					},
					Style: button.Style{Variant: button.Quiet, Size: button.Small, IconOnly: true},
				})
			} else {
				ic := icons.Maximize2()
				if initExpanded {
					ic = icons.Minimize2()
				}
				b = button.IconButton(expandLabel, ic, button.Style{Variant: button.Quiet, Size: button.Small})
			}
			expandGuard := attachReleaseGuard(b, probe.DisabledPeek)
			onExpand := o.OnExpand
			b.Description(expandLabel).OnClick(func() {
				if expandGuard.consumeBlocked() {
					return
				}
				onExpand()
			})
			narrowStyle(b)
		}
		if o.OnClose != nil {
			closeLabel := func() string {
				return i18n.TextFor(i18n.ResolveLocaleIn(c), "drawerClose", nil)
			}
			b := button.IconButton(closeLabel, icons.X(), button.Style{Variant: button.Quiet, Size: button.Small}).
				Description(closeLabel)
			closeGuard := attachReleaseGuard(b, probe.DisabledPeek)
			onClose := o.OnClose
			b.OnClick(func() {
				if closeGuard.consumeBlocked() {
					return
				}
				onClose()
			})
			narrowStyle(b)
		}
	})
	return row
}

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
	probe := attachHostProbe(panel, false)
	tokens := probe.Tokens()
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

// Options selects local dialog/drawer geometry for Surface. Narrow drawers and
// Expanded surfaces fill the viewport. Label names the dialog.
// Optional *Func fields override their static counterparts reactively when non-nil.
type Options struct {
	Label        string
	LabelFunc    func() string
	Drawer       bool
	DrawerFunc   func() bool
	Expanded     bool
	ExpandedFunc func() bool
	Disabled     bool
	DisabledFunc func() bool
	Configure    func(panel ui.Element)
	OnDismiss    func()
}

func modalOwner() ui.Element {
	return ui.Box().
		Style(paintutil.AnchorStyle).
		PassThrough(true).
		IgnoreInput(true).
		AccessHidden(true).
		DimDisabled(false)
}

func ownedDialog(
	owner ui.Element,
	open *ui.Signal[bool],
	readDisabled func() bool,
	onDismiss func(),
	build func(back, panel ui.Element, tokens ui.Reader[*theme.Tokens], dir ui.Reader[ui.Direction], requestDismiss func()),
) {
	if open == nil {
		return
	}
	c := ui.Current()
	probe := attachHostProbe(owner, true)
	tokens := probe.Tokens()
	dirReader := mount.WatchDirection(c, owner)
	disReader := combinedDisabledReader{readSync: readDisabled, probe: probe}

	alive := true
	ui.OnCleanup(func() { alive = false })

	initPresent := open.Peek() && !disReader.Peek()
	present := ui.NewSignal(initPresent)
	desiredPresent := initPresent
	setPresent := func(on bool) {
		desiredPresent = on
		if present.Peek() != on {
			present.Set(on)
		}
	}

	var disabledAtInput bool
	requestDismiss := func() {
		if !alive {
			return
		}
		if disabled := disReader.Peek(); disabled || disabledAtInput {
			// A descendant may have re-enabled the owner during this event.
			// Refuse that dismissal and reconcile with the live owner.
			if disabled && probe.SyncDisabled() {
				// Publish the suspension even if the owner recovers before paint.
				probe.disSig.Set(true)
			}
			setPresent(open.Peek() && !disabled)
			return
		}
		if !open.Peek() {
			setPresent(false)
			return
		}
		desiredPresent = false
		open.Set(false)
		if onDismiss != nil {
			onDismiss()
		}
		// Reconcile after OnDismiss so synchronous open.Set(true) keeps the
		// modal mounted and interactive within MyGo's refusable dismiss cycle.
		wantNow := open.Peek() && !disReader.Peek()
		setPresent(wantNow)
	}

	ui.Watch(func() [2]bool {
		return [2]bool{open.Get(), disReader.Get()}
	}, func(next, _ [2]bool) {
		if !alive {
			return
		}
		setPresent(next[0] && !next[1])
	})

	ui.Watch(present.Get, func(cur, prev bool) {
		if !alive || cur == desiredPresent {
			return
		}
		if prev && !cur && desiredPresent {
			requestDismiss()
		}
	})

	ui.DialogBase(present, func(back, panel ui.Element) {
		disabledAtInput = false
		back.ObserveInput(func(ev ui.InputEvent) {
			switch ev.Kind {
			case ui.InputKeyDown, ui.InputKeyUp, ui.InputPointerDown, ui.InputPointerUp:
				disabledAtInput = disReader.Peek()
				if disabledAtInput {
					c.Post(func() { disabledAtInput = false })
				}
			}
		})
		back.Direction(dirReader.Peek())
		ui.Watch(dirReader.Get, func(next, _ ui.Direction) {
			if back.Valid() {
				back.Direction(next)
			}
		})
		build(back, panel, tokens, dirReader, requestDismiss)
	})
}

// Surface uses native DialogBase for modal focus, top-layer dismissal, and
// focus return. It only changes open; submission, cancellation, and persistence
// belong to the caller. Passing a nil open signal renders nothing safely.
func Surface(open *ui.Signal[bool], o Options, header, body, footer func(), scroll *ui.ScrollState) {
	owner := modalOwner()
	if open == nil {
		return
	}
	c := ui.Current()
	winSize := c.Size()
	readLabel, labelDyn, initLabel := readers.InitialString(o.Label, o.LabelFunc)
	readDrawer, _, _ := readers.InitialBool(o.Drawer, o.DrawerFunc)
	readExpanded, _, _ := readers.InitialBool(o.Expanded, o.ExpandedFunc)
	readDisabled, _, _ := readers.InitialBool(o.Disabled, o.DisabledFunc)

	ownedDialog(owner, open, readDisabled, o.OnDismiss, func(back, panel ui.Element, tokens ui.Reader[*theme.Tokens], dir ui.Reader[ui.Direction], _ func()) {
		back.Style(s.Dynamic(func() s.Attr {
			tok := tokens.Get()
			drawer := readDrawer()
			if drawer {
				return s.Of(s.Background(tok.Surface.Scrim), s.Align(s.End), s.Justify(s.Start))
			}
			return s.Of(s.Background(tok.Surface.Scrim), s.Align(s.Center), s.Justify(s.Center))
		}))

		if labelDyn {
			panel.Label(readLabel)
		} else {
			panel.Label(initLabel)
		}
		panel.MaterialFunc(func() ui.Material {
			tok := tokens.Get()
			return tok.FloatingMaterialFor(tok.Surface.Overlay)
		})
		panel.Style(s.Dynamic(func() s.Attr {
			tok := tokens.Get()
			sz := winSize.Get()
			w, h := sz.Width, sz.Height
			drawer := readDrawer()
			expanded := readExpanded()
			rtl := dir.Get() == ui.RightToLeft

			pw, ph := min(float32(560), max(0, w-24)), min(float32(620), max(0, h-24))
			full := expanded || (drawer && w < 720)
			if drawer {
				pw, ph = min(float32(460), w), h
			}
			if full {
				pw, ph = w, h
			}
			radius := tok.Radius.Panel
			if drawer || full {
				radius = 0
			}
			base := s.Of(
				s.Background(tok.FloatingFillFor(tok.Surface.Overlay)),
				s.Direction(s.Vertical),
				s.Width(pw),
				s.Height(ph),
				s.MinWidth(0),
				s.Radius(radius),
				s.Shadow(s.BoxShadow{}),
			)
			if drawer {
				return s.Of(base, drawerEdgeStyle(*tok, DrawerRight, pw < w, rtl))
			}
			bw := min(theme.BorderWidthBase, pw/2, ph/2)
			return s.Of(base, s.BorderWidth(bw), s.BorderColor(tok.Border.Base))
		}))
		if o.Configure != nil {
			o.Configure(panel)
		}

		if header != nil {
			header()
		}
		bodyScroll := ui.ScrollView().
			Style(s.Grow(1), s.MinHeight(0), s.Padding(20), s.Gap(theme.SpaceControl))
		if scroll != nil {
			bodyScroll.TrackScroll(scroll)
		}
		if body != nil {
			bodyScroll.Children(body)
		}
		if footer != nil {
			ui.Column().
				Style(
					s.NoShrink(true),
					s.Padding(12, 20),
					s.BorderWidth(1, 0, 0, 0),
					s.Dynamic(func() s.Attr {
						return s.BorderColor(tokens.Get().Border.Base)
					}),
				).
				Children(footer)
		}
	})
}

// InfoCard is a neutral local disclosure container. Supply a native Collapsible
// or Accordion inside it; open, loading/error, and body data remain independent.
func InfoCard() ui.Element {
	return Card(CardInfo)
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
// Question cards omit the border; the caller adds children to the returned element.
func Card(kind CardKind) ui.Element {
	padding := theme.SpaceControl
	switch kind {
	case CardMedia:
		padding = 16
	case CardRequest, CardQuestion:
		padding = 20
	}
	e := ui.Column().Style(s.Gap(theme.SpaceControl), s.Padding(padding))
	probe := attachHostProbe(e, false)
	tokens := probe.Tokens()
	e.Style(s.Dynamic(func() s.Attr {
		tok := tokens.Get()
		if kind == CardQuestion {
			return s.Of(
				s.Radius(tok.Radius.Card),
				s.Background(tok.Surface.Base),
				s.Shadow(s.BoxShadow{}),
			)
		}
		if tok.Traits.StrokeElevation {
			return tok.OLEDFrameStyle(tok.Radius.Card, theme.OLEDFrameRest)
		}
		return s.Of(
			s.Radius(tok.Radius.Card),
			s.Background(tok.Surface.Base),
			s.BorderWidth(theme.BorderWidthBase),
			s.BorderColor(tok.InsetBorder()),
			s.Shadow(s.BoxShadow{}),
		)
	}))
	return e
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
// Optional *Func fields override their static counterparts reactively when non-nil.
type PopoverOptions struct {
	Placement            Placement
	PlacementFunc        func() Placement
	MatchAnchorWidth     bool
	MatchAnchorWidthFunc func() bool
	AutoWidth            bool
	Width                float32
	WidthFunc            func() float32
	MaxWidth             float32
	MaxWidthFunc         func() float32
	MaxHeight            float32
	MaxHeightFunc        func() float32
	Padding              float32
	NoPadding            bool
	NoScroll             bool
	Gap                  float32
	Label                string
	LabelFunc            func() string
	Role                 ui.AccessRole
	AnchorReader         ui.Reader[ui.Element]
	Disabled             bool
	DisabledFunc         func() bool
	Configure            func(panel ui.Element)
	OnDismiss            func()
}

// Popover builds interactive content in a native anchored popover with a
// scrolling body limited to the larger available side of the anchor.
// Both container anchors and leaf anchors (such as ui.Text and ui.Link) are
// supported; ancestor disabled state is tracked automatically from the call
// site, and PopoverOptions.Disabled/DisabledFunc supplies optional synchronous
// availability for self-disabled leaf anchors or pre-frame disable transitions.
// Passing a nil open signal or invalid anchor renders nothing safely.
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
	readPlace := func() Placement { return o.Placement }
	placeDyn := false
	if o.PlacementFunc != nil {
		m := ui.NewMemo(o.PlacementFunc)
		readPlace = m.Get
		placeDyn = true
	}
	readMatchAnchor, _, _ := readers.InitialBool(o.MatchAnchorWidth, o.MatchAnchorWidthFunc)
	readWidth, _, _ := readers.Initial(o.Width, o.WidthFunc)
	readMaxWidth, _, _ := readers.Initial(o.MaxWidth, o.MaxWidthFunc)
	readMaxHeight, _, _ := readers.Initial(o.MaxHeight, o.MaxHeightFunc)
	readLabel, labelDyn, initLabel := readers.InitialString(o.Label, o.LabelFunc)
	readDisabled, _, _ := readers.InitialBool(o.Disabled, o.DisabledFunc)

	var anchorSrc ui.Reader[ui.Element]
	if hasAnchorReader {
		anchorSrc = o.AnchorReader
	} else {
		anchorSrc = ui.NewSignal(anchor)
	}

	owner := modalOwner()
	ownerProbe := attachHostProbe(owner, true)
	tokens := ownerProbe.Tokens()
	dirReader := mount.WatchDirection(c, owner)
	disReader := combinedDisabledReader{readSync: readDisabled, probe: ownerProbe}
	// Pass disReader so leaf anchors (ui.Text/ui.Link) have a verified ancestor
	// and explicit disabled source while container anchors continue probing
	// their own disabled state as well.
	layout := overlay.WatchAnchorLayoutWith(anchorSrc, disReader)

	alive := true
	ui.OnCleanup(func() { alive = false })

	anchorReady := ui.NewMemo(func() bool {
		if disReader.Get() {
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
	seenReady := false
	initOpen := open.Peek() && !disReader.Peek() && anchorSrc.Peek().Valid()
	present := ui.NewSignal(initOpen)
	desiredPresent := initOpen
	setPresent := func(on bool) {
		desiredPresent = on
		if present.Peek() != on {
			present.Set(on)
		}
	}
	var firstCheck *ui.FrameLoop
	stopFirstCheck := func() {
		if firstCheck != nil {
			firstCheck.Stop()
			firstCheck = nil
		}
	}
	ui.OnCleanup(stopFirstCheck)
	startFirstCheck := func() {
		if firstCheck != nil || !alive || seenReady {
			return
		}
		step := 0
		var loop *ui.FrameLoop
		loop = ui.OnFrame(func(_ ui.Frame) bool {
			if !alive || seenReady {
				if firstCheck == loop {
					firstCheck = nil
				}
				return false
			}
			if step == 0 {
				step = 1
				return true
			}
			if firstCheck == loop {
				firstCheck = nil
			}
			seenReady = true
			el := anchorSrc.Peek()
			avail := !disReader.Peek() && el.Valid() && layout.Ready().Peek() && el.InView(ui.InViewOptions{}).Peek()
			if !avail && present.Peek() {
				setPresent(false)
			}
			return false
		})
		firstCheck = loop
	}
	if initOpen {
		startFirstCheck()
	}

	ui.Watch(func() [4]bool {
		el := anchorSrc.Get()
		rdy := anchorReady.Get()
		dis := disReader.Get()
		return [4]bool{open.Get(), rdy, el.Valid(), dis}
	}, func(next, _ [4]bool) {
		if !alive {
			return
		}
		if next[1] {
			seenReady = true
			stopFirstCheck()
		}
		want := next[0] && !next[3] && next[2] && (next[1] || !seenReady)
		if want && !next[1] && !seenReady {
			startFirstCheck()
		}
		setPresent(want)
	})

	ui.Watch(present.Get, func(cur, prev bool) {
		if !alive || cur == desiredPresent {
			return
		}
		if prev && !cur && desiredPresent {
			desiredPresent = false
			if open.Peek() {
				el := anchorSrc.Peek()
				stillAvail := !disReader.Peek() && el.Valid() && (!seenReady || (layout.Ready().Peek() && el.InView(ui.InViewOptions{}).Peek()))
				if stillAvail {
					open.Set(false)
					if o.OnDismiss != nil {
						o.OnDismiss()
					}
				}
			}
			// Reconcile after OnDismiss so synchronous open.Set(true) keeps
			// the popover open within MyGo's refusable dismiss cycle.
			el := anchorSrc.Peek()
			rdy := anchorReady.Peek()
			wantNow := open.Peek() && !disReader.Peek() && el.Valid() && (rdy || !seenReady)
			setPresent(wantNow)
		}
	})

	mountPopover := func(el ui.Element, pl Placement) {
		if !el.Valid() {
			return
		}
		ui.PopoverBase(el, present, func(panel ui.Element) {
			panel.Direction(dirReader.Peek())
			ui.Watch(dirReader.Get, func(next, _ ui.Direction) {
				if panel.Valid() {
					panel.Direction(next)
				}
			})
			if o.Role != 0 {
				panel.Role(o.Role)
			}
			if labelDyn {
				panel.Label(readLabel)
			} else if initLabel != "" {
				panel.Label(initLabel)
			}

			panel.MaterialFunc(func() ui.Material {
				return tokens.Get().FloatingMaterial()
			})

			geom := ui.NewMemo(func() popoverGeom {
				sz := winSize.Get()
				w, h := sz.Width, sz.Height
				r := layout.Bounds().Get()
				if r.W == 0 && r.H == 0 && el.Valid() {
					r = el.Bounds()
				}
				edge := popoverMargin(w, h)
				curPlace := readPlace()
				room := popoverRoom(h, r, curPlace, readMaxHeight(), edge)
				effOpts := o
				effOpts.MatchAnchorWidth = readMatchAnchor()
				effOpts.Width = readWidth()
				effOpts.MaxWidth = readMaxWidth()
				width, maxWidth, autoWidth := popoverSizing(w, r, effOpts, edge)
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
				return popoverGeom{
					width:     width,
					maxWidth:  maxWidth,
					autoWidth: autoWidth,
					room:      room,
					border:    border,
					padV:      padV,
					padH:      padH,
					gap:       gap,
				}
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
		}, popoverNativePlacement(pl))
	}

	if hasAnchorReader || placeDyn {
		type popKey struct {
			id uint64
			pl Placement
		}
		mount.Keyed(func() popKey {
			el := anchorSrc.Get()
			return popKey{id: el.ID(), pl: readPlace()}
		}, func(k popKey) {
			mountPopover(anchorSrc.Peek(), k.pl)
		})
	} else {
		mountPopover(anchor, o.Placement)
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
