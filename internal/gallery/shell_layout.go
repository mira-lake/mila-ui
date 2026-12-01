package gallery

import (
	"github.com/egoist/mygo/ui"

	uibutton "github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/split"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const shellLayoutID = "shell-layout"

type codeLayoutDemo struct {
	Navigation, Tool             float32
	NavigationClosed, ToolClosed bool
	CardsClosed, CompactCards    bool
	NarrowPane                   split.WorkbenchPane
	ToolID                       int
}

func renderCodeLayout(c *ui.Context, d *codeLayoutDemo, width float32) {
	compact := width < 760
	pane := split.WorkbenchAll
	if compact {
		pane = d.NarrowPane
		if pane == split.WorkbenchAll {
			pane = split.WorkbenchConversation
		}
	}
	quiet := uibutton.Style{Variant: uibutton.Quiet, Size: uibutton.Small}
	split.ShellLayout(c, split.ShellLayoutOptions{
		Width: width, NavigationWidth: &d.Navigation, ToolWidth: &d.Tool,
		NavigationClosed: d.NavigationClosed, ToolClosed: d.ToolClosed,
		CardsClosed: d.CardsClosed || (compact && !d.CompactCards), Pane: pane,
	}, split.ShellLayoutSlots{
		NavigationRail: func() {
			ui.Column(c).Fill().Padding(12, 6).Gap(12).AlignItems(ui.Center).Children(func() {
				ui.Text(c, "A1").FontSize(12).FontWeight(600).TextColor(c.Theme().TextMuted)
				c.Key("navigation")
				uibutton.IconButton(c, layoutCopy(c.Locale(), "ToggleA"), icons.PanelLeft(), quiet).OnClick(func() {
					if compact {
						d.NarrowPane = split.WorkbenchNavigation
					} else {
						d.NavigationClosed = !d.NavigationClosed
					}
				})
				c.Key("conversation")
				uibutton.IconButton(c, layoutCopy(c.Locale(), "ShowB"), icons.Square(), quiet).Hidden(!compact).OnClick(func() {
					d.NarrowPane = split.WorkbenchConversation
				})
				c.Key("cards")
				uibutton.IconButton(c, layoutCopy(c.Locale(), "ToggleCards"), icons.Layers(), quiet).OnClick(func() {
					if compact {
						d.CompactCards, d.CardsClosed = !d.CompactCards, false
						d.NarrowPane = split.WorkbenchConversation
					} else {
						d.CardsClosed = !d.CardsClosed
					}
				})
			})
		},
		Navigation:   func() { layoutRegion(c, "A2") },
		Conversation: func() { layoutRegion(c, "B1").Justify(ui.End) },
		Cards: func() {
			tok := theme.TokensOf(c)
			panel := ui.Column(c).FillWidth().Height(176).Padding(16).Radius(tok.Radius.Card).
				Background(c.Theme().Surface).Border(1, c.Theme().Border.Alpha(.65))
			tok.Shadow.Card.Apply(panel)
			panel.Children(func() {
				ui.Text(c, "B2").FontSize(13).FontWeight(500).TextColor(c.Theme().TextMuted)
			})
		},
		Tool: func() { layoutRegion(c, [2]string{"C1 · 01", "C1 · 02"}[d.ToolID]) },
		ToolSwitch: func() {
			ui.Row(c).Gap(4).AlignItems(ui.Center).Children(func() {
				ui.Text(c, "C2").FontSize(12).TextColor(c.Theme().TextMuted).Margin(0, 4)
				ui.RadioGroup(c, func() {
					for i, label := range []string{"01", "02"} {
						c.Key(label)
						activate := func() {
							d.ToolClosed = false
							if compact {
								d.NarrowPane = split.WorkbenchTool
							}
						}
						button := uibutton.StyleButton(c, ui.RadioBase(c, &d.ToolID, i), quiet).Label(label)
						if d.ToolID == i && !d.ToolClosed {
							button.Background(c.Theme().Accent.Alpha(.1)).TextColor(c.Theme().Accent)
						}
						button.OnChange(activate).OnClick(activate).Children(func() { ui.Text(c, label) })
					}
				}).Row().Gap(4).Label("C2")
				uibutton.IconButton(c, layoutCopy(c.Locale(), "ToggleC"), icons.PanelRight(), quiet).OnClick(func() {
					if compact {
						if d.NarrowPane == split.WorkbenchTool {
							d.NarrowPane = split.WorkbenchConversation
						} else {
							d.NarrowPane = split.WorkbenchTool
						}
					} else {
						d.ToolClosed = !d.ToolClosed
					}
				})
			})
		},
	}).FillHeight()
}

const codeLayoutUsage = `// Initialize and retain model.NavigationWidth = 220, model.ToolWidth = 320.
// The zero options presentation is the default three-pane ABC workbench shell layout.
// Supply real local width, not the window width when this layout is nested.
c.Key("shell-layout")
split.ShellLayout(c, split.ShellLayoutOptions{
    Width: availableWidth,
    NavigationWidth: &model.NavigationWidth, ToolWidth: &model.ToolWidth,
    NavigationClosed: model.NavigationClosed, ToolClosed: model.ToolClosed,
    CardsClosed: model.CardsClosed, Pane: model.Pane,
}, split.ShellLayoutSlots{
    NavigationRail: buildA1, Navigation: buildA2,
    Conversation: buildB1, Cards: buildB2,
    Tool: buildC1, ToolSwitch: buildC2,
}).Grow(1).MinHeight(0)
// Callbacks supply content only. Routing and C2 selection remain host-owned.
// A1 is fixed at 52 DIP. B2 floats over B1 without changing its geometry.
// On a narrow container, explicitly select a WorkbenchPane; retain widths.`

func (s *State) shellLayoutOriginalSize(c *ui.Context) {
	w, h := c.Size()
	c.Key("shell-layout-original-size-stage")
	ui.Column(c).Fill().Background(c.Theme().Background).Children(func() {
		s.originalSizeHeader(c, "shell-layout-original-size-back", w, h)
		c.Key("workbench")
		ui.Column(c).FillWidth().Grow(1).MinHeight(0).Clip().Children(func() {
			renderCodeLayout(c, &s.Layouts.Code, w)
		})
	})
	// Let native controls and overlays see Escape before the window shortcut.
	if c.Shortcut(0, ui.KeyEscape) && !c.ShortcutRepeated() {
		s.closeOriginalSize()
	}
}

func (s *State) codeLayoutSections() []documentSection {
	d := &s.Layouts.Code
	return []documentSection{
		{ID: "usage", Title: layoutCopy(s.locale, "Usage"), Body: func(c *ui.Context, width float32) {
			if s.ComponentsOnly && s.Mode == "" && !s.Browser.ModuleStageOnly {
				s.originalSizeAction(c, "shell-layout-original-size")
			}
			s.documentExample(c, documentExampleOptions{ID: "usage", Label: layoutCopy(c.Locale(), "Usage"), Code: codeLayoutUsage, Preview: func() {
				stageWidth := width
				if !s.Browser.ModuleStageOnly {
					stageWidth -= 2*documentExampleInset + 2
				}
				stageWidth = max(160, stageWidth)
				ui.Box(c).Width(stageWidth).Height(520).MinWidth(0).Clip().Radius(theme.TokensOf(c).Radius.Panel).Border(1, c.Theme().Border.Alpha(.5)).Children(func() {
					renderCodeLayout(c, d, stageWidth-2)
				})
			}, Settings: func() {
				uibutton.Button(c, layoutCopy(c.Locale(), "ResetLayout"), uibutton.Options{Style: uibutton.Style{Size: uibutton.Small}}).OnClick(func() {
					*d = newLayoutFamily().Code
				})
			}})
		}},
		{ID: "contract", Title: layoutCopy(s.locale, "ContractTitle"), Body: func(c *ui.Context, _ float32) {
			ui.Text(c, layoutCopy(c.Locale(), "CodeContract")).FontSize(theme.TokensOf(c).Typography.Body).LineHeight(1.7)
		}},
	}
}

func codeLayoutCatalogEntry() CatalogEntry {
	return CatalogEntry{Index: 270, ID: shellLayoutID, Name: layoutCopy("zh-Hans", "CodeTitle"), ShortName: layoutCopy("zh-Hans", "CodeTitle"), Purpose: layoutCopy("zh-Hans", "CodePurpose"), NavigationGroup: "工作台与场景", NavigationModule: "默认工作台布局", Category: "布局与容器", Topic: "shell-layout", sourceFile: "shell_layout.go", Measure: MeasureWide, LivePreview: false, frame: scrollFrame,
		sections: func(s *State) []documentSection { return s.codeLayoutSections() },
		render: func(s *State, c *ui.Context, d demoSize) {
			for _, section := range s.codeLayoutSections() {
				section.Body(c, d.ContentWidth)
			}
		}}
}
