package gallery

import (
	"github.com/egoist/mygo/ui"

	uibutton "github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/split"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const shellLayoutID = "shell-layout"

type codeLayoutDemo struct {
	Navigation, Tool             float32
	NavigationClosed, ToolClosed bool
	CardsClosed, CompactCards    bool
	DragCollapse                 bool
	NarrowPane                   split.WorkbenchPane
	ToolID                       int
}

func shellDemoLeftWingSurface(tok theme.Tokens) ui.Color {
	switch tok.Mode {
	case theme.AppearanceBlack:
		return tok.Surface.Canvas
	case theme.AppearanceDark:
		return tok.Surface.Inset
	default:
		return tok.Surface.Subtle
	}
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
	tok := theme.TokensOf(c)
	leftBg := shellDemoLeftWingSurface(tok)
	canvasBg := tok.Surface.Canvas
	quiet := uibutton.Style{Variant: uibutton.Quiet, Size: uibutton.Small}
	var navMax float32
	if !compact {
		// Reserve enough right-wing width so C2 controls and window caption buttons
		// stay unclipped even when C1 is closed and A2 is dragged to its maximum.
		navMax = min(float32(420), max(float32(40), width-52-300))
	}
	c.Key("shell")
	split.ShellLayout(c, split.ShellLayoutOptions{
		Width:                width,
		NavigationWidth:      &d.Navigation,
		ToolWidth:            &d.Tool,
		NavigationMax:        navMax,
		DragCollapse:         d.DragCollapse,
		OnNavigationCollapse: func() { d.NavigationClosed = true },
		OnToolCollapse:       func() { d.ToolClosed = true },
		NavigationClosed:     d.NavigationClosed,
		ToolClosed:           d.ToolClosed,
		CardsClosed:          d.CardsClosed || (compact && !d.CompactCards),
		Pane:                 pane,
	}, split.ShellLayoutSlots{
		NavigationRail: func() {
			ui.Column(c).Fill().Padding(10, 6).Gap(10).AlignItems(ui.Center).Background(leftBg).Children(func() {
				ui.Text(c, "A1").FontSize(tok.Typography.Caption).FontWeight(600).TextColor(tok.Text.Muted)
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
		Navigation: func() {
			layoutRegion(c, "A2").Background(leftBg)
		},
		Conversation: func() {
			layoutRegion(c, "B1").Background(canvasBg).Justify(ui.End)
		},
		Cards: func() {
			panel := ui.Column(c).FillWidth().Height(176).Padding(16).Radius(tok.Radius.Card).
				Background(tok.Surface.Raised).Border(theme.BorderWidthBase, tok.Border.Subtle)
			tok.Shadow.Card.Apply(panel)
			panel.Children(func() {
				ui.Text(c, "B2").FontSize(tok.Typography.Label).FontWeight(500).TextColor(tok.Text.Muted)
			})
		},
		Tool: func() {
			layoutRegion(c, [2]string{"C1 · 01", "C1 · 02"}[d.ToolID]).Background(canvasBg)
		},
		ToolSwitch: func() {
			ui.Row(c).Fill().MinWidth(0).PaddingStart(12).AlignItems(ui.Center).Gap(4).Background(canvasBg).Children(func() {
				ui.Text(c, "C2").FontSize(tok.Typography.Caption).TextColor(tok.Text.Muted).Margin(0, 4)
				ui.Box(c).Grow(1).MinWidth(0)
				toolVisible := !d.ToolClosed
				if compact {
					toolVisible = pane == split.WorkbenchTool
				}
				ui.Row(c).Gap(4).Role(ui.RoleGroup).Label("C2").Children(func() {
					for i, label := range []string{"01", "02"} {
						c.Key(label)
						style := quiet
						style.Selected = d.ToolID == i && toolVisible
						uibutton.Button(c, label, uibutton.Options{Style: style}).OnClick(func() {
							d.ToolID = i
							d.ToolClosed = false
							if compact {
								d.NarrowPane = split.WorkbenchTool
							}
						})
					}
				})
				c.Key("toggle-tool")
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
				if !compact {
					c.Key("demo-win-controls")
					split.WindowControls(c, split.WindowControlsOptions{})
				}
			})
		},
	}).FillHeight()
}

const codeLayoutUsage = `// Initialize and retain model.NavigationWidth = 260, model.ToolWidth = 340.
// Both A1 (52 DIP) and A2 span the full height; C2 (38 DIP) spans the right wing above B1 and C1.
// Supply real local width, not the window width when this layout is nested.
c.Key("shell-layout")
split.ShellLayout(c, split.ShellLayoutOptions{
    Width: availableWidth,
    NavigationWidth: &model.NavigationWidth, ToolWidth: &model.ToolWidth,
    DragCollapse: model.DragCollapse,
    OnNavigationCollapse: func() { model.NavigationClosed = true },
    OnToolCollapse: func() { model.ToolClosed = true },
    NavigationClosed: model.NavigationClosed, ToolClosed: model.ToolClosed,
    CardsClosed: model.CardsClosed, Pane: model.Pane,
}, split.ShellLayoutSlots{
    NavigationRail: buildA1, Navigation: buildA2,
    Conversation: buildB1, Cards: buildB2,
    Tool: buildC1, ToolSwitch: buildC2,
}).Grow(1).MinHeight(0)
// Optional NavigationMin/Max/MaxRatio, ToolMin/Max/MaxRatio, and ConversationMin add desktop pane clamps.
// Callbacks supply content only. Routing and C2 controls remain host-owned.
// B2 floats over B1 (capped at 280 DIP by default) without changing its geometry.`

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

func (s *State) codeLayoutSections() documentDetail {
	d := &s.Layouts.Code
	return documentDetail{
		Stages: []documentStage{{
			ID:              "usage",
			Title:           layoutCopy(s.locale, "Usage"),
			OriginalSizeKey: "shell-layout-original-size",
			Preview: func(c *ui.Context, width float32) {
				stageWidth := width
				if !s.Browser.ModuleStageOnly {
					stageWidth -= 2*documentExampleInset + 2
				}
				stageWidth = max(160, stageWidth)
				ui.Box(c).Width(stageWidth).Height(520).MinWidth(0).Clip().Radius(theme.TokensOf(c).Radius.Panel).Border(1, c.Theme().Border.Alpha(.5)).Children(func() {
					renderCodeLayout(c, d, stageWidth-2)
				})
			},
			Settings: func(c *ui.Context) {
				ui.Row(c).Wrap().Gap(theme.SpaceControl).AlignItems(ui.Center).Children(func() {
					c.Key("drag-collapse")
					checkbox.Checkbox(c, &d.DragCollapse, checkbox.Options{Label: layoutCopy(c.Locale(), "DragCollapse")})
					c.Key("reset-layout")
					uibutton.Button(c, layoutCopy(c.Locale(), "ResetLayout"), uibutton.Options{Style: uibutton.Style{Size: uibutton.Small}}).OnClick(func() {
						*d = newLayoutFamily().Code
					})
				})
			},
		}},
		Code: codeLayoutUsage,
	}
}

func codeLayoutCatalogEntry() CatalogEntry {
	return CatalogEntry{Index: 270, ID: shellLayoutID, Name: layoutCopy("zh-Hans", "CodeTitle"), ShortName: layoutCopy("zh-Hans", "CodeTitle"), Purpose: layoutCopy("zh-Hans", "CodePurpose"), NavigationGroup: "工作台与场景", NavigationModule: "默认工作台布局", Category: "布局与容器", Topic: "shell-layout", Guide: "split", sourceFile: "shell_layout.go", Measure: MeasureWide, LivePreview: false, frame: scrollFrame,
		sections: func(s *State) documentDetail { return s.codeLayoutSections() },
		render: func(s *State, c *ui.Context, d demoSize) {
			s.renderDocumentDetail(c, s.codeLayoutSections(), d.ContentWidth)
		}}
}
