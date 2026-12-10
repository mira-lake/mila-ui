package status

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/statuscore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// BarOptions configures a discrete service status history bar.
// Segments are rendered in caller-supplied order without implicit aggregation.
// Statuses optionally overrides [DefaultBarStatuses]. Retain a shared
// *BarInspection to coordinate legend spotlighting across multiple bars.
type BarOptions struct {
	// Label sets the accessible name of the bar and prefixes each inspected
	// segment's accessible description. It does not render a visible heading;
	// when empty, a localized default label is used.
	Label string
	// Segments holds the ordered status intervals to render. An empty slice
	// renders a localized empty-state placeholder inset row (and still shows the
	// legend when ShowLegend is true).
	Segments []BarSegment
	// Statuses optionally overrides [DefaultBarStatuses]. If a custom dictionary
	// omits [BarUnknown], unrecognized segment statuses still fall back to a
	// neutral [BarUnknown] entry without adding it to the legend.
	Statuses []BarStatus
	// StartLabel optionally renders the leading endpoint label below the bar.
	StartLabel string
	// EndLabel optionally renders the trailing endpoint label below the bar.
	EndLabel string
	// Style selects [BarStyleStrip] (default) or [BarStyleBlock].
	Style BarStyle
	// Height optionally overrides the visual bar height in DIPs, clamped to
	// [8, 64] DIP. When <= 0 or non-finite, default height follows Style and
	// Compact (Strip: 20/16 DIP; Block: 13/10 DIP).
	Height float32
	// Compact selects denser default bar height (when Height <= 0), tighter
	// minimum hit height, and narrower vertical spacing between bar, endpoints,
	// and legend.
	Compact bool
	// ShowLegend mounts a coordinated [BarLegend] beneath the bar.
	ShowLegend bool
	// ShowCounts passes per-status segment counts to the built-in legend when
	// ShowLegend is true and Segments is non-empty.
	ShowCounts bool
	// Inspection coordinates bidirectional highlighting with a shared
	// [BarLegend] and other bars. When nil, Bar uses component-local state.
	Inspection *BarInspection
	// Disabled suppresses hover, focus, tooltips, and animations.
	Disabled bool
	// ReduceMotion disables color, filter, and tooltip transitions while keeping
	// period tooltips inspectable.
	ReduceMotion bool
}

type barLocal struct {
	statusCache       barStatusCache
	colors            barColorMotion
	filter            barFilterMotion
	tooltip           barTooltipState
	geom              barGeometry
	lastScale         float32
	targets           []ui.Color
	statuses          []BarStatusID
	keyboardIndex     int
	keyboardDismissed bool
	wasFocused        bool
	wasFocusVisible   bool
	wasHovered        bool
	keyboardMode      bool
	pointerKnown      bool
	pointerX          float32
	pointerY          float32
	lateDisabled      bool
	counts            map[BarStatusID]int
	localInsp         BarInspection
}

// Bar renders an ordered strip of discrete status segments with gap-snapping
// hover and keyboard period inspection, an anchored floating tooltip, optional
// endpoint labels, and an optional interactive legend. Live updates transition
// changed segments smoothly in place by stable segment ID.
func Bar(c *ui.Context, o BarOptions) ui.Element {
	tok := theme.TokensOf(c)
	visualH := statuscore.BarHeight(o.Height, o.Compact, o.Style == BarStyleBlock)
	hitH := max(visualH+8, 26)
	if o.Compact {
		hitH = max(visualH+6, 22)
	}

	label := o.Label
	if label == "" {
		label = i18n.Text(c, "statusBarLabel", nil)
	}

	rootGap := theme.SpaceMicro
	if !o.Compact {
		rootGap = theme.SpaceInline
	}
	root := ui.Column(c).FillWidth().MinWidth(0).Gap(rootGap).Disabled(o.Disabled)
	local := ui.Local(root, "status-bar", func() barLocal {
		return barLocal{
			keyboardIndex: -1,
			tooltip:       barTooltipState{graceIndex: -1},
		}
	})
	table := local.statusCache.get(c, tok, o.Statuses)

	// Observe ancestor disabled transitions on the root itself so both empty
	// and populated branches recover cleanly when an ancestor re-enables.
	rootWatch := paintutil.BindDisabledWatch(c, root)
	root.Draw(func(_ *ui.Painter, _ ui.Rect) {
		rootWatch.Sample(c, &local.lateDisabled)
	})

	insp := o.Inspection
	if insp == nil {
		insp = &local.localInsp
		insp.inspection.Reconcile(table.index)
	}
	ownerID := root.ID()
	services := c.Services()
	winTip := ui.Local(c.Root(), barWindowTooltipKey{}, func() barWindowTooltipState {
		return barWindowTooltipState{}
	})
	mount.Bind(c, root, "status-bar-insp-mount", barInspectionMountKey{insp: insp, ownerID: ownerID}, func(k barInspectionMountKey) {
		if k.insp.inspection.ReleaseOwner(k.ownerID) {
			services.Invalidate()
		}
	})
	mount.Bind(c, root, "status-bar-wintip-mount", barWindowTooltipMountKey{winTip: winTip, ownerID: ownerID}, func(k barWindowTooltipMountKey) {
		if k.winTip.removeBar(k.ownerID) {
			services.Invalidate()
		}
	})

	disabled := o.Disabled || root.IsDisabled() || local.lateDisabled
	windowHidden := c.WindowHidden()
	windowActive := c.WindowActive()
	available := !disabled && !windowHidden && windowActive && root.InView()
	reduced := motion.Reduced(c, o.ReduceMotion) || !available

	if len(o.Segments) == 0 {
		local.colors.adopt(nil, nil, c.Now(), true)
		local.geom = barGeometry{}
		local.tooltip.reset()
		local.keyboardIndex = -1
		local.keyboardDismissed = false
		local.wasFocused = false
		local.wasFocusVisible = false
		local.wasHovered = false
		winTip.setBar(ownerID, ui.Rect{}, false)
		if winTip.preferOwner == ownerID {
			winTip.preferOwner = 0
			c.Invalidate()
		}
		insp.setBarHover(c, ownerID, "")
		insp.setBarFocus(c, ownerID, "")
		root.Role(ui.RoleGroup).Label(label).Children(func() {
			ui.Row(c).FillWidth().MinWidth(0).MinHeight(hitH).AlignItems(ui.Center).
				Padding(0, theme.SpaceTight).Radius(tok.Radius.Control).
				Background(tok.Surface.Inset).Border(theme.BorderWidthBase, tok.Border.Subtle).Children(func() {
				ui.Text(c, i18n.Text(c, "statusBarEmpty", nil)).FontSize(tok.Typography.Caption).TextColor(tok.Text.Tertiary)
			})
			if o.ShowLegend {
				BarLegend(c.Key("legend"), BarLegendOptions{
					Statuses:     o.Statuses,
					Style:        o.Style,
					ShowCounts:   o.ShowCounts,
					Inspection:   insp,
					Disabled:     disabled,
					ReduceMotion: o.ReduceMotion,
				})
			}
		})
		return root
	}

	n := len(o.Segments)
	local.targets = local.targets[:0]
	local.statuses = local.statuses[:0]
	for _, seg := range o.Segments {
		resolved := table.lookup(seg.Status)
		local.targets = append(local.targets, resolved.tone.Mark)
		local.statuses = append(local.statuses, resolved.status.ID)
	}
	now := c.Now()
	local.colors.adopt(o.Segments, local.targets, now, reduced)

	if local.keyboardIndex >= n {
		local.keyboardIndex = n - 1
	}

	if !available && local.pointerKnown {
		local.keyboardMode = false
	}

	x, y, _ := root.PointerPosition()
	wx, wy := root.LocalToWindow(x, y)
	pointerMoved := available && local.pointerKnown && overlay.PointerMoved(wx, wy, local.pointerX, local.pointerY, 1e-3)
	if pointerMoved {
		local.keyboardMode = false
	}
	if root.LayoutBounds().W > 0 {
		local.pointerX, local.pointerY, local.pointerKnown = wx, wy, true
	}

	rtl := c.Direction() == ui.RightToLeft

	root.Children(func() {
		c.Key("plot")
		plot := ui.Box(c).FillWidth().MinWidth(0).Height(hitH).Role(ui.RoleGroup).Disabled(o.Disabled)
		if !disabled {
			plot.Focusable()
			tok.ConfigureFocusRing(plot, false)
		}

		res := stepBarInteraction(c, plot, local, winTip, insp, table, ownerID, label, n, visualH, o, tok, wx, wy, available, pointerMoved, reduced, rtl)
		paintBarSegments(c, plot, local, rootWatch, services, res, insp, n, visualH, now, tok, disabled, available, reduced, rtl)
		renderBarFooter(c, local, table, insp, tok, o, disabled)
	})

	return root
}

type barInteractionResult struct {
	hoverIdx         int
	focusIdx         int
	activeIdx        int
	activeTooltipIdx int
	buildAnchorX     float32
	pointerOver      bool
	pointerLocalX    float32
	pointerLocalY    float32
}

func stepBarInteraction(
	c *ui.Context,
	plot ui.Element,
	local *barLocal,
	winTip *barWindowTooltipState,
	insp *BarInspection,
	table barStatusTable,
	ownerID uint64,
	label string,
	n int,
	visualH float32,
	o BarOptions,
	tok theme.Tokens,
	wx, wy float32,
	available, pointerMoved, reduced, rtl bool,
) barInteractionResult {
	pb := plot.LayoutBounds()
	var plotRect ui.Rect
	if pb.W > 0 && pb.H > 0 {
		pwx, pwy := plot.LocalToWindow(0, 0)
		plotRect = ui.Rect{X: pwx, Y: pwy, W: pb.W, H: pb.H}
		winTip.setBar(ownerID, plotRect, available)
	} else {
		winTip.setBar(ownerID, ui.Rect{}, false)
	}
	scale := local.lastScale
	if scale <= 0 {
		scale = 1
	}
	layout := barLayout(scale, n, visualH, tok.Radius.Micro, rtl)
	if !local.geom.Matches(statuscore.Rect(plotRect), layout) {
		local.geom = layout.Geometry(statuscore.Rect(plotRect))
	}
	geom := local.geom

	plot.ObserveInput(func(ev ui.InputEvent) {
		if !available {
			return
		}
		if ev.Kind == ui.InputPointerDown {
			// Clicking a read-only strip never activates the keyboard focus
			// ring or locks a tooltip; remember the clicked segment only so
			// subsequent arrow keys continue from here instead of jumping.
			local.keyboardMode = false
			local.keyboardDismissed = true
			if idx := local.geom.At(ev.X, ev.Y); idx >= 0 {
				local.keyboardIndex = idx
			}
		}
	})

	stepMove := func(delta int) {
		if !available || n == 0 {
			return
		}
		local.keyboardMode = true
		local.keyboardDismissed = false
		winTip.preferOwner = ownerID
		if local.keyboardIndex < 0 {
			if delta < 0 {
				local.keyboardIndex = n - 1
			} else {
				local.keyboardIndex = 0
			}
		} else {
			local.keyboardIndex = max(0, min(n-1, local.keyboardIndex+delta))
		}
		c.Invalidate()
	}

	leftDelta, rightDelta := -1, 1
	if rtl {
		leftDelta, rightDelta = 1, -1
	}
	plot.OnShortcut(0, ui.KeyLeft, func() { stepMove(leftDelta) })
	plot.OnShortcut(0, ui.KeyRight, func() { stepMove(rightDelta) })
	plot.OnShortcut(0, ui.KeyHome, func() {
		if available && n > 0 {
			local.keyboardMode = true
			local.keyboardDismissed = false
			local.keyboardIndex = 0
			winTip.preferOwner = ownerID
			c.Invalidate()
		}
	})
	plot.OnShortcut(0, ui.KeyEnd, func() {
		if available && n > 0 {
			local.keyboardMode = true
			local.keyboardDismissed = false
			local.keyboardIndex = n - 1
			winTip.preferOwner = ownerID
			c.Invalidate()
		}
	})

	hoverIdx := -1
	pointerOver := false
	var pointerLocalX, pointerLocalY float32
	if available {
		if px, py, over := plot.PointerPosition(); over {
			pointerOver = true
			pointerLocalX, pointerLocalY = px, py
			hoverIdx = geom.At(px, py)
		}
	}

	focusIdx := -1
	focusedNow := available && plot.Focused()
	focusVis := focusedNow && plot.FocusVisible()
	if focusedNow {
		if !local.wasFocused {
			if focusVis {
				local.keyboardMode = true
				local.keyboardDismissed = false
				if local.keyboardIndex < 0 {
					local.keyboardIndex = n - 1
				}
				if winTip.preferOwner != ownerID {
					winTip.preferOwner = ownerID
					c.Invalidate()
				}
			} else {
				// Pointer click gave focus without keyboard navigation: do
				// not show a focus ring or pin a tooltip on the end slot.
				local.keyboardMode = false
				local.keyboardDismissed = true
			}
		} else if focusVis && !local.wasFocusVisible && !local.keyboardDismissed {
			// Transitioned from pointer focus into visible keyboard focus.
			local.keyboardMode = true
			if winTip.preferOwner != ownerID {
				winTip.preferOwner = ownerID
				c.Invalidate()
			}
		}
		if (focusVis || local.keyboardMode) && !local.keyboardDismissed {
			if local.keyboardIndex < 0 {
				local.keyboardIndex = n - 1
			}
			focusIdx = local.keyboardIndex
		}
	} else {
		local.keyboardMode = false
		local.keyboardDismissed = false
	}
	local.wasFocused = focusedNow
	local.wasFocusVisible = focusVis

	// Keep at most one active period tooltip across all bars in a window on
	// every single frame: if the pointer just moved onto a later-built bar,
	// yield immediately before mounting this bar's overlay so two tooltips
	// never coexist even on the first handoff frame.
	hoveredNow := available && hoverIdx >= 0
	if hoveredNow && (!local.wasHovered || pointerMoved || winTip.preferOwner == 0) {
		if winTip.preferOwner != ownerID {
			winTip.preferOwner = ownerID
			c.Invalidate()
		}
	} else if !hoveredNow && pointerMoved {
		if otherID := winTip.barAt(wx, wy, ownerID); otherID != 0 {
			if winTip.preferOwner != otherID {
				winTip.preferOwner = otherID
				c.Invalidate()
			}
		}
	}
	local.wasHovered = hoveredNow

	yieldTooltip := winTip.preferOwner != 0 && winTip.preferOwner != ownerID
	tipHoverIdx := hoverIdx
	tipFocusIdx := focusIdx
	if yieldTooltip {
		tipHoverIdx = -1
		tipFocusIdx = -1
		local.tooltip.reset()
	}

	if available && hoverIdx >= 0 && hoverIdx < len(local.statuses) {
		insp.setBarHover(c, ownerID, local.statuses[hoverIdx])
	} else {
		insp.setBarHover(c, ownerID, "")
	}
	if available && focusIdx >= 0 && focusIdx < len(local.statuses) {
		insp.setBarFocus(c, ownerID, local.statuses[focusIdx])
	} else {
		insp.setBarFocus(c, ownerID, "")
	}

	activeTooltipIdx := local.tooltip.render(
		c, tok, ownerID, plot, geom,
		o.Segments, local.colors.keys, table,
		tipHoverIdx, tipFocusIdx, local.keyboardMode, available, reduced,
	)
	var buildAnchorX float32
	if activeTooltipIdx >= 0 {
		buildAnchorX = geom.AnchorX(pb.W, activeTooltipIdx, n, rtl)
	}
	if (!available || (hoverIdx < 0 && focusIdx < 0 && activeTooltipIdx < 0 && !local.tooltip.showing)) && winTip.preferOwner == ownerID {
		winTip.preferOwner = 0
		c.Invalidate()
	}

	// Layered Escape: register only while there is an active tooltip/focus
	// indicator or legend pin to dismiss, consuming one layer at a time so
	// subsequent Escape presses propagate cleanly to host dialogs or drawers.
	hasKeyboardInspect := focusIdx >= 0
	hasDismissiblePin := insp.inspection.Dismissible()
	if available && (hasKeyboardInspect || activeTooltipIdx >= 0 || hasDismissiblePin) {
		plot.OnShortcut(0, ui.KeyEscape, func() {
			if hasKeyboardInspect || activeTooltipIdx >= 0 {
				local.keyboardDismissed = true
				local.tooltip.reset()
				c.Invalidate()
				return
			}
			if insp.inspection.Dismiss() {
				c.Invalidate()
			}
		})
	}

	activeIdx := hoverIdx
	if focusIdx >= 0 && (local.keyboardMode || activeIdx < 0) {
		activeIdx = focusIdx
	}
	if activeIdx < 0 {
		activeIdx = activeTooltipIdx
	}

	accessibleLabel := label
	if activeIdx >= 0 && activeIdx < n {
		seg := o.Segments[activeIdx]
		resolved := table.lookup(seg.Status)
		segLabel := barSegmentLabel(c, seg, activeIdx)
		accessibleLabel = label + " · " + i18n.Text(c, "statusBarSegmentAccessible", map[string]any{
			"label":  segLabel,
			"status": resolved.status.Label,
		})
		if seg.Description != "" {
			accessibleLabel += " · " + seg.Description
		}
	}
	plot.Label(accessibleLabel).Description(i18n.Text(c, "statusBarInspectHint", nil))

	return barInteractionResult{
		hoverIdx:         hoverIdx,
		focusIdx:         focusIdx,
		activeIdx:        activeIdx,
		activeTooltipIdx: activeTooltipIdx,
		buildAnchorX:     buildAnchorX,
		pointerOver:      pointerOver,
		pointerLocalX:    pointerLocalX,
		pointerLocalY:    pointerLocalY,
	}
}

func paintBarSegments(
	c *ui.Context,
	plot ui.Element,
	local *barLocal,
	rootWatch paintutil.DisabledWatch,
	services ui.Services,
	res barInteractionResult,
	insp *BarInspection,
	n int,
	visualH float32,
	now time.Time,
	tok theme.Tokens,
	disabled, available, reduced, rtl bool,
) {
	filterID := insp.ActiveStatus()
	local.filter.set(filterID, now, reduced)
	activeFilterID := filterID
	if activeFilterID == "" {
		activeFilterID = local.filter.lastFilterID
	}

	dimBackdrop := tok.Surface.Subtle
	dimMix := float32(.74)
	if tok.Mode == theme.AppearanceBlack {
		dimBackdrop = tok.Surface.Canvas
		dimMix = .65
	}
	disabledColor := tok.Disabled.Border
	activeOutline := tok.Text.Primary
	highContrast := tok.HighContrast || tok.Mode == theme.AppearanceBlack
	var pace motion.FramePace
	if !reduced {
		pace = motion.PaceOf(c, motion.CadenceInteractive)
	}

	radius := tok.Radius.Micro
	plot.Draw(func(p *ui.Painter, r ui.Rect) {
		if !paintutil.VisibleOverlap(r, p.Visible()) {
			return
		}
		drawScale := p.Scale()
		if drawScale > 0 {
			local.lastScale = drawScale
		}
		drawGeom := barLayout(drawScale, n, visualH, radius, rtl).Geometry(statuscore.Rect(r))
		local.geom = drawGeom
		if available {
			hoverMismatch := res.pointerOver && drawGeom.At(res.pointerLocalX, res.pointerLocalY) != res.hoverIdx
			anchorMismatch := res.activeTooltipIdx >= 0 && math.Abs(float64(drawGeom.AnchorX(r.W, res.activeTooltipIdx, n, rtl)-res.buildAnchorX)) > 0.25
			if hoverMismatch || anchorMismatch {
				services.Invalidate()
			}
		}
		if drawGeom.Count() == 0 {
			return
		}

		lateDis := rootWatch.Disabled(c)
		effReduced := reduced || lateDis
		paintNow := p.Now()
		colorProg := local.colors.progress(paintNow, effReduced)
		filterAmt := local.filter.value(paintNow, effReduced)
		animating := !effReduced && (colorProg < 1 || local.filter.animating(paintNow, effReduced))

		for i := 0; i < n; i++ {
			box := ui.Rect(drawGeom.Rect(i))
			if !paintutil.VisibleOverlap(box, p.Visible()) {
				continue
			}
			col := local.colors.colorAt(i, colorProg)
			if disabled || lateDis {
				col = col.Mix(disabledColor, .68)
			} else if activeFilterID != "" && filterAmt > 0 && i < len(local.statuses) && local.statuses[i] != activeFilterID {
				col = col.Mix(dimBackdrop, dimMix*filterAmt)
			}

			isActive := !disabled && !lateDis && i == res.activeIdx
			if isActive {
				// Subtle vertical lift within the reserved hit box keeps surrounding
				// layout completely still while emphasizing the inspected period.
				extra := min(float32(2), (r.H-box.H)/2)
				if extra > 0 {
					box.Y -= extra
					box.H += extra * 2
				}
				if activeFilterID != "" && filterAmt > 0 && i < len(local.statuses) && local.statuses[i] != activeFilterID {
					col = local.colors.colorAt(i, colorProg).Mix(dimBackdrop, .28*filterAmt)
				}
			}
			rad := min(drawGeom.Radius, min(box.W/2, box.H/2))
			p.Fill(box, col, rad)

			if isActive && highContrast && box.W >= 3 {
				p.Stroke(box, activeOutline, rad, 1)
			}
			if !disabled && !lateDis && i == res.focusIdx {
				p.FocusRing(box, [4]float32{rad, rad, rad, rad})
			}
		}

		if animating && paintutil.PaintActive(c, r, p.Visible()) && !lateDis {
			motion.RequestFrame(p, pace)
		}
	})
}

func renderBarFooter(
	c *ui.Context,
	local *barLocal,
	table barStatusTable,
	insp *BarInspection,
	tok theme.Tokens,
	o BarOptions,
	disabled bool,
) {
	if o.StartLabel != "" || o.EndLabel != "" {
		c.Key("endpoints")
		ui.Row(c).FillWidth().MinWidth(0).Gap(theme.SpaceInline).Justify(ui.SpaceBetween).AlignItems(ui.Center).Children(func() {
			ui.Text(c, o.StartLabel).FontSize(tok.Typography.Micro).FontFeatures("tnum").TextColor(tok.Text.Tertiary).SingleLine().Ellipsis("…")
			ui.Text(c, o.EndLabel).FontSize(tok.Typography.Micro).FontFeatures("tnum").TextColor(tok.Text.Tertiary).SingleLine().Ellipsis("…")
		})
	}

	if o.ShowLegend {
		var counts map[BarStatusID]int
		if o.ShowCounts {
			if local.counts == nil {
				local.counts = make(map[BarStatusID]int, len(table.list))
			} else {
				clear(local.counts)
			}
			for _, id := range local.statuses {
				local.counts[id]++
			}
			counts = local.counts
		}
		BarLegend(c.Key("legend"), BarLegendOptions{
			Statuses:     o.Statuses,
			Counts:       counts,
			Style:        o.Style,
			ShowCounts:   o.ShowCounts,
			Inspection:   insp,
			Disabled:     disabled,
			ReduceMotion: o.ReduceMotion,
		})
	}
}
