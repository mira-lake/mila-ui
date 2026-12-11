package actioncluster

import (
	"slices"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/clustercore"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type clusterOverlayKey uint64

const (
	clusterEdgeMargin      = float64(theme.SpaceControl)
	clusterHoverPad        = float64(theme.SpaceTight + theme.SpaceMicro)
	shortcutBadgeDiameter  = float32(18)
	bridgeReachMultiplier  = 1.48
	itemSettledShowEpsilon = 0.015
)

type preparedItems struct {
	items []resolvedItem
	ids   []string
	index map[string]int
}

func (p *preparedItems) lookup(key string) (int, resolvedItem, bool) {
	if i, ok := p.index[key]; ok && i >= 0 && i < len(p.items) {
		return i, p.items[i], true
	}
	return -1, resolvedItem{key: key}, false
}

type clusterLifecycleSnap struct {
	open       bool
	rev        uint64
	reduced    bool
	winHidden  bool
	winActive  bool
	ownDis     bool
	inView     bool
	bounds     ui.Rect
	hoverOpen  bool
	hoverInput bool
}

type clusterLayoutSnap struct {
	resolved      clustercore.ResolvedLayout
	anchorCenter  clustercore.Point
	trigDiam      float32
	itemDiam      float32
	iconSize      float32
	trigR         float64
	itemR         float64
	isLine        bool
	maxBridgeDist float64
}

// Cluster renders a circular trigger button that expands a floating cluster of
// secondary icon actions with liquid metaball adhesion.
//
// When open is nil, Cluster renders nothing and returns a zero Element.
// Expansion floats above surrounding content without shifting layout and closes
// on Escape, outside clicks, anchor loss, or item selection (unless KeepOpen is
// set). When an enabled item is activated with KeepOpen false, open is set to
// false before Options.OnSelect and then Item.OnAction run; if a callback
// synchronously reopens open, pending focus return to the trigger is cancelled.
// The returned Element is the trigger button; its Draw, DrawOver, OnHover,
// OnPointer, and ObserveInput slots remain available to the caller.
func Cluster[V ui.ListValue[Item]](open *ui.Signal[bool], items V, o Options) ui.Element {
	if open == nil {
		return ui.Element{}
	}

	c := ui.Current()
	itemsFn := normalizeItems(items)
	baseTokens := theme.TokensOf()
	winHidden := c.WindowHidden()
	winActive := c.WindowActive()
	winSize := c.Size()

	st := &clusterState{}
	alive := true

	mountTheme := ui.Untrack(func() *ui.Theme { return c.Theme() })
	overrideTheme := ui.NewSignal[*ui.Theme](nil)
	tokens := ui.NewMemo(func() *theme.Tokens {
		if nt := overrideTheme.Get(); nt != nil {
			return theme.TokensPtrFor(nt)
		}
		base := baseTokens.Get()
		if curWin := c.Theme(); curWin != nil && curWin != mountTheme && (base == nil || base.Native == nil || *curWin != *base.Native) {
			return theme.TokensPtrFor(curWin)
		}
		return base
	})
	palette := ui.NewMemo(func() clusterPalette {
		return resolvePalette(tokens.Get(), c.Preferences().HighContrast)
	})

	sizeMemo := ui.NewMemo(o.size)
	ownDisabled := ui.NewMemo(o.disabled)
	ancestorDisabled := ui.NewSignal(false)
	ownUnavailable := ui.NewMemo(func() bool {
		return ownDisabled.Get() || winHidden.Get()
	})
	unavailableMemo := ui.NewMemo(func() bool {
		return ownUnavailable.Get() || ancestorDisabled.Get()
	})
	reduceMotionMemo := motion.Reduced(o.reduceMotion)
	interactivePace := motion.PaceOf(motion.CadenceInteractive)
	ambientPace := motion.PaceOf(motion.CadenceAmbient)

	openLabelFn := func() string {
		lbl, _ := fallbackLabels(c, o.label(), o.closeLabel())
		return lbl
	}
	closeLabelFn := func() string {
		_, cls := fallbackLabels(c, o.label(), o.closeLabel())
		return cls
	}
	curTriggerLabel := func() string {
		if open.Get() {
			return closeLabelFn()
		}
		return openLabelFn()
	}

	var itemsRev uint64
	var latestPrepared preparedItems
	preparedRev := ui.NewMemo(func() uint64 {
		ri, ids, idx := prepareItems(itemsFn())
		latestPrepared = preparedItems{items: ri, ids: ids, index: idx}
		itemsRev++
		return itemsRev
	})

	hostHoveredSig := ui.NewSignal(false)
	trigPressedSig := ui.NewSignal(false)
	anchorBoundsSig := ui.NewSignal(ui.Rect{})
	overlayActiveSig := ui.NewSignal(false)
	animatingSig := ui.NewSignal(false)
	openedByHoverSig := ui.NewSignal(false)

	var guard func() bool
	var host, trigger, probeFocus, closeBtn, restingFace, liquidCanvas ui.Element
	itemButtons := make(map[string]ui.Element)
	var trigPointerPressed bool
	var trigReleaseSeen bool

	hoverEnabledNow := func() bool {
		if !o.hoverOpen() || ownUnavailable.Peek() || st.paintDisabled || ancestorDisabled.Peek() {
			return false
		}
		if st.wasVisible && host.Valid() && !host.InView(ui.InViewOptions{}).Peek() {
			return false
		}
		return ui.Untrack(c.Preferences).Hover()
	}

	effectiveDisabledNow := func() bool {
		return ownUnavailable.Peek() || st.paintDisabled || ancestorDisabled.Peek()
	}

	armHoverSuppress := func() {
		if !hoverEnabledNow() {
			st.hoverSuppress = false
			return
		}
		if !st.hostHovered && !st.closeBtnHovered {
			st.hoverSuppress = false
			return
		}
		st.hoverSuppress = true
	}

	var syncHoverLeave func()
	syncHoverLeave = func() {
		if !alive || !open.Peek() || !st.openedByHover || !hoverEnabledNow() {
			st.leaveGrace.Reset()
			return
		}
		if st.pointerInsideCluster() {
			st.leaveGrace.Reset()
			return
		}
		st.leaveGrace.Start(overlay.HoverPanelCloseDelay, func() {
			if !alive || !open.Peek() || !st.openedByHover {
				return
			}
			if st.pointerInsideCluster() {
				return
			}
			st.openedByHover = false
			openedByHoverSig.Set(false)
			st.leaveGrace.Reset()
			open.Set(false)
		})
	}

	startHoverDwell := func() {
		if !alive || !hoverEnabledNow() || st.hoverSuppress || open.Peek() || !st.hostHovered {
			st.hoverDwell.Reset()
			return
		}
		delay := overlay.HoverDelayFor(ui.Untrack(func() *ui.Theme { return c.Theme() }).TooltipDelay, overlay.HoverOpenDelay, overlay.HoverOpenFloor)
		st.hoverDwell.StartOnWith(host, delay, overlay.HoverDwellOptions{Disabled: unavailableMemo}, func() {
			if !alive || !hoverEnabledNow() || st.hoverSuppress || open.Peek() || !st.hostHovered {
				return
			}
			st.openedByHover = true
			openedByHoverSig.Set(true)
			st.leaveGrace.Reset()
			open.Set(true)
		})
	}

	focusItemAt := func(idx int) {
		items := latestPrepared.items
		if idx < 0 || idx >= len(items) {
			return
		}
		if btn, ok := itemButtons[items[idx].key]; ok && btn.Valid() {
			btn.Focus()
		}
	}

	focusedItemIndex := func() int {
		for i, ri := range latestPrepared.items {
			if btn, ok := itemButtons[ri.key]; ok && btn.Valid() && ui.Untrack(btn.Focused) {
				return i
			}
		}
		return -1
	}

	dismiss := func(returnFocus bool) {
		st.leaveGrace.Reset()
		st.openedByHover = false
		openedByHoverSig.Set(false)
		if open.Peek() {
			open.Set(false)
		}
		if returnFocus && trigger.Valid() {
			st.returnFocus = true
		}
	}

	// hostAvailableNow synchronously verifies that host and every ancestor are
	// enabled, shown, and not inert before executing floating-layer activations,
	// even if an ancestor became disabled earlier in the same turn before paint.
	hostAvailableNow := func(keepOpen bool, targetBtn ui.Element) bool {
		if !alive || !host.Valid() || !trigger.Valid() || effectiveDisabledNow() {
			return false
		}
		if guard != nil && !guard() {
			return false
		}
		if ui.Untrack(trigger.Focused) {
			return true
		}
		var restoreFocus ui.Element
		if closeBtn.Valid() && ui.Untrack(closeBtn.Focused) {
			restoreFocus = closeBtn
		} else {
			for _, btn := range itemButtons {
				if btn.Valid() && ui.Untrack(btn.Focused) {
					restoreFocus = btn
					break
				}
			}
		}
		if !keepOpen && !restoreFocus.Valid() {
			trigger.Focus(ui.FocusOptions{PreventScroll: true})
			if !ui.Untrack(trigger.Focused) {
				st.paintDisabled = true
				if open.Peek() {
					open.Set(false)
				}
				return false
			}
			return true
		}
		if probeFocus.Valid() {
			probeFocus.Focus(ui.FocusOptions{PreventScroll: true})
			ok := ui.Untrack(probeFocus.Focused)
			switch {
			case restoreFocus.Valid():
				restoreFocus.Focus(ui.FocusOptions{PreventScroll: true})
			case ok && keepOpen && targetBtn.Valid():
				targetBtn.Focus(ui.FocusOptions{PreventScroll: true})
			case ok && trigger.Valid():
				trigger.Focus(ui.FocusOptions{PreventScroll: true})
			}
			if !ok {
				st.paintDisabled = true
				if open.Peek() {
					open.Set(false)
				}
				return false
			}
		}
		return true
	}

	activateItemByKey := func(key string) {
		_, ri, ok := latestPrepared.lookup(key)
		if !ok {
			return
		}
		it := ri.item
		if it.Disabled {
			return
		}
		if !hostAvailableNow(it.KeepOpen, itemButtons[key]) {
			return
		}
		if !it.KeepOpen {
			st.openedByHover = false
			openedByHoverSig.Set(false)
			st.leaveGrace.Reset()
			armHoverSuppress()
			st.returnFocus = true
			open.Set(false)
		}
		if o.OnSelect != nil {
			o.OnSelect(it.ID)
		}
		if it.OnAction != nil {
			it.OnAction()
		}
		// If a host callback synchronously reopened the cluster, cancel any
		// stale focus-return request from the closed transition.
		if open.Peek() {
			st.returnFocus = false
		}
	}

	host = ui.Box().Style(
		s.Shrink(0),
		s.Position(s.Relative),
		s.Width(func() s.Length { return s.Px(sizeMemo.Get().TriggerDiameter()) }),
		s.Height(func() s.Length { return s.Px(sizeMemo.Get().TriggerDiameter()) }),
	)
	overlay.BindAnchorLifecycle(host)

	host.OnHover(func(in bool) {
		if !alive {
			return
		}
		st.hostHovered = in
		hostHoveredSig.Set(in)
		if !in {
			if trigPressedSig.Peek() {
				trigPressedSig.Set(false)
			}
			st.hoverSuppress = false
			st.hoverDwell.Reset()
			syncHoverLeave()
			return
		}
		if open.Peek() {
			st.leaveGrace.Reset()
			return
		}
		startHoverDwell()
	})

	host.ObserveInput(func(ev ui.InputEvent) {
		if !alive {
			return
		}
		switch ev.Kind {
		case ui.InputPointerDown:
			if ev.Button == 0 && !ownUnavailable.Peek() {
				trigPointerPressed = true
				trigReleaseSeen = false
				trigPressedSig.Set(true)
			}
		case ui.InputPointerUp:
			if ev.Button == 0 {
				if trigPointerPressed && !ev.Canceled {
					trigReleaseSeen = true
				}
				if trigPressedSig.Peek() {
					trigPressedSig.Set(false)
				}
			}
		}
	})

	host.Children(func() {
		trigger = ui.ButtonBase().
			Style(
				s.Shrink(0),
				s.Position(s.Relative),
				s.Width(func() s.Length { return s.Px(sizeMemo.Get().TriggerDiameter()) }),
				s.Height(func() s.Length { return s.Px(sizeMemo.Get().TriggerDiameter()) }),
				s.Radius(theme.RadiusPill),
				s.Background(func() s.Color {
					if overlayActiveSig.Get() {
						return s.Transparent
					}
					return palette.Get().surface
				}),
				s.BorderWidth(func() float32 {
					if overlayActiveSig.Get() {
						return 0
					}
					return palette.Get().borderW
				}),
				s.BorderColor(func() s.Color {
					if overlayActiveSig.Get() {
						return s.Transparent
					}
					if unavailableMemo.Get() {
						return tokens.Get().Disabled.Border
					}
					return palette.Get().border
				}),
				s.Shadow(func() []s.BoxShadow {
					if overlayActiveSig.Get() || palette.Get().suppressShadows {
						return nil
					}
					return []s.BoxShadow{tokens.Get().Shadow.Floating.BoxShadow()}
				}),
			).
			Role(ui.RoleMenuButton).
			HasPopup(ui.PopupMenu).
			Expanded(open).
			Label(curTriggerLabel).
			Disabled(ownUnavailable)

		ui.Watch(tokens.Get, func(tok, _ *theme.Tokens) {
			if alive && trigger.Valid() && tok != nil {
				tok.ConfigureFocusRing(trigger, false)
			}
		})

		attachClusterTooltip(trigger, func() string {
			if open.Get() {
				return ""
			}
			return openLabelFn()
		}, tokens)

		trigger.OnKey(func(k ui.KeyEvent) bool {
			trigPointerPressed = false
			trigReleaseSeen = false
			if k.Mods != 0 || effectiveDisabledNow() {
				return false
			}
			if !open.Peek() {
				if k.Key == ui.KeyDown || k.Key == ui.KeyUp {
					st.openedByHover = false
					openedByHoverSig.Set(false)
					st.focusFirst = true
					open.Set(true)
					return true
				}
				return false
			}
			switch k.Key {
			case ui.KeyEscape:
				dismiss(true)
				st.returnFocus = false
				armHoverSuppress()
				trigger.Focus()
				return true
			case ui.KeyDown, ui.KeyRight, ui.KeyHome:
				focusItemAt(firstEnabledIndex(latestPrepared.items))
				return true
			case ui.KeyUp, ui.KeyLeft, ui.KeyEnd:
				focusItemAt(lastEnabledIndex(latestPrepared.items))
				return true
			}
			return false
		})

		trigger.OnPointer(func(ev ui.PointerEvent) {
			if !alive || ev.Button != 0 {
				return
			}
			switch ev.Kind {
			case ui.PointerPress:
				trigPointerPressed = true
				trigReleaseSeen = false
			case ui.PointerRelease:
				if trigPressedSig.Peek() {
					trigPressedSig.Set(false)
				}
				c.Post(func() {
					trigPointerPressed = false
					trigReleaseSeen = false
				})
			case ui.PointerCancel:
				trigPointerPressed = false
				trigReleaseSeen = false
				if trigPressedSig.Peek() {
					trigPressedSig.Set(false)
				}
			}
		})

		trigger.OnClick(func() {
			wasPointer := trigPointerPressed
			releaseOK := trigReleaseSeen
			trigPointerPressed = false
			trigReleaseSeen = false
			if wasPointer && !releaseOK {
				return
			}
			if ownUnavailable.Peek() {
				return
			}
			if !(wasPointer && releaseOK) && !ui.Untrack(trigger.Focused) && effectiveDisabledNow() {
				return
			}
			next := !open.Peek()
			st.openedByHover = false
			openedByHoverSig.Set(false)
			st.leaveGrace.Reset()
			st.hoverDwell.Reset()
			if next {
				st.focusFirst = false
				st.hoverSuppress = false
			} else {
				armHoverSuppress()
			}
			open.Set(next)
		})

		// Internal resting trigger foreground keeps trigger's Draw/DrawOver
		// slots untouched for callers.
		trigger.Children(func() {
			restingFace = ui.Box().
				Style(s.Position(s.Absolute), s.Insets(0)).
				PassThrough(true).
				IgnoreInput(true).
				AccessHidden(true).
				DimDisabled(false).
				Hidden(overlayActiveSig)
			restingFace.DrawOver(func(p *ui.Painter, r ui.Rect) {
				if overlayActiveSig.Peek() {
					return
				}
				pal := palette.Peek()
				unavail := unavailableMemo.Peek() || p.Disabled()
				hov := !unavail && hostHoveredSig.Peek()
				prs := !unavail && trigPressedSig.Peek()
				paintTriggerForeground(p, r, pal.triggerPalette, sizeMemo.Peek().IconSize(), 0, o.Icon, o.CloseIcon, hov, prs, unavail)
			})
		})

		// Repaint resting face when palette, size, hover, press, or disabled state changes.
		ui.Watch(func() [4]any {
			return [4]any{
				palette.Get(),
				sizeMemo.Get(),
				hostHoveredSig.Get(),
				[2]bool{trigPressedSig.Get(), unavailableMemo.Get()},
			}
		}, func(_, _ [4]any) {
			if alive && restingFace.Valid() && !overlayActiveSig.Peek() {
				restingFace.Repaint()
			}
		})

		// Non-tabbable internal focus sentinel inside host lets floating-layer
		// activations verify live ancestor availability synchronously before paint.
		// PassThrough keeps it out of pointer hit-testing without marking it inert.
		probeFocus = ui.Box().
			Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Width(0), s.Height(0)).
			Focusable().
			TabStop(false).
			PassThrough(true).
			AccessHidden(true).
			DimDisabled(false)

		// Inert 1x1 host probe observes ancestor Disabled, dynamic ui.Themed
		// overrides, and visual window bounds without touching trigger's slots.
		probe := ui.Box().
			Style(s.Position(s.Absolute), s.Left(0), s.Top(0), s.Width(1), s.Height(1)).
			PassThrough(true).
			IgnoreInput(true).
			AccessHidden(true).
			DimDisabled(false)
		probe.Draw(func(p *ui.Painter, _ ui.Rect) {
			if !alive {
				return
			}
			ancDis := p.Disabled() && !ownUnavailable.Peek()
			st.paintDisabled = p.Disabled()
			if ancDis != ancestorDisabled.Peek() {
				c.Post(func() {
					if alive {
						ancestorDisabled.Set(ancDis)
					}
				})
			}
			if b := trigger.Bounds(); b.W > 0 && b.H > 0 && b != anchorBoundsSig.Peek() {
				c.Post(func() {
					if alive {
						anchorBoundsSig.Set(b)
					}
				})
			}
			base := baseTokens.Peek()
			winTheme := ui.Untrack(func() *ui.Theme { return c.Theme() })
			nt := p.Theme()
			if nt != nil && (winTheme == nil || *nt != *winTheme) && (base == nil || base.Native == nil || *nt != *base.Native) {
				if prev := overrideTheme.Peek(); prev == nil || *prev != *nt {
					cp := *nt
					c.Post(func() {
						if alive {
							overrideTheme.Set(&cp)
						}
					})
				}
			} else if overrideTheme.Peek() != nil {
				c.Post(func() {
					if alive {
						overrideTheme.Set(nil)
					}
				})
			}
		})
	})

	hostInView := host.InView(ui.InViewOptions{})
	triggerSize := trigger.Size()

	// Synchronize visual anchor bounds on layout and viewport resize without
	// leaving extra pending frames.
	ui.Watch(func() [2]ui.Size {
		return [2]ui.Size{triggerSize.Get(), winSize.Get()}
	}, func(_, _ [2]ui.Size) {
		if !alive || !trigger.Valid() {
			return
		}
		if b := trigger.Bounds(); b.W > 0 && b.H > 0 && b != anchorBoundsSig.Peek() {
			anchorBoundsSig.Set(b)
		}
	})

	// Watch anchor availability only while logically open so reopening after a
	// late ancestor re-enable starts from a fresh paint probe.
	ui.Show(open.Get, func() {
		g := overlay.WatchAnchorWith(host, overlay.WatchAnchorOptions{
			Open:     open,
			Disabled: ownUnavailable,
			Discard: func() {
				if !alive {
					return
				}
				st.resetHover()
				openedByHoverSig.Set(false)
				st.returnFocus = false
				st.motion.SnapIDs(false, latestPrepared.ids)
				animatingSig.Set(false)
				overlayActiveSig.Set(false)
			},
		})
		guard = g
		ui.OnCleanup(func() {
			guard = nil
		})
	})

	// Central lifecycle and motion state synchronization.
	ui.Watch(func() clusterLifecycleSnap {
		return clusterLifecycleSnap{
			open:       open.Get(),
			rev:        preparedRev.Get(),
			reduced:    reduceMotionMemo.Get(),
			winHidden:  winHidden.Get(),
			winActive:  winActive.Get(),
			ownDis:     ownDisabled.Get(),
			inView:     hostInView.Get(),
			bounds:     anchorBoundsSig.Get(),
			hoverOpen:  o.hoverOpen(),
			hoverInput: c.Preferences().Hover(),
		}
	}, func(next, prev clusterLifecycleSnap) {
		if !alive {
			return
		}
		st.wasVisible = st.wasVisible || next.inView
		anchorLost := st.wasVisible && !next.inView
		unavail := next.ownDis || next.winHidden
		isOpen := next.open

		if (unavail || anchorLost) && isOpen {
			st.resetHover()
			openedByHoverSig.Set(false)
			st.returnFocus = false
			open.Set(false)
			isOpen = false
		}
		if anchorLost {
			st.lastAnchor = ui.Rect{}
		} else if next.bounds.W > 0 && next.bounds.H > 0 {
			st.lastAnchor = next.bounds
		}
		if !next.hoverOpen || !next.hoverInput || unavail || anchorLost {
			st.resetHover()
			st.hoverSuppress = false
			openedByHoverSig.Set(false)
		}
		if st.returnFocus && !isOpen && !unavail && !anchorLost {
			st.returnFocus = false
			if trigger.Valid() {
				trigger.Focus()
			}
		}

		anchorBounds := next.bounds
		if anchorLost {
			anchorBounds = ui.Rect{}
		} else if anchorBounds.W <= 0 || anchorBounds.H <= 0 {
			anchorBounds = st.lastAnchor
		}

		instant := next.reduced || next.winHidden || !next.winActive || unavail || anchorLost
		st.syncMotion(isOpen, latestPrepared.ids, instant, c.Now())
		st.stepTo(c.Now())

		active := !anchorLost && st.motion.Active() && anchorBounds.W > 0 && anchorBounds.H > 0
		animating := active && st.motion.Animating()
		overlayActiveSig.Set(active)
		animatingSig.Set(animating)
		if active && liquidCanvas.Valid() {
			liquidCanvas.Repaint()
		}
		if isOpen && st.focusFirst && !unavail && !anchorLost {
			c.Post(func() {
				if alive && st.focusFirst && open.Peek() {
					st.focusFirst = false
					focusItemAt(firstEnabledIndex(latestPrepared.items))
				}
			})
		}
	})

	layoutMemo := ui.NewMemoFunc(func() clusterLayoutSnap {
		_ = preparedRev.Get()
		items := latestPrepared.items
		sz := sizeMemo.Get()
		trigDiam := sz.TriggerDiameter()
		itemDiam := sz.ItemDiameter()
		iconSize := sz.IconSize()
		trigR := float64(trigDiam) * 0.5
		itemR := float64(itemDiam) * 0.5

		bounds := anchorBoundsSig.Get()
		if bounds.W <= 0 || bounds.H <= 0 {
			bounds = st.lastAnchor
		}
		ws := winSize.Get()
		winW, winH := ws.Width, ws.Height
		if winW <= 0 {
			winW = bounds.X + bounds.W + 160
		}
		if winH <= 0 {
			winH = bounds.Y + bounds.H + 160
		}

		anchorCenter := clustercore.Point{
			X: float64(bounds.X) + float64(bounds.W)*0.5,
			Y: float64(bounds.Y) + float64(bounds.H)*0.5,
		}
		spec := clustercore.LayoutSpec{
			Requested:     o.layout().core(),
			Count:         len(items),
			TriggerRadius: trigR,
			ItemRadius:    itemR,
			Orbit:         float64(o.orbit()),
			Gap:           sz.defaultGap(),
			AnchorCenter:  anchorCenter,
			ViewportW:     float64(winW),
			ViewportH:     float64(winH),
			EdgeMargin:    clusterEdgeMargin,
		}
		if st.layoutSpec != spec {
			st.layout = clustercore.ResolveLayout(spec)
			st.layoutSpec = spec
		}
		resolved := st.layout
		isLine := resolved.Kind.IsLine()
		maxBridgeDist := (trigR + itemR) * bridgeReachMultiplier
		// Ensure bridges detach cleanly before droplets reach their settled rest
		// positions across every size and layout (especially compact straight lines).
		if isLine {
			settledStep := 2*itemR + sz.defaultGap()
			if limit := settledStep * 0.94; limit < maxBridgeDist {
				maxBridgeDist = limit
			}
		} else if resolved.Orbit > 0 {
			if limit := resolved.Orbit * 0.88; limit < maxBridgeDist {
				maxBridgeDist = limit
			}
		}
		st.updateCorridor(anchorCenter, trigR, itemR, resolved.Centers, isLine)
		return clusterLayoutSnap{
			resolved:      resolved,
			anchorCenter:  anchorCenter,
			trigDiam:      trigDiam,
			itemDiam:      itemDiam,
			iconSize:      iconSize,
			trigR:         trigR,
			itemR:         itemR,
			isLine:        isLine,
			maxBridgeDist: maxBridgeDist,
		}
	}, func(a, b clusterLayoutSnap) bool {
		return a.anchorCenter == b.anchorCenter &&
			a.trigDiam == b.trigDiam &&
			a.itemDiam == b.itemDiam &&
			a.iconSize == b.iconSize &&
			a.isLine == b.isLine &&
			a.maxBridgeDist == b.maxBridgeDist &&
			a.resolved.Kind == b.resolved.Kind &&
			a.resolved.Orbit == b.resolved.Orbit &&
			slices.Equal(a.resolved.Centers, b.resolved.Centers)
	})

	syncSettledState := func() {
		if !alive {
			return
		}
		if !st.motion.Animating() {
			if animatingSig.Peek() {
				animatingSig.Set(false)
			}
			if !open.Peek() && !st.motion.Active() && overlayActiveSig.Peek() {
				overlayActiveSig.Set(false)
			}
		}
	}

	// Floating liquid overlay layer.
	ui.Show(overlayActiveSig.Get, func() {
		overlay.Owner(clusterOverlayKey(host.ID()), func(_ ui.Element) {
			// Outside-click backdrop for explicit click/keyboard expansion.
			ui.Show(func() bool {
				return open.Get() && !(o.hoverOpen() && openedByHoverSig.Get())
			}, func() {
				ui.Box().
					Style(s.Position(s.Absolute), s.Insets(0)).
					OnClick(func() {
						dismiss(false)
					})
			})

			// Non-blocking corridor hover sensor for HoverOpen clusters:
			// passes through clicks outside the cluster envelope while keeping
			// hover alive across the bridge gap between trigger and items.
			ui.Show(func() bool {
				return open.Get() && o.hoverOpen() && openedByHoverSig.Get()
			}, func() {
				ui.Box().
					Style(s.Position(s.Absolute), s.Insets(0)).
					AccessHidden(true).
					HitTest(func(x, y float32, _ ui.Rect) bool {
						return st.pointNearCorridor(x, y)
					}).
					OnHover(func(in bool) {
						st.corridorHovered = in
						syncHoverLeave()
					})
				ui.OnCleanup(func() {
					st.corridorHovered = false
				})
			})

			// Shadow backing under settled circles when shadows are active.
			ui.Show(func() bool {
				return !palette.Get().suppressShadows
			}, func() {
				ui.Box().
					Style(
						s.Position(s.Absolute),
						s.Left(func() s.Length { return s.Px(anchorBoundsSig.Get().X) }),
						s.Top(func() s.Length { return s.Px(anchorBoundsSig.Get().Y) }),
						s.Width(func() s.Length { return s.Px(layoutMemo.Get().trigDiam) }),
						s.Height(func() s.Length { return s.Px(layoutMemo.Get().trigDiam) }),
						s.Radius(theme.RadiusPill),
						s.Background(func() s.Color { return palette.Get().surface }),
						s.Shadow(func() []s.BoxShadow { return []s.BoxShadow{tokens.Get().Shadow.Floating.BoxShadow()} }),
					).
					IgnoreInput(true).
					AccessHidden(true)

				ui.Show(func() bool {
					return open.Get() && !animatingSig.Get()
				}, func() {
					ui.For(
						func() []string {
							_ = preparedRev.Get()
							return latestPrepared.ids
						},
						func(k string) string { return k },
						func(key string) {
							ui.Box().
								Style(
									s.Position(s.Absolute),
									s.Left(func() s.Length {
										_ = preparedRev.Get()
										lay := layoutMemo.Get()
										i, _, ok := latestPrepared.lookup(key)
										if !ok || i >= len(lay.resolved.Centers) {
											return s.Px(0)
										}
										return s.Px(float32(lay.resolved.Centers[i].X - lay.itemR))
									}),
									s.Top(func() s.Length {
										_ = preparedRev.Get()
										lay := layoutMemo.Get()
										i, _, ok := latestPrepared.lookup(key)
										if !ok || i >= len(lay.resolved.Centers) {
											return s.Px(0)
										}
										return s.Px(float32(lay.resolved.Centers[i].Y - lay.itemR))
									}),
									s.Width(func() s.Length { return s.Px(layoutMemo.Get().itemDiam) }),
									s.Height(func() s.Length { return s.Px(layoutMemo.Get().itemDiam) }),
									s.Radius(theme.RadiusPill),
									s.Background(func() s.Color { return palette.Get().surface }),
									s.Shadow(func() []s.BoxShadow { return []s.BoxShadow{tokens.Get().Shadow.Floating.BoxShadow()} }),
								).
								IgnoreInput(true).
								AccessHidden(true)
						},
					)
				})
			})

			// Unified metaball liquid canvas.
			canvas := ui.Box().
				Style(s.Position(s.Absolute), s.Insets(0)).
				IgnoreInput(true).
				AccessHidden(true)
			liquidCanvas = canvas
			paintutil.RepaintOnWindowState(canvas)
			ui.OnCleanup(func() {
				if liquidCanvas == canvas {
					liquidCanvas = ui.Element{}
				}
			})

			// Repaint canvas when palette or layout updates while settled.
			ui.Watch(func() [3]any {
				return [3]any{palette.Get(), preparedRev.Get(), [2]any{anchorBoundsSig.Get(), animatingSig.Get()}}
			}, func(_, _ [3]any) {
				if alive && canvas.Valid() {
					canvas.Repaint()
				}
			})

			canvas.Draw(func(p *ui.Painter, r ui.Rect) {
				clip := p.Visible()
				if !paintutil.VisibleOverlap(r, clip) {
					return
				}
				lay := layoutMemo.Peek()
				pal := palette.Peek()
				items := latestPrepared.items
				itemIDs := latestPrepared.ids
				reduced := reduceMotionMemo.Peek()
				disabledNow := effectiveDisabledNow() || p.Disabled()
				wasAnimating := st.motion.Animating()

				if disabledNow || reduced || !paintutil.PaintActive(c, r, clip) {
					if wasAnimating {
						st.motion.SnapIDs(st.motion.Open, itemIDs)
						c.Post(syncSettledState)
					}
				} else if wasAnimating {
					if st.stepTo(p.Now()) {
						motion.RequestFrame(p, interactivePace.Peek())
					} else {
						c.Post(syncSettledState)
					}
				}

				// Keep foreground glyphs painted on the landing frame where
				// st.stepTo finishes before settled ButtonBase faces mount.
				paintInFlight := wasAnimating || animatingSig.Peek() || !open.Peek()

				offsets := lay.resolved.Offsets
				n := len(offsets)
				curCircles := ensureCircles(st.paintCircles, n)
				curProg := ensureFloats(st.paintProgress, n)

				trigCircle := clustercore.Circle{CX: lay.anchorCenter.X, CY: lay.anchorCenter.Y, R: lay.trigR}
				for i, off := range offsets {
					prog := 0.0
					if i < len(st.motion.Items) {
						prog = st.motion.Items[i].Value
					}
					curProg[i] = prog
					if prog <= itemSettledShowEpsilon {
						curCircles[i] = clustercore.Circle{CX: lay.anchorCenter.X, CY: lay.anchorCenter.Y, R: 0}
						continue
					}
					radScale := 0.72 + 0.28*min(1.0, prog*1.25)
					curCircles[i] = clustercore.Circle{
						CX: lay.anchorCenter.X + off.X*prog,
						CY: lay.anchorCenter.Y + off.Y*prog,
						R:  lay.itemR * radScale,
					}
				}
				bridges := clustercore.BridgePairsInto(st.paintBridges, trigCircle, curCircles, lay.isLine, lay.maxBridgeDist)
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
					lay.iconSize,
					o.Icon,
					o.CloseIcon,
					paintInFlight,
				)
			})

			// Interactive overlay controls mounted while logically open.
			ui.Show(open.Get, func() {
				scope := ui.Box().
					Style(s.Position(s.Absolute), s.Insets(0)).
					PassThrough(true)

				handleEscape := func() {
					dismiss(true)
					st.returnFocus = false
					armHoverSuppress()
					if trigger.Valid() {
						trigger.Focus()
					}
				}

				// Focus-chain OnKey handles Escape before native tooltips and
				// navigates enabled items with arrows/Home/End.
				scope.OnKey(func(k ui.KeyEvent) bool {
					if k.Mods != 0 {
						return false
					}
					switch k.Key {
					case ui.KeyEscape:
						handleEscape()
						return true
					case ui.KeyRight, ui.KeyDown:
						focusItemAt(stepEnabledIndex(latestPrepared.items, focusedItemIndex(), +1))
						return true
					case ui.KeyLeft, ui.KeyUp:
						focusItemAt(stepEnabledIndex(latestPrepared.items, focusedItemIndex(), -1))
						return true
					case ui.KeyHome:
						focusItemAt(firstEnabledIndex(latestPrepared.items))
						return true
					case ui.KeyEnd:
						focusItemAt(lastEnabledIndex(latestPrepared.items))
						return true
					}
					return false
				})

				// OverlayShortcut catches Escape even when focus is outside the cluster.
				scope.OverlayShortcut(0, ui.KeyEscape, handleEscape)

				scope.Children(func() {
					// Gate single-key OverlayShortcuts before key matching so printable
					// characters are never marked Handled while a TextClient has focus.
					// c.KeysDown() flushes synchronously inside engine.watchers before
					// engine.key evaluates OverlayShortcuts; hiding shortcutHost excludes
					// its shortcuts from overlayFor so native text input receives the key.
					textFocusedSig := ui.NewSignal(c.FocusTakesText()).OwnedWrite()
					ui.WatchFunc(c.KeysDown, func(_, _ []ui.Key) {
						if !alive {
							return
						}
						takes := c.FocusTakesText()
						if textFocusedSig.Peek() != takes {
							textFocusedSig.Set(takes)
						}
					}, slices.Equal)
					shortcutHost := ui.Box().
						Style(s.Position(s.Absolute), s.Width(0), s.Height(0)).
						PassThrough(true).
						IgnoreInput(true).
						AccessHidden(true).
						Hidden(textFocusedSig)

					closeBtnHovered := ui.NewSignal(false)
					closeBtnPressed := ui.NewSignal(false)
					closeBtn = ui.ButtonBase().
						Style(
							s.Position(s.Absolute),
							s.Left(func() s.Length { return s.Px(anchorBoundsSig.Get().X) }),
							s.Top(func() s.Length { return s.Px(anchorBoundsSig.Get().Y) }),
							s.Width(func() s.Length { return s.Px(layoutMemo.Get().trigDiam) }),
							s.Height(func() s.Length { return s.Px(layoutMemo.Get().trigDiam) }),
							s.Radius(theme.RadiusPill),
						).
						Role(ui.RoleMenuButton).
						Expanded(true).
						Label(closeLabelFn)
					ui.OnCleanup(func() {
						closeBtn = ui.Element{}
					})

					ui.Watch(tokens.Get, func(tok, _ *theme.Tokens) {
						if alive && closeBtn.Valid() && tok != nil {
							tok.ConfigureFocusRing(closeBtn, false)
						}
					})

					suppressTip := ui.NewSignal(st.suppressCloseTip)
					closeBtn.OnHover(func(in bool) {
						st.closeBtnHovered = in
						closeBtnHovered.Set(in)
						if !in {
							if closeBtnPressed.Peek() {
								closeBtnPressed.Set(false)
							}
							if suppressTip.Peek() && !ui.Untrack(closeBtn.Focused) {
								st.suppressCloseTip = false
								suppressTip.Set(false)
							}
						}
						syncHoverLeave()
					})
					closeBtn.OnFocus(func(focused bool) {
						if !focused && suppressTip.Peek() && !closeBtnHovered.Peek() {
							st.suppressCloseTip = false
							suppressTip.Set(false)
						}
					})
					closeBtn.ObserveInput(func(ev ui.InputEvent) {
						switch ev.Kind {
						case ui.InputPointerDown:
							closeBtnPressed.Set(true)
						case ui.InputPointerUp:
							if closeBtnPressed.Peek() {
								closeBtnPressed.Set(false)
							}
						}
					})
					ui.OnCleanup(func() {
						st.closeBtnHovered = false
					})

					attachClusterTooltip(closeBtn, func() string {
						if suppressTip.Get() {
							return ""
						}
						return closeLabelFn()
					}, tokens)

					closeBtn.OnClick(func() {
						if effectiveDisabledNow() {
							return
						}
						armHoverSuppress()
						dismiss(true)
					})

					var closeFace ui.Element
					closeBtn.Children(func() {
						closeFace = ui.Box().
							Style(s.Position(s.Absolute), s.Insets(0)).
							PassThrough(true).
							IgnoreInput(true).
							AccessHidden(true).
							Hidden(animatingSig)
						closeFace.DrawOver(func(p *ui.Painter, r ui.Rect) {
							if animatingSig.Peek() {
								return
							}
							pal := palette.Peek()
							paintTriggerForeground(p, r, pal.triggerPalette, layoutMemo.Peek().iconSize, 1, o.Icon, o.CloseIcon, closeBtnHovered.Peek(), closeBtnPressed.Peek(), false)
						})
					})
					ui.Watch(func() [3]any {
						return [3]any{palette.Get(), closeBtnHovered.Get(), [2]bool{closeBtnPressed.Get(), animatingSig.Get()}}
					}, func(_, _ [3]any) {
						if alive && closeFace.Valid() && !animatingSig.Peek() {
							closeFace.Repaint()
						}
					})

					// Expanded action items keyed by resolved unique ID so prepending or
					// reordering siblings preserves focus identity.
					ui.For(
						func() []string {
							_ = preparedRev.Get()
							return latestPrepared.ids
						},
						func(k string) string { return k },
						func(key string) {
							readItem := func() resolvedItem {
								_ = preparedRev.Get()
								_, ri, _ := latestPrepared.lookup(key)
								return ri
							}
							peekItem := func() resolvedItem {
								_, ri, _ := latestPrepared.lookup(key)
								return ri
							}

							initRI := peekItem()
							btnHovered := ui.NewSignal(false)
							btnPressed := ui.NewSignal(false)

							itemLeft := func() float32 {
								_ = preparedRev.Get()
								lay := layoutMemo.Get()
								i, _, ok := latestPrepared.lookup(key)
								if !ok || i >= len(lay.resolved.Centers) {
									return 0
								}
								return float32(lay.resolved.Centers[i].X - lay.itemR)
							}
							itemTop := func() float32 {
								_ = preparedRev.Get()
								lay := layoutMemo.Get()
								i, _, ok := latestPrepared.lookup(key)
								if !ok || i >= len(lay.resolved.Centers) {
									return 0
								}
								return float32(lay.resolved.Centers[i].Y - lay.itemR)
							}

							initRole := ui.RoleMenuItem
							if initRI.item.KeepOpen || initRI.item.Active {
								initRole = ui.RoleMenuItemCheckBox
							}
							btn := ui.ButtonBase().
								Style(
									s.Position(s.Absolute),
									s.Left(func() s.Length { return s.Px(itemLeft()) }),
									s.Top(func() s.Length { return s.Px(itemTop()) }),
									s.Width(func() s.Length { return s.Px(layoutMemo.Get().itemDiam) }),
									s.Height(func() s.Length { return s.Px(layoutMemo.Get().itemDiam) }),
									s.Radius(theme.RadiusPill),
								).
								Role(initRole).
								Label(func() string { return readItem().item.Label }).
								Disabled(func() bool { return readItem().item.Disabled })

							itemButtons[key] = btn
							ui.OnCleanup(func() {
								if cur, ok := itemButtons[key]; ok && cur == btn {
									delete(itemButtons, key)
								}
								st.setItemHovered(key, false)
							})

							// Keep Role and Checked synchronized when KeepOpen or Active toggles.
							ui.Watch(func() [2]bool {
								it := readItem().item
								return [2]bool{it.KeepOpen || it.Active, it.Active}
							}, func(next, _ [2]bool) {
								if !alive || !btn.Valid() {
									return
								}
								if next[0] {
									btn.Role(ui.RoleMenuItemCheckBox)
								} else {
									btn.Role(ui.RoleMenuItem)
								}
							})
							btn.Checked(func() bool {
								it := readItem().item
								return (it.KeepOpen || it.Active) && it.Active
							})

							ui.Watch(tokens.Get, func(tok, _ *theme.Tokens) {
								if alive && btn.Valid() && tok != nil {
									tok.ConfigureFocusRing(btn, false)
								}
							})

							attachClusterTooltip(btn, func() string { return readItem().item.Label }, tokens)

							btn.OnHover(func(in bool) {
								btnHovered.Set(in)
								if !in && btnPressed.Peek() {
									btnPressed.Set(false)
								}
								st.setItemHovered(key, in)
								syncHoverLeave()
							})
							btn.ObserveInput(func(ev ui.InputEvent) {
								switch ev.Kind {
								case ui.InputPointerDown:
									if !peekItem().item.Disabled && !effectiveDisabledNow() {
										btnPressed.Set(true)
									}
								case ui.InputPointerUp:
									if btnPressed.Peek() {
										btnPressed.Set(false)
									}
								}
							})
							btn.OnClick(func() {
								activateItemByKey(key)
							})

							// Register deduplicated single-key shortcut on shortcutHost so
							// matching is skipped (Handled=false) whenever a text client has focus.
							ui.DynamicOn(func() ui.Key {
								cur := readItem()
								if !cur.hasShortcut || cur.item.Disabled {
									return ui.KeyUnknown
								}
								return cur.shortcutKey
							}, func(sk ui.Key) {
								if sk == ui.KeyUnknown {
									return
								}
								shortcutHost.OverlayShortcut(0, sk, func() {
									if c.FocusTakesText() {
										return
									}
									activateItemByKey(key)
								})
							})

							var itemFace ui.Element
							btn.Children(func() {
								itemFace = ui.Box().
									Style(s.Position(s.Absolute), s.Insets(0)).
									PassThrough(true).
									IgnoreInput(true).
									AccessHidden(true).
									Hidden(animatingSig)
								paintutil.RepaintOnWindowState(itemFace)
								itemFace.DrawOver(func(p *ui.Painter, r ui.Rect) {
									if animatingSig.Peek() {
										return
									}
									cur := peekItem().item
									pal := palette.Peek()
									hov := !cur.Disabled && btnHovered.Peek()
									prs := !cur.Disabled && btnPressed.Peek()
									pulseAllowed := cur.Pulse && cur.Status != StatusNone && !reduceMotionMemo.Peek() && !cur.Disabled && !effectiveDisabledNow() && !p.Disabled()
									var phase float32
									pulsing := false
									if pulseAllowed {
										phase, pulsing = pulsePhaseAt(c, p, r)
										if pulsing {
											motion.RequestFrame(p, ambientPace.Peek())
										}
									}
									paintSettledItemForeground(p, r, pal, cur, layoutMemo.Peek().iconSize, hov, prs, pulsing, phase)
								})
							})

							ui.Watch(func() [4]any {
								cur := readItem().item
								return [4]any{
									palette.Get(),
									[4]any{cur.Active, cur.Disabled, cur.Danger, cur.Status},
									[4]bool{cur.Pulse, reduceMotionMemo.Get(), btnHovered.Get(), btnPressed.Get()},
									[2]bool{animatingSig.Get(), unavailableMemo.Get()},
								}
							}, func(_, _ [4]any) {
								if alive && itemFace.Valid() && !animatingSig.Peek() {
									itemFace.Repaint()
								}
							})

							// Corner shortcut key badge shown once settled.
							ui.Show(func() bool {
								return !animatingSig.Get() && readItem().hasShortcut
							}, func() {
								ui.Box().
									Style(
										s.Position(s.Absolute),
										s.Left(func() s.Length { return s.Px(itemLeft() + layoutMemo.Get().itemDiam - shortcutBadgeDiameter*0.72) }),
										s.Top(func() s.Length { return s.Px(itemTop() - shortcutBadgeDiameter*0.24) }),
										s.Width(shortcutBadgeDiameter),
										s.Height(shortcutBadgeDiameter),
										s.Align(s.Center),
										s.Justify(s.Center),
										s.Radius(theme.RadiusPill),
										s.Background(func() s.Color { return palette.Get().badgeBg }),
										s.BorderWidth(theme.BorderWidthBase),
										s.BorderColor(func() s.Color { return palette.Get().badgeBorder }),
									).
									IgnoreInput(true).
									AccessHidden(true).
									Children(func() {
										ui.Text(func() string { return readItem().badgeText }).
											Style(
												s.Dynamic(func() s.Attr { return tokens.Get().Typography.Attr(theme.TextMono) }),
												s.FontWeight(600),
												s.NoWrap(true),
												s.TextColor(func() s.Color { return palette.Get().badgeText }),
											)
									})
							})
						},
					)
				})
			})
		})
	})

	ui.OnCleanup(func() {
		alive = false
		st.resetHover()
		if open.Peek() {
			open.Set(false)
		}
	})

	return trigger
}

func attachClusterTooltip(anchor ui.Element, label func() string, tokens ui.Reader[*theme.Tokens]) {
	c := ui.Current()
	ui.TooltipBase(anchor, label, func(tip ui.Element) {
		tip.Style(s.Dynamic(func() s.Attr {
			tok := tokens.Get()
			t := c.Theme()
			attrs := []s.Attr{
				s.MaxWidth(t.Space(80)),
				s.Padding(t.Space(1.25), t.Space(2)),
				s.Radius(t.Space(1.25)),
				s.Background(tok.Surface.Inverse),
				s.TextColor(tok.Text.OnInverse),
				s.FontSize(tok.Typography.Label),
			}
			if tok.Traits.StrokeElevation {
				attrs = append(attrs, s.BorderWidth(theme.BorderWidthBase), s.BorderColor(tok.Border.Control))
			}
			if !tok.Traits.SuppressShadows {
				attrs = append(attrs, tok.Shadow.Card.Attr())
			}
			return s.Of(attrs...)
		}))
		ui.Text(label)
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
