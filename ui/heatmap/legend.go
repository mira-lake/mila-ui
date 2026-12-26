package heatmap

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func renderHeatmapLegend(ctrl *heatmapController) {
	c := ctrl.c
	ui.Row().Style(
		s.Wrap(true),
		s.Gap(theme.SpaceMicro),
		s.Align(s.Center),
	).Children(func() {
		ui.Text(i18n.Live(c, "heatmapLess")).Style(
			paintutil.MutedCaption(ctrl.tokens),
			s.Margin(0, theme.SpaceMicro, 0, 0),
		)

		for lvl := 0; lvl < 5; lvl++ {
			level := lvl
			levelLabel := func() string {
				snap := ctrl.currentSnapshot()
				thresholds := heatmapScale(snap.summary.Peak.Value, ctrl.readThresholds())
				label := i18n.TextFor(i18n.ResolveLocaleIn(c), "heatmapLevel", map[string]any{"level": level})
				if level == 0 {
					return label + ": 0"
				}
				if level == 4 {
					return fmt.Sprintf("%s: > %g", label, thresholds[2])
				}
				return fmt.Sprintf("%s: ≤ %g", label, thresholds[level-1])
			}

			onSig := ctrl.levelOnSigs[level]
			btnStyle := button.Style{
				Variant:  button.Quiet,
				Size:     button.Compact,
				IconOnly: true,
			}
			b := button.ToggleButton(onSig, levelLabel, button.Options{
				Style: btnStyle,
				Content: func() {
					ui.Box().Style(s.Dynamic(func() s.Attr {
						tok := ctrl.tokens.Get()
						cs := ctrl.cellSizeSig.Get()
						radius := min(tok.Radius.Control, cs*2/9)
						legendSize := min(float32(14), cs)
						scale := heatmapValueScale(tok, tok.Native, ctrl.readColor())
						colors := scale.Levels()
						var borderAttr s.Attr
						if scale.ZeroOutline && level == 0 {
							borderAttr = s.Of(
								s.BorderWidth(theme.BorderWidthBase),
								s.BorderColor(tok.Border.Hairline),
							)
						}
						return s.Of(
							s.Width(legendSize),
							s.Height(legendSize),
							s.Radius(min(tok.Radius.Small, radius)),
							s.Background(colors[level]),
							borderAttr,
						)
					}))
				},
			})
			if ctrl.ownDisabledMemo != nil {
				b.Disabled(ctrl.ownDisabledMemo.Get)
			}
			b.Style(s.Width(22))
			b.OnChange(func() {
				if onSig.Peek() {
					ctrl.highlightSig.Set(level + 1)
					for j := range ctrl.levelOnSigs {
						if j != level && ctrl.levelOnSigs[j].Peek() {
							ctrl.levelOnSigs[j].Set(false)
						}
					}
				} else if ctrl.highlightSig.Peek() == level+1 {
					ctrl.highlightSig.Set(0)
				}
			})
		}

		ui.Text(i18n.Live(c, "heatmapMore")).Style(
			paintutil.MutedCaption(ctrl.tokens),
			s.Margin(0, 0, 0, theme.SpaceMicro),
		)
	})
}
