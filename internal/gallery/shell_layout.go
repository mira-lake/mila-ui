package gallery

import (
	"github.com/egoist/mygo/ui"

	uibutton "github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/split"
	"github.com/mira-lake/mila-ui/ui/theme"
)

const (
	shellLayoutID    = "shell-layout"
	shellLayoutMacID = "shell-layout-mac"
	shellLayoutWebID = "shell-layout-web"

	shellLayoutMacIndex = 820
	shellLayoutWebIndex = 821

	shellDemoTitleBarHeight float32 = 34
	shellDemoPaneHeaderH    float32 = 36
)

type shellPlatform uint8

const (
	shellPlatformWindows shellPlatform = iota
	shellPlatformMac
	shellPlatformWeb
)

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

func shellDemoSeamColor(tok theme.Tokens) ui.Color {
	if tok.Mode == theme.AppearanceLight {
		return tok.Border.Subtle
	}
	return tok.Border.Hairline
}

func renderCodeLayout(c *ui.Context, d *codeLayoutDemo, width float32) {
	renderShellPlatformLayout(c, shellPlatformWindows, d, width)
}

func renderShellPlatformLayout(c *ui.Context, platform shellPlatform, d *codeLayoutDemo, width float32) {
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
	seam := shellDemoSeamColor(tok)
	quiet := uibutton.Style{Variant: uibutton.Quiet, Size: uibutton.Small}
	compactBtn := uibutton.Style{Variant: uibutton.Quiet, Size: uibutton.Compact}

	var navMin, navMax, convMin, toolMin float32
	if !compact {
		// Reserve safe pane widths so A2/B1/C1 labels and header recovery
		// controls stay readable and unclipped at extreme divider drags.
		navMin = 120
		convMin = 160
		navMax = min(float32(420), max(navMin, width-52-240))
		toolMin = 170
	}

	renderNavToggle := func(style uibutton.Style) {
		c.Key("navigation")
		uibutton.IconButton(c, layoutCopy(c.Locale(), "ToggleA"), icons.PanelLeft(), style).OnClick(func() {
			if compact {
				d.NarrowPane = split.WorkbenchNavigation
			} else {
				d.NavigationClosed = !d.NavigationClosed
			}
		})
	}

	renderToolButtons := func(showSelected bool) {
		ui.Row(c).Gap(4).Role(ui.RoleGroup).Label("C2").Children(func() {
			for i, label := range []string{"01", "02"} {
				c.Key(label)
				style := quiet
				style.Selected = showSelected && d.ToolID == i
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
	}

	var titleBarSlot func()
	if platform != shellPlatformWeb {
		titleBarSlot = func() {
			ui.Row(c).Fill().MinWidth(0).AlignItems(ui.Center).Gap(6).Background(leftBg).Children(func() {
				if platform == shellPlatformMac {
					// Decorative indicator for native macOS traffic-light safe area.
					ui.Row(c).Gap(6).Padding(0, 6, 0, 12).AlignItems(ui.Center).Shrink(0).AccessHidden(true).Children(func() {
						ui.Box(c).Size(10, 10).Radius(tok.Radius.Pill).Background(tok.Status.Danger.Fill)
						ui.Box(c).Size(10, 10).Radius(tok.Radius.Pill).Background(tok.Status.Warning.Fill)
						ui.Box(c).Size(10, 10).Radius(tok.Radius.Pill).Background(tok.Status.Success.Fill)
					})
					renderNavToggle(compactBtn)
				} else {
					ui.Box(c).Width(52).Shrink(0).Center().Children(func() {
						renderNavToggle(compactBtn)
					})
				}
				ui.Text(c, "TitleBar").FontSize(tok.Typography.Caption).TextColor(tok.Text.Muted).SingleLine()
				// Embedded showcase uses a plain flex spacer (real window hosts call .DragWindow()).
				ui.Box(c).Grow(1).MinWidth(0).FillHeight()
				if platform == shellPlatformWindows && !compact {
					c.Key("demo-win-controls")
					split.WindowControls(c, split.WindowControlsOptions{})
				}
			})
		}
	}

	var toolSwitchSlot func()
	if compact {
		toolSwitchSlot = func() {
			ui.Row(c).Fill().MinWidth(0).Padding(0, 8, 0, 12).AlignItems(ui.Center).Gap(4).Background(canvasBg).Children(func() {
				ui.Text(c, "C2").FontSize(tok.Typography.Caption).TextColor(tok.Text.Muted).Margin(0, 4)
				ui.Box(c).Grow(1).MinWidth(0)
				renderToolButtons(pane == split.WorkbenchTool)
			})
		}
	}

	var cardsTopInset float32
	if !compact {
		cardsTopInset = shellDemoPaneHeaderH + 16
	}

	c.Key("shell")
	split.ShellLayout(c, split.ShellLayoutOptions{
		Width:                width,
		TitleBarHeight:       shellDemoTitleBarHeight,
		HeaderHeight:         shellDemoPaneHeaderH,
		CardsTopInset:        cardsTopInset,
		NavigationWidth:      &d.Navigation,
		ToolWidth:            &d.Tool,
		NavigationMin:        navMin,
		NavigationMax:        navMax,
		ConversationMin:      convMin,
		ToolMin:              toolMin,
		DragCollapse:         d.DragCollapse,
		OnNavigationCollapse: func() { d.NavigationClosed = true },
		OnToolCollapse:       func() { d.ToolClosed = true },
		NavigationClosed:     d.NavigationClosed,
		ToolClosed:           d.ToolClosed,
		CardsClosed:          d.CardsClosed || (compact && !d.CompactCards),
		Pane:                 pane,
	}, split.ShellLayoutSlots{
		TitleBar: titleBarSlot,
		NavigationRail: func() {
			ui.Column(c).Fill().Padding(10, 6).Gap(10).AlignItems(ui.Center).Background(leftBg).Children(func() {
				ui.Text(c, "A1").FontSize(tok.Typography.Caption).FontWeight(600).TextColor(tok.Text.Muted)
				if platform == shellPlatformWeb {
					renderNavToggle(quiet)
				}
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
			ui.Column(c).Fill().MinWidth(0).MinHeight(0).Background(canvasBg).Children(func() {
				if !compact {
					ui.Row(c).FillWidth().Height(shellDemoPaneHeaderH).Shrink(0).Padding(0, 8, 0, 12).
						AlignItems(ui.Center).Gap(4).BorderWidth(0, 0, 1, 0).BorderColor(seam).Children(func() {
						ui.Text(c, "B1").FontSize(tok.Typography.Caption).FontWeight(500).TextColor(tok.Text.Muted).SingleLine()
						ui.Box(c).Grow(1).MinWidth(0)
						if d.ToolClosed {
							renderToolButtons(false)
						}
					})
				}
				layoutRegion(c, "B1").Background(canvasBg).Grow(1).MinHeight(0).Justify(ui.End)
			})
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
			ui.Column(c).Fill().MinWidth(0).MinHeight(0).Background(canvasBg).Children(func() {
				if !compact {
					ui.Row(c).FillWidth().Height(shellDemoPaneHeaderH).Shrink(0).Padding(0, 8, 0, 12).
						AlignItems(ui.Center).Gap(4).BorderWidth(0, 0, 1, 0).BorderColor(seam).Children(func() {
						ui.Text(c, "C1").FontSize(tok.Typography.Caption).FontWeight(500).TextColor(tok.Text.Muted).SingleLine()
						ui.Box(c).Grow(1).MinWidth(0)
						if !d.ToolClosed {
							renderToolButtons(true)
						}
					})
				}
				layoutRegion(c, [2]string{"C1 · 01", "C1 · 02"}[d.ToolID]).Background(canvasBg).Grow(1).MinHeight(0)
			})
		},
		ToolSwitch: toolSwitchSlot,
	}).FillHeight()
}

const codeLayoutWindowsUsage = `// Windows / Linux desktop shell: 34-DIP full-width TitleBar above A1 | A2 | B1 | C1.
// Initialize and retain model.NavigationWidth = 280, model.ToolWidth = 340.
c.Key("shell-layout")
split.ShellLayout(c, split.ShellLayoutOptions{
    Width: availableWidth, CardsTopInset: 52, // clears inner 36-DIP B1 header + 16-DIP gap
    NavigationWidth: &model.NavigationWidth, ToolWidth: &model.ToolWidth,
    DragCollapse: model.DragCollapse,
    OnNavigationCollapse: func() { model.NavigationClosed = true },
    OnToolCollapse: func() { model.ToolClosed = true },
    NavigationClosed: model.NavigationClosed, ToolClosed: model.ToolClosed,
    CardsClosed: model.CardsClosed, Pane: model.Pane,
}, split.ShellLayoutSlots{
    TitleBar: func() {
        // Left: sidebar toggle; middle: .DragWindow(); right: split.WindowControls(...)
        buildWindowsTitleBar()
    },
    NavigationRail: buildA1, Navigation: buildA2,
    Conversation: buildB1, Cards: buildB2, Tool: buildC1,
}).Grow(1).MinHeight(0)
// Leave ToolSwitch nil on desktop so B1 and C1 own their own aligned 36-DIP header/tab bars.`

const codeLayoutMacUsage = `// macOS desktop shell: 34-DIP full-width TitleBar reserving top-left traffic lights.
// All vertical seams start beneath TitleBar so X=52 never crosses macOS window controls.
c.Key("shell-layout")
split.ShellLayout(c, split.ShellLayoutOptions{
    Width: availableWidth, CardsTopInset: 52, // clears inner 36-DIP B1 header + 16-DIP gap
    NavigationWidth: &model.NavigationWidth, ToolWidth: &model.ToolWidth,
    DragCollapse: model.DragCollapse,
    OnNavigationCollapse: func() { model.NavigationClosed = true },
    OnToolCollapse: func() { model.ToolClosed = true },
    NavigationClosed: model.NavigationClosed, ToolClosed: model.ToolClosed,
    CardsClosed: model.CardsClosed, Pane: model.Pane,
}, split.ShellLayoutSlots{
    TitleBar: func() {
        // Reserve c.TitleBar().Left for native traffic lights, then place sidebar toggle + .DragWindow().
        buildMacTitleBar()
    },
    NavigationRail: buildA1, Navigation: buildA2,
    Conversation: buildB1, Cards: buildB2, Tool: buildC1,
}).Grow(1).MinHeight(0)
// Omit right-side Windows caption buttons on macOS.`

const codeLayoutWebUsage = `// Web shell: leave TitleBar nil so the browser owns the outer frame and A1 | A2 | B1 | C1 start at Top=0.
// Place the sidebar toggle inside A1; B1 and C1 own their own aligned 36-DIP header/tab bars.
c.Key("shell-layout")
split.ShellLayout(c, split.ShellLayoutOptions{
    Width: availableWidth, CardsTopInset: 52, // clears inner 36-DIP B1 header + 16-DIP gap
    NavigationWidth: &model.NavigationWidth, ToolWidth: &model.ToolWidth,
    DragCollapse: model.DragCollapse,
    OnNavigationCollapse: func() { model.NavigationClosed = true },
    OnToolCollapse: func() { model.ToolClosed = true },
    NavigationClosed: model.NavigationClosed, ToolClosed: model.ToolClosed,
    CardsClosed: model.CardsClosed, Pane: model.Pane,
}, split.ShellLayoutSlots{
    NavigationRail: buildA1WithSidebarToggle, Navigation: buildA2,
    Conversation: buildB1, Cards: buildB2, Tool: buildC1,
}).Grow(1).MinHeight(0)`

func (s *State) shellLayoutDemo(platform shellPlatform) *codeLayoutDemo {
	if s.Browser.ModuleStageOnly {
		slot := &s.Layouts.ModuleCode[platform]
		if *slot == nil {
			value := newCodeLayoutDemo()
			*slot = &value
		}
		return *slot
	}
	switch platform {
	case shellPlatformMac:
		return &s.Layouts.CodeMac
	case shellPlatformWeb:
		return &s.Layouts.CodeWeb
	default:
		return &s.Layouts.Code
	}
}

func (s *State) shellLayoutOriginalSize(c *ui.Context, platform shellPlatform) {
	w, h := c.Size()
	d := s.shellLayoutDemo(platform)
	c.Key("shell-layout-original-size-stage")
	ui.Column(c).Fill().Background(c.Theme().Background).Children(func() {
		s.originalSizeHeader(c, "shell-layout-original-size-back", w, h)
		c.Key("workbench")
		ui.Column(c).FillWidth().Grow(1).MinHeight(0).Clip().Children(func() {
			renderShellPlatformLayout(c, platform, d, w)
		})
	})
	// Let native controls and overlays see Escape before the window shortcut.
	if c.Shortcut(0, ui.KeyEscape) && !c.ShortcutRepeated() {
		s.closeOriginalSize()
	}
}

func shellLayoutCode(platform shellPlatform) string {
	switch platform {
	case shellPlatformMac:
		return codeLayoutMacUsage
	case shellPlatformWeb:
		return codeLayoutWebUsage
	default:
		return codeLayoutWindowsUsage
	}
}

func (s *State) codeLayoutSections(platform shellPlatform) documentDetail {
	d := s.shellLayoutDemo(platform)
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
					renderShellPlatformLayout(c, platform, d, stageWidth-2)
				})
			},
			Settings: func(c *ui.Context) {
				ui.Row(c).Wrap().Gap(theme.SpaceControl).AlignItems(ui.Center).Children(func() {
					c.Key("drag-collapse")
					checkbox.Checkbox(c, &d.DragCollapse, checkbox.Options{Label: layoutCopy(c.Locale(), "DragCollapse")})
					c.Key("reset-layout")
					uibutton.Button(c, layoutCopy(c.Locale(), "ResetLayout"), uibutton.Options{Style: uibutton.Style{Size: uibutton.Small}}).OnClick(func() {
						*d = newCodeLayoutDemo()
					})
				})
			},
		}},
		Code: shellLayoutCode(platform),
	}
}

func codeLayoutCatalogEntry(platform shellPlatform) CatalogEntry {
	index := 270
	id := shellLayoutID
	titleKey := "CodeTitle"
	purposeKey := "CodePurpose"
	switch platform {
	case shellPlatformMac:
		index = shellLayoutMacIndex
		id = shellLayoutMacID
		titleKey = "CodeMacTitle"
		purposeKey = "CodeMacPurpose"
	case shellPlatformWeb:
		index = shellLayoutWebIndex
		id = shellLayoutWebID
		titleKey = "CodeWebTitle"
		purposeKey = "CodeWebPurpose"
	}
	return CatalogEntry{
		Index:            index,
		ID:               id,
		Name:             layoutCopy("zh-Hans", titleKey),
		ShortName:        layoutCopy("zh-Hans", titleKey),
		Purpose:          layoutCopy("zh-Hans", purposeKey),
		NavigationGroup:  "工作台与场景",
		NavigationModule: "默认工作台布局",
		Category:         "布局与容器",
		Topic:            "shell-layout",
		Guide:            "split",
		sourceFile:       "shell_layout.go",
		Measure:          MeasureWide,
		LivePreview:      false,
		frame:            scrollFrame,
		sections:         func(s *State) documentDetail { return s.codeLayoutSections(platform) },
		render: func(s *State, c *ui.Context, d demoSize) {
			s.renderDocumentDetail(c, s.codeLayoutSections(platform), d.ContentWidth)
		},
	}
}
