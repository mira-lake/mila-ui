package gallery

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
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
	Navigation, Tool             *ui.Signal[float32]
	NavigationClosed, ToolClosed *ui.Signal[bool]
	CardsClosed, CompactCards    *ui.Signal[bool]
	DragCollapse                 *ui.Signal[bool]
	NarrowPane                   *ui.Signal[uint8]
	ToolID                       *ui.Signal[int]
}

func (d *codeLayoutDemo) reset() {
	d.Navigation.Set(280)
	d.Tool.Set(340)
	d.NavigationClosed.Set(false)
	d.ToolClosed.Set(false)
	d.CardsClosed.Set(false)
	d.CompactCards.Set(false)
	d.DragCollapse.Set(false)
	d.NarrowPane.Set(uint8(split.WorkbenchConversation))
	d.ToolID.Set(0)
}

func shellDemoLeftWingSurface(tok theme.Tokens) style.Color {
	switch tok.Mode {
	case theme.AppearanceBlack:
		return tok.Surface.Canvas
	case theme.AppearanceDark:
		return tok.Surface.Inset
	default:
		return tok.Surface.Subtle
	}
}

func shellDemoSeamColor(tok theme.Tokens) style.Color {
	if tok.Mode == theme.AppearanceLight {
		return tok.Border.Subtle
	}
	return tok.Border.Hairline
}

func renderWindowShell(platform shellPlatform, d *codeLayoutDemo) {
	size := ui.Current().Size()
	renderShellPlatformLayout(platform, d, func() float32 { return size.Get().Width })
}

func renderShellPlatformLayout(platform shellPlatform, d *codeLayoutDemo, width func() float32) {
	c := ui.Current()
	compact := func() bool { return width() < 760 }
	pane := func() split.WorkbenchPane {
		if compact() {
			return split.WorkbenchPane(d.NarrowPane.Get())
		}
		return split.WorkbenchAll
	}
	tokens := theme.TokensOf()
	leftBg := func() style.Color { return shellDemoLeftWingSurface(*tokens.Get()) }
	canvasBg := func() style.Color { return tokens.Get().Surface.Canvas }
	seam := func() style.Color { return shellDemoSeamColor(*tokens.Get()) }
	caption := style.Dynamic(func() style.Attr {
		tok := tokens.Get()
		return style.Of(style.FontSize(tok.Typography.Caption), style.TextColor(tok.Text.Muted))
	})
	quiet := uibutton.Style{Variant: uibutton.Quiet, Size: uibutton.Small}
	compactBtn := uibutton.Style{Variant: uibutton.Quiet, Size: uibutton.Compact}

	renderNavToggle := func(style uibutton.Style) {
		uibutton.IconButton(layoutCopy(c.Locale(), "ToggleA"), icons.PanelLeft(), style).OnClick(func() {
			if compact() {
				d.NarrowPane.Set(uint8(split.WorkbenchNavigation))
			} else {
				d.NavigationClosed.Set(!d.NavigationClosed.Peek())
			}
		})
	}

	renderToolButtons := func(showSelected bool) {
		ui.Row().Style(style.Gap(4)).Role(ui.RoleGroup).Label("C2").Children(func() {
			for i, label := range []string{"01", "02"} {
				style := quiet
				if showSelected {
					style.Selected = func() bool { return (!compact() || pane() == split.WorkbenchTool) && d.ToolID.Get() == i }
				}
				uibutton.Button(label, uibutton.Options{Style: style}).OnClick(func() {
					d.ToolID.Set(i)
					d.ToolClosed.Set(false)
					if compact() {
						d.NarrowPane.Set(uint8(split.WorkbenchTool))
					}
				})
			}
		})

		uibutton.IconButton(layoutCopy(c.Locale(), "ToggleC"), icons.PanelRight(), quiet).OnClick(func() {
			if compact() {
				if split.WorkbenchPane(d.NarrowPane.Peek()) == split.WorkbenchTool {
					d.NarrowPane.Set(uint8(split.WorkbenchConversation))
				} else {
					d.NarrowPane.Set(uint8(split.WorkbenchTool))
				}
			} else {
				d.ToolClosed.Set(!d.ToolClosed.Peek())
			}
		})
	}

	var titleBarSlot func()
	if platform != shellPlatformWeb {
		titleBarSlot = func() {
			ui.Row().Style(style.Width(style.Fill), style.Height(style.Fill), style.MinWidth(0), style.Align(style.Center), style.Gap(6), style.Background(leftBg)).Children(func() {
				if platform == shellPlatformMac {
					// Decorative indicator for native macOS traffic-light safe area.
					ui.Row().Style(style.Gap(6), style.Padding(0, 6, 0, 12), style.Align(style.Center), style.NoShrink(true)).AccessHidden(true).Children(func() {
						ui.Box().Style(style.Width(10), style.Height(10), style.Radius(func() float32 { return tokens.Get().Radius.Pill }), style.Background(func() style.Color { return tokens.Get().Status.Danger.Fill }))
						ui.Box().Style(style.Width(10), style.Height(10), style.Radius(func() float32 { return tokens.Get().Radius.Pill }), style.Background(func() style.Color { return tokens.Get().Status.Warning.Fill }))
						ui.Box().Style(style.Width(10), style.Height(10), style.Radius(func() float32 { return tokens.Get().Radius.Pill }), style.Background(func() style.Color { return tokens.Get().Status.Success.Fill }))
					})
					renderNavToggle(compactBtn)
				} else {
					ui.Box().Style(style.Width(52), style.NoShrink(true), style.Align(style.Center), style.Justify(style.Center)).Children(func() {
						renderNavToggle(compactBtn)
					})
				}
				ui.Text("TitleBar").Style(caption, style.SingleLine(true))
				// Embedded showcase uses a plain flex spacer (real window hosts call .DragWindow()).
				ui.Box().Style(style.Grow(1), style.MinWidth(0), style.Height(style.Fill))
				if platform == shellPlatformWindows {
					ui.Show(func() bool { return !compact() }, func() {
						split.WindowControls(split.WindowControlsOptions{})
					})
				}
			})
		}
	}

	toolSwitchSlot := func() {
		ui.Row().Style(style.Width(style.Fill), style.Height(style.Fill), style.MinWidth(0), style.Padding(0, 8, 0, 12), style.Align(style.Center), style.Gap(4), style.Background(canvasBg)).Children(func() {
			ui.Text("C2").Style(caption, style.Margin(0, 4))
			ui.Box().Style(style.Grow(1), style.MinWidth(0))
			renderToolButtons(true)
		})
	}
	ui.DynamicOn(compact, func(isCompact bool) {
		cardsTopInset := shellDemoPaneHeaderH + 16
		if isCompact {
			cardsTopInset = 0
		}
		split.ShellLayout(split.ShellLayoutOptions{
			HideToolSwitch:       func() bool { return !compact() },
			TitleBarHeight:       shellDemoTitleBarHeight,
			HeaderHeight:         shellDemoPaneHeaderH,
			CardsTopInset:        cardsTopInset,
			NavigationWidth:      d.Navigation,
			ToolWidth:            d.Tool,
			NavigationMin:        120,
			NavigationMax:        420,
			ConversationMin:      160,
			ToolMin:              170,
			DragCollapse:         d.DragCollapse.Get,
			OnNavigationCollapse: setFlag(d.NavigationClosed, true),
			OnToolCollapse:       setFlag(d.ToolClosed, true),
			NavigationClosed:     d.NavigationClosed.Get,
			ToolClosed:           d.ToolClosed.Get,
			CardsClosed:          func() bool { return d.CardsClosed.Get() || compact() && !d.CompactCards.Get() },
			Pane:                 pane,
		}, split.ShellLayoutSlots{
			TitleBar: titleBarSlot,
			NavigationRail: func() {
				ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(10, 6), style.Gap(10), style.Align(style.Center), style.Background(leftBg)).Children(func() {
					ui.Text("A1").Style(caption, style.FontWeight(600))
					if platform == shellPlatformWeb {
						renderNavToggle(quiet)
					}

					uibutton.IconButton(layoutCopy(c.Locale(), "ShowB"), icons.Square(), quiet).Hidden(func() bool { return !compact() }).OnClick(func() {
						d.NarrowPane.Set(uint8(split.WorkbenchConversation))
					})

					uibutton.IconButton(layoutCopy(c.Locale(), "ToggleCards"), icons.Layers(), quiet).OnClick(func() {
						if compact() {
							d.CompactCards.Set(!d.CompactCards.Peek())
							d.CardsClosed.Set(false)
							d.NarrowPane.Set(uint8(split.WorkbenchConversation))
						} else {
							d.CardsClosed.Set(!d.CardsClosed.Peek())
						}
					})
				})
			},
			Navigation: func() {
				layoutRegion(readers.Fixed("A2")).Style(style.Background(leftBg))
			},
			Conversation: func() {
				ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.MinWidth(0), style.MinHeight(0), style.Background(canvasBg)).Children(func() {
					ui.Show(func() bool { return !compact() }, func() {
						ui.Row().Style(style.Width(style.Fill), style.Height(shellDemoPaneHeaderH), style.NoShrink(true), style.Padding(0, 8, 0, 12), style.Align(style.Center), style.Gap(4), style.BorderColor(seam), style.BorderWidth(0, 0, 1, 0)).Children(func() {
							ui.Text("B1").Style(caption, style.FontWeight(500), style.SingleLine(true))
							ui.Box().Style(style.Grow(1), style.MinWidth(0))
							ui.Show(d.ToolClosed.Get, func() { renderToolButtons(false) })
						})
					})
					layoutRegion(readers.Fixed("B1")).Style(style.Background(canvasBg), style.Grow(1), style.MinHeight(0), style.Justify(style.End))
				})
			},
			Cards: func() {
				panel := ui.Column().Style(style.Width(style.Fill), style.Height(176), style.Padding(16), style.BorderWidth(theme.BorderWidthBase), style.Dynamic(func() style.Attr {
					tok := tokens.Get()
					return style.Of(style.Radius(tok.Radius.Card), style.Background(tok.Surface.Raised), style.BorderColor(tok.Border.Subtle), tok.Shadow.Card.Attr())
				}))
				panel.Children(func() {
					ui.Text("B2").Style(paintutil.LabelSize(tokens), style.FontWeight(500), paintutil.MutedText(tokens))
				})
			},
			Tool: func() {
				ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.MinWidth(0), style.MinHeight(0), style.Background(canvasBg)).Children(func() {
					ui.Show(func() bool { return !compact() }, func() {
						ui.Row().Style(style.Width(style.Fill), style.Height(shellDemoPaneHeaderH), style.NoShrink(true), style.Padding(0, 8, 0, 12), style.Align(style.Center), style.Gap(4), style.BorderColor(seam), style.BorderWidth(0, 0, 1, 0)).Children(func() {
							ui.Text("C1").Style(caption, style.FontWeight(500), style.SingleLine(true))
							ui.Box().Style(style.Grow(1), style.MinWidth(0))
							ui.Show(inverted(d.ToolClosed), func() { renderToolButtons(true) })
						})
					})
					layoutRegion(func() string { return [2]string{"C1 · 01", "C1 · 02"}[d.ToolID.Get()] }).Style(style.Background(canvasBg), style.Grow(1), style.MinHeight(0))
				})
			},
			ToolSwitch: toolSwitchSlot,
		}).Style(style.Height(style.Fill))
	})
}

const codeLayoutWindowsUsage = `// Windows / Linux desktop shell: 34-DIP full-width TitleBar above A1 | A2 | B1 | C1.

// Retain signals on the window model. Start the widths at 280 and 340 DIPs.
split.ShellLayout(split.ShellLayoutOptions{
    CardsTopInset: 52, // clears inner 36-DIP B1 header + 16-DIP gap
    NavigationWidth: model.NavigationWidth, ToolWidth: model.ToolWidth,
    DragCollapse: model.DragCollapse.Get,
    OnNavigationCollapse: func() { model.NavigationClosed.Set(true) },
    OnToolCollapse: func() { model.ToolClosed.Set(true) },
    NavigationClosed: model.NavigationClosed.Get, ToolClosed: model.ToolClosed.Get,
    CardsClosed: model.CardsClosed.Get, Pane: model.Pane.Get,
}, split.ShellLayoutSlots{
    TitleBar: func() {
        // Left: sidebar toggle; middle: .DragWindow(); right: split.WindowControls(...)
        buildWindowsTitleBar()
    },
    NavigationRail: buildA1, Navigation: buildA2,
    Conversation: buildB1, Cards: buildB2, Tool: buildC1,
}).Style(style.Grow(1), style.MinHeight(0))
// Leave ToolSwitch nil on desktop so B1 and C1 own their own aligned 36-DIP header/tab bars.`

const codeLayoutMacUsage = `// macOS desktop shell: 34-DIP full-width TitleBar reserving top-left traffic lights.
// All vertical seams start beneath TitleBar so X=52 never crosses macOS window controls.

// Retain signals on the window model. Start the widths at 280 and 340 DIPs.
split.ShellLayout(split.ShellLayoutOptions{
    CardsTopInset: 52, // clears inner 36-DIP B1 header + 16-DIP gap
    NavigationWidth: model.NavigationWidth, ToolWidth: model.ToolWidth,
    DragCollapse: model.DragCollapse.Get,
    OnNavigationCollapse: func() { model.NavigationClosed.Set(true) },
    OnToolCollapse: func() { model.ToolClosed.Set(true) },
    NavigationClosed: model.NavigationClosed.Get, ToolClosed: model.ToolClosed.Get,
    CardsClosed: model.CardsClosed.Get, Pane: model.Pane.Get,
}, split.ShellLayoutSlots{
    TitleBar: func() {
        // Reserve ui.Current().TitleBar().Get().Left for native traffic lights, then place sidebar toggle + .DragWindow().
        buildMacTitleBar()
    },
    NavigationRail: buildA1, Navigation: buildA2,
    Conversation: buildB1, Cards: buildB2, Tool: buildC1,
}).Style(style.Grow(1), style.MinHeight(0))
// Omit right-side Windows caption buttons on macOS.`

const codeLayoutWebUsage = `// Web shell: leave TitleBar nil so the browser owns the outer frame and A1 | A2 | B1 | C1 start at Top=0.
// Place the sidebar toggle inside A1; B1 and C1 own their own aligned 36-DIP header/tab bars.

// Retain signals on the window model. Start the widths at 280 and 340 DIPs.
split.ShellLayout(split.ShellLayoutOptions{
    CardsTopInset: 52, // clears inner 36-DIP B1 header + 16-DIP gap
    NavigationWidth: model.NavigationWidth, ToolWidth: model.ToolWidth,
    DragCollapse: model.DragCollapse.Get,
    OnNavigationCollapse: func() { model.NavigationClosed.Set(true) },
    OnToolCollapse: func() { model.ToolClosed.Set(true) },
    NavigationClosed: model.NavigationClosed.Get, ToolClosed: model.ToolClosed.Get,
    CardsClosed: model.CardsClosed.Get, Pane: model.Pane.Get,
}, split.ShellLayoutSlots{
    NavigationRail: buildA1WithSidebarToggle, Navigation: buildA2,
    Conversation: buildB1, Cards: buildB2, Tool: buildC1,
}).Style(style.Grow(1), style.MinHeight(0))`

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

func (s *State) shellLayoutOriginalSize(platform shellPlatform) {
	c := ui.Current()
	d := s.shellLayoutDemo(platform)

	ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(style.Palette.Background)).Children(func() {
		s.originalSizeHeader("shell-layout-original-size-back")

		ui.Column().Style(style.Width(style.Fill), style.Grow(1), style.MinHeight(0), style.Overflow(style.Clip)).Children(func() {
			renderWindowShell(platform, d)
		})
	})
	// Let native controls and overlays see Escape before the window shortcut.
	ui.Shortcut(0, ui.KeyEscape, func() {
		if !c.ShortcutRepeated() {
			s.closeOriginalSize()
		}
	})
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
	module := s.Browser.ModuleStageOnly
	return documentDetail{
		Stages: []documentStage{{
			ID:              "usage",
			Title:           layoutCopy(s.locale, "Usage"),
			OriginalSizeKey: "shell-layout-original-size",
			Preview: func(width float32) {
				initialWidth := width
				var margin float32
				if !module {
					margin = 1
					initialWidth -= 2 * (documentExampleInset + margin)
				}
				tokens := theme.TokensOf()
				stage := ui.Box().Style(style.Width(style.Fill), style.Margin(0, margin), style.Height(520), style.MinWidth(160), style.Overflow(style.Clip), style.Radius(func() float32 { return tokens.Get().Radius.Panel }), style.BorderWidth(1), style.BorderColor(style.Palette.Border.Alpha(.5)))
				size := stage.Size()
				stage.Children(func() {
					renderShellPlatformLayout(platform, d, func() float32 {
						if w := size.Get().Width; w > 0 {
							return w - 2
						}
						return max(160, initialWidth) - 2
					})
				})
			},
			Settings: func() {
				c := ui.Current()
				ui.Row().Style(style.Wrap(true), style.Gap(theme.SpaceControl), style.Align(style.Center)).Children(func() {
					checkbox.Checkbox(d.DragCollapse, checkbox.Options{Label: func() string { return layoutCopy(c.Locale(), "DragCollapse") }})

					uibutton.Button(layoutCopy(c.Locale(), "ResetLayout"), uibutton.Options{Style: uibutton.Style{Size: uibutton.Small}}).OnClick(d.reset)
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
		render: func(s *State, d demoSize) {
			s.renderDocumentDetail(s.codeLayoutSections(platform), d.ContentWidth)
		},
	}
}
