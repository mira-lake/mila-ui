package actioncluster

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
)

type clusterOverlayKey uint64

func mountClusterOverlay(ctrl *clusterControl, tr *clusterTransition, look *clusterAppearance, layout *clusterLayout) {
	overlay.Owner(clusterOverlayKey(ctrl.anchor.host.ID()), func(layer ui.Element) {
		ctrl.mountDismissal(layer)
		mountClusterShadows(ctrl.open, tr.animating, look, layout)
		tr.mountCanvas(ctrl, look, layout)
		ui.Show(ctrl.open, func() {
			keepFocus := ctrl.st.keepFocus
			scope := ui.Box().Style(paintutil.CanvasStyle).PassThrough(true)
			if keepFocus {
				scope.KeepFocus()
			}
			// Take Escape on the focus chain before tooltips, and as an
			// overlay shortcut when focus is outside the cluster.
			scope.OnKey(func(k ui.KeyEvent) bool {
				return mount.RepeatActivation(k) || k.Mods == 0 && ctrl.navigate(k.Key, false)
			})
			scope.OverlayShortcut(0, ui.KeyEscape, func() { ctrl.escape() })
			scope.Children(func() {
				shortcutHost := mountShortcutHost(scope)
				ctrl.mountCloseButton(tr.animating, look, layout)
				// A row can become disabled without changing the visible count.
				readers.WatchFunc(func() int {
					_ = ctrl.items.Get()
					return layout.snap.Get().placedCount()
				}, func(placed, _ int) {
					if ctrl.alive && ctrl.open.Peek() {
						ctrl.transferFocusBeforeOverflow(placed)
					}
				}, nil)
				forKeys(layout.placedIDs, func(key string) {
					ctrl.mountItem(key, tr, look, layout)
				})
				forKeys(layout.placedShortcutIDs, func(key string) {
					ctrl.mountItemShortcutAndBadge(key, shortcutHost, tr.animating, look, layout)
				})
			})
		})
	})
}

func (ctrl *clusterControl) mountDismissal(layer ui.Element) {
	// Retire disabled actions before overlay navigation can move focus.
	// Direct activation and shortcuts still check at dispatch.
	mount.ObserveInput(layer, func(ev ui.InputEvent) {
		if ev.Kind == ui.InputKeyDown || ev.Kind == ui.InputKeyUp || ev.Kind == ui.InputPointerUp {
			ctrl.checkOpenTrigger()
		}
	})

	ui.Show(func() bool {
		return ctrl.open.Get() && !(ctrl.hoverOpen && ctrl.openedByHover.Get())
	}, func() {
		backdrop := ui.Box().Style(paintutil.CanvasStyle)
		if ctrl.st.keepFocus {
			backdrop.KeepFocus()
		}
		bindOverlayClick(backdrop, nil, func() { ctrl.dismiss(false) })
	})

	// A hover opening keeps the gaps between circles hot but lets
	// pointer input outside the corridor reach the underlying page.
	ui.Show(func() bool {
		return ctrl.open.Get() && ctrl.hoverOpen && ctrl.openedByHover.Get()
	}, func() {
		ui.Box().
			Style(paintutil.CanvasStyle).
			AccessHidden(true).
			HitTest(func(x, y float32, _ ui.Rect) bool {
				return ctrl.st.pointNearCorridor(x, y)
			}).
			OnHover(func(in bool) {
				ctrl.st.corridorHovered = in
				ctrl.syncHoverLeave()
			})
		ui.OnCleanup(func() { ctrl.st.corridorHovered = false })
	})
}

func mountClusterShadows(open, animating *ui.Signal[bool], look *clusterAppearance, layout *clusterLayout) {
	ui.Show(func() bool {
		return look.tokens.Get().Shadow.Floating.Color.A > 0
	}, func() {
		shadow := func(circle s.Attr) {
			ui.Box().Style(
				circle,
				s.Background(func() s.Color { return look.palette.Get().surface }),
				s.Shadow(func() []s.BoxShadow { return []s.BoxShadow{look.tokens.Get().Shadow.Floating.BoxShadow()} }),
			).IgnoreInput(true).AccessHidden(true)
		}
		shadow(layout.triggerCircle())
		ui.Show(func() bool {
			return open.Get() && !animating.Get()
		}, func() {
			forKeys(layout.placedIDs, func(key string) {
				shadow(layout.itemCircle(key))
			})
		})
	})
}

func mountShortcutHost(scope ui.Element) ui.Element {
	c := ui.Current()
	return ui.Box().
		Style(s.Position(s.Absolute), s.Size(0)).
		PassThrough(true).
		AccessHidden(true).
		Hidden(func() bool {
			// KeysDown changes before shortcut matching, but not on repeats.
			// Recheck when a held shortcut moves focus out to an editor.
			_ = c.KeysDown()
			_ = scope.FocusWithin()
			return c.FocusTakesText()
		})
}

func (ctrl *clusterControl) mountCloseButton(animating *ui.Signal[bool], look *clusterAppearance, layout *clusterLayout) {
	hovered, pressed := ui.NewSignal(false), ui.NewSignal(false)
	btn := ui.ButtonBase().
		Style(layout.triggerCircle()).
		Role(ui.RoleMenuButton).
		Expanded(true).
		Label(func() string { return look.closeLabel() })
	if ctrl.st.keepFocus {
		btn.KeepFocus()
	}
	ctrl.closeBtn = btn
	ui.OnCleanup(func() {
		ctrl.closeBtn = ui.Element{}
		ctrl.st.closeBtnHovered = false
	})
	paintutil.BindFocusRing(btn, look.tokens, nil)

	suppressTip := ctrl.suppressCloseTip
	leftWhileSuppressed := false
	releaseTip := func() {
		leftWhileSuppressed = false
		suppressTip.Set(false)
	}
	btn.OnHover(func(in bool) {
		ctrl.st.closeBtnHovered = in
		hovered.Set(in)
		if !in {
			pressed.Set(false)
			if suppressTip.Peek() {
				if !ui.Untrack(btn.Focused) {
					releaseTip()
				} else {
					leftWhileSuppressed = true
				}
			}
		} else if leftWhileSuppressed && suppressTip.Peek() {
			releaseTip()
		}
		ctrl.syncHoverLeave()
	})
	btn.OnFocus(func(focused bool) {
		if !focused {
			ctrl.st.focusedItemBlur = true
		}
		if !focused && suppressTip.Peek() && !hovered.Peek() {
			releaseTip()
		}
	})
	attachClusterTooltip(btn, func() string {
		if suppressTip.Get() {
			return ""
		}
		return look.closeLabel()
	}, look.tipTokens)
	bindOverlayClick(btn, pressed, func() {
		if ctrl.checkOpenTrigger() {
			ctrl.armHoverSuppress()
			ctrl.dismiss(true)
		}
	})

	var face ui.Element
	btn.Children(func() {
		face = clusterFace().Hidden(animating)
		face.DrawOver(func(p *ui.Painter, r ui.Rect) {
			if !animating.Peek() {
				pal := *look.palette.Peek()
				paintTriggerForeground(p, r, pal.triggerPalette, layout.snap.Peek().iconSize, 1, look.peekIcon(), look.peekCloseIcon(), hovered.Peek(), pressed.Peek(), false)
			}
		})
	})

	type closeFaceKey struct {
		palette                     *clusterPalette
		icon, closeIcon             *ui.SVG
		hovered, pressed, animating bool
	}
	paintutil.RepaintOn(func() any {
		return closeFaceKey{
			palette:   look.palette.Get(),
			icon:      look.readIcon(),
			closeIcon: look.readCloseIcon(),
			hovered:   hovered.Get(),
			pressed:   pressed.Get(),
			animating: animating.Get(),
		}
	}, face)
}
