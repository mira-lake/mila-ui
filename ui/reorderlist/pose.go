package reorderlist

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/reordercore"
	"github.com/mira-lake/mila-ui/internal/uishared/dragmotion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func springForPose(kind reordercore.SpringKind, velocity float32) ui.Animation {
	switch kind {
	case reordercore.SpringSettle:
		anim := settleSpring
		if velocity != 0 {
			anim.Spring.Velocity = velocity
		}
		return anim
	case reordercore.SpringDecline:
		return declineSpring
	default:
		return neighborSpring
	}
}

func applyRowPoses(
	c *ui.Context,
	state *State,
	list ui.Element,
	rows []ui.Element,
	grips []ui.Element,
	surfaces []ui.Element,
	items []Item,
	visualActive bool,
	activeIdx, targetIdx int,
	slots []reordercore.RowSlot,
	gap float32,
	reduced bool,
	o Options,
	selection theme.SelectionTokens,
) {
	frame := reordercore.PlanRowPoses(
		&state.drag,
		state.poseScratch,
		itemSlice(items),
		visualActive,
		activeIdx,
		targetIdx,
		slots,
		gap,
		reduced,
		c.Now(),
	)
	state.poseScratch = frame.Poses

	tok := theme.TokensOf(c)
	flatSurface := o.Surface == SurfaceInset || o.Surface == SurfaceFlush
	rtl := c.Direction() == ui.RightToLeft
	selectedMark := func(i int) ui.Color {
		if o.SelectedID != "" && items[i].ID == o.SelectedID {
			return selection.Mark
		}
		return ui.Transparent
	}

	if frame.VisualActive {
		for i, pose := range frame.Poses {
			if pose.Lifted {
				cursor := ui.CursorGrabbing
				if pose.Disallowed {
					cursor = ui.CursorNotAllowed
				}
				rows[i].Translate(0, pose.OffsetY).ZIndex(pose.ZIndex).Cursor(cursor)
				grips[i].Cursor(cursor)
				if surfaces[i].Valid() {
					surfaces[i].Cursor(cursor)
				}
				styleLiftedRow(tok, rows[i], grips[i], selection, selectedMark(i), true, pose.Disallowed, flatSurface, rtl)
				continue
			}
			switch pose.Kind {
			case reordercore.PoseTranslate:
				rows[i].Translate(0, pose.OffsetY)
			case reordercore.PoseAnimate:
				rows[i].AnimatePose(ui.Pose{Y: pose.OffsetY}, springForPose(pose.Spring, pose.Velocity))
			}
		}

		if wellSpec := frame.LandingWell; wellSpec.Visible {
			landX, landY, landW, landH := wellSpec.Rect.X, wellSpec.Rect.Y, wellSpec.Rect.W, wellSpec.Rect.H
			disallowed := wellSpec.Disallowed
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
		}
		return
	}

	if frame.ReducedShortCircuit {
		if frame.PressedIdx >= 0 && frame.PressedIdx < len(rows) {
			i := frame.PressedIdx
			rows[i].ZIndex(10)
			grips[i].Cursor(ui.CursorGrabbing)
			styleLiftedRow(tok, rows[i], grips[i], selection, selectedMark(i), false, false, flatSurface, rtl)
		}
		return
	}

	if frame.DropGlowWait > 0 {
		c.After(frame.DropGlowWait + dragmotion.TimerTickPad)
	}

	for i, pose := range frame.Poses {
		if pose.ZIndex != 0 {
			rows[i].ZIndex(pose.ZIndex)
		}
		if pose.Pressed {
			grips[i].Cursor(ui.CursorGrabbing)
			styleLiftedRow(tok, rows[i], grips[i], selection, selectedMark(i), false, false, flatSurface, rtl)
		} else if pose.DropGlow {
			if flatSurface {
				styleRowOverlay(rows[i], selection.Mark, tok.Radius.Panel, selectedMark(i), true, rtl)
			} else {
				rows[i].Border(1, selection.Mark)
			}
		}
		switch pose.Kind {
		case reordercore.PoseTranslate:
			rows[i].Translate(0, pose.OffsetY)
		case reordercore.PoseAnimate:
			rows[i].AnimatePose(ui.Pose{Y: pose.OffsetY}, springForPose(pose.Spring, pose.Velocity))
		}
	}
	if frame.NeedInvalidate {
		c.Invalidate()
	}
}

func styleLiftedRow(tok theme.Tokens, row, grip ui.Element, selection theme.SelectionTokens, mark ui.Color, fullLift, disallowed, flatSurface, rtl bool) {
	fill, border, shadow := tok.Surface.Raised, selection.Border, tok.Shadow.Card
	if fullLift {
		fill, border, shadow = tok.Surface.Overlay, selection.Mark, tok.Shadow.Floating
	}
	if disallowed {
		border = tok.Status.Danger.Mark
	}
	if tok.Traits.FlatRestingSurfaces {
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
