package diffviewercore

import "github.com/mira-lake/mila-ui/internal/uikernel/kernelbase"

// GutterBand represents one clipped gutter background tint rectangle to paint
// for a changed line on SideOld or SideNew.
type GutterBand struct {
	Side Side
	Rect Rect
}

// GutterProjectParams configures gutter continuity band projection for one
// paint pass.
type GutterProjectParams struct {
	StageRect         Rect
	LocalTop          float32
	LocalBottom       float32
	ScrollY           float64
	LineHeight        float32
	GutterW           float32
	CharW             float32
	TrackW            float32
	Layout            Layout
	ClassicIndicators bool
	Wrap              bool
	Pane              PaneLayout
	WantOld           bool
	WantNew           bool
	Connectors        bool
	Flagged           func(Side, int) bool
	HasSelection      bool
	Selection         LineRange
}

// ProjectGutterBands appends clipped gutter tint rectangles for every visible
// changed line into dst[:0], reusing dst's backing array across frames.
// A non-positive wrapped row count uses the native extent excluding annotations.
func ProjectGutterBands(
	dst []GutterBand,
	p GutterProjectParams,
	hunks []Hunk,
	annHeights map[AnnotationKey]float64,
	lineTop func(Side, int) float64,
	wrappedRows func(Side, int, float32) int,
) []GutterBand {
	dst = dst[:0]
	if len(hunks) == 0 || lineTop == nil || (!p.WantOld && !p.WantNew) {
		return dst
	}
	if !kernelbase.IsFinite64(p.ScrollY) || !kernelbase.PosFinite32(p.LineHeight) ||
		!kernelbase.PosFinite32(p.GutterW) ||
		!kernelbase.IsFinite32(p.StageRect.Y) || !kernelbase.IsFinite32(p.LocalTop) || !kernelbase.IsFinite32(p.LocalBottom) ||
		p.LocalBottom <= p.LocalTop {
		return dst
	}
	visTop := p.ScrollY + float64(p.LocalTop)
	visBottom := p.ScrollY + float64(p.LocalBottom)
	if !kernelbase.IsFinite64(visTop) || !kernelbase.IsFinite64(visBottom) {
		return dst
	}
	unified := p.Layout == LayoutUnified

	projectLines := func(side Side, paneX, paneW float32, start, end int, stopY float64) {
		if start < 0 || end <= start || !kernelbase.PosFinite32(paneW) || !kernelbase.IsFinite32(paneX) {
			return
		}
		clipW := min(p.GutterW, paneW)
		if !(clipW > 0) {
			return
		}
		var wrapW float32
		if p.Wrap {
			wrapW = SideWrapWidth(paneW, p.GutterW, p.CharW, p.TrackW, p.ClassicIndicators)
		}
		firstLine := FirstVisibleLine(start, end, visTop, func(line int) float64 {
			return lineTop(side, line)
		})
		for line := firstLine; line < end; line++ {
			top := lineTop(side, line)
			if !kernelbase.IsFinite64(top) {
				continue
			}
			if top >= visBottom {
				break
			}
			if p.HasSelection && p.Selection.Contains(side, line) || p.Flagged != nil && p.Flagged(side, line) {
				continue
			}
			bottom := top + float64(p.LineHeight)
			if p.Wrap {
				nextTop := stopY
				if line+1 < end {
					nextTop = lineTop(side, line+1)
				}
				if !kernelbase.IsFinite64(nextTop) {
					continue
				}
				if nextTop <= visTop {
					continue
				}
				avail := nextTop - top - annHeights[AnnotationKey{Side: side, Line: line}]
				if avail > float64(p.LineHeight) {
					rows := 1
					if wrappedRows != nil {
						rows = wrappedRows(side, line, wrapW)
					}
					bottom = top + avail
					if rows > 0 {
						bottom = min(bottom, top+float64(rows)*float64(p.LineHeight))
					}
				}
			}
			if bottom <= visTop {
				continue
			}
			cy0 := max(p.LocalTop, float32(top-p.ScrollY))
			cy1 := min(p.LocalBottom, float32(bottom-p.ScrollY))
			if !kernelbase.IsFinite32(p.StageRect.Y+cy0) || !kernelbase.PosFinite32(cy1-cy0) {
				continue
			}
			dst = append(dst, GutterBand{
				Side: side,
				Rect: Rect{X: paneX, Y: p.StageRect.Y + cy0, W: clipW, H: cy1 - cy0},
			})
		}
	}

	for _, side := range [...]Side{SideOld, SideNew} {
		if side == SideOld && !p.WantOld || side == SideNew && !p.WantNew {
			continue
		}
		x, w := p.Pane.OldX, p.Pane.OldW
		if side == SideNew {
			x, w = p.Pane.NewX, p.Pane.NewW
		}
		first := FirstVisibleHunk(hunks, side, visTop, lineTop)
		for _, h := range hunks[first:] {
			start, end := h.lines(side)
			if start < 0 {
				continue
			}
			if lineTop(side, start) >= visBottom {
				break
			}
			if end <= start || p.Connectors && !unified && h.OldEnd > h.OldStart && h.NewEnd > h.NewStart {
				continue
			}
			var stopY float64
			if p.Wrap {
				if unified && side == SideOld {
					stopY = lineTop(SideNew, max(0, h.NewStart))
				} else {
					stopY = lineTop(side, end)
				}
			}
			projectLines(side, x, w, start, end, stopY)
		}
	}
	return dst
}
