package sidebar

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/sidebarcore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/navrow"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func workspaceLiftedChrome(tok theme.Tokens, fullLift bool) (fill, border s.Color, shadow theme.ShadowSpec) {
	fill, border, shadow = tok.Surface.Raised, tok.Selection.Border, tok.Shadow.Card
	if fullLift {
		fill, border, shadow = tok.Surface.Overlay, tok.Selection.Mark, tok.Shadow.Floating
	}
	if tok.Traits.FlatRestingSurfaces {
		fill = tok.Surface.Hover
	}
	return fill, border, shadow
}

func (d *workspaceDrag) slotIndex(r *workspaceRow) int {
	id, ref := r.id, r.slot.Peek().ref
	return d.scope.SlotIndex(id.Kind, id.ProjectID, id.WorktreeID, id.HasWorktree, ref.PI, ref.WI, ref.SI)
}

func (d *workspaceDrag) shift(index int) float32 {
	step := d.slots.SlotAt(d.from).H + workspaceLayoutMetrics.SlotGap(d.scope.Kind)
	return sidebarcore.NeighborShift(index, d.from, d.to, step)
}

func (v *workspaceView) place(r *workspaceRow) {
	d := &v.drag
	if !d.active() || !d.lifted && !d.pre || !v.alive || !r.el.Valid() {
		return
	}
	i := d.slotIndex(r)
	if i < 0 || i >= d.slots.Len() {
		return
	}
	if i == d.from {
		r.lifted.Set(true)
		r.offset.Jump(d.y - d.slots.SlotAt(d.from).Y)
		r.el.Repaint()
	} else if d.lifted {
		shift := d.shift(i)
		if v.reduced.Peek() {
			r.offset.Jump(shift)
		} else if r.offset.Target() != shift {
			r.offset.Set(shift)
		}
	}
}

func (d *workspaceDrag) clearGesture() {
	d.stopGlow()
	d.ticket++
	d.src = nil
	d.id = sidebarcore.NodeID{}
	d.pre, d.lifted, d.pending, d.posted = false, false, false, false
	d.scope = sidebarcore.DragScope{}
	clear(d.scratch)
	d.scratch = d.scratch[:0]
	d.comparison = nil
	clear(d.snapshot)
	d.snapshot = d.snapshot[:0]
	d.slots = sidebarcore.SlotModel{}
}

func (v *workspaceView) finishDrag(outcome sidebarcore.PostCommitOutcome) {
	d := &v.drag
	d.stopHold()
	d.scrollLoop.Stop()
	if !v.alive || !v.tree.Valid() {
		d.clearGesture()
		return
	}
	reduced := v.reduced.Peek() || outcome == sidebarcore.PostCommitMismatch
	accepted := outcome == sidebarcore.PostCommitAccepted
	for _, row := range v.rows {
		if !row.el.Valid() {
			continue
		}
		i := d.slotIndex(row)
		// A refresh can move a participant past the last captured slot.
		if i < 0 {
			continue
		}
		row.lifted.Set(false)
		if reduced || i >= d.slots.Len() {
			row.offset.Jump(0)
			continue
		}
		residual := row.offset.Peek()
		anim := workspaceNeighborSpring
		if !accepted {
			anim = workspaceDeclineSpring
		} else if i == d.from {
			anim = workspaceSettleSpring
			anim.Spring.Velocity = d.velocity
			residual = d.y - d.slots.LandingY(d.from, d.to)
		} else {
			residual -= d.shift(i)
		}
		// Rebasing the offset after reordering is not a pointer movement.
		row.offset.Stop()
		row.offset.Jump(residual)
		if residual != 0 {
			row.offset.Animate(0, anim)
		}
	}
	dropped := d.id
	v.stopGlow()
	d.clearGesture()
	if accepted && !reduced {
		d.glow = dropped
		d.glowTimer = ui.Current().After(workspaceDragDropGlowHold, func() {
			if r := v.rows[d.glow]; v.alive && r != nil && r.el.Valid() {
				r.el.Repaint()
			}
			d.glow = sidebarcore.NodeID{}
			d.glowTimer = nil
		})
	}
	d.dropping.Set(accepted && !reduced)
	d.moving.Set(false)
	bumpRev(d.revision)
	v.tree.Repaint()
}

func (v *workspaceView) paintWell(p *ui.Painter, r ui.Rect) {
	d := &v.drag
	tok := theme.TokensPtrFor(p.Theme())
	rtl := v.rtl.Peek()
	slots, activeIdx, targetIdx, isBlock := &d.slots, d.from, d.to, d.id.Kind != sidebarcore.NodeSession
	activeSlot := slots.SlotAt(activeIdx)
	landX := activeSlot.X
	landY := slots.LandingY(activeIdx, targetIdx)
	landH := activeSlot.H
	fill := tok.Surface.Inset
	rim := tok.Selection.Border
	mark := tok.Selection.Mark
	const inset = float32(1)
	radius := tok.Radius.Control
	if isBlock {
		radius = theme.NestedRadius(tok.Radius.Panel, inset)
	}
	strokeW := theme.BorderWidthBase

	w := r.W
	if w <= 12 || landH <= 12 {
		return
	}
	well := ui.Rect{
		X: r.X + landX + inset,
		Y: r.Y + landY + inset,
		W: w - inset*2,
		H: landH - inset*2,
	}
	p.Fill(well, fill, radius)
	p.Border(well, rim, strokeW, radius)
	rail := ui.Rect{
		X: well.X + 4,
		Y: well.Y + 6,
		W: 2.5,
		H: max(float32(6), well.H-12),
	}
	if rtl {
		rail.X = well.X + well.W - 4 - rail.W
	}
	p.Fill(rail, mark, 1.25)
}

func (v *workspaceView) paintGroup(p *ui.Painter, r ui.Rect) {
	d := &v.drag
	slot := d.slots.SlotAt(d.from)
	if slot.H <= slot.HeadH+1 {
		return
	}
	t := theme.TokensPtrFor(p.Theme())
	p.Border(ui.Rect{X: r.X + slot.X, Y: r.Y + d.y, W: r.W, H: slot.H}, t.Selection.Mark, theme.BorderWidthBase, t.Radius.Panel)
}

func (r *workspaceRow) paint() {
	v, el := r.v, r.el
	alive := mount.Alive()
	// Publishing one session update also replaces the slots of unchanged rows.
	type paintState struct {
		disabled, selected, contained bool
		guide                         sidebarcore.VirtualGuide
	}
	state := ui.NewMemo(func() paintState {
		d := r.data.Get()
		return paintState{d.disabled, d.selected, d.contained, r.slot.Get().ref.Guide}
	})
	ui.Effect(func() {
		if !*alive || !el.Valid() {
			return
		}
		state.Get()
		r.hover.Get()
		r.press.Get()
		r.lifted.Get()
		el.FocusVisible()
		v.drag.moving.Get()
		v.tokens.Get()
		v.rtl.Get()
		el.Repaint()
	})
	el.Draw(func(p *ui.Painter, b ui.Rect) {
		if !*alive || !el.Valid() {
			return
		}
		tok := theme.TokensPtrFor(p.Theme())
		d := r.data.Peek()
		rtl := v.rtl.Peek()
		enabled := !p.Disabled() && !d.disabled
		interactive := enabled && !v.drag.moving.Peek()
		hovered, pressed := interactive && r.hover.Peek(), interactive && r.press.Peek()
		fill := navrow.Fill(*tok, d.selected, hovered, pressed)
		contained := d.contained && enabled
		stroked := tok.Traits.StrokeElevation

		if contained {
			if stroked {
				fade := float32(.45)
				if pressed {
					fade = 0
				} else if hovered {
					fade = .25
				}
				fill = tok.Selection.Surface.Mix(tok.Surface.Canvas, fade)
			} else {
				fill = tok.Selection.Surface.Mix(tok.Surface.Base, .5)
				if pressed {
					fill = tok.Selection.SurfacePressed.Mix(tok.Surface.Base, .2)
				} else if hovered {
					fill = tok.Selection.SurfaceHover.Mix(tok.Surface.Base, .28)
				}
			}
		}
		radius := tok.Radius.Control
		if r.lifted.Peek() {
			ink, _, shadow := workspaceLiftedChrome(*tok, v.drag.lifted)
			if r.id == v.drag.id || !d.selected {
				fill = ink
			}
			if r.id.Kind != sidebarcore.NodeSession || v.drag.scope.Kind != sidebarcore.NodeSession {
				radius = tok.Radius.Panel
			}
			if v.drag.scope.Kind == sidebarcore.NodeSession {
				shadow.Paint(p, b, radius)
			} else if r.id != v.drag.id {
				p.Fill(ui.Rect{X: b.X, Y: b.Y - theme.SpaceHairline, W: b.W, H: theme.SpaceHairline}, ink, 0)
			}
		}
		p.Fill(b, fill, radius)
		if enabled && d.selected && r.id.Kind == sidebarcore.NodeSession && !r.lifted.Peek() {
			paintutil.PaintSelectionMark(p, b, tok, rtl, paintutil.SelectionMark{InsetX: 3, InsetY: 8, Width: 2})
		}
		if contained && !stroked {
			x := b.X
			if rtl {
				x = b.X + b.W - 2
			}
			p.Fill(ui.Rect{X: x, Y: b.Y + (b.H-14)/2, W: 2, H: 14}, tok.Selection.Border, 1)
		}
		g := r.slot.Peek().ref.Guide
		if g&sidebarcore.GuideLine != 0 {
			y, end := b.Y-theme.SpaceHairline, b.Y+b.H
			if g&sidebarcore.GuideFirst != 0 {
				y = b.Y + 4
			}
			if g&sidebarcore.GuideLast != 0 {
				end -= 4
			}
			x := b.X + workspaceGuideCenterX
			if rtl {
				x = b.X + b.W - workspaceGuideCenterX - 1
			}
			p.Fill(ui.Rect{X: x, Y: y, W: 1, H: end - y}, tok.Border.Subtle, 0)
		}
	})
	el.DrawOver(func(p *ui.Painter, b ui.Rect) {
		if !*alive || !el.Valid() {
			return
		}
		tok := theme.TokensPtrFor(p.Theme())
		if v.sweepID == r.id && !p.Disabled() {
			if elapsed, ok := v.sweep.ActiveFor(r.id.ItemID, p.Now(), paintutil.RevealSweepDuration); ok {
				paintutil.PaintRevealSweep(p, b, tok.Radius.Control, elapsed, paintutil.RevealSweepDuration, tok.Selection.Mark, workspaceRevealPeakAlpha(*tok), v.rtl.Peek())
			}
		}
		if r.lifted.Peek() {
			if r.id == v.drag.id {
				slot := v.drag.slots.SlotAt(v.drag.from)
				if slot.H <= slot.HeadH+1 || v.drag.pre {
					_, edge, _ := workspaceLiftedChrome(*tok, v.drag.lifted)
					if tok.Border.TopHighlight.A > 0 && b.W > 2*tok.Radius.Control {
						p.Fill(ui.Rect{X: b.X + tok.Radius.Control, Y: b.Y + 1, W: b.W - 2*tok.Radius.Control, H: 1}, tok.Border.Hairline, 0)
					}
					p.Border(b, edge, theme.BorderWidthBase, tok.Radius.Control)
				}
			}
		} else if el.FocusVisible() {
			navrow.PaintFocus(p, b, *tok, tok.Radius.Control)
		} else if v.drag.glow == r.id {
			p.Border(b, tok.Selection.Mark, theme.BorderWidthBase*2, tok.Radius.Control)
		} else if tok.Traits.StrokeElevation && tok.HighContrast && r.data.Peek().selected {
			p.Border(b, tok.Selection.Border, 1, tok.Radius.Control)
		}
	})
}
