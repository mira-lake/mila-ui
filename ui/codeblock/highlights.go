package codeblock

import (
	"math"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/codechrome"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func advanceLocatePulse(c *ui.Context, s *State, hidden bool) float32 {
	if !s.pulseActive {
		return 0
	}
	if hidden || c.WindowHidden() || s.pulseLine < 0 || s.pulseLine >= s.lines {
		s.clearPulse()
		return 0
	}
	now := c.Now()
	if s.pulsePending || s.pulseStarted.IsZero() {
		s.pulsePending = false
		s.pulseStarted = now
	}
	elapsed := max(time.Duration(0), now.Sub(s.pulseStarted))
	reduced := c.Preferences().ReduceMotion
	hold := theme.DurationSlow
	fade := 2 * theme.DurationRelease
	peak := float32(1.0)
	if reduced {
		hold = 2 * theme.DurationRelease
		fade = theme.DurationSlow
		peak = 0.65
	}
	total := hold + fade
	if elapsed >= total {
		s.clearPulse()
		return 0
	}
	if elapsed < hold {
		c.After(hold - elapsed)
		return peak
	}
	u := float32(elapsed-hold) / float32(fade)
	rem := 1 - u
	c.AnimationFrame()
	if reduced {
		return peak * rem
	}
	return peak * rem * rem
}

func paintCodeBlockGutterHighlights(services ui.Services, view ui.Element, s *State, bg, fallbackInk, numInk, railColor, pulseBase ui.Color, pulseLine int, pulseStrength float32, panels codechrome.PanelParts) {
	view.DrawOver(func(p *ui.Painter, r ui.Rect) {
		if r.W <= 0 || r.H <= 0 {
			return
		}
		if s.pendingScrollLine > 0 {
			idx := min(max(s.pendingScrollLine, 1)-1, s.lines-1)
			prevY := s.view.ScrollY()
			s.applyUpperThirdScroll(idx, float64(r.H))
			s.pendingScrollLine = 0
			s.restoreReadingScroll = false
			if math.Abs(s.view.ScrollY()-prevY) > 0.5 {
				services.Invalidate()
				return
			}
		}
		if !s.LineNumbers || len(s.view.LineBackgrounds) == 0 {
			return
		}
		charW := codechrome.MeasureCharWidth(p, s.view.Font)
		gutterW := codechrome.GutterWidth(charW, s.lines)
		if !(gutterW > 0) {
			return
		}
		lh := codechrome.LineHeight(s.view.Font, s.view.LineHeight, p.Scale())
		firstVis, lastVis := s.view.VisibleLines()
		if lastVis >= s.lines {
			lastVis = s.lines - 1
		}
		if firstVis < 0 {
			firstVis = 0
		}
		clipW := min(gutterW, r.W)
		panelRect := panels.PanelBounds()
		panelOverlap := panelRect.H > 0 && panelRect.X < r.X+clipW && panelRect.X+panelRect.W > r.X
		var stripBuf [2][2]float32
		strips := stripBuf[:0]
		if panelOverlap {
			panelTop := max(float32(0), panelRect.Y-r.Y)
			panelBottom := min(r.H, panelRect.Y+panelRect.H-r.Y)
			if panelTop > 0 {
				strips = append(strips, [2]float32{0, panelTop})
			}
			if panelBottom < r.H {
				strips = append(strips, [2]float32{panelBottom, r.H})
			}
		} else {
			strips = append(strips, [2]float32{0, r.H})
		}
		if len(strips) == 0 {
			return
		}
		scrollY := s.view.ScrollY()
		bgs := s.view.LineBackgrounds
		pulseIdx := -1
		if pulseStrength > 0 && pulseLine >= 0 && len(bgs) > 0 && bgs[len(bgs)-1].First == pulseLine && bgs[len(bgs)-1].Last == pulseLine {
			pulseIdx = len(bgs) - 1
		}
		for _, strip := range strips {
			stripTop, stripBot := strip[0], strip[1]
			p.Clip(ui.Rect{X: r.X, Y: r.Y + stripTop, W: clipW, H: stripBot - stripTop}, 0, func() {
				for line := firstVis; line <= lastVis; line++ {
					rowBg := bg
					hasStatic, hasPulse := false, false
					for idx, b := range bgs {
						if line < b.First || line > b.Last || b.Color.A == 0 {
							continue
						}
						rowBg = b.Color.Over(rowBg)
						if idx == pulseIdx {
							hasPulse = true
						} else {
							hasStatic = true
						}
					}
					if !hasStatic && !hasPulse {
						continue
					}
					y0 := float32(s.view.LineTop(line) - scrollY)
					y1 := float32(s.view.LineTop(line+1) - scrollY)
					cy0 := max(stripTop, y0)
					cy1 := min(stripBot, y1)
					if cy1 <= cy0 {
						continue
					}
					p.Fill(ui.Rect{X: r.X, Y: r.Y + cy0, W: clipW, H: cy1 - cy0}, rowBg, 0)
					if hasStatic {
						p.Fill(ui.Rect{X: r.X, Y: r.Y + cy0, W: 2, H: cy1 - cy0}, railColor, 0)
					} else if hasPulse {
						p.Fill(ui.Rect{X: r.X, Y: r.Y + cy0, W: 2, H: cy1 - cy0}, pulseBase.Alpha(pulseStrength), 0)
					}
					ink := numInk
					if theme.ContrastRatio(ink, rowBg) < theme.ContrastNormalText {
						ink = fallbackInk
					}
					if theme.ContrastRatio(ink, rowBg) < theme.ContrastNormalText {
						ink = codeContrastInk(rowBg)
					}
					codechrome.PaintGutterNumber(p, r.X, gutterW, charW, r.Y+y0, lh, s.view.Font, line+1, ink)
				}
			})
		}
	})
}
