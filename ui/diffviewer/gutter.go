package diffviewer

import (
	"math"
	"sort"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uishared/codechrome"
)

type diffAnnotationKey struct {
	side editor.DiffSide
	line int
}

func paintDiffGutterContinuity(input ui.Element, s *editor.DiffState, local *diffViewerLocal, face *ui.Theme) {
	if s.NoBackground || s.NoLineNumbers || local.comparing || len(local.hunks) == 0 {
		return
	}
	def := editor.DefaultTheme(face)
	bg, added, deleted := def.Background, def.Added, def.Deleted
	if s.Theme != nil {
		if s.Theme.Background != (ui.Color{}) {
			bg = s.Theme.Background
		}
		if s.Theme.Added != (ui.Color{}) {
			added = s.Theme.Added
		}
		if s.Theme.Deleted != (ui.Color{}) {
			deleted = s.Theme.Deleted
		}
	}
	dark := codechrome.IsDarkBackground(bg)
	addTint := codechrome.SolveDiffGutterTint(bg, added, dark)
	delTint := codechrome.SolveDiffGutterTint(bg, deleted, dark)
	if addTint.A == 0 && delTint.A == 0 {
		return
	}
	hunks := local.hunks
	input.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if r.W <= 0 || r.H <= 0 || s.NoBackground || s.NoLineNumbers || len(hunks) == 0 {
			return
		}
		font := codechrome.EditorFont(s.Font)
		charW, oneLineH := codechrome.MeasureCharSize(p, font)
		maxLines := max(s.Old.LineCount(), s.New.LineCount())
		gutterW := codechrome.DiffGutterWidth(charW, maxLines)
		if !(gutterW > 0) {
			return
		}
		lh := codechrome.LineHeight(font, s.LineHeight, p.Scale())
		scrollY := s.ScrollY()
		visBottom := scrollY + float64(r.H)
		sel, hasSel := s.SelectedLines()
		isSelected := func(side editor.DiffSide, line int) bool {
			return hasSel && sel.Side == side && line >= sel.Start && line <= sel.End
		}
		unified := s.Layout == editor.DiffUnified
		oldX := r.X
		newX := r.X
		oldW := r.W
		newW := r.W
		if !unified {
			leftW := diffSplitLeftWidth(r.W, gutterW, charW, s, face)
			oldW = leftW
			newX = r.X + leftW + 1
			newW = max(float32(0), r.W-leftW-1)
		}
		var annHeights map[diffAnnotationKey]float64
		if s.Wrap && len(s.Annotations) > 0 {
			if local.annHeights == nil {
				local.annHeights = make(map[diffAnnotationKey]float64, len(s.Annotations))
			} else {
				clear(local.annHeights)
			}
			for _, a := range s.Annotations {
				if a.Height > 0 {
					local.annHeights[diffAnnotationKey{side: a.Side, line: a.Line}] += float64(a.Height)
				}
			}
			annHeights = local.annHeights
		} else if len(local.annHeights) > 0 {
			clear(local.annHeights)
		}
		paintLines := func(side editor.DiffSide, paneX, paneW float32, start, end int, stopY float64, tint ui.Color) {
			if tint.A == 0 || end <= start || paneW <= 0 {
				return
			}
			clipW := min(gutterW, paneW)
			if clipW <= 0 {
				return
			}
			buf := s.New
			if side == editor.DiffOld {
				buf = s.Old
			}
			wrapW := diffSideWrapWidth(paneW, gutterW, charW, s, face)
			// Binary-search the first potentially visible line inside large hunks,
			// keeping one predecessor in case its wrapped rows cross scrollY.
			firstLine := start + sort.Search(end-start, func(i int) bool {
				return s.LineTop(side, start+i) >= scrollY
			})
			if firstLine > start {
				firstLine--
			}
			for line := firstLine; line < end; line++ {
				top := s.LineTop(side, line)
				if top >= visBottom {
					break
				}
				if isSelected(side, line) {
					continue
				}
				bottom := top + float64(lh)
				if s.Wrap {
					nextTop := stopY
					if line+1 < end {
						nextTop = s.LineTop(side, line+1)
					}
					if nextTop <= scrollY {
						continue
					}
					avail := nextTop - top - annHeights[diffAnnotationKey{side: side, line: line}]
					if avail > float64(lh) {
						rows := wrappedLineRows(p, buf, line, font, wrapW, oneLineH)
						bottom = min(top+avail, top+float64(rows)*float64(lh))
					}
				}
				if bottom <= scrollY {
					continue
				}
				cy0 := max(float32(0), float32(top-scrollY))
				cy1 := min(r.H, float32(bottom-scrollY))
				if cy1 <= cy0 {
					continue
				}
				p.Fill(ui.Rect{X: paneX, Y: r.Y + cy0, W: clipW, H: cy1 - cy0}, tint, 0)
			}
		}

		// Jump near the first potentially visible hunk via binary search.
		first := sort.Search(len(hunks), func(i int) bool {
			_, bottom, ok := diffHunkVerticalBand(s, hunks[i])
			return ok && bottom > scrollY
		})
		if first > 0 {
			first--
		}
		for i := first; i < len(hunks); i++ {
			h := hunks[i]
			bandTop, bandBottom, ok := diffHunkVerticalBand(s, h)
			if !ok {
				continue
			}
			if bandTop >= visBottom {
				break
			}
			if bandBottom <= scrollY {
				continue
			}
			if h.OldEnd > h.OldStart {
				stopY := s.LineTop(editor.DiffOld, h.OldEnd)
				if unified {
					stopY = s.LineTop(editor.DiffNew, h.NewStart)
				}
				paintLines(editor.DiffOld, oldX, oldW, h.OldStart, h.OldEnd, stopY, delTint)
			}
			if h.NewEnd > h.NewStart {
				stopY := s.LineTop(editor.DiffNew, h.NewEnd)
				paintLines(editor.DiffNew, newX, newW, h.NewStart, h.NewEnd, stopY, addTint)
			}
		}
	})
}

func diffSplitLeftWidth(totalW, gutterW, charW float32, s *editor.DiffState, face *ui.Theme) float32 {
	room := max(totalW-1, float32(0))
	if !(s.SplitPercent > 0) {
		return room / 2
	}
	textX := gutterW + 4
	if s.Indicators == editor.DiffClassic {
		textX += 2 * charW
	}
	trackW := diffTrackWidth(s, face)
	minSide := max(face.Space(10), textX+12*charW+trackW+4)
	if room < 2*minSide {
		return room / 2
	}
	share := min(s.SplitPercent, 100) / 100
	return max(minSide, min(share*room, room-minSide))
}

func diffTrackWidth(s *editor.DiffState, face *ui.Theme) float32 {
	if s.NoScrollbars || s.FitContent {
		return 0
	}
	if face != nil && face.ScrollbarStyle.TrackWidth > 0 {
		return face.ScrollbarStyle.TrackWidth
	}
	return 10
}

func diffSideWrapWidth(paneW, gutterW, charW float32, s *editor.DiffState, face *ui.Theme) float32 {
	textX := gutterW + 4
	if s.Indicators == editor.DiffClassic {
		textX += 2 * charW
	}
	ww := paneW - textX - diffTrackWidth(s, face) - 4
	return max(ww, charW*8)
}

func wrappedLineRows(p *ui.Painter, buf *editor.Buffer, line int, font ui.Font, wrapW, oneH float32) int {
	if buf == nil || line < 0 || line >= buf.LineCount() || !(wrapW > 0) || !(oneH > 0) {
		return 1
	}
	text := buf.Line(line)
	if text == "" {
		return 1
	}
	_, h := p.MeasureText(wrapW, ui.Span{Text: text, Font: font.Family, Size: font.Size, Weight: font.Weight, Italic: font.Italic})
	return max(1, int(math.Round(float64(h/oneH))))
}
