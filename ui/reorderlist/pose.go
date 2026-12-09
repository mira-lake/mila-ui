package reorderlist

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/draggeom"
	"github.com/mira-lake/mila-ui/internal/uishared/dragmotion"
	"github.com/mira-lake/mila-ui/internal/uishared/uimath"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func applyRowPoses(
	c *ui.Context,
	list ui.Element,
	rows []ui.Element,
	grips []ui.Element,
	surfaces []ui.Element,
	items []Item,
	d *dragState,
	visualActive bool,
	activeIdx, targetIdx int,
	slots []rowSlot,
	gap float32,
	reduced bool,
	o Options,
	selection theme.SelectionTokens,
) {
	tok := theme.TokensOf(c)
	flatSurface := o.Surface == SurfaceInset || o.Surface == SurfaceFlush
	rtl := c.Direction() == ui.RightToLeft
	selectedMark := func(i int) ui.Color {
		if o.SelectedID != "" && items[i].ID == o.SelectedID {
			return selection.Mark
		}
		return ui.Transparent
	}

	if visualActive && activeIdx >= 0 && activeIdx < len(rows) && len(slots) == len(rows) {
		visY := d.dragVisualY
		if p := d.commit; p != nil {
			visY = p.visualY
		}
		dragOffsetY := visY - slots[activeIdx].y
		cursor := ui.CursorGrabbing
		if d.disallowedTarget {
			cursor = ui.CursorNotAllowed
		}
		rows[activeIdx].Translate(0, dragOffsetY).ZIndex(20).Cursor(cursor)
		grips[activeIdx].Cursor(cursor)
		if surfaces[activeIdx].Valid() {
			surfaces[activeIdx].Cursor(cursor)
		}
		styleLiftedRow(tok, rows[activeIdx], grips[activeIdx], selection, selectedMark(activeIdx), true, d.disallowedTarget, flatSurface, rtl)

		step := slots[activeIdx].h + gap
		for i := range rows {
			if i == activeIdx {
				continue
			}
			shift := draggeom.NeighborShift(i, activeIdx, targetIdx, step)
			if reduced {
				if shift != 0 {
					rows[i].Translate(0, shift)
				}
			} else {
				rows[i].AnimatePose(ui.Pose{Y: shift}, neighborSpring)
			}
		}

		// Recessed landing slot well (visible across Light, Dark, and Pure Black themes).
		landX := slots[activeIdx].x
		landY := slotLandingY(slots, activeIdx, targetIdx)
		landW := slots[activeIdx].w
		landH := slots[activeIdx].h
		disallowed := d.disallowedTarget
		fill, rim := tok.Surface.Inset, selection.Border
		if disallowed {
			rim = tok.Status.Danger.Border
		}
		const inset = float32(1)
		radius := theme.NestedRadius(tok.Radius.Panel, inset)
		if flatSurface {
			radius = tok.Radius.Control
		}
		list.Draw(func(p *ui.Painter, r ui.Rect) {
			if landW <= 12 || landH <= 12 {
				return
			}
			well := ui.Rect{
				X: r.X + landX + inset,
				Y: r.Y + landY + inset,
				W: landW - inset*2,
				H: landH - inset*2,
			}
			p.Fill(well, fill, radius)
			p.Stroke(well, rim, radius, 1)
			if flatSurface && !disallowed {
				rail := ui.Rect{
					X: well.X + 4,
					Y: well.Y + 6,
					W: 2.5,
					H: max(6, well.H-12),
				}
				if rtl {
					rail.X = well.X + well.W - 4 - rail.W
				}
				p.Fill(rail, selection.Mark, 1.25)
			}
		})
		return
	}

	// Tactile press elevation while handle is held prior to crossing dragThreshold.
	pressIdx := -1
	if d.pressID != "" && !d.canceled && !d.lifted {
		pressIdx = itemIndexByID(items, d.pressID)
	}

	dropGlowIdx := -1
	if d.dropGlowID != "" {
		now := c.Now()
		if !reduced && now.Before(d.dropGlowUntil) {
			dropGlowIdx = itemIndexByID(items, d.dropGlowID)
			c.After(d.dropGlowUntil.Sub(now) + dragmotion.TimerTickPad)
		} else {
			d.dropGlowID = ""
			d.dropGlowUntil = time.Time{}
		}
	}

	if reduced {
		if pressIdx >= 0 && pressIdx < len(rows) {
			rows[pressIdx].ZIndex(10)
			grips[pressIdx].Cursor(ui.CursorGrabbing)
			styleLiftedRow(tok, rows[pressIdx], grips[pressIdx], selection, selectedMark(pressIdx), false, false, flatSurface, rtl)
		}
		clear(d.settles)
		d.settleDeclined = false
		d.skipNeighborPose = false
		return
	}

	returnSpring := neighborSpring
	if d.settleDeclined {
		returnSpring = declineSpring
	}

	needInvalidate := false
	for i, item := range items {
		if i == pressIdx {
			rows[i].ZIndex(10)
			grips[i].Cursor(ui.CursorGrabbing)
			styleLiftedRow(tok, rows[i], grips[i], selection, selectedMark(i), false, false, flatSurface, rtl)
			if sp, ok := d.settles[item.ID]; ok {
				rows[i].Translate(0, sp.residual)
			}
			continue
		}
		if i == dropGlowIdx {
			if flatSurface {
				styleRowOverlay(rows[i], selection.Mark, tok.Radius.Panel, selectedMark(i), true, rtl)
			} else {
				rows[i].Border(1, selection.Mark)
			}
		}
		if sp, ok := d.settles[item.ID]; ok {
			anim := neighborSpring
			if sp.primary {
				anim = settleSpring
				if sp.velocity != 0 {
					anim.Spring.Velocity = sp.velocity
				}
			}
			if sp.declined {
				anim = declineSpring
			}
			if sp.needBreak {
				if sp.primary {
					rows[i].ZIndex(8)
				}
				rows[i].Translate(0, sp.residual)
				sp.needBreak = false
				d.settles[item.ID] = sp
				needInvalidate = true
				continue
			}
			if !sp.seeded {
				if sp.primary {
					rows[i].ZIndex(8)
				}
				rows[i].AnimatePose(ui.Pose{Y: sp.residual}, anim)
				sp.seeded = true
				d.settles[item.ID] = sp
				needInvalidate = true
				continue
			}
			delete(d.settles, item.ID)
			if len(d.settles) == 0 {
				d.settleDeclined = false
			}
			rows[i].AnimatePose(ui.Pose{}, anim)
			continue
		}
		if d.skipNeighborPose {
			continue
		}
		rows[i].AnimatePose(ui.Pose{}, returnSpring)
	}
	if needInvalidate {
		c.Invalidate()
	}
	d.skipNeighborPose = false
}

func styleLiftedRow(tok theme.Tokens, row, grip ui.Element, selection theme.SelectionTokens, mark ui.Color, fullLift, disallowed, flatSurface, rtl bool) {
	fill, border, shadow := tok.Surface.Raised, selection.Border, tok.Shadow.Card
	if fullLift {
		fill, border, shadow = tok.Surface.Overlay, selection.Mark, tok.Shadow.Floating
	}
	if disallowed {
		border = tok.Status.Danger.Mark
	}
	if tok.Mode == theme.AppearanceBlack {
		fill = tok.Surface.Hover
	}
	shadow.Apply(row.Radius(tok.Radius.Panel).Background(fill))
	if tok.Mode == theme.AppearanceDark {
		row.InsetShadow(0, 1, 0, 0, tok.Border.Hairline)
	}
	if flatSurface {
		styleRowOverlay(row, border, tok.Radius.Panel, mark, true, rtl)
	} else {
		row.Border(1, border)
	}
	grip.Background(tok.Action.GhostPressed).TextColor(tok.Text.Primary)
}

func rowVisualTop(list, row ui.Element, fallback float32) float32 {
	lb := list.Bounds()
	rb := row.Bounds()
	if lb.W <= 0 || rb.H <= 0 {
		return fallback
	}
	return rb.Y - lb.Y
}

func captureRowVisualYs(list ui.Element, rows []ui.Element, items []Item) map[string]float32 {
	lb := list.Bounds()
	if lb.W <= 0 || len(rows) != len(items) {
		return nil
	}
	out := make(map[string]float32, len(items))
	for i, el := range rows {
		b := el.Bounds()
		if b.H <= 0 {
			continue
		}
		out[items[i].ID] = b.Y - lb.Y
	}
	return out
}

// While the gesture's IDs match, refresh its slots in place. A row that
// hasn't committed new bounds yet keeps its last measured size.
func captureRowSlots(slots []rowSlot, list ui.Element, rows []ui.Element, items []Item, topPad, gap float32) []rowSlot {
	lb := list.Bounds()
	if lb.W <= 0 || len(rows) != len(items) {
		return slots
	}
	if len(slots) != len(items) {
		slots = make([]rowSlot, len(items))
	}
	cursor := topPad
	for i, el := range rows {
		b := el.Bounds()
		if b.W > 0 && b.H > 0 {
			slots[i] = rowSlot{id: items[i].ID, x: b.X - lb.X, w: b.W, h: b.H}
		} else if slots[i].h <= 0 {
			return nil
		}
		slots[i].y = cursor
		cursor += slots[i].h + gap
	}
	return slots
}

func rowSlotsSpan(slots []rowSlot) (minY, maxBottom float32) {
	if len(slots) == 0 {
		return 0, 0
	}
	minY = slots[0].y
	maxBottom = slots[0].y + slots[0].h
	for _, s := range slots[1:] {
		minY = min(minY, s.y)
		maxBottom = max(maxBottom, s.y+s.h)
	}
	return minY, maxBottom
}

func rowAxis(slot rowSlot) (start, extent float32) {
	return slot.y, slot.h
}

func slotLandingY(slots []rowSlot, from, to int) float32 {
	return draggeom.Landing(slots, from, to, false, rowAxis)
}

func nearestLandingSlotY(slots []rowSlot, from, currentTo int, dragTop float32) int {
	nearest, nearestDist := draggeom.Nearest(slots, from, dragTop, false, rowAxis)
	if currentTo >= 0 && currentTo < len(slots) && currentTo != nearest {
		curDist := uimath.Abs32(dragTop - slotLandingY(slots, from, currentTo))
		hysteresis := min(float32(5), slots[currentTo].h*.12)
		if nearestDist+hysteresis >= curDist {
			return currentTo
		}
	}
	return nearest
}
