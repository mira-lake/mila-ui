package heatmap

import (
	"math"
	"strconv"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/go-text/typesetting/segmenter"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/theme"
)

// Limit both shaping and segmentation work, including for a single long
// combining sequence. Inspect one extra rune to find the last safe break.
func readoutPreview(label string) string {
	const limit = 128
	n := 0
	for i := range label {
		if n == limit {
			_, size := utf8.DecodeRuneInString(label[i:])
			var seg segmenter.Segmenter
			if seg.InitWithString(label[:i+size]) != nil {
				// Preserve complete runes up to the first malformed byte.
				end := 0
				for end < i {
					r, width := utf8.DecodeRuneInString(label[end:i])
					if r == utf8.RuneError && width == 1 {
						break
					}
					end += width
				}
				return label[:end] + "…"
			}
			it := seg.GraphemeIterator()
			end := 0
			for it.Next() {
				end = it.Grapheme().OffsetInBytes
			}
			return label[:end] + "…"
		}
		n++
	}
	return label
}

func renderHeatmapReadout(ctrl *heatmapController) {
	c := ctrl.c
	winSize := c.Size()

	ui.Show(ctrl.overlayAliveSig, func() {
		ownerKey := "hm-readout-" + strconv.FormatUint(ctrl.rootEl.ID(), 10)
		overlay.Owner(ownerKey, func(_ ui.Element) {
			// Passively observe unmodified Escape while a hover or leave-grace
			// readout is alive so Escape dismisses the readout without preempting
			// a focused editor, modal layer, or earlier host window Escape shortcut.
			escInitialized := false
			readers.WatchBool(func() bool {
				return c.KeyDown(ui.KeyEscape)
			}, func(down, prev bool) {
				if !escInitialized {
					escInitialized = true
					return
				}
				if !down || prev || !ctrl.alive {
					return
				}
				date := ctrl.readoutLastDateSig.Peek()
				if date == "" {
					date = ctrl.hoveredDateSig.Peek()
				}
				if date == "" {
					date = ctrl.graceDateSig.Peek()
				}
				c.Post(func() {
					if !ctrl.alive || ui.Untrack(func() bool { return c.Modifiers() != 0 }) {
						return
					}
					if date != "" {
						ctrl.dismissedSig.Set(date)
					}
					ctrl.resetReadoutImmediate()
				})
			})

			readLabel := func() string {
				snap := ctrl.currentSnapshot()
				date := ctrl.activeReadoutDate(snap)
				if date == "" {
					date = ctrl.readoutLastDateSig.Get()
				}
				if date == "" {
					return ""
				}
				if idx, ok := snap.dayIndex(date); ok {
					return snap.days[idx].Label
				}
				return ""
			}

			readHidden := func() bool {
				snap := ctrl.currentSnapshot()
				return ctrl.activeReadoutDate(snap) == ""
			}

			preview := ui.NewMemo(func() string { return readoutPreview(readLabel()) })
			// Position-only changes do not publish a new element size. Follow
			// committed layout only while the readout is mounted.
			bounds := func() [4]ui.Rect {
				return [4]ui.Rect{ctrl.viewportEl.Bounds(), ctrl.areaEl.Bounds(), ctrl.headerTotalEl.Bounds(), ctrl.headerUnitEl.Bounds()}
			}
			lastBounds := bounds()
			layout := ui.NewSignal(uint64(0))
			ui.AfterFrame(func() {
				if next := bounds(); next != lastBounds {
					lastBounds = next
					layout.Set(layout.Peek() + 1)
				}
			})
			readout := ui.Text(preview).
				Label(readLabel).
				Role(ui.RoleTooltip).
				AccessHidden(readHidden).
				PassThrough(true).
				IgnoreInput(true)

			readout.MaterialFunc(func() ui.Material {
				return ctrl.tokens.Get().FloatingMaterial()
			})

			// Cache text measurements separately from horizontal scroll offset so
			// scrolling the viewport does not reshape text every pixel.
			var (
				lastLabel    string
				lastMaxW     float32
				lastTokStamp uint64
				cachedW      float32
				cachedH      float32
			)

			readout.Style(
				ui.LiveOpacity(ctrl.exitOpacity),
				s.Dynamic(func() s.Attr {
					snap := ctrl.currentSnapshot()
					tok := ctrl.tokens.Get()
					winSz := winSize.Get()
					scrollX := ctrl.scroll.X()
					red := ctrl.isReduced()
					g := ctrl.geometry.Get()

					date := ctrl.activeReadoutDate(snap)
					if date == "" {
						date = ctrl.readoutLastDateSig.Get()
					}
					label := preview.Get()
					idx := -1
					if date != "" {
						if i, ok := snap.dayIndex(date); ok {
							idx = i
						}
					}

					pitch, offset := g.pitch, g.offset

					const edge = theme.SpaceTight
					const gap = theme.SpaceInline
					const maxReadoutCap = float32(260)

					var vpRect, areaRect ui.Rect
					if ctrl.viewportEl.Valid() {
						_ = layout.Get()
						vpRect = ctrl.viewportEl.Bounds()
					}
					if ctrl.areaEl.Valid() {
						areaRect = ctrl.areaEl.Bounds()
					}
					headerRect := unionReadoutRect(
						visibleReadoutRect(ctrl.headerTotalEl, winSz.Width, winSz.Height),
						visibleReadoutRect(ctrl.headerUnitEl, winSz.Width, winSz.Height),
					)
					monthsRect := visibleReadoutRect(ctrl.monthsEl, winSz.Width, winSz.Height)
					if monthsRect.W > 0 && vpRect.W > 0 {
						x0, x1 := max(monthsRect.X, vpRect.X), min(monthsRect.X+monthsRect.W, vpRect.X+vpRect.W)
						if x1 > x0 {
							monthsRect.X, monthsRect.W = x0, x1-x0
						} else {
							monthsRect = ui.Rect{}
						}
					}

					maxTooltipW := maxReadoutCap
					if winSz.Width > 0 {
						maxTooltipW = min(maxReadoutCap, max(float32(60), winSz.Width-2*edge))
					} else if vpRect.W > 0 {
						maxTooltipW = min(maxReadoutCap, max(float32(60), vpRect.W-2*theme.SpaceControl))
					}

					stamp := paintutil.TokenStamp(tok)
					if label != lastLabel || maxTooltipW != lastMaxW || stamp != lastTokStamp {
						captionAttr := s.FontSize(tok.Typography.Caption)
						textW := c.ShapeText(label, captionAttr, 0).Width
						cachedW = min(maxTooltipW, float32(math.Ceil(float64(textW)))+2*theme.SpaceControl+4)
						textH := c.ShapeText(label, s.Of(captionAttr, s.MaxLines(2)), max(1, cachedW-2*theme.SpaceControl-2)).Height
						cachedH = float32(math.Ceil(float64(textH))) + 2*theme.SpaceInline + 2
						lastLabel, lastMaxW, lastTokStamp = label, maxTooltipW, stamp
					}

					col, row := 0, 0
					if idx >= 0 {
						col = (offset + idx) / 7
						row = (offset + idx) % 7
					}
					originX := areaRect.X
					if areaRect.W == 0 {
						originX = vpRect.X - scrollX
					}
					cellRect := ui.Rect{
						X: originX + float32(col)*pitch,
						Y: areaRect.Y + float32(row)*pitch,
						W: g.cellSize,
						H: g.cellSize,
					}

					tipLeft, tipTop := placeHeatmapReadout(
						winSz.Width, winSz.Height,
						vpRect, headerRect, monthsRect, cellRect,
						areaRect.Y, pitch, cachedW, cachedH,
					)

					var animAttr s.Attr
					if !red {
						animAttr = ui.Animate(&ui.Transition{
							Position:  true,
							Animation: ui.Animation{Duration: theme.DurationNormal},
						})
					}

					return s.Of(
						s.Position(s.Absolute),
						s.Left(tipLeft),
						s.Top(tipTop),
						s.MaxWidth(maxTooltipW),
						s.MinWidth(0),
						s.MaxLines(2),
						s.FontSize(tok.Typography.Caption),
						s.TextColor(tok.Text.Primary),
						s.Background(tok.Surface.Overlay),
						s.Padding(theme.SpaceInline, theme.SpaceControl),
						s.Radius(tok.Radius.Control),
						s.BorderWidth(1),
						s.BorderColor(tok.Border.Floating),
						animAttr,
					)
				}),
			)
		})
	})
}

func visibleReadoutRect(el ui.Element, winW, winH float32) ui.Rect {
	if !el.Valid() {
		return ui.Rect{}
	}
	r := el.Bounds()
	if r.W <= 0 || r.H <= 0 ||
		(winW > 0 && (r.X+r.W <= 0 || r.X >= winW)) ||
		(winH > 0 && (r.Y+r.H <= 0 || r.Y >= winH)) {
		return ui.Rect{}
	}
	return r
}

func unionReadoutRect(a, b ui.Rect) ui.Rect {
	if b.W <= 0 || b.H <= 0 {
		return a
	}
	if a.W <= 0 || a.H <= 0 {
		return b
	}
	x0, y0 := min(a.X, b.X), min(a.Y, b.Y)
	return ui.Rect{X: x0, Y: y0, W: max(a.X+a.W, b.X+b.W) - x0, H: max(a.Y+a.H, b.Y+b.H) - y0}
}

func readoutOverlapArea(a, b ui.Rect, pad float32) float32 {
	if a.W <= 0 || a.H <= 0 || b.W <= 0 || b.H <= 0 {
		return 0
	}
	dx := min(a.X+a.W, b.X+b.W+pad) - max(a.X, b.X-pad)
	dy := min(a.Y+a.H, b.Y+b.H+pad) - max(a.Y, b.Y-pad)
	if dx <= 0 || dy <= 0 {
		return 0
	}
	return dx * dy
}

func placeHeatmapReadout(
	winW, winH float32,
	vpRect, headerRect, monthsRect, cellRect ui.Rect,
	plotTop, pitch, tooltipW, tooltipH float32,
) (float32, float32) {
	const edge, gap = theme.SpaceTight, theme.SpaceInline
	// Keep within the scroll viewport when it fits there; borrow surrounding
	// window side space when a compact grid is narrower than the readout.
	minX, maxX := vpRect.X, vpRect.X+max(0, vpRect.W-tooltipW)
	if winW > 0 {
		winMin, winMax := edge, max(edge, winW-edge-tooltipW)
		if vpRect.W <= 0 || tooltipW > vpRect.W {
			minX, maxX = winMin, winMax
		} else if lo, hi := max(minX, winMin), min(maxX, winMax); lo <= hi {
			minX, maxX = lo, hi
		} else {
			minX, maxX = winMin, winMax
		}
	}
	baseX := max(minX, min(maxX, cellRect.X+cellRect.W/2-tooltipW/2))

	monthsTop, monthsBot := monthsRect.Y, monthsRect.Y+monthsRect.H
	if monthsRect.H <= 0 {
		monthsTop, monthsBot = plotTop-18-gap, plotTop-gap
	}
	aboveY, belowY, aboveCellY := monthsTop-gap-tooltipH, cellRect.Y+pitch+gap, cellRect.Y-gap-tooltipH

	fits := func(x, y float32) bool {
		r := ui.Rect{X: x, Y: y, W: tooltipW, H: tooltipH}
		if r.Y < 0 || (winW > 0 && (r.X < edge-0.5 || r.X+r.W > winW-edge+0.5)) || (winH > 0 && (r.Y < edge-0.5 || r.Y+r.H > winH-edge+0.5)) {
			return false
		}
		return readoutOverlapArea(r, headerRect, 1) == 0 && readoutOverlapArea(r, monthsRect, 0) == 0 && readoutOverlapArea(r, cellRect, 0) == 0
	}

	if fits(baseX, aboveY) {
		return baseX, aboveY
	}
	if aboveY >= edge && winW > 0 && readoutOverlapArea(ui.Rect{X: baseX, Y: aboveY, W: tooltipW, H: tooltipH}, headerRect, 1) > 0 {
		if rx := headerRect.X + headerRect.W + gap; rx <= cellRect.X+cellRect.W+gap && fits(rx, aboveY) {
			return rx, aboveY
		}
		if lx := headerRect.X - gap - tooltipW; lx+tooltipW >= cellRect.X-gap && fits(lx, aboveY) {
			return lx, aboveY
		}
	}
	if fits(baseX, belowY) {
		return baseX, belowY
	}
	sideMinY := max(edge, monthsBot+gap)
	sideMaxY := sideMinY
	if winH > 0 {
		sideMaxY = max(sideMinY, winH-edge-tooltipH)
	}
	sideY := max(sideMinY, min(sideMaxY, cellRect.Y+cellRect.H/2-tooltipH/2))
	for _, pt := range [3][2]float32{
		{cellRect.X + cellRect.W + gap, sideY},
		{cellRect.X - gap - tooltipW, sideY},
		{baseX, aboveCellY},
	} {
		if fits(pt[0], pt[1]) {
			return pt[0], pt[1]
		}
	}

	clampY := func(y float32) float32 {
		if winH <= 0 {
			return max(0, y)
		}
		return max(edge, min(max(edge, winH-edge-tooltipH), y))
	}
	bestY, bestScore := clampY(belowY), float32(math.MaxFloat32)
	for _, y := range [3]float32{clampY(belowY), clampY(aboveY), clampY(aboveCellY)} {
		r := ui.Rect{X: baseX, Y: y, W: tooltipW, H: tooltipH}
		if sc := 4*readoutOverlapArea(r, headerRect, 0) + 4*readoutOverlapArea(r, cellRect, 0) + readoutOverlapArea(r, monthsRect, 0); sc < bestScore {
			bestY, bestScore = y, sc
		}
	}
	return baseX, bestY
}
