package gallery

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	uibutton "github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/split"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/shell"
)

const (
	shellLayoutID    = "shell-layout"
	shellLayoutMacID = "shell-layout-mac"
	shellLayoutWebID = "shell-layout-web"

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
	DragCollapse, Maximized      *ui.Signal[bool]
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
	d.Maximized.Set(false)
	d.NarrowPane.Set(uint8(shell.PaneConversation))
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

func shellCopy(locale, key string) string { return galleryText(locale, key) }

func shellToolLabels(locale string) [2]string {
	return [2]string{shellCopy(locale, "tabsFiles"), shellCopy(locale, "tabsNotes")}
}

func shellToolBodies(locale string) [2]string {
	return [2]string{shellCopy(locale, "threadInfoFilesTitle"), shellCopy(locale, "mdEditorInspectorTitle")}
}

func renderWindowShell(platform shellPlatform, d *codeLayoutDemo) {
	size := ui.Current().Size()
	renderShellPlatformLayout(platform, d, func() float32 { return size.Get().Width })
}

func renderShellPlatformLayout(platform shellPlatform, d *codeLayoutDemo, width func() float32) {
	c := ui.Current()
	compact := func() bool { return width() < 760 }
	pane := func() shell.Pane {
		if compact() {
			return shell.Pane(d.NarrowPane.Get())
		}
		return shell.PaneAll
	}
	tokens := theme.TokensOf()
	leftBg := func() style.Color { return shellDemoLeftWingSurface(*tokens.Get()) }
	canvasBg := func() style.Color { return tokens.Get().Surface.Canvas }
	seam := func() style.Color { return shellDemoSeamColor(*tokens.Get()) }
	caption := paintutil.MutedCaption(tokens)
	quiet := uibutton.Style{Variant: uibutton.Quiet, Size: uibutton.Small}
	compactBtn := uibutton.Style{Variant: uibutton.Quiet, Size: uibutton.Compact}

	renderNavToggle := func(btnStyle uibutton.Style) {
		uibutton.IconButton(func() string { return layoutCopy(c.Locale(), "ToggleA") }, icons.PanelLeft(), btnStyle).OnClick(func() {
			if compact() {
				if shell.Pane(d.NarrowPane.Peek()) == shell.PaneNavigation {
					d.NarrowPane.Set(uint8(shell.PaneConversation))
				} else {
					d.NarrowPane.Set(uint8(shell.PaneNavigation))
				}
			} else {
				d.NavigationClosed.Set(!d.NavigationClosed.Peek())
			}
		})
	}

	// The controls move between the conversation and inspector headers.
	// Carry the activated control across that remount, never across a drag.
	const toggleIndex = 2
	pendingFocus := -1
	var pendingVisible bool
	restoreFocus := func(btn ui.Element, index int) {
		if pendingFocus == index {
			pendingFocus = -1
			btn.AutoFocus(ui.FocusOptions{PreventScroll: true, FocusVisible: pendingVisible})
		}
	}
	renderToolButtons := func(showSelected bool) {
		ui.Row().Style(style.Gap(4), style.NoShrink(true)).Role(ui.RoleGroup).Label(func() string { return shellCopy(c.Locale(), "iconPickerCat_tools") }).Children(func() {
			for i := range 2 {
				idx := i
				btnStyle := quiet
				if showSelected {
					btnStyle.Selected = func() bool { return (!compact() || pane() == shell.PaneTool) && d.ToolID.Get() == idx }
				}
				btn := uibutton.Button(func() string { return shellToolLabels(c.Locale())[idx] }, uibutton.Options{Style: btnStyle}).Style(style.NoShrink(true))
				restoreFocus(btn, idx)
				btn.OnClick(func() {
					if !compact() && d.ToolClosed.Peek() {
						pendingFocus = idx
						pendingVisible = btn.FocusVisible()
					}
					d.ToolID.Set(idx)
					d.ToolClosed.Set(false)
					if compact() {
						d.NarrowPane.Set(uint8(shell.PaneTool))
					}
				})
			}
		})

		toggle := uibutton.IconButton(func() string { return shellCopy(c.Locale(), "panelRevealTogglePanel") }, icons.PanelRight(), quiet).Style(style.NoShrink(true))
		restoreFocus(toggle, toggleIndex)
		toggle.OnClick(func() {
			if compact() {
				if shell.Pane(d.NarrowPane.Peek()) == shell.PaneTool {
					d.NarrowPane.Set(uint8(shell.PaneConversation))
				} else {
					d.NarrowPane.Set(uint8(shell.PaneTool))
				}
			} else {
				pendingFocus = toggleIndex
				pendingVisible = toggle.FocusVisible()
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
				ui.Text(func() string { return shellCopy(c.Locale(), "shellWorkbench") }).Style(caption, style.SingleLine(true), style.MinWidth(0))
				// Embedded showcase uses a plain flex spacer (real window hosts call .DragWindow()).
				ui.Box().Style(style.Grow(1), style.MinWidth(0), style.Height(style.Fill))
				if platform == shellPlatformWindows {
					split.WindowControls(split.WindowControlsOptions{
						Maximized:        d.Maximized.Get,
						OnMinimize:       func() {},
						OnToggleMaximize: func() { d.Maximized.Set(!d.Maximized.Peek()) },
						OnClose:          func() {},
					})
				}
			})
		}
	}

	toolSwitchSlot := func() {
		ui.Row().Style(style.Width(style.Fill), style.Height(style.Fill), style.MinWidth(0), style.Padding(0, 8, 0, 12), style.Align(style.Center), style.Gap(4), style.Background(canvasBg)).Children(func() {
			ui.Text(func() string { return shellCopy(c.Locale(), "iconPickerCat_tools") }).Style(caption, style.Margin(0, 4), style.SingleLine(true), style.MinWidth(0))
			ui.Box().Style(style.Grow(1), style.MinWidth(0))
			renderToolButtons(true)
		})
	}
	shell.Layout(shell.Options{
		HideToolSwitch:       func() bool { return !compact() },
		TitleBarHeight:       shellDemoTitleBarHeight,
		HeaderHeight:         shellDemoPaneHeaderH,
		CardsTopInset:        shellDemoPaneHeaderH + 16,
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
	}, shell.Slots{
		TitleBar: titleBarSlot,
		NavigationRail: func() {
			ui.Column().Role(ui.RoleNavigation).Label(func() string { return shellCopy(c.Locale(), "navNavigation") }).Style(style.Width(style.Fill), style.Height(style.Fill), style.Padding(10, 6), style.Gap(10), style.Align(style.Center), style.Background(leftBg)).Children(func() {
				if platform == shellPlatformWeb {
					renderNavToggle(quiet)
				}

				uibutton.IconButton(func() string { return layoutCopy(c.Locale(), "ShowB") }, icons.Square(), quiet).Hidden(func() bool { return !compact() }).OnClick(func() {
					d.NarrowPane.Set(uint8(shell.PaneConversation))
				})

				uibutton.IconButton(func() string { return layoutCopy(c.Locale(), "ToggleCards") }, icons.Layers(), quiet).OnClick(func() {
					if compact() {
						d.CompactCards.Set(!d.CompactCards.Peek())
						d.CardsClosed.Set(false)
						d.NarrowPane.Set(uint8(shell.PaneConversation))
					} else {
						d.CardsClosed.Set(!d.CardsClosed.Peek())
					}
				})
			})
		},
		Navigation: func() {
			layoutRegion(func() string { return shellCopy(c.Locale(), "navNavigation") }).Style(style.Background(leftBg))
		},
		Conversation: func() {
			ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.MinWidth(0), style.MinHeight(0), style.Background(canvasBg)).Children(func() {
				ui.Show(func() bool { return !compact() }, func() {
					ui.Row().Style(style.Width(style.Fill), style.Height(shellDemoPaneHeaderH), style.NoShrink(true), style.Padding(0, 8, 0, 12), style.Align(style.Center), style.Gap(4), style.BorderColor(seam), style.BorderWidth(0, 0, 1, 0)).Children(func() {
						ui.Text(func() string { return shellCopy(c.Locale(), "pageTransitionConversation") }).Style(caption, style.FontWeight(500), style.SingleLine(true), style.Grow(1), style.MinWidth(0))
						ui.Show(d.ToolClosed.Get, func() { renderToolButtons(false) })
					})
				})
				ui.Column().Style(style.Width(style.Fill), style.Grow(1), style.MinWidth(0), style.MinHeight(0), style.Overflow(style.Clip), style.Padding(theme.SpaceGroup), style.Background(canvasBg)).Children(func() {
					ui.Show(compact, func() {
						ui.Text(func() string { return shellCopy(c.Locale(), "pageTransitionConversation") }).Style(paintutil.LabelSize(tokens), style.FontWeight(500), paintutil.MutedText(tokens), style.SingleLine(true))
					})
				})
			})
		},
		Cards: func() {
			panel := ui.Column().Style(style.Width(style.Fill), style.Height(176), style.Padding(theme.SpaceGroup), style.BorderWidth(theme.BorderWidthBase), style.Dynamic(func() style.Attr {
				tok := tokens.Get()
				return style.Of(style.Radius(tok.Radius.Card), style.Background(tok.Surface.Raised), style.BorderColor(tok.Border.Subtle), tok.Shadow.Card.Attr())
			}))
			panel.Children(func() {
				ui.Text(func() string { return shellCopy(c.Locale(), "foundationSurfaceOverlay") }).Style(paintutil.LabelSize(tokens), style.FontWeight(500), paintutil.MutedText(tokens), style.SingleLine(true))
			})
		},
		Tool: func() {
			ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.MinWidth(0), style.MinHeight(0), style.Background(canvasBg)).Children(func() {
				ui.Show(func() bool { return !compact() }, func() {
					ui.Row().Style(style.Width(style.Fill), style.MinHeight(shellDemoPaneHeaderH), style.NoShrink(true),
						style.Padding(theme.SpaceHairline, theme.SpaceTight, theme.SpaceHairline, theme.SpaceControl),
						style.Wrap(true), style.AlignContent(style.Center), style.Align(style.Center), style.Justify(style.SpaceBetween), style.Gap(theme.SpaceMicro),
						style.BorderColor(seam), style.BorderWidth(0, 0, theme.BorderWidthBase, 0)).Children(func() {
						ui.Text(func() string { return shellCopy(c.Locale(), "panelRevealInspectorTitle") }).Style(caption, style.FontWeight(500), style.SingleLine(true), style.MinWidth(0)).TooltipTruncated()
						ui.Show(inverted(d.ToolClosed), func() {
							ui.Row().Style(style.Gap(theme.SpaceMicro), style.NoShrink(true)).Children(func() { renderToolButtons(true) })
						})
					})
				})
				layoutRegion(func() string { return shellToolBodies(c.Locale())[d.ToolID.Get()] }).Style(style.Background(canvasBg), style.Grow(1), style.MinHeight(0))
			})
		},
		ToolSwitch: toolSwitchSlot,
	}).Style(style.Height(style.Fill))
}

func (s *State) shellLayoutDemo(platform shellPlatform) *codeLayoutDemo {
	s.Layouts.ensure()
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
		return compiledExample("ShellLayout-02")
	case shellPlatformWeb:
		return compiledExample("ShellLayout-03")
	default:
		return compiledExample("ShellLayout-01")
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
				stage := ui.Box().Style(style.Width(style.Fill), style.Margin(0, margin), style.Height(520), style.MinWidth(160), style.Overflow(style.Clip), paintutil.PanelRadius(tokens), style.BorderWidth(1), style.BorderColor(style.Palette.Border.Alpha(.5)))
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

					uibutton.Button(liveText(layoutCopy, "ResetLayout"), uibutton.Options{Style: uibutton.Style{Size: uibutton.Small}}).OnClick(d.reset)
				})
			},
		}},
		Code: shellLayoutCode(platform),
	}
}

func codeLayoutCatalogEntry(platform shellPlatform) CatalogEntry {
	id := shellLayoutID
	titleKey := "CodeTitle"
	purposeKey := "CodePurpose"
	switch platform {
	case shellPlatformMac:
		id = shellLayoutMacID
		titleKey = "CodeMacTitle"
		purposeKey = "CodeMacPurpose"
	case shellPlatformWeb:
		id = shellLayoutWebID
		titleKey = "CodeWebTitle"
		purposeKey = "CodeWebPurpose"
	}
	return CatalogEntry{
		key:              id,
		Name:             layoutCopy("zh-Hans", titleKey),
		ShortName:        layoutCopy("zh-Hans", titleKey),
		Purpose:          layoutCopy("zh-Hans", purposeKey),
		NavigationGroup:  "工作台与场景",
		NavigationModule: "默认工作台布局",
		Category:         "布局与容器",
		Topic:            "shell-layout",
		Guide:            "shell",
		sourceFile:       "shell_layout.go",
		Measure:          MeasureWide,
		LivePreview:      false,
		frame:            scrollFrame,
		sections:         func(s *State) documentDetail { return s.codeLayoutSections(platform) },
	}
}
