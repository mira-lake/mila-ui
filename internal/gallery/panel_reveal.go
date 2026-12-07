package gallery

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/input"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	panelRevealID   = "panel-reveal"
	panelRevealPage = 811
)

type panelRevealDemo struct {
	Open        bool
	Mode        string
	Edge        string
	Reduced     bool
	Filter      string
	Checkpoints int
	code        exampleCodeCache[panelRevealCodeKey]
}

type panelRevealCodeKey struct {
	Mode, Edge string
	Reduced    bool
}

type panelRevealFamily struct {
	Forms, Modules, Previews [1]panelRevealDemo
}

func newPanelRevealFamily() panelRevealFamily {
	live := panelRevealDemo{
		Open:        true,
		Mode:        "push",
		Edge:        "right",
		Checkpoints: 3,
	}
	preview := panelRevealDemo{
		Open: true,
		Mode: "push",
		Edge: "right",
	}
	return panelRevealFamily{
		Forms:    [1]panelRevealDemo{live},
		Modules:  [1]panelRevealDemo{live},
		Previews: [1]panelRevealDemo{preview},
	}
}

func panelRevealCopy(locale, key string) string {
	return galleryText(locale, "panelReveal"+key)
}

func panelRevealMode(value string) (motion.PanelRevealMode, string) {
	if value == "overlay" {
		return motion.PanelRevealOverlay, "PanelRevealOverlay"
	}
	return motion.PanelRevealPush, "PanelRevealPush"
}

func panelRevealEdge(value string) (motion.PanelRevealEdge, string) {
	switch value {
	case "left":
		return motion.PanelEdgeLeft, "PanelEdgeLeft"
	case "top":
		return motion.PanelEdgeTop, "PanelEdgeTop"
	case "bottom":
		return motion.PanelEdgeBottom, "PanelEdgeBottom"
	default:
		return motion.PanelEdgeRight, "PanelEdgeRight"
	}
}

func panelRevealToggleIcon(edge motion.PanelRevealEdge) *ui.SVG {
	switch edge {
	case motion.PanelEdgeLeft:
		return icons.PanelLeft()
	case motion.PanelEdgeTop:
		return icons.PanelTop()
	case motion.PanelEdgeBottom:
		return icons.PanelBottom()
	default:
		return icons.PanelRight()
	}
}

func panelRevealModeOptions(locale string) []segmented.SegmentOption {
	return []segmented.SegmentOption{
		{ID: "push", Label: panelRevealCopy(locale, "ModePush")},
		{ID: "overlay", Label: panelRevealCopy(locale, "ModeOverlay")},
	}
}

func panelRevealEdgeOptions(locale string) []segmented.SegmentOption {
	return []segmented.SegmentOption{
		{ID: "right", Label: panelRevealCopy(locale, "EdgeRight")},
		{ID: "left", Label: panelRevealCopy(locale, "EdgeLeft")},
		{ID: "top", Label: panelRevealCopy(locale, "EdgeTop")},
		{ID: "bottom", Label: panelRevealCopy(locale, "EdgeBottom")},
	}
}

func panelRevealSettings(c *ui.Context, d *panelRevealDemo) {
	locale := c.Locale()
	ui.Row(c).Wrap().Gap(12).AlignItems(ui.End).Children(func() {
		pageTransitionLabel(c, panelRevealCopy(locale, "Mode"), func() {
			segmented.Segmented(c, &d.Mode, panelRevealModeOptions(locale), segmented.Options{
				Label: panelRevealCopy(locale, "Mode"),
				Size:  button.Small,
			})
		})
		pageTransitionLabel(c, panelRevealCopy(locale, "Edge"), func() {
			segmented.Segmented(c, &d.Edge, panelRevealEdgeOptions(locale), segmented.Options{
				Label: panelRevealCopy(locale, "Edge"),
				Size:  button.Small,
			})
		})
		checkbox.Checkbox(c, &d.Reduced, checkbox.Options{
			Label: panelRevealCopy(locale, "ReduceMotion"),
		})
	})
}

type panelRevealItem struct {
	name string
	meta string
}

var panelRevealItems = []panelRevealItem{
	{name: "ui/motion/panel.go", meta: "+312"},
	{name: "ui/split/workbench.go", meta: "+148"},
	{name: "ui/split/shell.go", meta: "+8"},
	{name: "tests/motion/panel_test.go", meta: "+290"},
	{name: "tests/split/workbench_reveal_test.go", meta: "+184"},
}

func panelRevealOverlayShadow(tok theme.Tokens, edge motion.PanelRevealEdge) theme.ShadowSpec {
	col := tok.Shadow.Floating.Color
	if col.A == 0 {
		return theme.ShadowSpec{}
	}
	switch edge {
	case motion.PanelEdgeLeft:
		return theme.ShadowSpec{X: 6, Y: 0, Blur: 22, Spread: 0, Color: col}
	case motion.PanelEdgeTop:
		return theme.ShadowSpec{X: 0, Y: 6, Blur: 22, Spread: 0, Color: col}
	case motion.PanelEdgeBottom:
		return theme.ShadowSpec{X: 0, Y: -6, Blur: 22, Spread: 0, Color: col}
	default: // PanelEdgeRight
		return theme.ShadowSpec{X: -6, Y: 0, Blur: 22, Spread: 0, Color: col}
	}
}

func panelRevealSurface(c *ui.Context, el ui.Element, tok theme.Tokens, mode motion.PanelRevealMode, edge motion.PanelRevealEdge) {
	if mode == motion.PanelRevealOverlay {
		border := tok.Border.Control
		if tok.Mode == theme.AppearanceBlack {
			border = tok.Border.Strong
		} else if tok.HighContrast {
			border = tok.Border.Base
		}
		el.Background(tok.Surface.Overlay).BorderColor(border)
		applyPanelEdgeBorder(el, edge)
		panelRevealOverlayShadow(tok, edge).Apply(el)
		return
	}
	border := tok.Border.Subtle
	bg := tok.Surface.Raised
	switch tok.Mode {
	case theme.AppearanceBlack:
		border = tok.Border.Control
		bg = tok.Surface.Canvas
	case theme.AppearanceDark:
		bg = tok.Surface.Subtle
	}
	el.Background(bg).BorderColor(border)
	applyPanelEdgeBorder(el, edge)
}

func applyPanelEdgeBorder(el ui.Element, edge motion.PanelRevealEdge) {
	switch edge {
	case motion.PanelEdgeLeft:
		el.BorderWidth(0, 1, 0, 0)
	case motion.PanelEdgeTop:
		el.BorderWidth(0, 0, 1, 0)
	case motion.PanelEdgeBottom:
		el.BorderWidth(1, 0, 0, 0)
	default: // PanelEdgeRight
		el.BorderWidth(0, 0, 0, 1)
	}
}

func renderPanelRevealInspector(c *ui.Context, d *panelRevealDemo, tok theme.Tokens, mode motion.PanelRevealMode, edge motion.PanelRevealEdge, horizontal bool) {
	locale := c.Locale()
	surface := ui.Column(c).Fill().MinWidth(0).MinHeight(0)
	panelRevealSurface(c, surface, tok, mode, edge)
	surface.Children(func() {
		ui.Row(c).FillWidth().Padding(8, 10).Gap(8).AlignItems(ui.Center).
			BorderWidth(0, 0, 1, 0).BorderColor(tok.Border.Hairline).Children(func() {
			ui.Text(c, panelRevealCopy(locale, "InspectorTitle")).
				FontSize(theme.TokensOf(c).Typography.Label).FontWeight(600).TextColor(tok.Text.Primary).Grow(1).MinWidth(0).SingleLine()
			c.Key("panel-close")
			button.IconButton(c, panelRevealCopy(locale, "ClosePanel"), icons.X(), button.Style{
				Variant:      button.Quiet,
				Size:         button.Small,
				ReduceMotion: d.Reduced,
			}).Size(24, 24).OnClick(func() {
				d.Open = false
			})
		})

		body := ui.Scroll(c).FillWidth().Grow(1).MinHeight(0).Padding(10).Gap(8)
		body.Children(func() {
			c.Key("panel-filter-input")
			input.Input(c, &d.Filter, input.Options{
				Label:       panelRevealCopy(locale, "FilterLabel"),
				Placeholder: panelRevealCopy(locale, "FilterPlaceholder"),
				Size:        button.Small,
			})
			query := strings.ToLower(strings.TrimSpace(d.Filter))
			matched := 0
			renderItem := func(it panelRevealItem) {
				matched++
				c.Key(it.name)
				row := ui.Row(c).FillWidth().MinWidth(0).Padding(5, 8).Gap(8).Radius(theme.TokensOf(c).Radius.Control).
					AlignItems(ui.Center).Background(tok.Surface.Canvas)
				if tok.Mode == theme.AppearanceBlack {
					row.Border(1, tok.Border.Hairline)
				}
				row.Children(func() {
					ui.Icon(c, icons.FileCode()).Size(13, 13).Shrink(0).TextColor(tok.Text.Muted).AccessHidden(true)
					ui.Text(c, it.name).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(tok.Text.Primary).
						Grow(1).MinWidth(0).SingleLine().Ellipsis("…")
					ui.Text(c, it.meta).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(tok.Status.Success.Text).Shrink(0)
				})
			}
			if horizontal {
				ui.Column(c).FillWidth().Gap(4).Children(func() {
					for _, it := range panelRevealItems {
						if query != "" && !strings.Contains(strings.ToLower(it.name), query) {
							continue
						}
						renderItem(it)
					}
				})
			} else {
				ui.Row(c).FillWidth().Wrap().Gap(6).Children(func() {
					for _, it := range panelRevealItems {
						if query != "" && !strings.Contains(strings.ToLower(it.name), query) {
							continue
						}
						ui.Box(c.Key("wrap-" + it.name)).Width(190).MaxWidthPercent(100).Children(func() {
							renderItem(it)
						})
					}
				})
			}
			if matched == 0 {
				ui.Text(c, panelRevealCopy(locale, "FilterEmpty")).
					FontSize(theme.TokensOf(c).Typography.Caption).TextColor(tok.Text.Muted).Padding(4, 2)
			}
		})
	})
}

func renderPanelRevealMain(c *ui.Context, d *panelRevealDemo, tok theme.Tokens, mode motion.PanelRevealMode) {
	locale := c.Locale()
	ui.Column(c).Fill().MinWidth(0).MinHeight(0).Padding(18).Gap(12).Background(tok.Surface.Canvas).Children(func() {
		ui.Row(c).FillWidth().Gap(10).AlignItems(ui.Center).Children(func() {
			ui.Column(c).Grow(1).MinWidth(0).Gap(2).Children(func() {
				ui.Text(c, panelRevealCopy(locale, "WorkspaceTitle")).
					FontSize(theme.TokensOf(c).Typography.Section).FontWeight(600).TextColor(tok.Text.Primary).SingleLine().Ellipsis("…")
				hintKey := "WorkspaceHintPush"
				if mode == motion.PanelRevealOverlay {
					hintKey = "WorkspaceHintOverlay"
				}
				ui.Text(c, panelRevealCopy(locale, hintKey)).
					FontSize(theme.TokensOf(c).Typography.Caption).TextColor(tok.Text.Muted).LineHeight(1.45)
			})
		})

		card := ui.Column(c).FillWidth().Padding(12, 14).Gap(8).Radius(theme.TokensOf(c).Radius.Card).
			Background(tok.Surface.Subtle).Border(1, tok.Border.Hairline)
		card.Children(func() {
			ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
				ui.Text(c, panelRevealCopy(locale, "CardTitle")).
					FontSize(theme.TokensOf(c).Typography.Label).FontWeight(600).TextColor(tok.Text.Primary).Grow(1).MinWidth(0).SingleLine()
				pill := ui.Row(c).Padding(2, 8).Radius(theme.RadiusPill).Background(tok.Status.Info.Surface)
				pill.Children(func() {
					ui.Text(c, fmt.Sprintf("%s %d", panelRevealCopy(locale, "CheckpointCount"), d.Checkpoints)).
						FontSize(theme.TokensOf(c).Typography.Caption).FontWeight(500).TextColor(tok.Status.Info.Text)
				})
			})
			ui.Text(c, panelRevealCopy(locale, "CardBody")).
				FontSize(theme.TokensOf(c).Typography.Caption).TextColor(tok.Text.Secondary).LineHeight(1.5)
			ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Center).Children(func() {
				c.Key("main-checkpoint-action")
				button.Button(c, panelRevealCopy(locale, "CheckpointAction"), button.Options{
					Style: button.Style{
						Variant:      button.Neutral,
						Size:         button.Small,
						ReduceMotion: d.Reduced,
					},
				}).OnClick(func() {
					d.Checkpoints++
				})
				ui.Text(c, panelRevealCopy(locale, "RetainNote")).
					FontSize(theme.TokensOf(c).Typography.Caption).TextColor(tok.Text.Muted).Grow(1).MinWidth(0).SingleLine().Ellipsis("…")
			})
		})
	})
}

func renderPanelReveal(c *ui.Context, d *panelRevealDemo) {
	locale := c.Locale()
	tok := theme.TokensFor(c.Theme())
	mode, _ := panelRevealMode(d.Mode)
	edge, _ := panelRevealEdge(d.Edge)
	horizontal := edge == motion.PanelEdgeLeft || edge == motion.PanelEdgeRight

	panelSize := float32(248)
	if !horizontal {
		panelSize = 152
	}

	ui.Column(c).FillWidth().MinWidth(0).Gap(12).Children(func() {
		panelRevealSettings(c, d)
		ui.Column(c).FillWidth().Height(396).MinWidth(0).
			Border(1, tok.Border.Base).Radius(theme.TokensOf(c).Radius.Panel).Clip().
			Background(tok.Surface.Canvas).Children(func() {
			// Workbench header bar with persistent toggle button.
			ui.Row(c).FillWidth().Height(42).Shrink(0).Padding(0, 12).Gap(8).
				AlignItems(ui.Center).Justify(ui.SpaceBetween).
				BorderWidth(0, 0, 1, 0).BorderColor(tok.Border.Hairline).
				Background(tok.Surface.Canvas).Children(func() {
				ui.Row(c).Gap(8).AlignItems(ui.Center).MinWidth(0).Children(func() {
					ui.Text(c, panelRevealCopy(locale, "HeaderTitle")).
						FontSize(theme.TokensOf(c).Typography.Label).FontWeight(600).TextColor(tok.Text.Primary).SingleLine()
					badgeText := panelRevealCopy(locale, "ModePush")
					if mode == motion.PanelRevealOverlay {
						badgeText = panelRevealCopy(locale, "ModeOverlay")
					}
					ui.Row(c).Padding(2, 7).Radius(theme.RadiusPill).
						Background(tok.Surface.Inset).Children(func() {
						ui.Text(c, badgeText).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(tok.Text.Muted)
					})
				})
				c.Key("panel-toggle")
				toggleBtn := button.IconButton(c, panelRevealCopy(locale, "TogglePanel"), panelRevealToggleIcon(edge), button.Style{
					Variant:      button.Quiet,
					Size:         button.Small,
					ReduceMotion: d.Reduced,
				})
				if d.Open {
					toggleBtn.Background(tok.Selection.Surface).TextColor(tok.Selection.Text)
				}
				toggleBtn.OnClick(func() {
					d.Open = !d.Open
				})
			})

			// Stage body: push uses flex flow with zero gap; overlay keeps main untouched.
			stage := ui.Box(c).FillWidth().Grow(1).MinWidth(0).MinHeight(0).Clip()
			stage.Children(func() {
				reveal := func() {
					c.Key("stage-panel-reveal")
					motion.PanelReveal(c, d.Open, motion.PanelRevealOptions{
						Mode:         mode,
						Edge:         edge,
						Size:         panelSize,
						ReduceMotion: d.Reduced,
					}, func() {
						renderPanelRevealInspector(c, d, tok, mode, edge, horizontal)
					})
				}
				if mode == motion.PanelRevealOverlay {
					ui.Box(c.Key("stage-main")).Fill().MinWidth(0).MinHeight(0).Children(func() {
						renderPanelRevealMain(c, d, tok, mode)
					})
					reveal()
					return
				}

				if horizontal {
					ui.Row(c).Fill().Gap(0).AlignItems(ui.Stretch).Direction(ui.LeftToRight).Children(func() {
						if edge == motion.PanelEdgeLeft {
							reveal()
						}
						ui.Box(c.Key("stage-main")).Grow(1).MinWidth(0).MinHeight(0).Children(func() {
							renderPanelRevealMain(c, d, tok, mode)
						})
						if edge == motion.PanelEdgeRight {
							reveal()
						}
					})
				} else {
					ui.Column(c).Fill().Gap(0).AlignItems(ui.Stretch).Children(func() {
						if edge == motion.PanelEdgeTop {
							reveal()
						}
						ui.Box(c.Key("stage-main")).Grow(1).MinWidth(0).MinHeight(0).Children(func() {
							renderPanelRevealMain(c, d, tok, mode)
						})
						if edge == motion.PanelEdgeBottom {
							reveal()
						}
					})
				}
			})
		})
	})
}

func renderPanelRevealPreview(c *ui.Context, d *panelRevealDemo) {
	locale := c.Locale()
	tok := theme.TokensFor(c.Theme())
	ui.Column(c).FillWidth().Height(112).MinWidth(0).
		Border(1, tok.Border.Base).Radius(theme.TokensOf(c).Radius.Card).Clip().
		Background(tok.Surface.Canvas).Children(func() {
		ui.Row(c).FillWidth().Height(30).Shrink(0).Padding(0, 8).AlignItems(ui.Center).
			Justify(ui.SpaceBetween).BorderWidth(0, 0, 1, 0).BorderColor(tok.Border.Hairline).Children(func() {
			ui.Text(c, panelRevealCopy(locale, "HeaderTitle")).FontSize(theme.TokensOf(c).Typography.Caption).FontWeight(600)
			c.Key("preview-toggle")
			btn := button.IconButton(c, panelRevealCopy(locale, "TogglePanel"), icons.PanelRight(), button.Style{
				Variant: button.Quiet,
				Size:    button.Small,
			}).Size(22, 22)
			if d.Open {
				btn.Background(tok.Selection.Surface).TextColor(tok.Selection.Text)
			}
			btn.OnClick(func() {
				d.Open = !d.Open
			})
		})
		ui.Row(c).FillWidth().Grow(1).MinHeight(0).Gap(0).AlignItems(ui.Stretch).Direction(ui.LeftToRight).Children(func() {
			ui.Column(c.Key("preview-main")).Grow(1).MinWidth(0).Padding(8, 10).Gap(4).Children(func() {
				ui.Text(c, panelRevealCopy(locale, "WorkspaceTitle")).FontSize(theme.TokensOf(c).Typography.Caption).FontWeight(500).SingleLine().Ellipsis("…")
				ui.Box(c).FillWidth().Height(6).Radius(3).Background(tok.Surface.Inset)
				ui.Box(c).WidthPercent(70).Height(6).Radius(3).Background(tok.Surface.Inset)
			})
			c.Key("preview-panel")
			motion.PanelReveal(c, d.Open, motion.PanelRevealOptions{
				Mode: motion.PanelRevealPush,
				Edge: motion.PanelEdgeRight,
				Size: 88,
			}, func() {
				ui.Column(c).Fill().Padding(8).Gap(4).Background(tok.Surface.Subtle).
					BorderWidth(0, 0, 0, 1).BorderColor(tok.Border.Hairline).Children(func() {
					ui.Text(c, panelRevealCopy(locale, "InspectorTitle")).FontSize(theme.TokensOf(c).Typography.Caption).FontWeight(600).SingleLine()
					ui.Box(c).FillWidth().Height(5).Radius(2.5).Background(tok.Border.Subtle)
					ui.Box(c).WidthPercent(75).Height(5).Radius(2.5).Background(tok.Border.Subtle)
				})
			})
		})
	})
}

func panelRevealCode(d *panelRevealDemo) string {
	key := panelRevealCodeKey{Mode: d.Mode, Edge: d.Edge, Reduced: d.Reduced}
	return d.code.get(key, func() string {
		mode, modeName := panelRevealMode(d.Mode)
		edge, edgeName := panelRevealEdge(d.Edge)
		size := 248
		if edge == motion.PanelEdgeTop || edge == motion.PanelEdgeBottom {
			size = 152
		}

		var reveal strings.Builder
		reveal.WriteString("    c.Key(\"inspector\")\n")
		reveal.WriteString("    motion.PanelReveal(c, model.Open, motion.PanelRevealOptions{\n")
		fmt.Fprintf(&reveal, "        Mode:         motion.%s,\n", modeName)
		fmt.Fprintf(&reveal, "        Edge:         motion.%s,\n", edgeName)
		fmt.Fprintf(&reveal, "        Size:         %d,\n", size)
		fmt.Fprintf(&reveal, "        ReduceMotion: %t,\n", d.Reduced)
		reveal.WriteString("    }, func() {\n")
		reveal.WriteString("        inspectorPanel(c)\n")
		reveal.WriteString("    })\n")
		revealBlock := reveal.String()

		var b strings.Builder
		b.WriteString("// Retain open state on the host model; panel body state stays alive while closed.\n")
		if mode == motion.PanelRevealOverlay {
			b.WriteString("ui.Box(c).Fill().Clip().Children(func() {\n")
			b.WriteString("    mainWorkspace(c)\n")
			b.WriteString(revealBlock)
			b.WriteString("})")
			return b.String()
		}

		mainSlot := "    ui.Box(c.Key(\"main\")).Grow(1).MinWidth(0).MinHeight(0).Children(func() { mainWorkspace(c) })\n"
		if edge == motion.PanelEdgeTop || edge == motion.PanelEdgeBottom {
			b.WriteString("ui.Column(c).Fill().Gap(0).AlignItems(ui.Stretch).Children(func() {\n")
		} else {
			b.WriteString("ui.Row(c).Fill().Gap(0).AlignItems(ui.Stretch).Direction(ui.LeftToRight).Children(func() {\n")
		}
		if edge == motion.PanelEdgeLeft || edge == motion.PanelEdgeTop {
			b.WriteString(revealBlock)
			b.WriteString(mainSlot)
		} else {
			b.WriteString(mainSlot)
			b.WriteString(revealBlock)
		}
		b.WriteString("})")
		return b.String()
	})
}

func (s *State) panelRevealSections() documentDetail {
	d := &s.PanelReveals.Forms[0]
	if s.Browser.ModuleStageOnly {
		d = &s.PanelReveals.Modules[0]
	}
	return documentDetail{
		Stages: []documentStage{{
			ID:    "usage",
			Title: panelRevealCopy(s.locale, "Usage"),
			Preview: func(c *ui.Context, _ float32) {
				renderPanelReveal(c, d)
			},
		}},
		Code: panelRevealCode(d),
	}
}

func panelRevealCatalogEntry() CatalogEntry {
	name := galleryText("zh-Hans", "catalog_panel_reveal_name")
	return CatalogEntry{
		Index:            panelRevealPage,
		ID:               panelRevealID,
		Name:             name,
		ShortName:        name,
		Purpose:          galleryText("zh-Hans", "catalog_panel_reveal_purpose"),
		NavigationGroup:  "基础控件",
		NavigationModule: "面板滑出揭示",
		Category:         "布局与容器",
		Topic:            "panel-reveal", Guide: "panel-reveal",
		sourceFile:  "panel_reveal.go",
		Measure:     MeasureWide,
		LivePreview: true,
		frame:       scrollFrame,
		sections:    func(s *State) documentDetail { return s.panelRevealSections() },
		render: func(s *State, c *ui.Context, d demoSize) {
			s.renderDocumentDetail(c, s.panelRevealSections(), d.ContentWidth)
		},
	}
}
