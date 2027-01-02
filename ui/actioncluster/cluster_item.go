package actioncluster

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func (ctrl *clusterControl) mountItem(key string, tr *clusterTransition, look *clusterAppearance, layout *clusterLayout) {
	c := ui.Current()
	// For keeps this row when the key survives a reorder or replacement.
	// Resolve the current item for each binding rather than capturing a row.
	peek := func() resolvedItem {
		_, ri, _ := ctrl.items.Peek().lookup(key)
		return ri
	}
	read := func() resolvedItem {
		_, ri, _ := ctrl.items.Get().lookup(key)
		return ri
	}
	label := func() string { return read().item.Label }
	hovered, pressed := ui.NewSignal(false), ui.NewSignal(false)
	btn := ui.ButtonBase().
		Style(layout.itemCircle(key)).
		HitTest(func(x, y float32, _ ui.Rect) bool {
			return !tr.animating.Peek() || ctrl.hitMovingItem(key, x, y)
		}).
		Label(label).
		Disabled(func() bool { return read().item.Disabled })
	if ctrl.st.keepFocus {
		btn.KeepFocus()
	}
	hadFocus := false
	btn.OnFocus(func(in bool) {
		hadFocus = in && ui.Untrack(btn.Focused)
		if !in {
			ctrl.st.focusedItemBlur = true
		}
	})
	ctrl.buttons[key] = btn
	ui.OnCleanup(func() {
		if ctrl.buttons[key] == btn {
			delete(ctrl.buttons, key)
		}
		ctrl.st.setItemHovered(key, false)
		if !hadFocus || !ctrl.alive {
			return
		}
		if ctrl.open.Peek() {
			if !ctrl.focusedButton().Valid() {
				ctrl.focusFallbackInsideOverlay(ctrl.items.Peek().items, layout.snap.Peek().placedCount())
			}
		}
	})

	readers.WatchInt(func() int {
		it := read().item
		if it.KeepOpen || it.Active {
			return int(ui.RoleMenuItemCheckBox)
		}
		return int(ui.RoleMenuItem)
	}, func(role, _ int) {
		if ctrl.alive && btn.Valid() {
			// Role alone leaves the cached accessibility subtree unchanged.
			btn.Role(ui.AccessRole(role)).Repaint()
		}
	})
	btn.Checked(func() bool { return read().item.Active })
	paintutil.BindFocusRing(btn, look.tokens, nil)
	attachClusterTooltip(btn, label, look.tipTokens)

	btn.OnHover(func(in bool) {
		hovered.Set(in)
		if !in {
			pressed.Set(false)
		}
		ctrl.st.setItemHovered(key, in)
		ctrl.syncHoverLeave()
	})
	mount.ObservePress(btn, pressed.Set)
	blocked := mount.GuardTargetRelease(btn, func() func() bool {
		opening := ctrl.st.openGen
		return func() bool { return ctrl.st.openGen == opening }
	})
	btn.OnClick(func() {
		if !blocked() {
			ctrl.activateItemByKey(key, false)
		}
	})

	ctrl.mountItemFace(c, btn, peek, read, hovered, pressed, tr, look, layout)
}

func (ctrl *clusterControl) mountItemShortcutAndBadge(
	key string,
	shortcutHost ui.Element,
	animating *ui.Signal[bool],
	look *clusterAppearance,
	layout *clusterLayout,
) {
	c := ui.Current()
	read := func() resolvedItem {
		_, ri, _ := ctrl.items.Get().lookup(key)
		return ri
	}
	activate := func() { ctrl.activateItemByKey(key, true) }
	mountItemShortcut(c, shortcutHost, read, activate)
	mountItemShortcutBadge(key, read, animating, look, layout)
}

func mountItemShortcut(c *ui.Context, shortcutHost ui.Element, read func() resolvedItem, activate func()) {
	// The DynamicOn owner retires the old shortcut even if the button
	// itself stays mounted under the same key.
	ui.DynamicOn(func() ui.Key {
		cur := read()
		if !cur.hasShortcut || cur.item.Disabled {
			return ui.KeyUnknown
		}
		return cur.shortcutKey
	}, func(sk ui.Key) {
		if sk != ui.KeyUnknown {
			shortcutHost.OverlayShortcut(0, sk, func() {
				if !c.ShortcutRepeated() && !c.FocusTakesText() {
					activate()
				}
			})
		}
	})
}

func (ctrl *clusterControl) mountItemFace(
	c *ui.Context,
	btn ui.Element,
	peek, read func() resolvedItem,
	hovered, pressed *ui.Signal[bool],
	tr *clusterTransition,
	look *clusterAppearance,
	layout *clusterLayout,
) {
	var face ui.Element
	btn.Children(func() {
		face = clusterFace().Hidden(tr.animating)
		paintutil.RepaintOnWindowState(face)
		face.DrawOver(func(p *ui.Painter, r ui.Rect) {
			if tr.animating.Peek() {
				return
			}
			cur := peek().item
			pal := *look.palette.Peek()
			hov := !cur.Disabled && hovered.Peek()
			prs := !cur.Disabled && pressed.Peek()
			var phase float32
			var pulsing bool
			if cur.Pulse && pal.statusColor(cur.Status).A > 0 && !tr.reduced.Peek() && !cur.Disabled && !ctrl.paintDisabled() && !p.Disabled() {
				phase, pulsing = pulsePhaseAt(c, p, r)
				if pulsing {
					motion.RequestFrame(p, tr.ambient.Peek())
				}
			}
			paintSettledItemForeground(p, r, pal, cur, layout.snap.Peek().iconSize, hov, prs, pulsing, phase)
		})
	})

	type itemFaceKey struct {
		palette                          *clusterPalette
		icon                             *ui.SVG
		active, disabled, danger         bool
		status                           StatusTone
		pulse, reduced, hovered, pressed bool
		animating, unavailable           bool
	}
	paintutil.RepaintOn(func() any {
		cur := read().item
		return itemFaceKey{
			palette:     look.palette.Get(),
			icon:        cur.Icon,
			active:      cur.Active,
			disabled:    cur.Disabled,
			danger:      cur.Danger,
			status:      cur.Status,
			pulse:       cur.Pulse,
			reduced:     tr.reduced.Get(),
			hovered:     hovered.Get(),
			pressed:     pressed.Get(),
			animating:   tr.animating.Get(),
			unavailable: ctrl.anchor.unavailable.Get(),
		}
	}, face)
}

func mountItemShortcutBadge(
	key string,
	read func() resolvedItem,
	animating *ui.Signal[bool],
	look *clusterAppearance,
	layout *clusterLayout,
) {
	ui.Show(func() bool {
		return !animating.Get() && read().hasShortcut
	}, func() {
		ui.Box().
			Style(
				layout.shortcutBadge(key, look),
				s.Background(func() s.Color { return look.palette.Get().badgeBg }),
				s.BorderWidth(theme.BorderWidthBase),
				s.BorderColor(func() s.Color { return look.palette.Get().badgeBorder }),
			).
			IgnoreInput(true).
			AccessHidden(true).
			Children(func() {
				ui.Text(func() string { return read().badgeText }).
					Style(
						s.Font(func() string { return look.tokens.Get().Typography.MonoFont }),
						s.FontSize(func() float32 { return look.tokens.Get().Typography.Micro }),
						s.LineHeight(theme.LineHeightCompact),
						s.FontWeight(600),
						s.NoWrap(true),
						s.TextColor(func() s.Color { return look.palette.Get().badgeText }),
					)
			})
	})
}
