package meter

import (
	"github.com/mira-lake/mila-ui/ui/motion"
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	contextWindowColumns         = 20
	contextWindowRows            = 10
	contextWindowCells           = contextWindowColumns * contextWindowRows
	contextWindowGap     float32 = 2
)

type contextWindowCell struct {
	key   usageItemKey
	color ui.Color
}

func contextWindowMap(c *ui.Context, v ContextSnapshot, items []usageTrackItem) (out [contextWindowCells]contextWindowCell) {
	tok := theme.TokensOf(c)
	unknown := contextWindowCell{usageItemKey{kind: 4}, tok.Border.Hairline}
	window := v.Window.Amount
	if !contextWindowAmountValid(v.Window) || window <= 0 {
		for i := range out {
			out[i] = unknown
		}
		return out
	}
	center := func(i int) float64 { return (float64(i) + .5) / contextWindowCells * window }
	free := false
	reserveStart := math.Inf(1)
	i, end := 0, 0.0
	for _, item := range items {
		switch item.key.kind {
		case 1:
			free = true
		case 3:
			reserveStart = min(reserveStart, window-item.value)
		default:
			end += item.value
			for i < len(out) && center(i) < end {
				out[i] = contextWindowCell{item.key, item.color}
				i++
			}
		}
	}
	// Occupied cells win over budget cells. Reserve overrides free only
	// in the unoccupied tail, including when the remaining amount is unknown.
	for ; i < len(out); i++ {
		switch {
		case center(i) >= reserveStart:
			out[i] = contextWindowCell{usageItemKey{kind: 3}, tok.Text.Tertiary}
		case free:
			out[i] = contextWindowCell{usageItemKey{kind: 1}, meterEmptyTrackColor(tok, true)}
		default:
			out[i] = unknown
		}
	}
	return out
}

// The last painted geometry backs pointer inspection; no UI elements are kept.
// All cells and gaps use integer device pixels, with unused space at the edges.
type contextWindowGeometry struct {
	x, y, side, gap float32
}

func contextWindowLayout(r ui.Rect, scale float32) contextWindowGeometry {
	left, top := float32(math.Ceil(float64(r.X*scale))), float32(math.Ceil(float64(r.Y*scale)))
	width := float32(math.Floor(float64((r.X+r.W)*scale))) - left
	height := float32(math.Floor(float64((r.Y+r.H)*scale))) - top
	gap := max(1, float32(math.Round(float64(contextWindowGap*scale))))
	side := float32(math.Floor(float64(min((width-(contextWindowColumns-1)*gap)/contextWindowColumns, (height-(contextWindowRows-1)*gap)/contextWindowRows))))
	if side < 1 {
		return contextWindowGeometry{}
	}
	left += float32(math.Floor(float64((width - contextWindowColumns*side - (contextWindowColumns-1)*gap) / 2)))
	top += float32(math.Floor(float64((height - contextWindowRows*side - (contextWindowRows-1)*gap) / 2)))
	return contextWindowGeometry{x: left / scale, y: top / scale, side: side / scale, gap: gap / scale}
}

func (g contextWindowGeometry) cell(i int) ui.Rect {
	step := g.side + g.gap
	return ui.Rect{X: g.x + float32(i%contextWindowColumns)*step, Y: g.y + float32(i/contextWindowColumns)*step, W: g.side, H: g.side}
}

func (g contextWindowGeometry) at(x, y float32) int {
	step := g.side + g.gap
	x, y = x-g.x, y-g.y
	if g.side <= 0 || x < 0 || y < 0 || x >= contextWindowColumns*step-g.gap || y >= contextWindowRows*step-g.gap {
		return -1
	}
	// Gaps belong to the nearest cell, so moving within one category never
	// briefly clears inspection. Only crossing a category boundary changes it.
	col, row := int((x+g.gap/2)/step), int((y+g.gap/2)/step)
	return row*contextWindowColumns + col
}

// Rebase interrupted transitions at the same stagger used by the painter.
func contextWindowCellProgress(i int, progress float32) float32 {
	lag := float32(i) / contextWindowCells * .18
	return max(0, min(1, (progress-lag)/(1-lag)))
}

func contextWindowTarget(item usageTrackItem, targets []ContextCompactionTarget) float64 {
	var amount float64
	if item.key.kind == 0 && item.key.ID != "" {
		for _, target := range targets {
			if target.CategoryID == item.key.ID && contextFinite(target.Amount) && target.Amount > 0 && target.Amount <= item.value {
				amount = max(amount, target.Amount)
			}
		}
	}
	return amount
}

func paintCompactionStrip(p *ui.Painter, pace motion.FramePace, box ui.Rect, color, surface, outline ui.Color, epoch time.Time, reduced bool) {
	if !paintutil.VisibleOverlap(box, p.Visible()) {
		return
	}
	if reduced {
		p.Stroke(box, outline, 1, 1/p.Scale())
		return
	}
	p.Fill(box, color.Mix(surface, contextWindowPulse(p.Now().Sub(epoch).Seconds())), 0)
	motion.RequestFrame(p, pace)
}

func contextWindowPulse(seconds float64) float32 {
	return float32(.1 + .6*math.Pow(math.Max(0, math.Sin(seconds*math.Pi*2/1.25)), 2))
}

func contextWindowGrid(c *ui.Context, v ContextSnapshot, o ContextWindowOptions, s *contextWindowLocal, items []usageTrackItem, hovered *int, reduced, disabled bool) {
	ambientPace := motion.PaceOf(c, motion.CadenceAmbient)
	tok := theme.TokensOf(c)
	grid := ui.Box(c).FillWidth().MinWidth(0).AspectRatio(float32(contextWindowColumns) / contextWindowRows)
	label := i18n.Text(c, "usageContext", nil) + " · " + contextUsageAmount(v.Used) + " / " + contextUsageAmount(v.Window)
	used, limit, known := contextUsageTrackReading(v, items)
	if v.CategoriesEstimated {
		label = i18n.Text(c, "usageReadableComposition", nil) + " · " + contextUsageAmount(ContextAmount{Known: known, Amount: used, Quality: "≈"}) + " / " + contextUsageAmount(v.Window)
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

	var affected [contextWindowCells]bool
	start := 0.0
	for _, item := range items {
		if item.key.kind != 0 {
			continue
		}
		amount := contextWindowTarget(item, o.Compaction.Targets)
		if amount > 0 && contextWindowAmountValid(v.Window) && v.Window.Amount > 0 {
			for i := range affected {
				at := (float64(i) + .5) / contextWindowCells * v.Window.Amount
				if at >= start && at < start+amount {
					affected[i] = true
				}
			}
		}
		start += item.value
	}
	surface, border, threshold := tok.Surface.Subtle, tok.Border.Control, o.Threshold
	epoch, phase, summary := s.compaction.phaseAt, o.Compaction.Phase, o.Compaction.SummaryCategoryID
	grid.Draw(func(p *ui.Painter, r ui.Rect) {
		visible := p.Visible()
		if !paintutil.VisibleOverlap(r, visible) {
			return
		}
		s.grid = contextWindowLayout(r, p.Scale())
		if s.grid.side <= 0 {
			return
		}
		running := false
		for i, cell := range s.cells {
			box := s.grid.cell(i)
			if !paintutil.VisibleOverlap(box, visible) {
				continue
			}
			progress := contextWindowCellProgress(i, s.progress)
			color := s.fromColors[i].Mix(cell.color, progress)
			if phase == ContextCompactionRunning && affected[i] && !reduced {
				t := p.Now().Sub(epoch).Seconds() - math.Min(.36, float64(i)/contextWindowCells*.36)
				color = color.Mix(surface, contextWindowPulse(t))
				running = true
			}
			if phase == ContextCompactionDone && s.receiptReveal && summary != "" && cell.key.ID == summary && s.progress < 1 && !reduced {
				color = color.Mix(surface, (1-s.progress)*.28)
			}
			if s.hasActive && s.active != cell.key {
				color = color.Mix(surface, .74)
			}
			if cell.key.kind == 3 {
				usageReservePaint(p, box, color, surface, 2)
			} else {
				p.Fill(box, color, 2)
			}
			if phase == ContextCompactionRunning && affected[i] && reduced {
				p.Stroke(box, border, 2, 1/p.Scale())
			}
			if cell.key.kind == 4 {
				points := [2][2]float32{{box.X + 2, box.Y + 2}, {box.X + box.W - 2, box.Y + box.H - 2}}
				p.StrokePolyline(points[:], .6, border)
			}
		}
		if contextWindowThreshold(threshold) {
			at := threshold * contextWindowCells
			row, col := int(at)/contextWindowColumns, math.Mod(at, contextWindowColumns)
			if math.Abs(col) < 1e-6 && row > 0 {
				last := s.grid.cell(contextWindowCells - 1)
				y := min(last.Y+last.H-1, s.grid.cell(row*contextWindowColumns).Y-s.grid.gap/2)
				left, right := max(r.X, s.grid.x-4), min(r.X+r.W, last.X+last.W+4)
				for x := left; x < right; x += 5 {
					p.Fill(ui.Rect{X: x, Y: y, W: min(2, right-x), H: 1}, border, 0)
				}
				p.Fill(ui.Rect{X: left, Y: y, W: min(4, right-left), H: 1}, border, 0)
				p.Fill(ui.Rect{X: max(left, right-4), Y: y, W: min(4, right-left), H: 1}, border, 0)
			} else if row < contextWindowRows {
				cellBox := s.grid.cell(row*contextWindowColumns + int(col))
				x := min(r.X+r.W-1, cellBox.X+float32(col-math.Floor(col))*cellBox.W)
				p.Fill(ui.Rect{X: x, Y: cellBox.Y, W: 1, H: cellBox.H}, border, 0)
			}
		}
		if running {
			motion.RequestFrame(p, ambientPace)
		}
	})
}

func contextWindowGridInput(grid ui.Element, s *contextWindowLocal, items []usageTrackItem, hovered *int) {
	if x, y, over := grid.PointerPosition(); over {
		bounds := grid.Bounds()
		index := s.grid.at(x+bounds.X, y+bounds.Y)
		if index >= 0 {
			for i, item := range items {
				if item.key == s.cells[index].key {
					*hovered = i
					break
				}
			}
		}
	}
	selected := *hovered
	grid.Focusable().TabStop(false).OnClick(func() {
		if selected >= 0 {
			s.inspection.toggle(items[selected].key)
		}
	})
	if selected >= 0 {
		grid.Cursor(ui.CursorPointer)
	}
}
