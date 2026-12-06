package appearance

import (
	"fmt"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/icons"
	uimarkdown "github.com/mira-lake/mila-ui/ui/markdown"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func renderLiveWorkbenchPreview(c *ui.Context, st *ThemePickerState, value SettingsValue, availWidth float32, reduceMotion bool) {
	tok := theme.TokensOf(c)
	text := func(key string) string { return i18n.Text(c, key, nil) }
	black := tok.Mode == theme.AppearanceBlack

	winW, _ := c.Size()
	effectiveW := availWidth
	if effectiveW <= 0 || (winW > 0 && winW < effectiveW) {
		effectiveW = winW
	}
	stacked := effectiveW > 0 && effectiveW < 560

	shell := ui.Row(c.Key("workbench-shell")).FillWidth().MinWidth(0).AlignItems(ui.Stretch).
		Radius(tok.Radius.Card).Background(tok.Surface.Canvas).
		Border(theme.BorderWidthBase, tok.Border.Hairline).Clip()
	if stacked {
		shell.Column()
	}

	shell.Children(func() {
		// Left mini-sidebar showing real active, hover, and resting nav items.
		sidebarBg := tok.Surface.Base
		if black {
			sidebarBg = tok.Surface.Canvas
		}
		sidebar := ui.Column(c.Key("workbench-sidebar")).Background(sidebarBg).Padding(10, 8).Gap(4)
		if stacked {
			sidebar.FillWidth().BorderWidth(0, 0, 1, 0).BorderColor(tok.Border.Hairline)
		} else {
			sidebar.Width(94).Shrink(0).BorderWidth(0, 1, 0, 0).BorderColor(tok.Border.Hairline)
		}
		sidebar.Children(func() {
			ui.Row(c).FillWidth().Gap(5).AlignItems(ui.Center).Padding(0, 6, 3, 6).Children(func() {
				ui.Box(c).Size(2, 10).Radius(theme.RadiusPill).Background(tok.Brand.Primary).AccessHidden(true)
				ui.Text(c, text("appearanceSidebarSection")).
					FontSize(tok.Typography.Micro).LineHeight(theme.LineHeightCompact).FontWeight(600).
					TextColor(tok.Text.Tertiary).SingleLine().Ellipsis("…")
			})
			navList := ui.Column(c).FillWidth().Gap(3)
			if stacked {
				navList.Row().Wrap().Gap(4)
			}
			navList.Children(func() {
				activeRow := tok.ApplyInteractive(ui.Row(c).Padding(4, 8, 4, 10).AlignItems(ui.Center), true, false, false)
				if !stacked {
					activeRow.FillWidth()
				}
				activeRow.Children(func() {
					ui.Text(c, text("appearanceNavActive")).
						FontSize(tok.Typography.Micro).LineHeight(theme.LineHeightCompact).FontWeight(600).
						TextColor(tok.Selection.Text).SingleLine()
				})

				hoverBg := tok.Surface.Hover
				if black {
					hoverBg = tok.Surface.Canvas
				}
				hoverRow := ui.Row(c).Padding(4, 8).Radius(tok.Radius.Control).Background(hoverBg).AlignItems(ui.Center)
				if black {
					hoverRow.Border(theme.BorderWidthBase, tok.Border.Subtle)
				}
				if !stacked {
					hoverRow.FillWidth()
				}
				hoverRow.Children(func() {
					ui.Text(c, text("appearanceNavHover")).
						FontSize(tok.Typography.Micro).LineHeight(theme.LineHeightCompact).
						TextColor(tok.Text.Secondary).SingleLine()
				})

				restRow := ui.Row(c).Padding(4, 8).Radius(tok.Radius.Control).AlignItems(ui.Center)
				if !stacked {
					restRow.FillWidth()
				}
				restRow.Children(func() {
					ui.Text(c, text("appearanceNavRest")).
						FontSize(tok.Typography.Micro).LineHeight(theme.LineHeightCompact).
						TextColor(tok.Text.Tertiary).SingleLine()
				})
			})
		})

		// Right 2-column live controls grid.
		cols := ui.Row(c.Key("sandbox-cols")).Grow(1).MinWidth(0).Padding(10).Gap(10).AlignItems(ui.Stretch)
		if stacked {
			cols.Column().FillWidth()
		}
		cols.Children(func() {
			// Column 1: interactive ToolCall, tinted status badges, material chip, Primary & Neutral buttons.
			left := ui.Column(c.Key("sandbox-left")).MinWidth(0).Gap(8).Padding(10, 12).
				Radius(tok.Radius.Card).Background(tok.Surface.Subtle).
				Border(theme.BorderWidthBase, tok.Border.Hairline)
			if stacked {
				left.FillWidth()
			} else {
				left.Grow(1.08)
			}
			left.Children(func() {
				card.ToolCall(c.Key("sandbox-tool"), &st.previewToolExpanded, card.ToolCallOptions{
					Succeeded: true,
					Icon:      icons.FileSearch(),
					IconTone:  card.ToolIconInspect,
					Name:      text("appearanceSandboxToolTitle"),
					Summary:   text("appearanceSandboxToolSummary"),
					Elapsed:   "18ms",
					Detail: func() {
						detailTok := theme.TokensOf(c)
						ui.Text(c, text("appearanceSandboxToolDetail")).
							Font(detailTok.Typography.MonoFont).FontSize(detailTok.Typography.Caption).
							TextColor(detailTok.Text.Secondary)
					},
				})

				ui.Row(c.Key("sandbox-badges")).FillWidth().MinWidth(0).Wrap().Gap(6).AlignItems(ui.Center).Children(func() {
					status.SessionWorkerBadge(c.Key("sandbox-workers"), status.SessionWorkerBadgeOptions{Count: 2})
					status.SessionRuntimeTag(c.Key("sandbox-runtime"), status.SessionRuntimeOptions{
						Kind: status.RuntimeAgent,
					})
					matLabel := text("appearanceMaterialSolid")
					if value.Theme.PanelMaterial == theme.PanelTranslucent &&
						!black && !c.Preferences().ReduceTransparency {
						matLabel = text("appearanceMaterialTranslucent")
					}
					ui.Row(c.Key("sandbox-panel-chip")).Padding(2, 7).Radius(tok.Radius.Small).
						Background(tok.Surface.Overlay).Border(theme.BorderWidthBase, tok.Border.Subtle).
						AlignItems(ui.Center).Children(func() {
						ui.Text(c, matLabel).FontSize(tok.Typography.Micro).
							TextColor(tok.Text.Secondary).SingleLine()
					})
				})

				ui.Row(c.Key("sandbox-actions")).FillWidth().MinWidth(0).Wrap().Gap(6).AlignItems(ui.Center).Children(func() {
					button.Button(c.Key("sandbox-primary"), text("appearanceSandboxPrimary"), button.Options{
						Style: button.Style{Variant: button.Primary, Size: button.Small, ReduceMotion: reduceMotion},
					})
					button.Button(c.Key("sandbox-secondary"), text("appearanceSandboxSecondary"), button.Options{
						Style: button.Style{Variant: button.Neutral, Size: button.Small, ReduceMotion: reduceMotion},
					})
				})
			})

			// Column 2: 2-line Markdown reading excerpt + compact composer strip edge.
			right := ui.Column(c.Key("sandbox-right")).MinWidth(0).Gap(8).Padding(10, 12).Justify(ui.SpaceBetween).
				Radius(tok.Radius.Card).Background(tok.Surface.Subtle).
				Border(theme.BorderWidthBase, tok.Border.Hairline)
			if stacked {
				right.FillWidth()
			} else {
				right.Grow(1)
			}
			right.Children(func() {
				if st.previewMarkdown == nil {
					st.previewMarkdown = new(uimarkdown.State)
				}
				uimarkdown.MarkdownReader(c.Key("sandbox-md"), st.previewMarkdown, text("appearanceSandboxMarkdown"), uimarkdown.MarkdownReaderOptions{
					Style:      value.CodeStyle,
					HideHeader: true,
				})

				widthBadge := "680 / 680"
				switch effectiveReadingWidth(value.ReadingWidth) {
				case ReadingWidthWide:
					widthBadge = "960 / 960"
				case ReadingWidthFull:
					widthBadge = text("appearanceSandboxFullCap")
				}
				fpsBadge := text("appearanceFPSAutoShort")
				if value.Motion.ReduceMotion {
					fpsBadge = text("appearanceMotionReducedShort")
				} else if value.Motion.MaxFPS > 0 {
					fpsBadge = fmt.Sprintf("%d FPS", int(value.Motion.MaxFPS))
				}

				ui.Row(c.Key("sandbox-composer")).FillWidth().MinWidth(0).Padding(6, 10).Gap(8).
					AlignItems(ui.Center).Justify(ui.SpaceBetween).Radius(tok.Radius.Panel).
					Background(tok.Surface.Inset).Border(theme.BorderWidthBase, tok.Border.Control).Children(func() {
					ui.Text(c, text("appearanceSandboxComposerHint")).FontSize(tok.Typography.Caption).
						TextColor(tok.Text.Muted).Grow(1).MinWidth(0).SingleLine().Ellipsis("…")
					ui.Row(c).Shrink(0).Gap(6).AlignItems(ui.Center).Children(func() {
						ui.Text(c, widthBadge).Font(tok.Typography.MonoFont).FontSize(tok.Typography.Micro).
							FontFeatures("tnum").TextColor(tok.Text.Secondary).SingleLine()
						ui.Text(c, "·").FontSize(tok.Typography.Micro).
							TextColor(tok.Text.Muted).SingleLine().AccessHidden(true)
						ui.Text(c, fpsBadge).Font(tok.Typography.MonoFont).FontSize(tok.Typography.Micro).
							FontFeatures("tnum").TextColor(tok.Text.Tertiary).SingleLine()
					})
				})
			})
		})
	})
}
