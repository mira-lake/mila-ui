package tabs

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/tabscore"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const tabAutoScrollStep = 12 * time.Millisecond

var (
	tabNeighborSpring = ui.Animation{
		Spring: ui.SpringOptions{Duration: 210 * time.Millisecond, Bounce: .03},
	}
	tabSettleSpring = ui.Animation{
		Spring: ui.SpringOptions{Duration: 190 * time.Millisecond, Bounce: .02},
	}
)

type tabDragHost struct {
	core         tabscore.DragState
	observeInput func(ui.InputEvent)
}

// The viewport receives the release only when it is hit. A later hover can
// already be elsewhere by the time DragEnded is delivered to the source tab.
func (d *tabDragHost) observeRelease(ev ui.InputEvent) {
	switch ev.Kind {
	case ui.InputPointerDown:
		d.core.ObservePointerDown(int(ev.Button))
	case ui.InputPointerUp:
		d.core.ObservePointerUp(int(ev.Button), ev.Canceled, ev.X, ev.Y)
	}
}

func (d *tabDragHost) pointerX(list, viewport ui.Element) (float32, bool) {
	if rx, ry, inside := d.core.ReleasePoint(); inside {
		wx, wy := viewport.LocalToWindow(rx, ry)
		x, _, ok := list.WindowToLocal(wx, wy)
		return x, ok
	}
	x, _, _ := list.PointerPosition()
	return x, false
}

type tabDragCommitEnv struct {
	local      *tabsLocal
	items      []Item
	selectedID string
	disabled   bool
	onReorder  func(string, int)
}

func stepTabDrag(
	c *ui.Context,
	local *tabsLocal,
	list, viewport ui.Element,
	elements, shells []ui.Element,
	items []Item,
	selectedID string,
	o Options,
	canReorder, rtl, reduced bool,
) (activeIdx, targetIdx int) {
	d := &local.drag
	itemList := tabItemList(items)
	if !canReorder {
		// A pointer can stay down across hide/disable and then resume sending
		// moves. Keep the original press canceled until that press is gone.
		if pressID := d.core.PressID(); pressID != "" {
			if idx := tabscore.IndexByID(itemList, pressID); idx >= 0 {
				if _, _, held := elements[idx].Dragged(); held {
					d.core.CancelPress()
					return -1, -1
				}
			}
		}
		d.core.ResetAll()
		return -1, -1
	}

	if d.observeInput == nil {
		d.observeInput = d.observeRelease
	}
	viewport.ObserveInput(d.observeInput)
	cur := -1
	if pressID := d.core.PressID(); pressID != "" {
		cur = tabscore.IndexByID(itemList, pressID)
		if cur < 0 {
			d.core.ResetActive()
		}
	} else if !d.core.AwaitingCommit() {
		for i, item := range items {
			if item.Disabled {
				continue
			}
			// Poll every enabled tab so it can receive the next native press.
			if _, _, held := elements[i].Dragged(); held && cur < 0 {
				cur = i
			}
		}
	}

	if cur >= 0 {
		el := elements[cur]
		dx, _, held := el.Dragged()
		sysCanceled := el.PressCanceled()
		ptrX, releasedInside := d.pointerX(list, viewport)
		if d.core.PressID() == "" {
			box := shells[cur].LayoutBounds()
			tabscore.BeginDragPress(&d.core, itemList, cur, ptrX, dx, box.X, box.W, list.LayoutBounds().X)
		}
		lb := toCoreRect(list.LayoutBounds())
		if tabscore.BeginDragTrack(&d.core, itemList, cur, lb, dx, held) {
			// LayoutBounds excludes drag and spring translations. Keep the original
			// IDs and grab point while updating the list-relative slots in place.
			allMeasured := true
			for i, sh := range shells {
				if !d.core.UpdateSlotBounds(i, toCoreRect(sh.LayoutBounds()), lb) {
					d.core.AbortUnmeasuredTrack()
					allMeasured = false
					break
				}
			}
			if allMeasured {
				d.core.MarkLifted()
			}
		}
		if held {
			if d.core.IsLifted() {
				if list.Shortcut(0, ui.KeyEscape) {
					d.core.CancelByEscape(cur, reduced)
				} else {
					autoScrollStripOnDrag(c, &local.strip, viewport, &d.core, rtl)
					d.core.UpdatePosition(ptrX, cur, rtl)
				}
			}
		} else {
			_, _, ended := el.DragEnded()
			if commitID, shouldCommit := d.core.FinishRelease(cur, ended, releasedInside, sysCanceled, ptrX, rtl, reduced); shouldCommit {
				commitEnv := &tabDragCommitEnv{
					local:      local,
					items:      items,
					selectedID: selectedID,
					disabled:   o.Disabled,
					onReorder:  o.OnReorder,
				}
				list.SetChanged().OnChange(func() {
					to, valid := tabscore.ValidateCommitDrag(&commitEnv.local.drag.core, tabItemList(commitEnv.items), commitID, commitEnv.disabled, commitEnv.onReorder != nil)
					if !valid {
						commitEnv.local.stripState.SuppressRevealOnce = false
						return
					}
					commitEnv.local.stripState.SuppressRevealOnce = commitID != commitEnv.selectedID
					commitEnv.onReorder(commitID, to)
				})
			}
		}
	}

	var dragOffsetX float32
	var slots []tabscore.Slot
	activeIdx, targetIdx, dragOffsetX, slots = d.core.ActiveDragPose(cur)
	applyTabPoses(c, list, elements, shells, items, &d.core, activeIdx, targetIdx, dragOffsetX, slots, rtl, reduced, o)
	return activeIdx, targetIdx
}

func applyTabPoses(
	c *ui.Context,
	list ui.Element,
	elements, shells []ui.Element,
	items []Item,
	d *tabscore.DragState,
	activeIdx, targetIdx int,
	dragOffsetX float32,
	slots []tabscore.Slot,
	rtl, reduced bool,
	o Options,
) {
	if activeIdx >= 0 {
		liftY := float32(0)
		if o.Variant == Deck {
			liftY = -1.5
		}
		shells[activeIdx].Translate(dragOffsetX, liftY).ZIndex(10)
		elements[activeIdx].Cursor(ui.CursorGrabbing)
		tok := theme.TokensOf(c)
		mark := tabMark(tok, o.Accent)
		styleDraggedTab(elements[activeIdx], o, tok, mark)

		step := slots[activeIdx].W + theme.SpaceMicro
		for i := range shells {
			if i == activeIdx {
				continue
			}
			shift := tabscore.NeighborShiftX(i, activeIdx, targetIdx, step, rtl)
			if reduced {
				if shift != 0 {
					shells[i].Translate(shift, 0)
				}
			} else {
				shells[i].AnimatePose(ui.Pose{X: shift}, tabNeighborSpring)
			}
		}

		// Paint a sculpted recessed cavity plus a floor-gutter magnetic landing bar
		// so the target slot reads clearly both mid-cross and immediately before drop,
		// without a perimeter dashed stroke colliding parallel to the card's border.
		isDeck := o.Variant == Deck
		fill, rim := tok.Surface.Inset, tok.Border.Subtle
		wellRadius := theme.NestedRadius(tok.Radius.Control, 1)
		list.Draw(func(p *ui.Painter, r ui.Rect) {
			spec := tabscore.DragWellGeometry(toCoreRect(r), slots, activeIdx, targetIdx, rtl, isDeck)
			if !spec.Show {
				return
			}
			well := fromCoreRect(spec.Well)
			p.Fill(well, fill, wellRadius)
			p.Stroke(well, rim, wellRadius, 1)
			p.Fill(fromCoreRect(spec.Bar), mark, 1)
		})
		return
	}

	if !d.BeginIdleSettle(reduced) {
		return
	}
	for i, item := range items {
		action, residual := d.StepSettleItem(item.ID)
		switch action {
		case tabscore.SettleSeed:
			shells[i].ZIndex(5).AnimatePose(ui.Pose{X: residual}, tabSettleSpring)
			c.Invalidate()
		case tabscore.SettleFinish:
			shells[i].AnimatePose(ui.Pose{}, tabSettleSpring)
		case tabscore.SettleNeighborReset:
			shells[i].AnimatePose(ui.Pose{}, tabNeighborSpring)
		}
	}
	d.EndIdleSettle()
}

func autoScrollStripOnDrag(c *ui.Context, strip *ui.ScrollState, viewport ui.Element, d *tabscore.DragState, rtl bool) {
	if strip.MaxX <= 0 {
		return
	}
	ptrX, _, inside := viewport.PointerPosition()
	next, scrolled, schedule := d.StepAutoScroll(ptrX, inside, viewport.LayoutBounds().W, strip.X, strip.MaxX, rtl, c.Now(), tabAutoScrollStep)
	if scrolled {
		strip.X = next
	}
	if schedule {
		c.After(16 * time.Millisecond)
	}
}
