package filetree

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
)

func (rt *treeRuntime) bindHoverAction(key string, ov ui.Element) {
	// Record active hover-action overlay so the row fades Modified/ContainsChanges/Status.
	rt.nextHoverInst++
	ovInstID := rt.nextHoverInst
	rt.hoverActionSet[key] = ov
	rt.hoverActionVer.Set(rt.hoverActionVer.Peek() + 1)
	ov.OnClick(func() {})
	ovHovered := false
	ov.OnHover(func(in bool) {
		if !rt.alive {
			return
		}
		ovHovered = in
		if in {
			rt.hoverOverlayInst = ovInstID
			rt.hoverOverlayHoverSig.Set(key)
		} else {
			rt.c.Post(func() {
				if rt.alive && !ovHovered && rt.hoverOverlayInst == ovInstID && rt.hoverOverlayHoverSig.Peek() == key {
					rt.hoverOverlayInst = 0
					rt.hoverOverlayHoverSig.Set("")
				}
			})
		}
	})
	ov.OnKey(func(k ui.KeyEvent) bool {
		if k.Mods == 0 && k.Key == ui.KeyEscape && ui.Untrack(ov.FocusWithin) {
			if rt.tr != nil && rt.tr.Valid() {
				rt.tr.Focus(ui.FocusOptions{PreventScroll: true})
			}
			return true
		}
		return false
	})
	ui.Watch(ov.FocusWithin, func(foc, _ bool) {
		if !rt.alive {
			return
		}
		if foc {
			rt.hoverOverlayFocusInst = ovInstID
			rt.hoverOverlayFocusSig.Set(key)
		} else if rt.hoverOverlayFocusInst == ovInstID && rt.hoverOverlayFocusSig.Peek() == key {
			rt.hoverOverlayFocusInst = 0
			rt.hoverOverlayFocusSig.Set("")
		}
	})

	ui.OnCleanup(func() {
		ovHovered = false
		if rt.hoverActionSet[key] == ov {
			delete(rt.hoverActionSet, key)
			rt.hoverActionVer.Set(rt.hoverActionVer.Peek() + 1)
		}
		if rt.hoverOverlayInst == ovInstID && rt.hoverOverlayHoverSig.Peek() == key {
			rt.hoverOverlayInst = 0
			rt.hoverOverlayHoverSig.Set("")
		}
		if rt.hoverOverlayFocusInst == ovInstID && rt.hoverOverlayFocusSig.Peek() == key {
			rt.hoverOverlayFocusInst = 0
			rt.hoverOverlayFocusSig.Set("")
		}
	})
}

// Shift+Tab visits the preceding row's last action before focus reaches
// that row. Offer it to native traversal for this event only.
func (rt *treeRuntime) prepareReverseTab() {
	if rt.tr == nil || !rt.tr.Valid() || ui.Untrack(rt.tr.Focused) || rt.hoverOverlayFocusSig.Peek() != "" || !rt.availableMemo.Peek() {
		return
	}
	_, before := rt.tr.Visible()
	if ui.Untrack(rt.tr.FocusWithin) {
		for _, row := range rt.mountedRows {
			if ui.Untrack(row.el.FocusWithin) {
				before = row.row.Index()
				break
			}
		}
	}
	for key, row := range rt.mountedRows {
		if row.row.Index() == before-1 && rt.rowHasControls(key) {
			rt.reverseRow.Set(key)
			rt.c.Post(func() {
				if rt.alive && rt.reverseRow.Peek() == key {
					rt.reverseRow.Set("")
				}
			})
			return
		}
	}
}

func (rt *treeRuntime) rowHasControls(key string) bool {
	if rt.o.Trailing != nil {
		return true
	}
	n := rt.boundModel.node(key)
	return rt.o.Read != nil && n != nil && n.Directory && n.Error != "" && !n.Loading
}

// Mount after permanent controls for Tab order and inside the row for clipping.
func (rt *treeRuntime) mountRowActions(key string, row *mountedRow, inView ui.Reader[bool]) {
	mount.Session(func() (uint64, bool) {
		_ = rt.viewTick.Get()
		if !inView.Get() || !rt.allowHoverTrailingFor(key) || !rt.rowHasControls(key) {
			return 0, false
		}
		show := row.el.FocusWithin() || (rt.tr != nil && rt.tr.Focused() && rt.cursorSig.Get() == key) ||
			rt.hoveredRowSig.Get() == key || rt.hoverOverlayHoverSig.Get() == key
		// An earlier action can take focus before Tab reaches the cursor.
		// A text-only trailing slot cannot reveal that row on its own.
		if !show && rt.cursorSig.Get() == key && rt.tr != nil && rt.tr.FocusWithin() {
			rt.hoverActionVer.Get()
			for k, panel := range rt.hoverActionSet {
				if before := rt.mountedRows[k]; before != nil && before.row.Index() < row.row.Index() && panel.FocusWithin() {
					show = true
					break
				}
			}
		}
		if !show && rt.reverseRow.Get() != key {
			return 0, false
		}
		// The same item can gain or lose file-only actions in place.
		id := rt.modelIDSig.Get() << 1
		if rt.boundModel.node(key).Directory {
			id |= 1
		}
		return id, true
	}, func(uint64) {
		item := rt.boundModel.keys.item(key)
		// Keep the button inside the row even if the trailing slots
		// leave less room than its natural width.
		host := ui.Row().PassThrough(true)
		var ov ui.Element
		var ok bool
		host.Children(func() {
			ov = ui.Row().Role(ui.RoleNone).Style(s.MarginStart(s.AutoMargin), s.NoShrink(true), s.Align(s.Center))
			ov.Children(func() { ok = ui.Untrack(func() bool { return rt.o.HoverTrailing(item) }) })
		})
		if !ok {
			host.Hidden(true)
			return
		}
		host.Style(
			s.Position(s.Absolute), s.Top(0), s.Bottom(0), s.InsetStart(0),
			s.InsetEnd(func() float32 {
				rt.viewTick.Get()
				inset := rt.hoverEndInset()
				if fixed := row.protected; fixed.Valid() {
					w := fixed.Size().Get().Width
					if w == 0 {
						w, _ = fixed.MeasureWithin(1e30, 1e30)
					}
					inset += w
				}
				return inset
			}),
		)
		rt.bindHoverAction(key, ov)
	})
}
