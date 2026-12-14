package workbench

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/sidebar"
	"github.com/mira-lake/mila-ui/ui/tag"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func (s *State) renderSidebarStageContent(locale string, leftBg style.Color, reduced, compact bool) {
	st := &s.settings.iface
	playing := func() bool { return st.sidebarDemo.run.Get() != nil }
	topicTitle := func() string { title, _ := sidebarTopicCopy(locale, st.sidebarTopic.Get()); return title }
	topicCaption := func() string { _, caption := sidebarTopicCopy(locale, st.sidebarTopic.Get()); return caption }
	renderInner := func() {
		// Topic descriptor + status readout (Replay lives in C pane header on wide
		// screens and in PinnedStage HeaderExtra on narrow screens).
		ui.Row().Key("stage-topic-bar").Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(8), style.Align(style.Center), style.Justify(style.SpaceBetween)).Children(func() {
			ui.Row().Key("stage-topic-left").Style(style.Grow(1), style.MinWidth(0), style.Gap(6), style.Align(style.Center)).Children(func() {
				tag.Tag(topicTitle, tag.Options{
					Size: tag.TagMicro,
					Tone: func() tag.Tone { return tag.TagBrand },
					Pill: true,
				}).Key("stage-topic-badge")
				ui.Show(playing, func() {
					ui.Text(wbText(locale, "演示中", "Playing")).
						Style(theme.Style(func(tok *theme.Tokens) style.Attr {
							return style.Of(style.FontSize(tok.Typography.Micro), style.TextColor(tok.Status.Info.Text), style.SingleLine(true))
						}))
				})
			})
			if !compact {
				ui.Text(wbText(locale, "悬停左侧项切换演示", "Hover a row to preview")).
					Style(theme.Style(func(tok *theme.Tokens) style.Attr {
						return style.Of(style.FontSize(tok.Typography.Micro), style.TextColor(tok.Text.Muted), style.SingleLine(true))
					}))
			}
		})
		ui.Text(topicCaption).Key("stage-topic-caption").
			Style(theme.Style(func(tok *theme.Tokens) style.Attr {
				return style.Of(style.FontSize(tok.Typography.Caption), style.TextColor(tok.Text.Tertiary), style.LineHeight(1.45))
			}))

		ui.Show(func() bool { return st.sidebarTopic.Get() == ifaceTopicDragCollapse }, func() {
			collapse := ui.NewMemo(func() bool { s.observeWorkspace(); return s.dragCollapse })
			renderDragCollapseMicroDemo(func(zh, en string) string { return wbText(locale, zh, en) }, collapse, &st.sidebarDemo)
		}, func() {
			// Live native WorkspaceTree mirror reacting to every left-column toggle.
			treeHeight := float32(292)
			if compact {
				treeHeight = 224
			}
			frame := ui.Column().Key("stage-tree-frame").Style(theme.Style(func(tok *theme.Tokens) style.Attr {
				return style.Of(style.Width(style.Fill), style.Height(treeHeight), style.MinWidth(0), style.Radius(tok.Radius.Control), style.BorderWidth(theme.BorderWidthBase), style.BorderColor(tok.Border.Hairline), style.Overflow(style.Clip))
			}))
			frame.Style(settingsBackground(leftBg, true)).Children(func() {
				sidebar.WorkspaceTreeFunc(func() ([]sidebar.WorkspaceProject, sidebar.WorkspaceTreeOptions) {
					return st.sidebarDemoProjects, s.sidebarPreviewOptions(locale, reduced)
				}).Key("stage-live-tree").Style(style.Width(style.Fill), style.Height(style.Fill))
			})
		})
		// Contextual callout when inspecting HoverCard toggle so the user sees what it controls.
		ui.Show(func() bool { return st.sidebarTopic.Get() == ifaceTopicHoverCard }, func() {
			card := ui.Column().Key("stage-hovercard-callout").Style(theme.Style(func(tok *theme.Tokens) style.Attr {
				return style.Of(style.Width(style.Fill), style.Padding(10, 12), style.Gap(4), style.Radius(tok.Radius.Control), style.Background(tok.Surface.Raised), style.BorderWidth(theme.BorderWidthBase), style.BorderColor(tok.Border.Subtle))
			}))
			card.Children(func() {
				ui.Show(func() bool { s.observeWorkspace(); return s.nav.prefs.HoverEnabled() }, func() {
					ui.Row().Style(style.Width(style.Fill), style.Justify(style.SpaceBetween), style.Align(style.Center)).Children(func() {
						ui.Text("feat/settings · L-PC").Style(theme.Style(func(tok *theme.Tokens) style.Attr {
							return style.Of(style.FontSize(tok.Typography.Caption), style.FontWeight(600), style.TextColor(tok.Text.Primary))
						}))
						ui.Text("↑2 · ↓0 · origin/main").Style(theme.Style(func(tok *theme.Tokens) style.Attr {
							return style.Of(style.FontSize(tok.Typography.Micro), style.TextColor(tok.Text.Tertiary), style.FontFeatures("tnum"))
						}))
					})
					ui.Text(wbText(locale, "2 个会话 · 1 处运行中 · 3 处未提交改动", "2 sessions · 1 running · 3 uncommitted changes")).
						Style(theme.Style(func(tok *theme.Tokens) style.Attr {
							return style.Of(style.FontSize(tok.Typography.Micro), style.TextColor(tok.Text.Secondary))
						}))
				}, func() {
					ui.Text(wbText(locale, "悬浮详情卡已关闭：鼠标停留在行上时不再弹出额外卡片。", "Hover cards disabled: pausing on rows keeps the sidebar quiet.")).
						Style(theme.Style(func(tok *theme.Tokens) style.Attr {
							return style.Of(style.FontSize(tok.Typography.Micro), style.TextColor(tok.Text.Muted))
						}))
				})
			})
		})
	}

	if compact {
		ui.Column().Key("stage-compact-wrap").Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(8)).Children(renderInner)
		return
	}

	ui.Column().Key("stage-pane-body").Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(12)).Children(renderInner)
}

func (s *State) sidebarPreviewOptions(locale string, reduced bool) sidebar.WorkspaceTreeOptions {
	s.observeWorkspace()
	st := &s.settings.iface
	topic := st.sidebarTopic.Get()
	run := st.sidebarDemo.run.Get()
	playing := run != nil
	inPulseWindow := playing && run.pulse.Get()
	showWorktrees := s.nav.prefs.ShowWorktrees()
	showNodes := s.nav.prefs.ShowWorktreeNodes()
	showGuides := s.nav.prefs.ShowWorktreeGuides()
	showWorkers := s.nav.prefs.ShowWorkerBadges()
	runtimeMode := s.nav.runtimeTagMode()
	if topic == ifaceTopicRuntimeTag && s.nav.prefs.ShowRuntimeTag() {
		// Show runtime tags continuously while inspecting this specific topic so
		// the effect is immediately legible without needing to hover inside the stage.
		runtimeMode = sidebar.RuntimeTagAlways
	}
	// When the user explicitly plays a micro-demo on a static display option,
	// briefly toggle that specific visual cue during the middle pulse window so
	// the before/after delta is unmistakable, then return cleanly to live state.
	if inPulseWindow {
		switch topic {
		case ifaceTopicWorktrees:
			showWorktrees = !showWorktrees
		case ifaceTopicNodes:
			if showWorktrees {
				showNodes = !showNodes
			}
		case ifaceTopicGuides:
			if showWorktrees {
				showGuides = !showGuides
			}
		case ifaceTopicWorkers:
			showWorkers = !showWorkers
		case ifaceTopicRuntimeTag:
			if runtimeMode == sidebar.RuntimeTagHidden {
				runtimeMode = sidebar.RuntimeTagAlways
			} else {
				runtimeMode = sidebar.RuntimeTagHidden
			}
		}
	}

	jumpActive := !s.uiPrefs.sidebarJumpDisabled && topic == ifaceTopicJump &&
		(reduced || !playing || inPulseWindow)
	peekActive := !s.uiPrefs.sidebarWorktreePeekDisabled && showWorktrees &&
		topic == ifaceTopicWorktreePeek &&
		(reduced || !playing || inPulseWindow)

	return sidebar.WorkspaceTreeOptions{
		Label:              wbText(locale, "侧栏实时预览", "Live sidebar preview"),
		SelectedID:         "demo-sess-shell",
		ShowWorktrees:      showWorktrees,
		RuntimeTagMode:     runtimeMode,
		HideWorkerBadges:   !showWorkers,
		HideWorktreeGuides: !showGuides,
		HideWorktreeNodes:  !showNodes,
		Jump: sidebar.WorkspaceJumpOptions{
			Enabled:     !s.uiPrefs.sidebarJumpDisabled,
			Modifier:    ui.Alt,
			ForceActive: jumpActive,
		},
		WorktreePeek: sidebar.WorkspaceWorktreePeekOptions{
			Enabled:     !s.uiPrefs.sidebarWorktreePeekDisabled,
			Modifier:    ui.Alt | ui.Shift,
			ForceActive: peekActive,
		},
		RevealID:        "demo-sess-review",
		RevealSeq:       st.sidebarRevealSeq.Get(),
		RevealHighlight: s.nav.prefs.RevealHighlight(),
		AnimateChanges:  !reduced,
		DisableReorder:  true,
		ReduceMotion:    reduced,
		Scroll:          st.sidebarDemoScroll,
		ContentPadding:  [4]float32{6, 6, 8, 6},
	}
}
