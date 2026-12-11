package meter

import (
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/metercore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type contextWindowCell struct {
	key   metercore.ItemKey
	color ui.Color
}

func contextWindowMap(c *ui.Context, v ContextSnapshot, items []metercore.TrackItem, itemColors []ui.Color, slots *[metercore.WindowCells]metercore.WindowCellSlot) (out [metercore.WindowCells]contextWindowCell) {
	tok := theme.TokensOf(c)
	metercore.ProjectWindowCells(toCoreAmount(v.Window), items, slots)
	freeColor := meterEmptyTrackColor(tok, true)
	for i := range slots {
		slot := slots[i]
		var color ui.Color
		switch {
		case slot.ItemIndex >= 0 && slot.ItemIndex < len(itemColors):
			color = itemColors[slot.ItemIndex]
		case slot.Key.Kind == metercore.ItemReserve:
			color = tok.Text.Tertiary
		case slot.Key.Kind == metercore.ItemFree:
			color = freeColor
		default:
			color = tok.Border.Hairline
		}
		out[i] = contextWindowCell{key: slot.Key, color: color}
	}
	return out
}

func paintCompactionStrip(p *ui.Painter, pace motion.FramePace, box ui.Rect, color, surface, outline ui.Color, epoch time.Time, reduced bool) {
	if !paintutil.VisibleOverlap(box, p.Visible()) {
		return
	}
	if reduced {
		p.Stroke(box, outline, 1, 1/p.Scale())
		return
	}
	p.Fill(box, color.Mix(surface, metercore.CompactionPulse(p.Now().Sub(epoch).Seconds())), 0)
	motion.RequestFrame(p, pace)
}

func contextWindowGrid(c *ui.Context, v ContextSnapshot, o ContextWindowOptions, s *contextWindowLocal, plan metercore.ContextUsagePlan, hovered *int, reduced, disabled bool) {
	ambientPace := motion.PaceOf(c, motion.CadenceAmbient)
	tok := theme.TokensOf(c)
	items := plan.Items
	grid := ui.Box(c).FillWidth().MinWidth(0).AspectRatio(float32(metercore.WindowColumns) / metercore.WindowRows)
	used, limit, known := plan.Used, plan.Limit, plan.Known
	label := i18n.Text(c, "usageContext", nil) + " · " + metercore.FormatContextUsageAmount(toCoreAmount(v.Used)) + " / " + metercore.FormatContextUsageAmount(toCoreAmount(v.Window))
	if v.CategoriesEstimated {
		label = i18n.Text(c, "usageReadableComposition", nil) + " · " + metercore.FormatContextUsageAmount(metercore.Amount{Known: known, Amount: used, Quality: "≈"}) + " / " + metercore.FormatContextUsageAmount(toCoreAmount(v.Window))
	}
	grid.Label(label).Role(ui.RoleGroup)
	if known {
		grid.Role(ui.RoleMeter).Range(0, limit, used)
	}
	disabled = disabled || grid.IsDisabled()
	if !disabled && len(items) > 0 {
		contextWindowGridInput(grid, s, items, hovered)
	}
	reduced = reduced || disabled || !grid.InView()

	var affected [metercore.WindowCells]bool
	s.targetsBuf = toCoreCompactionTargets(o.Compaction.Targets, s.targetsBuf)
	metercore.ProjectCompactionAffected(toCoreAmount(v.Window), items, s.targetsBuf, &affected)

	surface, border, threshold := tok.Surface.Subtle, tok.Border.Control, o.Threshold
	epoch, phase, summary := s.compaction.core.PhaseAt, o.Compaction.Phase, o.Compaction.SummaryCategoryID
	grid.Draw(func(p *ui.Painter, r ui.Rect) {
		visible := p.Visible()
		if !paintutil.VisibleOverlap(r, visible) {
			return
		}
		s.grid = metercore.ComputeWindowGridGeometry(toCoreRect(r), p.Scale())
		if s.grid.Side <= 0 {
			return
		}
		running := false
		for i, cell := range s.cells {
			box := fromCoreRect(s.grid.CellRect(i))
			if !paintutil.VisibleOverlap(box, visible) {
				continue
			}
			progress := metercore.WindowCellProgress(i, s.progress)
			color := s.fromColors[i].Mix(cell.color, progress)
			if phase == ContextCompactionRunning && affected[i] && !reduced {
				color = color.Mix(surface, metercore.CompactionCellPulse(p.Now().Sub(epoch).Seconds(), i))
				running = true
			}
			if phase == ContextCompactionDone && s.receiptReveal && summary != "" && cell.key.ID == summary && s.progress < 1 && !reduced {
				color = color.Mix(surface, (1-s.progress)*.28)
			}
			if s.hasActive && s.active != cell.key {
				color = color.Mix(surface, .74)
			}
			if cell.key.Kind == metercore.ItemReserve {
				usageReservePaint(p, box, color, surface, 2)
			} else {
				p.Fill(box, color, 2)
			}
			if phase == ContextCompactionRunning && affected[i] && reduced {
				p.Stroke(box, border, 2, 1/p.Scale())
			}
			if cell.key.Kind == metercore.ItemUnknown {
				points := [2][2]float32{{box.X + 2, box.Y + 2}, {box.X + box.W - 2, box.Y + box.H - 2}}
				p.StrokePolyline(points[:], .6, border)
			}
		}
		switch m := s.grid.ThresholdMarker(toCoreRect(r), threshold); m.Kind {
		case metercore.ThresholdMarkerRowDivider:
			for x := m.Left; x < m.Right; x += 5 {
				p.Fill(ui.Rect{X: x, Y: m.Y, W: min(2, m.Right-x), H: 1}, border, 0)
			}
			p.Fill(ui.Rect{X: m.Left, Y: m.Y, W: min(4, m.Right-m.Left), H: 1}, border, 0)
			p.Fill(ui.Rect{X: max(m.Left, m.Right-4), Y: m.Y, W: min(4, m.Right-m.Left), H: 1}, border, 0)
		case metercore.ThresholdMarkerCellTick:
			p.Fill(fromCoreRect(m.Tick), border, 0)
		}
		if running {
			motion.RequestFrame(p, ambientPace)
		}
	})
}

func contextWindowGridInput(grid ui.Element, s *contextWindowLocal, items []metercore.TrackItem, hovered *int) {
	if x, y, over := grid.PointerPosition(); over {
		bounds := grid.Bounds()
		index := s.grid.CellAt(x+bounds.X, y+bounds.Y)
		if index >= 0 {
			for i, item := range items {
				if item.Key == s.cells[index].key {
					*hovered = i
					break
				}
			}
		}
	}
	selected := *hovered
	grid.Focusable().TabStop(false).OnClick(func() {
		if selected >= 0 {
			s.inspection.Toggle(items[selected].Key)
		}
	})
	if selected >= 0 {
		grid.Cursor(ui.CursorPointer)
	}
}
