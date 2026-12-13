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
	HasSelection      bool
	Selection         LineRange
}

// ProjectGutterBands appends clipped gutter tint rectangles for every visible
// changed line into dst[:0], reusing dst's backing array across frames.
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
		wrapW := SideWrapWidth(paneW, p.GutterW, p.CharW, p.TrackW, p.ClassicIndicators)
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
			if p.HasSelection && p.Selection.Contains(side, line) {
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
						rows = max(1, wrappedRows(side, line, wrapW))
					}
					bottom = min(top+avail, top+float64(rows)*float64(p.LineHeight))
				}
			}
			if bottom <= visTop {
				continue
			}
			cy0 := max(p.LocalTop, float32(top-p.ScrollY))
			cy1 := min(p.LocalBottom, float32(bottom-p.ScrollY))
			if !kernelbase.IsFinite32(cy0) || !kernelbase.IsFinite32(cy1) || cy1 <= cy0 {
				continue
			}
			dst = append(dst, GutterBand{
				Side: side,
				Rect: Rect{X: paneX, Y: p.StageRect.Y + cy0, W: clipW, H: cy1 - cy0},
			})
		}
	}

	first := FirstVisibleHunk(hunks, p.Layout, visTop, lineTop)
	for i := first; i < len(hunks); i++ {
		h := hunks[i]
		bandTop, bandBottom, ok := HunkVerticalBand(p.Layout, h, lineTop)
		if !ok {
			continue
		}
		if bandTop >= visBottom {
			break
		}
		if bandBottom <= visTop {
			continue
		}
		if p.WantOld && h.OldStart >= 0 && h.OldEnd > h.OldStart {
			stopY := lineTop(SideOld, h.OldEnd)
			if unified {
				stopY = lineTop(SideNew, max(0, h.NewStart))
			}
			projectLines(SideOld, p.Pane.OldX, p.Pane.OldW, h.OldStart, h.OldEnd, stopY)
		}
		if p.WantNew && h.NewStart >= 0 && h.NewEnd > h.NewStart {
			stopY := lineTop(SideNew, h.NewEnd)
			projectLines(SideNew, p.Pane.NewX, p.Pane.NewW, h.NewStart, h.NewEnd, stopY)
		}
	}
	return dst
}
