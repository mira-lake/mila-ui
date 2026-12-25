package hovercard

import (
	"math"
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
			st.hoverSuppressed = false
			st.pendingGen++
			st.hoverDwell.Reset()
			st.scope.clearPending(st.token)
			focusVis := st.anchor.Valid() && ui.Untrack(st.anchor.FocusVisible)
			focused := st.anchor.Valid() && ui.Untrack(st.anchor.Focused)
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
			focusVis := owner.anchor.Valid() && ui.Untrack(owner.anchor.FocusVisible)
			focused := owner.anchor.Valid() && ui.Untrack(owner.anchor.Focused)
			if !owner.rawAnchorHovered() && !focusVis && !(owner.dismissedFocus && focused) {
				owner.dismissed = false
			}
		}
	})
	anchor.OnKey(func(k ui.KeyEvent) bool {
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
		wasOpen := st.openSig.Peek()
		onOpenChange := st.opts.OnOpenChange
		warmWin := st.warmWindow()
		scope := st.scope
		inputOwner = nil
		st.alive = false
		st.hoverDwell.Reset()
		st.leaveGrace.Reset()
		st.notifyEnclosingHover(false)
		if scope != nil {
			now := scope.lastNow
			if now.IsZero() {
				if ctx := st.ctx(); ctx != nil {
					now = ctx.Now()
				}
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
		disabled    bool
		siblingDis  bool
		anchorReady bool
		winHidden   bool
		winActive   bool
		inView      bool
		canHover    bool
		extHovered  bool
		focusVis    bool
		focused     bool
		panelFocus  bool
		bounds      ui.Rect
		winSize     ui.Size
		reduced     bool
	}
	initialHoverEvaluated := false
	var prev lifecycleSnap
	ui.Effect(func() {
		next := lifecycleSnap{
			disabled:    prop.ReadBool(st.opts.Disabled),
			siblingDis:  st.effDis.Get(),
			anchorReady: st.anchorLayout.Ready().Get(),
			winHidden:   st.winHiddenReader.Get(),
			winActive:   st.winActiveReader.Get(),
			inView:      st.inViewReader.Get(),
			canHover:    canHoverFor(c.Preferences()),
			extHovered:  prop.ReadBool(st.opts.Hovered),
			focusVis:    anchor.FocusVisible(),
			focused:     anchor.Focused(),
			panelFocus:  st.panelFocusSig.Get(),
			bounds:      st.anchorBoundsSig.Get(),
			winSize:     st.winSizeReader.Get(),
			reduced:     st.reducedReader.Get(),
		}
		readers.Untrack(func() {
			if !st.alive {
				return
			}
			oldPrev := prev
			prev = next

			if !oldPrev.focusVis && next.focusVis {
				st.suppressNextFocusPreview = true
				c.Post(func() { st.suppressNextFocusPreview = false })
			}

			// Mid-animation reduced motion or inactive window: settle immediately with 0 frames.
			if next.reduced || !next.winActive {
				if st.openSig.Peek() {
					paintutil.Snap(st.anim, 1)
				} else if st.exitingSig.Peek() {
					st.killExit()
				}
			}

			if next.winHidden {
				st.scope.clearWarmth()
			}
			if next.winHidden || next.disabled || next.siblingDis || !next.anchorReady || st.content == nil {
				st.close(true, true)
				return
			}

			// Refresh Scope warmth/position while open.
			if st.openSig.Peek() && st.scope != nil && st.scope.owns(st.token) {
				st.scope.touch(st.token, st.scopeID(), next.bounds.Y, c.Now(), st.warmWindow())
			}

			// Clear focus suppression/dismissal when focus leaves anchor.
			rawFocus := next.focusVis || next.focused
			if !rawFocus {
				st.focusSuppressed = false
				st.dismissedFocus = false
				if !st.rawAnchorHovered() && !st.anchorPressed {
					st.dismissed = false
				}
			}

			// Dismiss if trigger clipped offscreen.
			if next.bounds.W > 0 && next.bounds.H > 0 && !next.inView {
				if st.openSig.Peek() || st.hoverDwell.Active() {
					st.close(true, true)
				}
				return
			}

			// Dismiss if an outer scroll container moved a still-visible trigger > 12 DIP.
			if st.openSig.Peek() && next.bounds.W > 0 && next.bounds.H > 0 {
				resized := next.winSize.Width != st.openWinW || next.winSize.Height != st.openWinH
				if resized {
					st.openWinW, st.openWinH = next.winSize.Width, next.winSize.Height
					st.openAnchor = next.bounds
				} else if st.openAnchor.W > 0 && st.openAnchor.H > 0 {
					moved := math.Abs(float64(next.bounds.X-st.openAnchor.X)) > 12 ||
						math.Abs(float64(next.bounds.Y-st.openAnchor.Y)) > 12
					if moved {
						st.dismiss(false)
						return
					}
				} else {
					st.openWinW, st.openWinH = next.winSize.Width, next.winSize.Height
					st.openAnchor = next.bounds
				}
			}

			// Keyboard FocusVisible opens immediately when not suppressed/dismissed.
			effectiveFocusVis := next.focusVis && !st.focusSuppressed
			if !st.openSig.Peek() && effectiveFocusVis && !st.dismissed {
				st.tryOpen(true)
				return
			}

			// Evaluate initial external Hovered on first confirmed InView + ready layout.
			firstVisible := false
			if !initialHoverEvaluated && next.inView && next.anchorReady {
				initialHoverEvaluated = true
				firstVisible = true
			}

			// Restart hover dwell on restored availability, first visibility, or external Hovered/canHover transitions.
			rawHover := st.rawAnchorHovered()
			restored := (oldPrev.winHidden && !next.winHidden) ||
				(oldPrev.disabled && !next.disabled) ||
				(oldPrev.siblingDis && !next.siblingDis) ||
				(!oldPrev.anchorReady && next.anchorReady)
			if !rawHover {
				st.hoverSuppressed = false
				st.pendingGen++
				st.hoverDwell.Reset()
				st.scope.clearPending(st.token)
			} else if !st.openSig.Peek() && (firstVisible || restored || next.extHovered != oldPrev.extHovered || next.canHover != oldPrev.canHover) {
				if restored {
					st.pendingGen++
					st.hoverDwell.Reset()
				}
				// Defer through c.Post so HoverDwell.StartOnWith runs inside an active
				// window turn even when signals changed from outside a frame.
				scope, gen := st.scope, st.pendingGen
				epoch := scope.epoch()
				c.Post(func() {
					if st.alive && scope == st.scope && epoch == scope.epoch() && gen == st.pendingGen {
						st.startHoverOpen()
					}
				})
			}

			if st.openSig.Peek() {
				if st.isHeld() {
					st.leaveGrace.Reset()
				} else {
					// Defer LeaveGrace.Start onto a window turn when Watch flushed from external Set.
					c.Post(func() {
						if st.alive && st.openSig.Peek() {
							st.syncLeaveGrace()
						}
					})
				}
			}
		})
	})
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
					sz := st.winSizeReader.Get()
					maxH = min(maxH, max(float32(1), sz.Height-2*l.edge))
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
		panel.IgnoreInput(func() bool { return !st.openSig.Get() })
		panel.AccessHidden(func() bool { return !st.openSig.Get() })

		if st.opts.Interactive {
			panel.Role(ui.RoleDialog)
		} else {
			panel.Role(ui.RoleTooltip).KeepFocus()
		}
		mount.BindLabel(panel, st.opts.Label)

		panel.OnHover(func(in bool) {
			c := st.ctx()
			if c == nil || !st.alive || !st.openSig.Peek() {
				return
			}
			hovered := in && ui.Untrack(func() bool { return canHoverFor(c.Preferences()) })
			st.panelHoverSig.Set(hovered)
			st.notifyEnclosingHover(hovered)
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
			if hadFocus && anchor.Valid() && !st.effectiveDisabled() {
				st.focusSuppressed = true
				st.suppressNextFocusPreview = true
				if c := st.ctx(); c != nil {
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
			ui.Watch(panel.FocusWithin, func(in, _ bool) {
				if !st.alive {
					return
				}
				st.panelFocusSig.Set(in)
				if in {
					st.leaveGrace.Reset()
				} else if st.openSig.Peek() {
					st.syncLeaveGrace()
				}
			})
		}

		st.mountedPanel = panel
		st.publishPanel()
		ui.OnCleanup(func() {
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
				if c := st.ctx(); c != nil {
					withParentCard(c, st, st.content)
				}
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
		mount.KeyedUint64(readAttachRev, func(_ uint64) {
			k := lastAttach
			if k.overlap {
				overlay.Owner(st.token, func(_ ui.Element) {
					panel := ui.Box().Style(
						s.Attach(s.AnchorTopLeft, s.AnchorTopLeft),
						s.Margin(k.edge, 0, 0, k.edge),
					)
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
