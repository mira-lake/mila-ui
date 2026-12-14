package heatmap

import (
	"math"
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/overlay"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/theme"
)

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

			readout := ui.Text(readLabel).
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
					_ = winSize.Get()
					scrollX := ctrl.scroll.X()
					red := ctrl.isReduced()
					g := ctrl.geometry.Get()

					date := ctrl.activeReadoutDate(snap)
					if date == "" {
						date = ctrl.readoutLastDateSig.Get()
					}
					label := ""
					idx := -1
					if date != "" {
						if i, ok := snap.dayIndex(date); ok {
							idx = i
							label = snap.days[i].Label
						}
					}

					pitch, offset := g.pitch, g.offset

					var vpRect, areaRect ui.Rect
					if ctrl.viewportEl.Valid() {
						_ = ctrl.viewportEl.Size().Get()
						vpRect = ctrl.viewportEl.Bounds()
					}
					if ctrl.areaEl.Valid() {
						areaRect = ctrl.areaEl.Bounds()
					}
					viewW := vpRect.W
					maxTooltipW := float32(260)
					if viewW > 0 {
						maxTooltipW = min(maxTooltipW, max(60, viewW-2*theme.SpaceControl))
					}

					stamp := paintutil.TokenStamp(tok)
					if label != lastLabel || maxTooltipW != lastMaxW || stamp != lastTokStamp {
						textW := c.ShapeText(label, s.FontSize(tok.Typography.Caption), 0).Width
						cachedW = min(maxTooltipW, float32(math.Ceil(float64(textW)))+2*theme.SpaceControl+4)
						textH := c.ShapeText(label, s.FontSize(tok.Typography.Caption), max(1, cachedW-2*theme.SpaceControl-2)).Height
						cachedH = float32(math.Ceil(float64(textH))) + 2*theme.SpaceInline + 2
						lastLabel, lastMaxW, lastTokStamp = label, maxTooltipW, stamp
					}
					tooltipW, tooltipH := cachedW, cachedH

					col, row := 0, 0
					if idx >= 0 {
						col = (offset + idx) / 7
						row = (offset + idx) % 7
					}

					// Compute horizontal position inside the scroll viewport.
					minX := vpRect.X
					maxX := vpRect.X + max(0, viewW-tooltipW)
					centerX := areaRect.X + (float32(col)+0.5)*pitch
					if areaRect.W == 0 {
						centerX = vpRect.X - scrollX + (float32(col)+0.5)*pitch
					}
					tipLeft := max(minX, min(maxX, centerX-tooltipW/2))

					// Float above the months when there is vertical headroom, outside
					// the scroller's clip and all seven rows. Near the top viewport
					// edge, flip below the hovered cell so the readout never overlaps
					// month headers.
					monthsReserve := float32(18) + 2*theme.SpaceInline
					plotWinY := areaRect.Y
					flipBelow := plotWinY > 0 && plotWinY-monthsReserve < tooltipH
					var tipTop float32
					if flipBelow {
						tipTop = plotWinY + float32(row+1)*pitch + theme.SpaceInline
					} else {
						tipTop = plotWinY - monthsReserve - tooltipH
					}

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
