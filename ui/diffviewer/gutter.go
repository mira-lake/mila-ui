package diffviewer

import (
	"math"
	"sort"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/mira-lake/mila-ui/internal/uikernel/textdiffcore"
	"github.com/mira-lake/mila-ui/internal/uishared/codechrome"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type diffAnnotationKey struct {
	side editor.DiffSide
	line int
}

func paintDiffGutterContinuity(input ui.Element, s *editor.DiffState, local *diffViewerLocal, face *ui.Theme, tok theme.Tokens) {
	needGutter := !s.NoBackground && !s.NoLineNumbers
	needEmptyOldFiller := !s.NoBackground && s.Layout == editor.DiffSplit && s.Old != nil && s.Old.Len() == 0 && s.New != nil && s.New.Len() > 0
	needClassicSplitWords := !s.NoBackground && !s.Wrap && s.Layout == editor.DiffSplit && s.Indicators != editor.DiffBars && s.Inline != editor.DiffInlineNone
	if local.comparing || len(local.hunks) == 0 || (!needGutter && !needEmptyOldFiller && !needClassicSplitWords) {
		return
	}
	def := editor.DefaultTheme(face)
	bg, fg, added, deleted := def.Background, def.Text, def.Added, def.Deleted
	if s.Theme != nil {
		if s.Theme.Background != (ui.Color{}) {
			bg = s.Theme.Background
		}
		if s.Theme.Text != (ui.Color{}) {
			fg = s.Theme.Text
		}
		if s.Theme.Added != (ui.Color{}) {
			added = s.Theme.Added
		}
		if s.Theme.Deleted != (ui.Color{}) {
			deleted = s.Theme.Deleted
		}
	}
	var addTint, delTint ui.Color
	if needGutter {
		dark := codechrome.IsDarkBackground(bg)
		addTint = codechrome.SolveDiffGutterTint(bg, added, dark)
		delTint = codechrome.SolveDiffGutterTint(bg, deleted, dark)
		if addTint.A == 0 && delTint.A == 0 {
			needGutter = false
		}
	}
	if !needGutter && !needEmptyOldFiller && !needClassicSplitWords {
		return
	}
	wordDelTint := diffWordOverlayTone(tok.Status.Danger, tok)
	wordAddTint := diffWordOverlayTone(tok.Status.Success, tok)
	font := codechrome.EditorFont(s.Font)
	hunks := local.hunks
	input.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if r.W <= 0 || r.H <= 0 || len(hunks) == 0 {
			return
		}
		vis := p.Visible()
		if vis.W <= 0 || vis.H <= 0 {
			return
		}
		localTop := max(float32(0), vis.Y-r.Y)
		localBottom := min(r.H, vis.Y+vis.H-r.Y)
		if localBottom <= localTop {
			return
		}
		charW, oneLineH := codechrome.MeasureCharSize(p, font)
		maxLines := max(s.Old.LineCount(), s.New.LineCount())
		gutterW := float32(6)
		if !s.NoLineNumbers {
			gutterW = codechrome.DiffGutterWidth(charW, maxLines)
		}
		scrollY := s.ScrollY()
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
		lh := codechrome.LineHeight(font, s.LineHeight, p.Scale())
		if needEmptyOldFiller && !s.NoBackground && !unified && s.Old.Len() == 0 && s.New.Len() > 0 {
			paintEmptyOldSideFiller(p, r, localTop, localBottom, s, hunks, gutterW, oldW, lh, scrollY, bg, fg)
		}
		if needClassicSplitWords && !s.NoBackground && !unified && !s.Wrap && s.Inline != editor.DiffInlineNone {
			paintClassicSplitWordTints(p, r, localTop, localBottom, s, hunks, font, gutterW, charW, oldX, oldW, newX, newW, lh, scrollY, face, wordDelTint, wordAddTint)
		}
		if !needGutter || s.NoBackground || s.NoLineNumbers || !(gutterW > 0) {
			return
		}
		visTop := scrollY + float64(localTop)
		visBottom := scrollY + float64(localBottom)
		sel, hasSel := s.SelectedLines()
		isSelected := func(side editor.DiffSide, line int) bool {
			return hasSel && sel.Side == side && line >= sel.Start && line <= sel.End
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
			// keeping one predecessor in case its wrapped rows cross visTop.
			firstLine := start + sort.Search(end-start, func(i int) bool {
				return s.LineTop(side, start+i) >= visTop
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
					if nextTop <= visTop {
						continue
					}
					avail := nextTop - top - annHeights[diffAnnotationKey{side: side, line: line}]
					if avail > float64(lh) {
						rows := wrappedLineRows(p, buf, line, font, wrapW, oneLineH)
						bottom = min(top+avail, top+float64(rows)*float64(lh))
					}
				}
				if bottom <= visTop {
					continue
				}
				cy0 := max(localTop, float32(top-scrollY))
				cy1 := min(localBottom, float32(bottom-scrollY))
				if cy1 <= cy0 {
					continue
				}
				p.Fill(ui.Rect{X: paneX, Y: r.Y + cy0, W: clipW, H: cy1 - cy0}, tint, 0)
			}
		}

		// Jump near the first potentially visible hunk via binary search.
		first := sort.Search(len(hunks), func(i int) bool {
			_, bottom, ok := diffHunkVerticalBand(s, hunks[i])
			return ok && bottom > visTop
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
			if bandBottom <= visTop {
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

// paintEmptyOldSideFiller corrects the 1-line downward shift of hatched filler
// stripes on the empty left pane of a split added-file diff when the native
// layout places the filler block below line 0 instead of aligning it with the
// added hunk on the right pane. Clearing stops at the end of the native filler
// block so any old-side line-0 annotations rendered beneath it remain intact.
func paintEmptyOldSideFiller(p *ui.Painter, r ui.Rect, localTop, localBottom float32, s *editor.DiffState, hunks []editor.DiffHunk, gutterW, oldW, lh float32, scrollY float64, bg, fg ui.Color) {
	if s.NoBackground {
		return
	}
	bandTop, bandBottom := math.Inf(1), math.Inf(-1)
	for _, h := range hunks {
		if h.NewEnd > h.NewStart {
			bandTop = min(bandTop, s.LineTop(editor.DiffNew, h.NewStart))
			bandBottom = max(bandBottom, s.LineTop(editor.DiffNew, h.NewEnd))
		}
	}
	if math.IsInf(bandTop, 1) || !(bandBottom > bandTop) {
		return
	}
	oldTop0 := s.LineTop(editor.DiffOld, 0)
	oldBottom := s.LineTop(editor.DiffOld, 1)
	if oldTop0 != 0 || !(oldBottom > bandBottom+0.5) {
		return
	}
	textX := r.X + gutterW
	textW := max(float32(0), oldW-gutterW)
	if textW <= 0 {
		return
	}
	// Limit clearing strictly to the shifted native filler extent (line 0 +
	// fillerH) so any old-side DiffAnnotation placed after the filler block is
	// never covered.
	fillerH := bandBottom - bandTop
	clearEnd := min(oldBottom, bandTop+float64(lh)+fillerH)
	clearY0 := max(localTop, float32(bandTop-scrollY))
	clearY1 := min(localBottom, float32(clearEnd-scrollY))
	if bg.A > 0 && clearY1 > clearY0 {
		p.Fill(ui.Rect{X: textX, Y: r.Y + clearY0, W: textW, H: clearY1 - clearY0}, bg, 0)
	}
	fillY0 := max(localTop, float32(bandTop-scrollY))
	fillY1 := min(localBottom, float32(bandBottom-scrollY))
	if fillY1 <= fillY0 {
		return
	}
	target := ui.Rect{X: textX, Y: r.Y + fillY0, W: textW, H: fillY1 - fillY0}
	corner := [2]float64{float64(textX), float64(r.Y) + bandBottom - scrollY}
	stripe := bg.Mix(fg, 0.07)
	p.Clip(target, 0, func() {
		paintDiffFillerStripes(p, p.Visible(), corner, stripe)
	})
}

func paintDiffFillerStripes(p *ui.Painter, v ui.Rect, corner [2]float64, c ui.Color) {
	if v.W <= 0 || v.H <= 0 || c.A == 0 {
		return
	}
	x0, y0 := float64(v.X), float64(v.Y)
	x1, y1 := x0+float64(v.W), y0+float64(v.H)
	phase := corner[0] + corner[1]
	lo, hi := x0+y0, x1+y1
	for s := phase + 8*(math.Floor((lo-phase)/8)+1); s < hi; s += 8 {
		p.StrokePolyline([][2]float32{
			{float32(s - y1), float32(y1)},
			{float32(s - y0), float32(y0)},
		}, 1, c)
	}
}

func diffWordOverlayTone(tone theme.Tone, tok theme.Tokens) ui.Color {
	if tok.Mode == theme.AppearanceBlack {
		tint := tone.Mark
		tint.A = 64
		return tint
	}
	return tone.SurfacePressed
}

func paintClassicSplitWordTints(p *ui.Painter, r ui.Rect, localTop, localBottom float32, s *editor.DiffState, hunks []editor.DiffHunk, font ui.Font, gutterW, charW, oldX, oldW, newX, newW, lh float32, scrollY float64, face *ui.Theme, delTint, addTint ui.Color) {
	if s.Old == nil || s.New == nil {
		return
	}
	pad := float32(4)
	if s.NoLineNumbers {
		gutterW = 0
		pad = 8
	}
	textOffset := gutterW + pad
	if s.Indicators == editor.DiffClassic {
		textOffset += 2 * charW
	}
	trackW := diffTrackWidth(s, face)
	visTop := scrollY + float64(localTop)
	visBottom := scrollY + float64(localBottom)
	tabSize := s.TabSize
	if tabSize <= 0 {
		tabSize = 4
	}
	expandTabs := func(line string) (string, []int) {
		var out []byte
		pos := make([]int, len(line)+1)
		col := 0
		for i := 0; i < len(line); i++ {
			pos[i] = len(out)
			if line[i] == '\t' {
				spaces := tabSize - (col % tabSize)
				for range spaces {
					out = append(out, ' ')
				}
				col += spaces
			} else {
				out = append(out, line[i])
				col++
			}
		}
		pos[len(line)] = len(out)
		return string(out), pos
	}
	measureX := func(disp string, end int) float32 {
		if end <= 0 {
			return 0
		}
		w, _ := p.MeasureText(0, ui.Span{Text: disp[:end], Font: font.Family, Size: font.Size, Weight: font.Weight, Italic: font.Italic})
		return w
	}
	wordsMode := s.Inline != editor.DiffInlineChar
	for _, h := range hunks {
		pairs := min(h.OldEnd-h.OldStart, h.NewEnd-h.NewStart)
		if pairs <= 0 {
			continue
		}
		bandTop, bandBottom, ok := diffHunkVerticalBand(s, h)
		if !ok || bandTop >= visBottom || bandBottom <= visTop {
			continue
		}
		for k := range pairs {
			oldLine, newLine := h.OldStart+k, h.NewStart+k
			oldTop := s.LineTop(editor.DiffOld, oldLine)
			newTop := s.LineTop(editor.DiffNew, newLine)
			if oldTop+float64(lh) <= visTop && newTop+float64(lh) <= visTop {
				continue
			}
			if oldTop >= visBottom && newTop >= visBottom {
				break
			}
			oldText, newText := s.Old.Line(oldLine), s.New.Line(newLine)
			res, err := textdiffcore.Compare(oldText, newText, wordsMode)
			if err != nil {
				continue
			}
			oldDisp, oldPos := expandTabs(oldText)
			newDisp, newPos := expandTabs(newText)
			oldAvail := max(float32(0), oldW-textOffset-4)
			newAvail := max(float32(0), newW-textOffset-trackW-4)
			oldFullW := measureX(oldDisp, len(oldDisp))
			newFullW := measureX(newDisp, len(newDisp))
			oldByte, newByte := 0, 0
			for _, seg := range res.Segments {
				switch seg.Kind {
				case textdiffcore.Equal:
					oldByte += len(seg.Text)
					newByte += len(seg.Text)
				case textdiffcore.Delete:
					start, end := oldByte, oldByte+len(seg.Text)
					oldByte = end
					if delTint.A == 0 || oldFullW > oldAvail || oldTop+float64(lh) <= visTop || oldTop >= visBottom {
						continue
					}
					x0 := measureX(oldDisp, oldPos[start])
					x1 := measureX(oldDisp, oldPos[end])
					if x1 > x0 {
						y := r.Y + float32(oldTop-scrollY)
						p.Fill(ui.Rect{X: oldX + textOffset + x0, Y: y, W: x1 - x0, H: lh}, delTint, 3)
					}
				case textdiffcore.Insert:
					start, end := newByte, newByte+len(seg.Text)
					newByte = end
					if addTint.A == 0 || newFullW > newAvail || newTop+float64(lh) <= visTop || newTop >= visBottom {
						continue
					}
					x0 := measureX(newDisp, newPos[start])
					x1 := measureX(newDisp, newPos[end])
					if x1 > x0 {
						y := r.Y + float32(newTop-scrollY)
						p.Fill(ui.Rect{X: newX + textOffset + x0, Y: y, W: x1 - x0, H: lh}, addTint, 3)
					}
				}
			}
		}
	}
}
