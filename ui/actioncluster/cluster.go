package actioncluster

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/clustercore"
	"github.com/mira-lake/mila-ui/internal/uishared/handlepool"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type (
	clusterMountKey   struct{}
	clusterOverlayKey uint64
	triggerHandleKey  struct{}
	itemHandleKey     struct{}
	itemButtonKey     struct{ id string }
	itemBadgeKey      struct{ id string }
	itemShadowKey     struct{ id string }
)

const (
	clusterEdgeMargin      = float64(theme.SpaceControl)
	clusterHoverPad        = float64(theme.SpaceTight + theme.SpaceMicro)
	shortcutBadgeDiameter  = float32(18)
	bridgeReachMultiplier  = 1.48
	itemSettledShowEpsilon = 0.015
)

func closeCluster(open *bool) {
	if open != nil {
		*open = false
	}
}

// Cluster renders a circular trigger button that expands a floating cluster of
// secondary icon actions with liquid metaball adhesion. Call c.Key(...) before
// Cluster when sibling order can change, and retain open across builds.
//
// When open is nil, Cluster renders nothing and returns a zero Element.
// Expansion floats above surrounding content without shifting layout and closes
// on Escape, outside clicks, anchor loss, or item selection (unless KeepOpen is
// set). When an enabled item is activated with KeepOpen false, *open is set to
// false before Options.OnSelect and then Item.OnAction run; if a callback
// synchronously reopens *open, pending focus return to the trigger is
// cancelled. The returned Element is the trigger button for this build.
func Cluster(c *ui.Context, open *bool, items []Item, o Options) ui.Element {
	if open == nil {
		return ui.Element{}
	}

	trigDiam := o.Size.TriggerDiameter()
	itemDiam := o.Size.ItemDiameter()
	iconSize := o.Size.IconSize()
	openLabel, closeLabel := fallbackLabels(c, o.Label, o.CloseLabel)
	tok := theme.TokensOf(c)
	pal := resolvePalette(c, &tok)

	host := ui.Box(c).Size(trigDiam, trigDiam).Shrink(0)
	mount.Bind(c, host, clusterMountKey{}, open, closeCluster)

	st := ui.Local(host, clusterStateKey{}, func() clusterState { return clusterState{} })
	trigHandle := handlepool.Local(c, host, triggerHandleKey{})

	unavailable := o.Disabled || host.IsDisabled() || c.WindowHidden()
	if unavailable {
		*open = false
		st.clearPending()
	}

	// Track committed visibility: scrolling or hiding the anchor retires the
	// cluster immediately with no lingering retraction over unrelated views.
	inView := host.InView()
	st.wasVisible = st.wasVisible || inView
	anchorLost := st.wasVisible && !inView
	if anchorLost {
		*open = false
		st.clearPending()
		st.resetHover()
	}

	reduceMotion := motion.Reduced(c, o.ReduceMotion)
	hoverEnabled := o.HoverOpen && !unavailable && !anchorLost && c.Preferences().Hover()

	trigger := buildHostTrigger(c, host, st, trigHandle, open, trigDiam, openLabel, closeLabel, &tok, unavailable, hoverEnabled)

	if st.returnFocus && !*open && !unavailable && !anchorLost {
		st.returnFocus = false
		trigHandle.Focus(c)
	}

	// Watch anchor availability while logically open.
	var guard func() bool
	if *open {
		guard = overlay.WatchAnchor(c, host, open, func() {
			st.resetHover()
			st.clearPending()
		})
		if guard == nil {
			*open = false
			anchorLost = true
		}
	}

	// Use visual window-space bounds (including ancestor transforms) for both
	// overlay placement and WatchAnchorLayout tracking so transforms never cause
	// drift or redundant invalidation loops.
	anchorBounds := trigger.Bounds()
	if anchorLost {
		st.lastAnchor = ui.Rect{}
	} else if anchorBounds.W > 0 && anchorBounds.H > 0 {
		st.lastAnchor = anchorBounds
	} else {
		anchorBounds = st.lastAnchor
	}

	now := c.Now()
	instant := reduceMotion || c.Instant() || c.WindowHidden() || !c.WindowActive() || unavailable || anchorLost
	// Closed tracks still establish the starting pose for the next opening.
	// A direct identity match lets resting frames borrow those tracks. Synthetic
	// or changed keys go through the same identity resolution as open frames.
	var prepared []resolvedItem
	itemIDs := st.motion.ItemIDs
	if *open || st.motion.Active() || st.pendingID != "" || !sameRestingItems(items, itemIDs) {
		prepared, itemIDs = prepareItems(items)
	}
	st.syncMotion(*open, itemIDs, instant, now)
	st.stepTo(now)

	overlayActive := !anchorLost && st.motion.Active() && anchorBounds.W > 0 && anchorBounds.H > 0
	if overlayActive {
		overlay.WatchAnchorLayout(c, host, trigger, &anchorBounds)
	}

	if !overlayActive {
		paintRestingHostTrigger(trigger, &tok, pal, iconSize, o.Icon, o.CloseIcon, unavailable)
		return trigger
	}

	// Suppress duplicate host face/shadow while the floating overlay paints the
	// seamless liquid trigger and bridges directly over this slot.
	trigger.NoShadow().Background(ui.Color{}).Border(0, ui.Color{})

	buildLiquidOverlay(c, host, trigger, &tok, overlayBuildParams{
		trigHandle:   trigHandle,
		st:           st,
		open:         open,
		items:        prepared,
		itemIDs:      itemIDs,
		o:            o,
		pal:          pal,
		anchorBounds: anchorBounds,
		trigDiam:     trigDiam,
		itemDiam:     itemDiam,
		iconSize:     iconSize,
		closeLabel:   closeLabel,
		unavailable:  unavailable,
		reduceMotion: reduceMotion,
		hoverEnabled: hoverEnabled,
		guard:        guard,
	})
	return trigger
}

func sameRestingItems(items []Item, ids []string) bool {
	if len(items) != len(ids) {
		return false
	}
	for i := range items {
		if items[i].ID == "" || items[i].ID != ids[i] {
			return false
		}
	}
	return true
}

func buildHostTrigger(
	c *ui.Context,
	host ui.Element,
	st *clusterState,
	trigHandle *ui.Handle,
	open *bool,
	trigDiam float32,
	openLabel, closeLabel string,
	tok *theme.Tokens,
	unavailable, hoverEnabled bool,
) ui.Element {
	var trigger ui.Element
	host.Children(func() {
		curLabel := openLabel
		if *open {
			curLabel = closeLabel
		}

		trigger = ui.ButtonBase(c.Key("trigger")).
			Bind(trigHandle).
			Size(trigDiam, trigDiam).
			Shrink(0).
			Radius(theme.RadiusPill).
			Role(ui.RoleMenuButton).
			HasPopup(ui.PopupMenu).
			Expanded(*open).
			Label(curLabel).
			Description(curLabel).
			Disabled(unavailable)
		if !*open {
			trigger.Tooltip(curLabel)
		}
		tok.ConfigureFocusRing(trigger, false)

		// Register arrow-to-open only while collapsed so expanded navigation keys
		// belong exclusively to the overlay scope.
		if !*open && trigger.Focused() && !unavailable {
			if trigger.Shortcut(0, ui.KeyDown) || trigger.Shortcut(0, ui.KeyUp) {
				*open = true
				st.openedByHover = false
				st.focusFirst = true
			}
		}

		trigger.OnClick(func() {
			if unavailable {
				return
			}
			next := !*open
			*open = next
			st.openedByHover = false
			st.clearPending()
			if next {
				st.focusFirst = false
				st.hoverSuppress = false
			} else {
				st.hoverSuppress = hoverEnabled
			}
		})

		overTrigger := !unavailable && trigger.Hovered()
		st.updateHoverBefore(c, trigger, open, hoverEnabled, overTrigger)
	})
	return trigger
}

func paintRestingHostTrigger(trigger ui.Element, tok *theme.Tokens, pal clusterPalette, iconSize float32, customIcon, closeIcon *ui.SVG, unavailable bool) {
	if !pal.isOLED {
		tok.Shadow.Floating.Apply(trigger)
	} else {
		trigger.NoShadow()
	}
	trigHover := !unavailable && trigger.Hovered()
	trigPress := !unavailable && trigger.Pressed()
	trigBorder := pal.border
	if unavailable {
		trigBorder = tok.Disabled.Border
	}
	colors := pal.triggerPalette
	trigger.Background(pal.surface).Border(pal.borderW, trigBorder).DrawOver(func(p *ui.Painter, r ui.Rect) {
		paintTriggerForeground(p, r, colors, iconSize, 0, customIcon, closeIcon, trigHover, trigPress, unavailable)
	})
}

type overlayBuildParams struct {
	trigHandle   *ui.Handle
	st           *clusterState
	open         *bool
	items        []resolvedItem
	itemIDs      []string
	o            Options
	pal          clusterPalette
	anchorBounds ui.Rect
	trigDiam     float32
	itemDiam     float32
	iconSize     float32
	closeLabel   string
	unavailable  bool
	reduceMotion bool
	hoverEnabled bool
	guard        func() bool
}

func buildLiquidOverlay(c *ui.Context, host, trigger ui.Element, tok *theme.Tokens, cfg overlayBuildParams) {
	winW, winH := c.Size()
	if winW <= 0 {
		winW = cfg.anchorBounds.X + cfg.anchorBounds.W + 160
	}
	if winH <= 0 {
		winH = cfg.anchorBounds.Y + cfg.anchorBounds.H + 160
	}

	trigR := float64(cfg.trigDiam) * 0.5
	itemR := float64(cfg.itemDiam) * 0.5
	anchorCenter := clustercore.Point{
		X: float64(cfg.anchorBounds.X) + float64(cfg.anchorBounds.W)*0.5,
		Y: float64(cfg.anchorBounds.Y) + float64(cfg.anchorBounds.H)*0.5,
	}

	spec := clustercore.LayoutSpec{
		Requested:     cfg.o.Layout.core(),
		Count:         len(cfg.items),
		TriggerRadius: trigR,
		ItemRadius:    itemR,
		Orbit:         float64(cfg.o.Orbit),
		Gap:           cfg.o.Size.defaultGap(),
		AnchorCenter:  anchorCenter,
		ViewportW:     float64(winW),
		ViewportH:     float64(winH),
		EdgeMargin:    clusterEdgeMargin,
	}
	if cfg.st.layoutSpec != spec {
		cfg.st.layout = clustercore.ResolveLayout(spec)
		cfg.st.layoutSpec = spec
	}
	resolved := cfg.st.layout

	st := cfg.st
	isOpen := *cfg.open
	openGen := st.openGen
	isAnimating := st.motion.Animating()
	paintInFlight := isAnimating || !isOpen
	services := c.Services()
	watch := paintutil.BindDisabledWatch(c, host)

	isLine := resolved.Kind.IsLine()
	maxBridgeDist := (trigR + itemR) * bridgeReachMultiplier
	// Ensure bridges detach cleanly before droplets reach their settled rest
	// positions across every size and layout (especially compact straight lines).
	if isLine {
		settledStep := 2*itemR + cfg.o.Size.defaultGap()
		if limit := settledStep * 0.94; limit < maxBridgeDist {
			maxBridgeDist = limit
		}
	} else if resolved.Orbit > 0 {
		if limit := resolved.Orbit * 0.88; limit < maxBridgeDist {
			maxBridgeDist = limit
		}
	}

	dismiss := func(returnFocus bool) {
		if st.openGen != openGen {
			return
		}
		if *cfg.open {
			*cfg.open = false
		}
		st.clearPending()
		st.openedByHover = false
		st.leaveSince = time.Time{}
		if returnFocus {
			st.returnFocus = true
		}
	}

	activateItem := func(idx int) {
		if st.openGen != openGen || idx < 0 || idx >= len(cfg.items) {
			return
		}
		if cfg.guard != nil && !cfg.guard() {
			return
		}
		it := cfg.items[idx].item
		if it.Disabled {
			return
		}
		if !it.KeepOpen {
			*cfg.open = false
			st.openedByHover = false
			st.hoverSuppress = cfg.hoverEnabled
			st.returnFocus = true
		}
		if cfg.o.OnSelect != nil {
			cfg.o.OnSelect(it.ID)
		}
		if it.OnAction != nil {
			it.OnAction()
		}
		// If a host callback synchronously reopened the cluster, cancel any
		// stale focus-return request from the closed transition.
		if *cfg.open {
			st.returnFocus = false
		}
	}

	pointerInside := !cfg.unavailable && trigger.Hovered()
	layer := overlay.Owner(c, clusterOverlayKey(host.ID()))
	layer.Children(func() {
		if isOpen && (!cfg.hoverEnabled || !st.openedByHover) {
			ui.Box(c.Key("backdrop")).Absolute().Fill().OnClick(func() {
				dismiss(false)
			})
		}

		// Shadow backing under settled circles (omitted on OLED Pure Black).
		if !cfg.pal.isOLED {
			trigShadow := ui.Box(c.Key("trig-shadow")).
				Absolute().
				Left(cfg.anchorBounds.X).Top(cfg.anchorBounds.Y).
				Size(cfg.trigDiam, cfg.trigDiam).
				Radius(theme.RadiusPill).
				Background(cfg.pal.surface).
				IgnoreInput(true).
				AccessHidden(true)
			tok.Shadow.Floating.Apply(trigShadow)

			if isOpen && !isAnimating {
				for i, ctr := range resolved.Centers {
					sh := ui.Box(c.Key(itemShadowKey{id: cfg.items[i].key})).
						Absolute().
						Left(float32(ctr.X-itemR)).Top(float32(ctr.Y-itemR)).
						Size(cfg.itemDiam, cfg.itemDiam).
						Radius(theme.RadiusPill).
						Background(cfg.pal.surface).
						IgnoreInput(true).
						AccessHidden(true)
					tok.Shadow.Floating.Apply(sh)
				}
			}
		}

		// Unified metaball liquid canvas.
		paintOverlayCanvas(c, st, cfg, anchorCenter, trigR, itemR, resolved.Offsets, isLine, maxBridgeDist, paintInFlight, watch, services)

		if !isOpen {
			return
		}

		if buildOverlayItems(c, tok, cfg, openGen, isAnimating, resolved.Kind, resolved.Centers, itemR, watch, dismiss, activateItem) {
			pointerInside = true
		}

		if cfg.hoverEnabled && st.openedByHover && !pointerInside {
			if px, py, over := c.Root().PointerPosition(); over {
				trigC := clustercore.Circle{CX: anchorCenter.X, CY: anchorCenter.Y, R: trigR}
				itemCs := ensureCircles(st.paintCircles, len(resolved.Centers))
				for i, ctr := range resolved.Centers {
					itemCs[i] = clustercore.Circle{CX: ctr.X, CY: ctr.Y, R: itemR}
				}
				st.paintCircles = itemCs
				if clustercore.PointNearCluster(float64(px), float64(py), trigC, itemCs, isLine, clusterHoverPad) {
					pointerInside = true
				}
			}
		}
	})

	st.updateHoverAfter(c, cfg.open, cfg.hoverEnabled, pointerInside)
}

func paintOverlayCanvas(
	c *ui.Context,
	st *clusterState,
	cfg overlayBuildParams,
	anchorCenter clustercore.Point,
	trigR, itemR float64,
	offsets []clustercore.Point,
	isLine bool,
	maxBridgeDist float64,
	paintInFlight bool,
	watch paintutil.DisabledWatch,
	services ui.Services,
) {
	var pace motion.FramePace
	if st.motion.Animating() {
		pace = motion.PaceOf(c, motion.CadenceInteractive)
	}
	canvas := ui.Box(c.Key("liquid-canvas")).
		Absolute().Fill().
		IgnoreInput(true).
		AccessHidden(true)
	pal, items, itemIDs := cfg.pal, cfg.items, cfg.itemIDs
	reduced, iconSize := cfg.reduceMotion, cfg.iconSize
	customIcon, closeIcon := cfg.o.Icon, cfg.o.CloseIcon
	canvas.Draw(func(p *ui.Painter, r ui.Rect) {
		clip := p.Visible()
		if !paintutil.VisibleOverlap(r, clip) {
			return
		}
		disabledNow := watch.Disabled(c)
		if disabledNow || reduced || !paintutil.PaintActive(c, r, clip) {
			if st.motion.Animating() {
				st.motion.SnapIDs(st.motion.Open, itemIDs)
				services.Invalidate()
			}
		} else if st.motion.Animating() {
			if st.stepTo(p.Now()) {
				motion.RequestFrame(p, pace)
			} else {
				services.Invalidate()
			}
		}

		n := len(offsets)
		curCircles := ensureCircles(st.paintCircles, n)
		curProg := ensureFloats(st.paintProgress, n)

		trigCircle := clustercore.Circle{CX: anchorCenter.X, CY: anchorCenter.Y, R: trigR}
		for i, off := range offsets {
			prog := 0.0
			if i < len(st.motion.Items) {
				prog = st.motion.Items[i].Value
			}
			curProg[i] = prog
			if prog <= itemSettledShowEpsilon {
				curCircles[i] = clustercore.Circle{CX: anchorCenter.X, CY: anchorCenter.Y, R: 0}
				continue
			}
			radScale := 0.72 + 0.28*min(1.0, prog*1.25)
			curCircles[i] = clustercore.Circle{
				CX: anchorCenter.X + off.X*prog,
				CY: anchorCenter.Y + off.Y*prog,
				R:  itemR * radScale,
			}
		}
		bridges := clustercore.BridgePairsInto(st.paintBridges, trigCircle, curCircles, isLine, maxBridgeDist)
		st.paintCircles = curCircles
		st.paintProgress = curProg
		st.paintBridges = bridges

		paintLiquidCluster(
			p,
			pal,
			trigCircle,
			curCircles,
			curProg,
			bridges,
			items,
			st.motion.Trigger.Value,
			iconSize,
			customIcon,
			closeIcon,
			paintInFlight,
		)
	})
}

func buildOverlayItems(
	c *ui.Context,
	tok *theme.Tokens,
	cfg overlayBuildParams,
	openGen uint64,
	isAnimating bool,
	layoutKind clustercore.Layout,
	centers []clustercore.Point,
	itemR float64,
	watch paintutil.DisabledWatch,
	dismiss func(returnFocus bool),
	activateItem func(idx int),
) bool {
	st := cfg.st
	pal := &cfg.pal
	pointerInside := false

	// Wrap interactive controls in scope so focus-chain Escape overrides native
	// tooltips on focused items, while OverlayShortcut catches Escape elsewhere.
	scope := ui.Box(c.Key("key-scope")).Absolute().Fill().PassThrough()
	scope.OnChange(func() {
		if st.pendingID != "" && st.pendingGen == openGen {
			id := st.pendingID
			st.clearPending()
			if idx := findItemByKey(cfg.items, id); idx >= 0 {
				activateItem(idx)
			}
		}
	})
	if scope.Shortcut(0, ui.KeyEscape) || scope.OverlayShortcut(0, ui.KeyEscape) {
		dismiss(true)
		st.returnFocus = false
		st.hoverSuppress = cfg.hoverEnabled
		cfg.trigHandle.Focus(c)
		return false
	}

	scope.Children(func() {
		closeBtn := ui.ButtonBase(c.Key("overlay-trigger")).
			Absolute().
			Left(cfg.anchorBounds.X).Top(cfg.anchorBounds.Y).
			Size(cfg.trigDiam, cfg.trigDiam).
			Radius(theme.RadiusPill).
			Role(ui.RoleMenuButton).
			Expanded(true).
			Label(cfg.closeLabel).
			Description(cfg.closeLabel)
		if st.suppressCloseTip && !closeBtn.Hovered() && !closeBtn.Focused() {
			st.suppressCloseTip = false
		}
		if !st.suppressCloseTip {
			attachClusterTooltip(c, closeBtn, cfg.closeLabel, layoutKind, true)
		}
		tok.ConfigureFocusRing(closeBtn, false)
		closeBtn.OnClick(func() {
			dismiss(true)
			st.hoverSuppress = cfg.hoverEnabled
		})
		if closeBtn.Hovered() {
			pointerInside = true
		}
		if !isAnimating {
			closeHover := closeBtn.Hovered()
			closePress := closeBtn.Pressed()
			colors, iconSize := cfg.pal.triggerPalette, cfg.iconSize
			customIcon, closeIcon := cfg.o.Icon, cfg.o.CloseIcon
			closeBtn.DrawOver(func(p *ui.Painter, r ui.Rect) {
				paintTriggerForeground(p, r, colors, iconSize, 1, customIcon, closeIcon, closeHover, closePress, false)
			})
		}

		// Per-button handles are leased directly to each button element so
		// shrinking or removing items immediately returns unused handles to the pool.
		itemHandles := make([]*ui.Handle, len(cfg.items))
		focusedIdx := -1

		for i, ri := range cfg.items {
			idx := i
			item := ri.item
			ctr := centers[idx]

			role := ui.RoleMenuItem
			if item.KeepOpen || item.Active {
				role = ui.RoleMenuItemCheckBox
			}

			left := float32(ctr.X - itemR)
			top := float32(ctr.Y - itemR)
			btn := ui.ButtonBase(c.Key(itemButtonKey{id: ri.key})).
				Absolute().
				Left(left).Top(top).
				Size(cfg.itemDiam, cfg.itemDiam).
				Radius(theme.RadiusPill).
				Role(role).
				Label(item.Label).
				Description(item.Label).
				Disabled(item.Disabled)
			attachClusterTooltip(c, btn, item.Label, layoutKind, false)
			h := handlepool.Local(c, btn, itemHandleKey{})
			btn.Bind(h)
			itemHandles[idx] = h
			if btn.Focused() {
				focusedIdx = idx
			}
			if role == ui.RoleMenuItemCheckBox {
				btn.Checked(item.Active)
			}
			tok.ConfigureFocusRing(btn, false)

			if !item.Disabled {
				btn.OnClick(func() {
					activateItem(idx)
				})
				if ri.hasShortcut && !c.FocusTakesText() && (scope.Shortcut(0, ri.shortcutKey) || scope.OverlayShortcut(0, ri.shortcutKey)) {
					st.pendingID = ri.key
					st.pendingGen = openGen
					scope.SetChanged()
				}
			}

			if btn.Hovered() {
				pointerInside = true
			}

			if !isAnimating {
				hovered := !item.Disabled && btn.Hovered()
				pressed := !item.Disabled && btn.Pressed()
				pulseAllowed := item.Pulse && item.Status != StatusNone && !cfg.reduceMotion && !item.Disabled
				var pulsePace motion.FramePace
				if pulseAllowed {
					pulsePace = motion.PaceOf(c, motion.CadenceAmbient)
				}
				iconSize := cfg.iconSize
				btn.DrawOver(func(p *ui.Painter, r ui.Rect) {
					var phase float32
					pulsing := false
					if pulseAllowed && !watch.Disabled(c) {
						phase, pulsing = pulsePhaseAt(c, p, r)
						if pulsing {
							motion.RequestFrame(p, pulsePace)
						}
					}
					paintSettledItemForeground(p, r, *pal, item, iconSize, hovered, pressed, pulsing, phase)
				})

				if ri.hasShortcut {
					badgeX := left + cfg.itemDiam - shortcutBadgeDiameter*0.72
					badgeY := top - shortcutBadgeDiameter*0.24
					badge := ui.Box(c.Key(itemBadgeKey{id: ri.key})).
						Absolute().
						Left(badgeX).Top(badgeY).
						Size(shortcutBadgeDiameter, shortcutBadgeDiameter).
						Center().
						Radius(theme.RadiusPill).
						Background(cfg.pal.badgeBg).
						Border(theme.BorderWidthBase, cfg.pal.badgeBorder).
						IgnoreInput(true).
						AccessHidden(true)
					badge.Children(func() {
						txt := tok.Typography.Apply(ui.Text(c, ri.badgeText), theme.TextMono).FontWeight(600).SingleLine()
						txt.TextColor(cfg.pal.badgeText)
					})
				}
			}
		}

		if st.focusFirst {
			st.focusFirst = false
			if idx := firstEnabledIndex(cfg.items); idx >= 0 {
				itemHandles[idx].Focus(c)
			}
		}

		clusterHasFocus := focusedIdx >= 0 || closeBtn.Focused() || cfg.trigHandle.Focused(c)
		if clusterHasFocus {
			moveFocus := func(nextIdx int) {
				if nextIdx >= 0 && nextIdx < len(itemHandles) {
					itemHandles[nextIdx].Focus(c)
				}
			}
			if scope.Shortcut(0, ui.KeyRight) || scope.Shortcut(0, ui.KeyDown) ||
				scope.OverlayShortcut(0, ui.KeyRight) || scope.OverlayShortcut(0, ui.KeyDown) {
				moveFocus(stepEnabledIndex(cfg.items, focusedIdx, +1))
			} else if scope.Shortcut(0, ui.KeyLeft) || scope.Shortcut(0, ui.KeyUp) ||
				scope.OverlayShortcut(0, ui.KeyLeft) || scope.OverlayShortcut(0, ui.KeyUp) {
				moveFocus(stepEnabledIndex(cfg.items, focusedIdx, -1))
			} else if scope.Shortcut(0, ui.KeyHome) || scope.OverlayShortcut(0, ui.KeyHome) {
				moveFocus(firstEnabledIndex(cfg.items))
			} else if scope.Shortcut(0, ui.KeyEnd) || scope.OverlayShortcut(0, ui.KeyEnd) {
				moveFocus(lastEnabledIndex(cfg.items))
			}
		}
	})

	return pointerInside
}

func attachClusterTooltip(c *ui.Context, anchor ui.Element, label string, kind clustercore.Layout, isTrigger bool) {
	if label == "" {
		return
	}
	t := c.Theme()
	tok := theme.TokensOf(c)
	fill, text := tok.Surface.Inverse, tok.Text.OnInverse
	primary, fallback := ui.AnchorTop, ui.AnchorBottom
	var margin [4]float32
	switch kind {
	case clustercore.LayoutLineUp, clustercore.LayoutLineDown:
		// Keep tooltips beside vertical rails so adjacent items are never covered.
		primary, fallback = ui.AnchorStart, ui.AnchorEnd
		margin = [4]float32{0, t.Space(1.5), 0, t.Space(1.5)}
	case clustercore.LayoutLineLeft, clustercore.LayoutLineRight:
		primary, fallback = ui.AnchorTop, ui.AnchorBottom
		margin = [4]float32{t.Space(1.5), 0, t.Space(1.5), 0}
	default:
		if isTrigger && (kind == clustercore.LayoutFanUp || kind == clustercore.LayoutCornerTopLeft || kind == clustercore.LayoutCornerTopRight) {
			primary, fallback = ui.AnchorBottom, ui.AnchorStart
		}
		margin = [4]float32{t.Space(1.5), 0, t.Space(1.5), 0}
	}
	ui.TooltipBase(c, anchor, func(tip ui.Element) {
		tip.MaxWidth(t.Space(80)).Padding(t.Space(1.25), t.Space(2)).Radius(t.Space(1.25)).
			Background(fill).TextColor(text).FontSize(t.FontSize - 1)
		if tok.Mode == theme.AppearanceBlack {
			tip.Border(theme.BorderWidthBase, tok.Border.Control)
		} else {
			tok.Shadow.Card.Apply(tip)
		}
		tip.Children(func() { ui.Text(c, label) })
		tip.AttachTo(anchor, primary, fallback).Margin(margin[0], margin[1], margin[2], margin[3])
	})
}

func ensureCircles(buf []clustercore.Circle, n int) []clustercore.Circle {
	if cap(buf) < n {
		return make([]clustercore.Circle, n)
	}
	return buf[:n]
}

func ensureFloats(buf []float64, n int) []float64 {
	if cap(buf) < n {
		return make([]float64, n)
	}
	return buf[:n]
}
