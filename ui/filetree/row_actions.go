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
	rt.hoverActionSet[key] = ovInstID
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
		if rt.hoverActionSet[key] == ovInstID {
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

// Native Tab visits an attached layer immediately after its anchor's children.
// Anchor after the row controls so their own tab stops remain untouched.
func (rt *treeRuntime) mountRowActions(key string, row *mountedRow, inView ui.Reader[bool]) {
	var panel ui.Element
	mount.Session(func() (uint64, bool) {
		_ = rt.viewTick.Get()
		if !inView.Get() || !rt.allowHoverTrailingFor(key) || !rt.rowHasControls(key) {
			return 0, false
		}
		show := row.el.FocusWithin() || (rt.tr != nil && rt.tr.Focused() && rt.cursorSig.Get() == key) ||
			rt.hoveredRowSig.Get() == key || rt.hoverOverlayHoverSig.Get() == key || (panel.Valid() && panel.FocusWithin())
		if !show && rt.reverseRow.Get() != key {
			return 0, false
		}
		return rt.modelIDSig.Get(), true
	}, func(uint64) {
		item := rt.boundModel.keys.item(key)
		cell := rt.trackHoverPlacement(key)
		anchor := ui.Box().Style(s.Position(s.Absolute), s.Top(0), s.Size(0, 0), s.Dynamic(func() s.Attr {
			cell.rev.Get()
			return s.InsetEnd(cell.val.insetEnd)
		}))
		ui.AttachTo(anchor, ui.Placement{Align: s.End, EdgeMargin: -1}, func(ov ui.Element) {
			panel = ov
			ui.OnCleanup(func() { panel = ui.Element{} })
			ov.Role(ui.RoleNone).Style(s.Direction(s.Horizontal), s.Height(rt.rowHeight), s.Align(s.Center))
			var ok bool
			ov.Children(func() { ok = ui.Untrack(func() bool { return rt.o.HoverTrailing(item) }) })
			if !ok {
				ov.Hidden(true)
				return
			}
			rt.bindHoverAction(key, ov)
		})
	})
}
