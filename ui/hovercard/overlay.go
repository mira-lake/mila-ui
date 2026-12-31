package hovercard

import (
	"math"
	"time"
	"weak"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func (st *cardController) wireInput(c *ui.Context, anchor ui.Element) {
	onAnchorHover := func(in bool) {
		if !st.alive {
			return
		}
		st.anchorHoveredSig.Set(in)
		if !in {
			st.anchorPressed = false
			if st.rawAnchorHovered() {
				if st.openSig.Peek() {
					st.leaveGrace.Reset()
				}
				return
			}
			st.hoverSuppressed = false
			st.pendingGen++
			st.hoverDwell.Reset()
			st.scope.clearPending(st.token)
			focusVis, focused := st.anchorFocus()
			if !focusVis && !(st.dismissedFocus && focused) {
				st.dismissed = false
			}
			if st.openSig.Peek() {
				st.syncLeaveGrace()
			}
			return
		}
		if st.openSig.Peek() {
			st.leaveGrace.Reset()
		} else if st.opts.Interactive {
			// Hover entry precedes the move carrying the opening coordinates.
			c.Post(func() { st.startHoverOpen() })
		} else {
			st.startHoverOpen()
		}
	}

	// Native PreviewCardBase observes pointer hover on any anchor kind
	// (Text, Image, Icon, Box, Button) without overwriting anchor.OnHover
	// in either registration order and without setting flagClickable.
	previewHoverSig := ui.NewSignal(false).OwnedWrite()
	ui.PreviewCardBase(anchor, func(p ui.Element) {
		p.IgnoreInput(true).AccessHidden(true).Style(s.Width(0), s.Height(0), s.Opacity(0))
		p.OverlayShortcut(0, ui.KeyEscape, func() {
			if st.alive && st.openSig.Peek() && st.dismissByEscape != nil {
				st.dismissByEscape()
				return
			}
			previewHoverSig.Set(false)
		})
	}, ui.PreviewCardOptions{
		Delay:      -1,
		CloseDelay: -1,
		Open:       previewHoverSig,
	})
	ui.Watch(previewHoverSig.Get, func(on, _ bool) {
		if !st.alive {
			return
		}
		if on {
			if st.suppressNextFocusPreview {
				st.suppressNextFocusPreview = false
				previewHoverSig.Set(false)
				return
			}
			onAnchorHover(true)
			return
		}
		if st.anchorHoveredSig.Peek() {
			onAnchorHover(false)
		}
	})

	// An anchor can outlive this mount. Its input handlers have no unbind
	// operation, so drop their reference to the controller on cleanup.
	inputOwner := st
	if st.opts.Interactive {
		anchor.OnPointerMove(func(x, y float32) {
			if owner := inputOwner; owner != nil && !owner.openSig.Peek() {
				owner.openPoint.X, owner.openPoint.Y = owner.anchor.LocalToWindow(x, y)
			}
		})
	}

	// Non-click-capturing ObserveInput dismisses preview on primary press
	// without setting flagClickable, so inert anchors inside clickable rows
	// let clicks reach the parent row cleanly.
	mount.ObserveInput(anchor, func(ev ui.InputEvent) {
		owner := inputOwner
		if owner == nil || ev.Button != 0 {
			return
		}
		switch ev.Kind {
		case ui.InputPointerDown:
			owner.anchorPressed = true
			owner.dismiss(true)
		case ui.InputPointerUp:
			owner.anchorPressed = false
			focusVis, focused := owner.anchorFocus()
			if !owner.rawAnchorHovered() && !focusVis && !(owner.dismissedFocus && focused) {
				owner.dismissed = false
			}
		}
	})
	unregisterKey := overlay.RegisterKey(c, anchor, func(k ui.KeyEvent) bool {
		owner := inputOwner
		if owner == nil || k.Mods != 0 {
			return false
		}
		if k.Key == ui.KeyEnter || k.Key == ui.KeySpace {
			owner.dismiss(true)
		}
		return false
	})

	// Cleanup releases scope ownership, pending dwell, element/context handles,
	// and fires OnOpenChange(false) when the trigger unmounts while open.
	ui.OnCleanup(func() {
		wasOpen := st.opening || st.openSig.Peek()
		onOpenChange := st.opts.OnOpenChange
		warmWin := resolveDuration(st.opts.WarmWindow, DefaultWarmWindow)
		scope := st.scope
		inputOwner = nil
		unregisterKey()
		st.alive = false
		st.hoverDwell.Reset()
		st.leaveGrace.Reset()
		st.notifyEnclosingHover(false)
		if ctx := st.cWeak.Value(); ctx != nil {
			popParentCard(ctx, st)
		}
		if scope != nil {
			var now time.Time
			if ctx := st.cWeak.Value(); ctx != nil {
				now = ctx.Now()
			}
			scope.release(st.token, now, warmWin, false)
			scope.clearExiting(st.token)
		}
		st.openSig.Set(false)
		st.exitingSig.Set(false)
		st.panelSig.Set(ui.Element{})
		st.mountedPanel = ui.Element{}
		st.anchor = ui.Element{}
		st.scopeEl = ui.Element{}
		st.syncProbe = ui.Element{}
		st.enclosing = nil
		st.scope = nil
		st.content = nil
		st.anchorLayout = nil
		st.dismissByEscape = nil
		st.cWeak = weak.Pointer[ui.Context]{}
		if wasOpen && onOpenChange != nil {
			onOpenChange(false)
		}
	})

	// Unmount exit layer cleanly once exit fade reaches 0.
	ui.Watch(st.anim.Settled, func(settled, _ bool) {
		if !st.alive || !settled {
			return
		}
		if !st.openSig.Peek() && st.exitingSig.Peek() && st.anim.Peek() <= 0.001 {
			st.exitingSig.Set(false)
			st.scope.clearExiting(st.token)
		}
	})
}

func (st *cardController) watchLifecycle(c *ui.Context, anchor ui.Element) {
	type lifecycleSnap struct {
		avail      overlay.Availability
		canHover   bool
		extHovered bool
		focusVis   bool
		focused    bool
	}
	initialHoverEvaluated := false
	hasPrev := false
	var prev lifecycleSnap
	ui.Effect(func() {
		a := st.avail.Get()
		open := st.openSig.Get()
		exiting := st.exitingSig.Get()
		noMotion := (open || exiting) && (st.reducedReader.Get() || a.Inactive)
		next := lifecycleSnap{
			avail:      a,
			canHover:   canHoverFor(c.Preferences()),
			extHovered: prop.ReadBool(st.opts.Hovered),
			focusVis:   anchor.FocusVisible(),
			focused:    anchor.Focused(),
		}
		readers.Untrack(func() {
			if !st.alive {
				return
			}
			oldPrev := prev
			hadPrev := hasPrev
			prev = next
			hasPrev = true

			if !oldPrev.focusVis && next.focusVis {
				st.suppressNextFocusPreview = true
				c.Post(func() { st.suppressNextFocusPreview = false })
			}

			// Mid-animation reduced motion or inactive window: settle immediately with 0 frames.
			if noMotion {
				if st.openSig.Peek() {
					paintutil.Snap(st.anim, 1)
				} else if st.exitingSig.Peek() {
					st.killExit()
				}
			}

			// Always process hover/focus leave and suppression clearing before
			// early returns so state transitions during disabled/hidden/offscreen
			// periods remain consistent once availability recovers.
			rawFocus := next.focusVis || next.focused
			rawHover := st.rawAnchorHovered()
			if !rawFocus {
				st.focusSuppressed = false
				st.dismissedFocus = false
			}
			if !rawHover {
				st.hoverSuppressed = false
				st.pendingGen++
				st.hoverDwell.Reset()
				st.scope.clearPending(st.token)
			}
			dismissHeldByFocus := next.focusVis || (st.dismissedFocus && next.focused)
			if !rawHover && !dismissHeldByFocus && !st.anchorPressed {
				st.dismissed = false
			}

			if next.avail.Hidden && st.scope != nil {
				st.scope.warmUntil = time.Time{}
				st.scope.lastClosed = 0
			}
			if next.avail.Hidden || next.avail.Disabled || st.content == nil {
				st.close(true, true)
				return
			}

			// Dismiss if trigger clipped offscreen after initial layout.
			if !next.avail.BeforeLayout && !next.avail.InView {
				if st.openSig.Peek() || st.hoverDwell.Active() {
					st.close(true, true)
				}
				return
			}

			availNow := next.avail.CanAct()
			prevAvail := oldPrev.avail.CanAct()

			// While inactive or before initial layout/paint, keep any already-open
			// card mounted (animations were snapped above), but cancel pending
			// opens and skip new open attempts until CanAct recovers.
			if !availNow {
				if !st.openSig.Peek() {
					st.pendingGen++
					st.hoverDwell.Reset()
					st.scope.clearPending(st.token)
				} else if st.isHeld() {
					st.leaveGrace.Reset()
				} else {
					st.scheduleLeaveGrace()
				}
				return
			}

			// Keyboard FocusVisible opens immediately when not suppressed/dismissed.
			effectiveFocusVis := next.focusVis && !st.focusSuppressed
			if !st.openSig.Peek() && effectiveFocusVis && !st.dismissed {
				st.tryOpen(true)
				return
			}

			// Evaluate initial external Hovered on first confirmed CanAct.
			firstVisible := false
			if !initialHoverEvaluated && availNow {
				initialHoverEvaluated = true
				firstVisible = true
			}

			// Restart hover dwell on restored availability, first visibility, or external Hovered/canHover transitions.
			restored := hadPrev && !prevAvail && availNow
			if rawHover && !st.openSig.Peek() && (firstVisible || restored || next.extHovered != oldPrev.extHovered || next.canHover != oldPrev.canHover) {
				if restored {
					st.pendingGen++
					st.hoverDwell.Reset()
				}
				// Defer through c.Post so HoverDwell.StartOnWith runs inside an active
				// window turn even when signals changed from outside a frame.
				scope, gen := st.scope, st.pendingGen
				var epoch uint64
				if scope != nil {
					epoch = scope.closeEpoch
				}
				c.Post(func() {
					var curEpoch uint64
					if scope != nil {
						curEpoch = scope.closeEpoch
					}
					if st.alive && scope == st.scope && epoch == curEpoch && gen == st.pendingGen {
						st.startHoverOpen()
					}
				})
			}

			if st.openSig.Peek() {
				if st.isHeld() {
					st.leaveGrace.Reset()
				} else {
					st.scheduleLeaveGrace()
				}
			}
		})
	})
}

// A sibling of any enclosing card must yield while this layer holds focus.
func (st *cardController) registerPanel(panel ui.Element) {
	for owner := st; owner != nil; owner = owner.enclosing {
		if owner.opts.Interactive {
			owner.panels.Register(panel)
		}
	}
}

// Only shorten the scroll viewport when neither horizontal corner clears the pointer.
func (st *cardController) overlapHeight(l *hoverCardPlacementLayout, win ui.Size) float32 {
	h := min(l.maxH, max(float32(1), win.Height-2*l.edge))
	p := st.openPoint
	if p.X >= l.edge && p.Y >= l.edge && p.X < l.edge+l.cardW && p.X >= win.Width-l.edge-l.cardW {
		room := max(p.Y, win.Height-p.Y) - l.edge - 1
		if room < min(h, 2*l.padY+theme.ControlHeightMini) {
			return 0
		}
		h = min(h, room)
	}
	return h
}

func (st *cardController) mountOverlay(anchor ui.Element) {
	mounted := ui.NewMemo(func() bool {
		return st.openSig.Get() || st.exitingSig.Get()
	})

	layoutMemo := ui.NewMemoFunc(func() *hoverCardPlacementLayout {
		sz := st.winSizeReader.Get()
		rtl := st.dirSig.Get() == ui.RightToLeft
		value := resolveHoverCardPlacement(st.opts, st.anchorBoundsSig.Get(), sz.Width, sz.Height, rtl)
		return &value
	}, func(a, b *hoverCardPlacementLayout) bool { return *a == *b })

	buildPanel := func(panel ui.Element) {
		// DynamicOn builds a replacement before cleaning up its predecessor.
		if st.mountedPanel.Valid() {
			st.clearPanelInput()
		}
		st.enterDX, st.enterDY = layoutMemo.Peek().dx, layoutMemo.Peek().dy

		panel.Style(
			s.Direction(s.Vertical),
			s.Cursor(s.CursorDefault),
			s.Overflow(s.Scroll),
			s.MinWidth(0),
			s.MinHeight(0),
			s.Gap(12),
			s.Dynamic(func() s.Attr {
				l := layoutMemo.Get()
				tok := *st.tokens.Get()
				// Keep the reading surface opaque over the page behind it.
				tok.Surface.Overlay = theme.WithAlpha8(tok.Surface.Overlay, 255)
				maxH := l.maxH
				if l.overlap {
					maxH = st.overlapHeight(l, st.winSizeReader.Get())
				}
				return s.Of(
					s.Width(l.cardW),
					s.MaxHeight(maxH),
					s.Padding(l.padY, l.padX),
					tok.FloatingStyle(),
				)
			}),
			ui.LiveOpacity(func() float32 {
				t := st.anim.Get()
				if !st.exitFade && st.animMode == animModeSwap {
					return 0.80 + 0.20*t
				}
				return t
			}),
			ui.LivePose(func() s.Transform {
				t := st.anim.Get()
				if t >= 0.999 {
					return s.Transform{}
				}
				inv := 1 - t
				if st.exitFade {
					if st.animMode == animModeCold {
						return s.Transform{
							Scale: 1 - 0.015*inv,
							X:     st.enterDX * 0.5 * inv,
							Y:     st.enterDY * 0.5 * inv,
						}
					}
					return s.Transform{}
				}
				switch st.animMode {
				case animModeSwap:
					return s.Transform{Y: st.handoffDY * inv}
				case animModeWarm:
					return s.Transform{Scale: 1 - 0.015*inv}
				default:
					return s.Transform{
						Scale: 1 - 0.03*inv,
						X:     st.enterDX * inv,
						Y:     st.enterDY * inv,
					}
				}
			}),
		)
		panel.Scrollbars(true).TrackScroll(st.scroll)

		// While exiting, remove the panel from input and assistive technology
		// immediately so it never intercepts clicks or exposes stale roles.
		panel.IgnoreInput(func() bool { return !st.openSig.Get() || !st.opts.Interactive && layoutMemo.Get().overlap })
		panel.AccessHidden(func() bool { return !st.openSig.Get() })

		if st.opts.Interactive {
			panel.Role(ui.RoleDialog)
		} else {
			panel.Role(ui.RoleTooltip).KeepFocus()
			// Overlay shortcuts run after the anchor, its ancestors and focus
			// groups, but before the page's default scroll handling.
			c := ui.Current()
			ui.Show(func() bool {
				return st.openSig.Get() && st.openedByFocus && anchor.Focused() && !c.FocusTakesText() && st.scroll.MaxY() > 0
			}, func() {
				for _, key := range []ui.Key{ui.KeyUp, ui.KeyDown, ui.KeyPageUp, ui.KeyPageDown, ui.KeyHome, ui.KeyEnd} {
					panel.OverlayShortcut(0, key, func() {
						overlay.ScrollBodyKey(ui.KeyEvent{Key: key}, panel, st.scroll)
					})
				}
			})
		}
		mount.BindLabel(panel, st.opts.Label)

		panel.OnHover(func(in bool) {
			c := st.cWeak.Value()
			if c == nil || !st.alive || !st.openSig.Peek() {
				return
			}
			hovered := in && ui.Untrack(func() bool { return canHoverFor(c.Preferences()) })
			st.panelHoverSig.Set(hovered)
			st.syncEnclosingHold()
			if hovered {
				st.leaveGrace.Reset()
			} else {
				st.syncLeaveGrace()
			}
		})

		panelEscape := func() {
			if !st.alive || !st.openSig.Peek() {
				return
			}
			hadFocus := st.opts.Interactive && ui.Untrack(panel.FocusWithin)
			st.dismiss(false)
			if hadFocus && st.alive && anchor.Valid() && !st.effectiveDisabled() {
				st.focusSuppressed = true
				st.suppressNextFocusPreview = true
				if c := st.cWeak.Value(); c != nil {
					c.Post(func() { st.suppressNextFocusPreview = false })
				}
				anchor.Focus()
			}
		}
		st.dismissByEscape = panelEscape
		panel.OverlayShortcut(0, ui.KeyEscape, panelEscape)

		panel.OnPressOutside(func() {
			if !st.alive || !st.openSig.Peek() {
				return
			}
			st.dismiss(false)
		})

		if st.opts.Interactive {
			ui.Watch(panel.FocusWithin, func(_, _ bool) {
				if st.mountedPanel == panel && st.openSig.Peek() {
					st.syncEnclosingHold()
					st.scheduleLeaveGrace()
				}
			})
		}

		st.enclosing.registerPanel(panel)
		st.mountedPanel = panel
		st.publishPanel()
		ui.OnCleanup(func() {
			if c := st.cWeak.Value(); c != nil {
				popParentCard(c, st)
			}
			if st.mountedPanel != panel {
				return
			}
			st.mountedPanel = ui.Element{}
			st.panelSig.Set(ui.Element{})
			st.dismissByEscape = nil
			st.clearPanelInput()
		})

		panel.Children(func() {
			if st.content != nil {
				// Mount paired Draw/DrawOver hooks on a private container so
				// callers attaching DrawOver to the returned panel cannot
				// overwrite the stack pop.
				ui.Column().
					Style(s.Width(s.Fill), s.MinWidth(0), s.NoShrink(true), s.Gap(12)).
					Draw(func(*ui.Painter, ui.Rect) {
						if c := st.cWeak.Value(); c != nil && st.alive {
							pushParentCard(c, st)
						}
					}).
					DrawOver(func(*ui.Painter, ui.Rect) {
						if c := st.cWeak.Value(); c != nil {
							popParentCard(c, st)
						}
					}).
					Children(func() {
						if c := st.cWeak.Value(); c != nil {
							withParentCard(c, st, func() {
								overlay.WithCardPanels(func(child ui.Element) { st.registerPanel(child) }, st.content)
							})
						}
					})
			}
		})
	}

	var (
		lastAttach attachKey
		hasAttach  bool
		attachRev  uint64
	)
	readAttachRev := func() uint64 {
		l := layoutMemo.Get()
		next := attachKey{
			side:    l.side,
			align:   l.align,
			gap:     l.gap,
			edge:    l.edge,
			overlap: l.overlap,
		}
		if !hasAttach || next != lastAttach {
			hasAttach = true
			lastAttach = next
			attachRev++
		}
		return attachRev
	}

	ui.Show(mounted, func() {
		ui.AfterFrame(func() { st.syncOpenGeometry() })

		if st.opts.Interactive {
			ui.Watch(func() bool {
				l := layoutMemo.Get()
				return l.overlap && st.overlapHeight(l, st.winSizeReader.Get()) <= 0
			}, func(blocked, _ bool) {
				if blocked && st.dismissByEscape != nil {
					st.dismissByEscape()
				}
			})
		}
		mount.KeyedUint64(readAttachRev, func(_ uint64) {
			k := lastAttach
			if k.overlap {
				overlay.Owner(st.token, func(_ ui.Element) {
					panel := ui.Box()
					size := panel.Size()
					panel.Style(s.Dynamic(func() s.Attr {
						p, sz := st.openPoint, size.Get()
						if sz.Width == 0 {
							l := layoutMemo.Get()
							sz.Width, sz.Height = l.cardW, st.overlapHeight(l, st.winSizeReader.Get())
						}
						if (ui.Rect{X: k.edge, Y: k.edge, W: sz.Width, H: sz.Height}).Contains(p) {
							if p.X < st.winSizeReader.Get().Width-k.edge-sz.Width {
								return s.Of(s.Attach(s.AnchorTopRight, s.AnchorTopRight), s.Margin(k.edge, k.edge, 0, 0))
							}
							return s.Of(s.Attach(s.AnchorBottomLeft, s.AnchorBottomLeft), s.Margin(0, 0, k.edge, k.edge))
						}
						return s.Of(s.Attach(s.AnchorTopLeft, s.AnchorTopLeft), s.Margin(k.edge, 0, 0, k.edge))
					}))
					buildPanel(panel)
				})
				return
			}
			ui.AttachTo(anchor, ui.Placement{
				Side:       k.side,
				Align:      k.align,
				Offset:     k.gap,
				EdgeMargin: k.edge,
			}, buildPanel)
		})
	})
}

func (st *cardController) syncOpenGeometry() {
	if !st.alive || !st.openSig.Peek() || !st.anchor.Valid() {
		return
	}
	// Retiring a focused descendant can clear focus without OnFocusLeave.
	if st.opts.Interactive {
		st.syncEnclosingHold()
		st.syncLeaveGrace()
	}
	curWin := st.winSizeReader.Peek()
	curBounds := st.anchor.Bounds()
	if curBounds.W <= 0 || curBounds.H <= 0 {
		return
	}
	if curBounds != st.anchorBoundsSig.Peek() {
		st.anchorBoundsSig.Set(curBounds)
	}
	if st.scope != nil && st.scope.owns(st.token) {
		if c := st.cWeak.Value(); c != nil {
			st.scope.touch(st.token, st.scopeID(), curBounds.Y, c.Now(), resolveDuration(st.opts.WarmWindow, DefaultWarmWindow))
		}
	}
	if curWin != st.openWin || st.openAnchor.W <= 0 || st.openAnchor.H <= 0 {
		st.openWin = curWin
		st.openAnchor = curBounds
		return
	}
	if math.Abs(float64(curBounds.X-st.openAnchor.X)) > 12 ||
		math.Abs(float64(curBounds.Y-st.openAnchor.Y)) > 12 {
		if c := st.cWeak.Value(); c != nil {
			c.Post(func() { st.checkScrollDismiss() })
		}
	}
}

func (st *cardController) checkScrollDismiss() {
	if !st.alive || !st.openSig.Peek() {
		return
	}
	if !st.avail.Peek().InView {
		st.close(true, true)
		return
	}
	st.dismiss(false)
}
