package mila

import (
	"math"

	"github.com/egoist/mygo/ui"
)

const (
	contextWindowColumns            = 20
	contextWindowRows               = 10
	contextWindowCells              = contextWindowColumns * contextWindowRows
	contextWindowGap        float32 = 2.5
	contextWindowTileHeight float32 = 10
	contextWindowGridHeight         = contextWindowRows*contextWindowTileHeight + (contextWindowRows-1)*contextWindowGap
)

type contextWindowCell struct {
	key   usageItemKey
	color ui.Color
}

func contextWindowMap(c *ui.Context, v ContextSnapshot, items []usageTrackItem) (out [contextWindowCells]contextWindowCell) {
	free := false
	for _, item := range items {
		if item.key.kind == 1 {
			free = true
		}
	}
	for i := range out {
		out[i] = contextWindowCell{usageItemKey{kind: 4}, c.Theme().SurfaceHover}
		if !contextWindowAmountValid(v.Window) || v.Window.Amount <= 0 {
			continue
		}
		at := (float64(i) + .5) / contextWindowCells * v.Window.Amount
		end := 0.0
		for _, item := range items {
			if item.key.kind == 1 || item.key.kind == 3 {
				continue
			}
			end += item.value
			if at < end {
				out[i] = contextWindowCell{item.key, item.color}
				break
			}
		}
		if out[i].key.kind != 4 {
			continue
		}
		if free {
			out[i] = contextWindowCell{usageItemKey{kind: 1}, c.Theme().Border.Mix(c.Theme().Surface, .65)}
		}
		for _, item := range items {
			if item.key.kind == 3 && at >= v.Window.Amount-item.value {
				out[i] = contextWindowCell{item.key, c.Theme().TextMuted}
			}
		}
	}
	return out
}

func contextWindowCellRect(r ui.Rect, i int) ui.Rect {
	step := (r.W + contextWindowGap) / contextWindowColumns
	return ui.Rect{X: r.X + float32(i%contextWindowColumns)*step, Y: r.Y + float32(i/contextWindowColumns)*(contextWindowTileHeight+contextWindowGap), W: max(0, step-contextWindowGap), H: contextWindowTileHeight}
}
func contextWindowCellAt(x, y, width float32) int {
	if width <= 0 || x < 0 || x >= width || y < 0 || y >= contextWindowGridHeight {
		return -1
	}
	step := (width + contextWindowGap) / contextWindowColumns
	col, row := int(x/step), int(y/(contextWindowTileHeight+contextWindowGap))
	if col >= contextWindowColumns || row >= contextWindowRows || x-float32(col)*step >= step-contextWindowGap || y-float32(row)*(contextWindowTileHeight+contextWindowGap) >= contextWindowTileHeight {
		return -1
	}
	return row*contextWindowColumns + col
}

func contextWindowGrid(c *ui.Context, v ContextSnapshot, o ContextWindowOptions, s *contextWindowLocal, items []usageTrackItem, hovered *int, reduced bool) {
	grid := ui.Box(c).FillWidth().MinWidth(0).Height(contextWindowGridHeight)
	label := componentText(c, "usageContext", nil) + " · " + contextUsageAmount(v.Used) + " / " + contextUsageAmount(v.Window)
	grid.Label(label).Role(ui.RoleGroup)
	if contextWindowAmountValid(v.Used) && contextWindowAmountValid(v.Window) && v.Window.Amount > 0 {
		grid.Role(ui.RoleMeter).Range(0, math.Max(v.Used.Amount, v.Window.Amount), v.Used.Amount)
	}
	if x, y, over := grid.PointerPosition(); over {
		index := contextWindowCellAt(x, y, grid.Bounds().W)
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
	if len(items) > 0 {
		grid.Focusable().TabStop(false).OnClick(func() {
			if selected >= 0 {
				s.inspection.toggle(items[selected].key)
			}
		})
	}
	if selected >= 0 {
		grid.Cursor(ui.CursorPointer)
	}

	var affected [contextWindowCells]bool
	start := 0.0
	for _, item := range items {
		if item.key.kind != 0 {
			continue
		}
		for _, target := range o.Compaction.Targets {
			if target.CategoryID != item.key.ID || !contextFinite(target.Amount) || target.Amount <= 0 || target.Amount > item.value || !contextWindowAmountValid(v.Window) || v.Window.Amount <= 0 {
				continue
			}
			for i := range affected {
				at := (float64(i) + .5) / contextWindowCells * v.Window.Amount
				if at >= start && at < start+target.Amount {
					affected[i] = true
				}
			}
		}
		start += item.value
	}
	surface, border, threshold := c.Theme().Surface.Mix(c.Theme().Background, .5), c.Theme().Border, o.Threshold
	epoch, phase, summary := s.phaseAt, o.Compaction.Phase, o.Compaction.SummaryCategoryID
	grid.Draw(func(p *ui.Painter, r ui.Rect) {
		running := false
		for i, cell := range s.cells {
			box := contextWindowCellRect(r, i)
			scale := p.Scale()
			x0, x1 := float32(math.Round(float64(box.X*scale)))/scale, float32(math.Round(float64((box.X+box.W)*scale)))/scale
			y0, y1 := float32(math.Round(float64(box.Y*scale)))/scale, float32(math.Round(float64((box.Y+box.H)*scale)))/scale
			box = ui.Rect{X: x0, Y: y0, W: max(0, x1-x0), H: max(0, y1-y0)}
			lag := float32(i) / contextWindowCells * .18
			progress := max(0, min(1, (s.progress-lag)/(1-lag)))
			color := s.fromColors[i].Mix(cell.color, progress)
			if phase == ContextCompactionRunning && affected[i] && !reduced {
				t := p.Now().Sub(epoch).Seconds() - math.Min(.36, float64(i)/contextWindowCells*.36)
				wave := math.Pow(math.Max(0, math.Sin(t*math.Pi*2/1.25)), 2)
				color = color.Mix(surface, float32(.1+.6*wave))
				running = true
			}
			if phase == ContextCompactionDone && s.receiptReveal && summary != "" && cell.key.ID == summary && s.progress < 1 && !reduced {
				color = color.Mix(surface, (1-s.progress)*.28)
			}
			if s.hasActive && s.active != cell.key {
				color = color.Mix(surface, .74)
			}
			if cell.key.kind == 3 {
				p.Stroke(box, color.Alpha(.55), 2, 1)
			} else {
				p.Fill(box, color, 2)
			}
			if cell.key.kind == 4 {
				points := [2][2]float32{{box.X + 2, box.Y + 2}, {box.X + box.W - 2, box.Y + box.H - 2}}
				p.StrokePolyline(points[:], .6, border.Alpha(.4))
			}
		}
		if contextWindowThreshold(threshold) {
			at := threshold * contextWindowCells
			row, col := int(at)/contextWindowColumns, math.Mod(at, contextWindowColumns)
			if math.Abs(col) < 1e-6 && row > 0 {
				y := min(r.Y+r.H-1, r.Y+float32(row)*(contextWindowTileHeight+contextWindowGap)-contextWindowGap/2)
				for x := r.X; x < r.X+r.W; x += 5 {
					p.Fill(ui.Rect{X: x, Y: y, W: min(2, r.X+r.W-x), H: 1}, border, 0)
				}
			} else if row < contextWindowRows {
				cellBox := contextWindowCellRect(r, row*contextWindowColumns+int(col))
				x := min(r.X+r.W-1, cellBox.X+float32(col-math.Floor(col))*cellBox.W)
				p.Fill(ui.Rect{X: x, Y: r.Y + float32(row)*(contextWindowTileHeight+contextWindowGap), W: 1, H: contextWindowTileHeight}, border, 0)
			}
		}
		if running {
			p.AnimationFrameRate(30)
		}
	})
}
