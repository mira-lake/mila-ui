package chart

import (
	"math"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/chartcore"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	plotNoticePad        float32 = 8
	plotNoticePillPadX   float32 = 8
	plotNoticePillPadY   float32 = 3
	plotNoticePillBorder float32 = 1
	plotObstacleMargin   float32 = 6
)

func captionHeightForWidth(c *ui.Context, text string, t *theme.Tokens, maxW float32) float32 {
	if text == "" {
		return 0
	}
	if maxW < 0 {
		maxW = 0
	}
	font := style.Of(style.Font(t.Typography.UIFont), style.FontSize(t.Typography.Caption))
	return c.ShapeText(text, font, maxW).Height
}

type plotNoticeLayout struct {
	text string
	pos  chartcore.PlotNoticePlacement
	pill bool
}

// computePlotNotice evaluates candidate messages in priority order and returns
// the first unclipped, obstacle-free placement inside (plotW, plotH). When no
// candidate fits cleanly without clipping or overlapping obstacles, it returns
// an empty layout so the overlay yields instead of occluding chart content.
func computePlotNotice(c *ui.Context, candidates []string, t *theme.Tokens, plotW, plotH float32, obstacles []chartcore.Rect, preferBottom, forcePill bool) plotNoticeLayout {
	if plotW <= 0 || plotH <= 0 || len(candidates) == 0 {
		return plotNoticeLayout{}
	}
	font := style.Of(style.Font(t.Typography.UIFont), style.FontSize(t.Typography.Caption))
	effPadX := min(plotNoticePad, plotW/6)
	effPadY := min(plotNoticePad, plotH/6)
	availW := plotW - 2*effPadX
	availH := plotH - 2*effPadY
	if availW <= 1 || availH <= 1 {
		return plotNoticeLayout{}
	}
	chromeX, chromeY := float32(0), float32(0)
	if forcePill {
		chromeX = 2 * (plotNoticePillPadX + plotNoticePillBorder)
		chromeY = 2 * (plotNoticePillPadY + plotNoticePillBorder)
	}
	textMaxW := availW - chromeX - 1
	if textMaxW <= 1 {
		return plotNoticeLayout{}
	}
	for _, text := range candidates {
		if text == "" {
			continue
		}
		l := c.ShapeText(text, font, textMaxW)
		// Keep 1 DIP slack inside availW so subpixel glyph rounding never triggers an extra wrap.
		boxW := float32(math.Ceil(float64(l.Width))) + 1 + chromeX
		boxH := float32(math.Ceil(float64(l.Height))) + chromeY
		if boxW > availW || boxH > availH {
			continue
		}
		pos := chartcore.PlacePlotNotice(plotW, plotH, boxW, boxH, plotNoticePad, obstacles, preferBottom)
		if pos.Clear {
			return plotNoticeLayout{text: text, pos: pos, pill: forcePill}
		}
	}
	return plotNoticeLayout{}
}

func mountPlotNotice(notice *ui.Memo[plotNoticeLayout], tokens ui.Reader[*theme.Tokens]) {
	visible := ui.NewMemo(func() bool {
		n := notice.Get()
		return n.text != "" && n.pos.Clear && n.pos.W > 0 && n.pos.H > 0
	})
	ui.Show(visible.Get, func() {
		ui.Box().Direction(ui.LeftToRight).Style(
			style.Position(style.Absolute),
			style.Insets(0),
			style.Overflow(style.Clip),
			style.ZIndex(1),
		).IgnoreInput(true).Children(func() {
			ui.Box().Style(
				style.Position(style.Absolute),
				style.Align(style.Center),
				style.Justify(style.Center),
				style.Dynamic(func() style.Attr {
					n := notice.Get()
					t := tokens.Get()
					pos := style.Of(
						style.InsetStart(n.pos.X),
						style.Top(n.pos.Y),
						style.Width(n.pos.W),
					)
					if !n.pill {
						return pos
					}
					return style.Of(
						pos,
						style.Background(t.Surface.OverlayOpaque),
						style.BorderWidth(plotNoticePillBorder),
						style.BorderColor(t.Border.Floating),
						style.Radius(t.Radius.Small),
						style.Padding(plotNoticePillPadY, plotNoticePillPadX),
					)
				}),
			).Children(func() {
				ui.Text(func() string { return notice.Get().text }).Style(paintutil.SecondaryCaption(tokens), style.TextAlign(style.Center))
			})
		})
	})
}
