package gallery

import (
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/reorderlist"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/settings"
	"github.com/mira-lake/mila-ui/ui/sidebar"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/toggle"
)

func navSettingsCopy(locale, key string) string {
	return galleryText(locale, "projectNavSettings"+key)
}

func renderNavDotLiveSampleStrip(c *ui.Context, sem status.SessionDotSemantics, sat status.SessionDotSaturation, reduced bool) {
	locale := c.Locale()
	tok := theme.TokensFor(c.Theme())
	samples := []struct {
		tone   status.SessionTone
		unread bool
		paused bool
	}{
		{status.SessionRunning, false, false},
		{status.SessionRunning, false, true},
		{status.SessionWaiting, false, false},
		{status.SessionError, false, false},
		{status.SessionAgents, false, false},
		{status.SessionIdle, true, false},
		{status.SessionIdle, false, false},
		{status.SessionHibernated, false, false},
		{status.SessionUnknown, false, false},
	}
	strip := ui.Row(c).FillWidth().MinWidth(0).Wrap().Padding(10, 12).Gap(12).
		Radius(theme.TokensOf(c).Radius.Control).Background(tok.Surface.Inset).Border(theme.BorderWidthBase, tok.Border.Hairline)
	strip.Children(func() {
		for i, item := range samples {
			c.Key(i)
			ui.Row(c).Shrink(0).AlignItems(ui.Center).Gap(6).Children(func() {
				status.SessionStatusDot(c, status.SessionStatusOptions{
					Tone:         item.tone,
					Unread:       item.unread,
					QueuePaused:  item.paused,
					Semantics:    sem,
					Saturation:   sat,
					ReduceMotion: reduced,
				})
				captionTone := item.tone
				if item.tone == status.SessionIdle && item.unread {
					captionTone = status.SessionUnread
				}
				label := status.SessionStatusText(c, captionTone)
				if item.paused {
					label = navSettingsCopy(locale, "DotSamplePaused")
				}
				ui.Text(c, label).FontSize(theme.TokensOf(c).Typography.Micro).TextColor(tok.Text.Secondary).SingleLine()
			})
		}
	})
}

func renderNavSettingsOverview(c *ui.Context, d *navWorkbenchDemo, openWorkbench func(), compactPreview bool) {
	locale := c.Locale()
	d.init(locale)
	if compactPreview {
		ui.Column(c).FillWidth().MinWidth(0).MaxWidth(640).Gap(10).Children(func() {
			renderNavDotSettingsSection(c, d, true)
		})
		return
	}

	tok := theme.TokensFor(c.Theme())
	c.Key("nav-settings-page")
	ui.Column(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(24).Children(func() {
		ui.Column(c.Key("header-wrap")).FillWidth().MinWidth(0).MaxWidth(780).Children(func() {
			settings.PageHeader(c.Key("page-header"), settings.PageHeaderOptions{
				Title:       navSettingsCopy(locale, "Title"),
				Context:     d.summaryLine(locale),
				Description: navSettingsCopy(locale, "Description"),
				Divider:     true,
				Actions: func() {
					if openWorkbench != nil {
						c.Key("open-workbench")
						button.Button(c, navSettingsCopy(locale, "OpenWorkbench"), button.Options{
							Icon:  icons.ExternalLink(),
							Style: button.Style{Variant: button.Quiet, Size: button.Small, ReduceMotion: d.Reduced},
						}).FontSize(theme.TokensOf(c).Typography.Caption).OnClick(openWorkbench)
					}
					c.Key("reset-all")
					button.Button(c, navSettingsCopy(locale, "ResetAll"), button.Options{
						Icon:  icons.RotateCcw(),
						Style: button.Style{Variant: button.Quiet, Size: button.Small, Disabled: d.isPrefsDefault(), ReduceMotion: d.Reduced},
					}).FontSize(theme.TokensOf(c).Typography.Caption).OnClick(func() { d.resetPrefs() })
				},
			})
		})

		// Live synchronized sidebar preview stage so every preference change
		// immediately updates the real WorkspaceTree, hover cards, and status dots.
		stage := ui.Column(c.Key("live-stage")).FillWidth().MinWidth(0).MaxWidth(780).Padding(16).Gap(12)
		tok.ApplyPanel(stage)
		stage.Children(func() {
			ui.Row(c).FillWidth().MinWidth(0).Wrap().AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(8).Children(func() {
				ui.Text(c, navSettingsCopy(locale, "LiveStageTitle")).
					FontSize(theme.TokensOf(c).Typography.Caption).FontWeight(600).TextColor(tok.Text.Primary).SingleLine()
				ui.Row(c).Wrap().AlignItems(ui.Center).Gap(6).Children(func() {
					jumpVar := button.Neutral
					if d.JumpSimulated && d.JumpEnabled {
						jumpVar = button.Primary
					}
					c.Key("stage-sim-jump")
					button.Button(c, navWorkbenchCopy(locale, "ActSimulateJump"), button.Options{
						Icon:  icons.Hash(),
						Style: button.Style{Variant: jumpVar, Size: button.Small, Disabled: !d.JumpEnabled, ReduceMotion: d.Reduced},
					}).FontSize(theme.TokensOf(c).Typography.Caption).OnClick(func() {
						d.JumpSimulated = !d.JumpSimulated
						if d.JumpSimulated {
							d.WorktreePeekSimulated = false
						}
					})
					wtVar := button.Neutral
					if d.WorktreePeekSimulated && d.WorktreePeekEnabled && d.Prefs.ShowWorktrees() {
						wtVar = button.Primary
					}
					c.Key("stage-sim-wt")
					button.Button(c, navWorkbenchCopy(locale, "ActSimulateWorktreePeek"), button.Options{
						Icon:  icons.Eye(),
						Style: button.Style{Variant: wtVar, Size: button.Small, Disabled: !d.WorktreePeekEnabled || !d.Prefs.ShowWorktrees(), ReduceMotion: d.Reduced},
					}).FontSize(theme.TokensOf(c).Typography.Caption).OnClick(func() {
						d.WorktreePeekSimulated = !d.WorktreePeekSimulated
						if d.WorktreePeekSimulated {
							d.JumpSimulated = false
						}
					})
				})
			})
			ui.Row(c).FillWidth().MinWidth(0).Wrap().Gap(16).AlignItems(ui.Start).Children(func() {
				renderNavWorkbenchPane(c, d, nil, false)
				ui.Column(c).Basis(260).Grow(1).MinWidth(0).Gap(10).Children(func() {
					ui.Text(c, navSettingsCopy(locale, "LiveStageNote")).
						FontSize(theme.TokensOf(c).Typography.Caption).TextColor(tok.Text.Secondary).LineHeight(1.55)
					renderNavDotLiveSampleStrip(c, d.dotSemantics(), d.dotSaturation(), d.Reduced)
					if d.LastEvent != "" {
						ui.Text(c, d.LastEvent).FontSize(theme.TokensOf(c).Typography.Caption).TextColor(tok.Text.Tertiary).Role(ui.RoleStatus)
					}
				})
			})
		})

		settings.Page(c.Key("sections"), settings.PageOptions{MaxWidth: 780, Gap: 24}, func() {
			renderNavHierarchySettingsSection(c, d)
			renderNavBadgesSettingsSection(c, d)
			renderNavDotSettingsSection(c, d, false)
			renderNavHoverSettingsSection(c, d)
			renderNavSpotlightSettingsSection(c, d)
		})
	})
}

func renderNavHierarchySettingsSection(c *ui.Context, d *navWorkbenchDemo) {
	locale := c.Locale()
	settings.Section(c.Key("sec-hierarchy"), settings.SectionOptions{
		Title:         navSettingsCopy(locale, "SecHierarchyTitle"),
		Description:   navSettingsCopy(locale, "SecHierarchyDesc"),
		ModifiedCount: d.hierarchyModifiedCount(),
		ResetLabel:    navSettingsCopy(locale, "Reset"),
		OnReset:       d.resetHierarchy,
	}, func(s *settings.Scope) {
		showWT := d.Prefs.ShowWorktrees()
		s.Row(c.Key("show-worktrees"), settings.RowOptions{
			Title:       navSettingsCopy(locale, "ShowWorktreesTitle"),
			Description: navSettingsCopy(locale, "ShowWorktreesDesc"),
			Leading:     renderSettingsRowIcon(c, icons.GitBranch()),
			Modified:    !showWT,
			OnReset:     func() { d.Prefs.HideWorktrees = false },
		}, func() {
			navInvertedSwitch(c.Key("sw"), &d.swWorktrees, &d.Prefs.HideWorktrees, toggle.SwitchOptions{
				Label: navSettingsCopy(locale, "ShowWorktreesTitle"), ReduceMotion: d.Reduced,
			})
		})

		s.Row(c.Key("worktree-guides"), settings.RowOptions{
			Title:       navSettingsCopy(locale, "GuidesTitle"),
			Description: navSettingsCopy(locale, "GuidesDesc"),
			Leading:     renderSettingsRowIcon(c, icons.ListTree()),
			Modified:    !d.Prefs.ShowWorktreeGuides(),
			Disabled:    !showWT,
			OnReset:     func() { d.Prefs.HideWorktreeGuides = false },
		}, func() {
			navInvertedSwitch(c.Key("sw"), &d.swWorktreeGuides, &d.Prefs.HideWorktreeGuides, toggle.SwitchOptions{
				Label: navSettingsCopy(locale, "GuidesTitle"), Disabled: !showWT, ReduceMotion: d.Reduced,
			})
		})

		s.Row(c.Key("worktree-nodes"), settings.RowOptions{
			Title:       navSettingsCopy(locale, "WorktreeNodesTitle"),
			Description: navSettingsCopy(locale, "WorktreeNodesDesc"),
			Leading:     renderSettingsRowIcon(c, icons.Server()),
			Modified:    !d.Prefs.ShowWorktreeNodes(),
			Disabled:    !showWT,
			OnReset:     func() { d.Prefs.HideWorktreeNodes = false },
		}, func() {
			navInvertedSwitch(c.Key("sw"), &d.swWorktreeNodes, &d.Prefs.HideWorktreeNodes, toggle.SwitchOptions{
				Label: navSettingsCopy(locale, "WorktreeNodesTitle"), Disabled: !showWT, ReduceMotion: d.Reduced,
			})
		})

		sortKey := d.Prefs.EffectiveSort()
		if sortKey == sidebar.WorkspaceSortManual {
			sortKey = sidebar.WorkspaceSortRecent
		}
		s.Row(c.Key("sort-mode"), settings.RowOptions{
			Title:       navSettingsCopy(locale, "SortTitle"),
			Description: navSettingsCopy(locale, "SortDesc"),
			Leading:     renderSettingsRowIcon(c, icons.ArrowUpDown()),
			Modified:    d.Prefs.Sort == sidebar.WorkspaceSortName || d.Prefs.Sort == sidebar.WorkspaceSortStatus,
			OnReset:     func() { d.Prefs.Sort = "" },
		}, func() {
			ui.Box(c).Width(240).MaxWidthPercent(100).Children(func() {
				segmented.Segmented(c.Key("seg"), &sortKey, navSortOptions(locale), segmented.Options{
					Label: navSettingsCopy(locale, "SortTitle"), Size: button.Small, Block: true,
					OnChange: func(v string) {
						if v == sidebar.WorkspaceSortRecent {
							d.Prefs.Sort = ""
						} else {
							d.Prefs.Sort = v
						}
					},
				})
			})
		})
	})
}

func renderNavBadgesSettingsSection(c *ui.Context, d *navWorkbenchDemo) {
	locale := c.Locale()
	runtimeKey := "hover"
	switch d.runtimeTagMode() {
	case sidebar.RuntimeTagAlways:
		runtimeKey = "always"
	case sidebar.RuntimeTagHidden:
		runtimeKey = "hidden"
	}
	settings.Section(c.Key("sec-badges"), settings.SectionOptions{
		Title:         navSettingsCopy(locale, "SecBadgesTitle"),
		Description:   navSettingsCopy(locale, "SecBadgesDesc"),
		ModifiedCount: d.badgesModifiedCount(),
		ResetLabel:    navSettingsCopy(locale, "Reset"),
		OnReset:       d.resetBadges,
	}, func(s *settings.Scope) {
		s.Row(c.Key("worker-badges"), settings.RowOptions{
			Title:       navSettingsCopy(locale, "WorkerBadgesTitle"),
			Description: navSettingsCopy(locale, "WorkerBadgesDesc"),
			Leading:     renderSettingsRowIcon(c, icons.Network()),
			Modified:    !d.Prefs.ShowWorkerBadges(),
			OnReset:     func() { d.Prefs.HideWorkerBadges = false },
		}, func() {
			navInvertedSwitch(c.Key("sw"), &d.swWorkerBadges, &d.Prefs.HideWorkerBadges, toggle.SwitchOptions{
				Label: navSettingsCopy(locale, "WorkerBadgesTitle"), ReduceMotion: d.Reduced,
			})
		})

		s.Row(c.Key("runtime-tag-mode"), settings.RowOptions{
			Title:       navSettingsCopy(locale, "RuntimeTagTitle"),
			Description: navSettingsCopy(locale, "RuntimeTagDesc"),
			Leading:     renderSettingsRowIcon(c, icons.Terminal()),
			Modified:    runtimeKey != "hover",
			OnReset:     func() { d.Prefs.HideRuntimeTag, d.AlwaysShowRuntimeTag = false, false },
		}, func() {
			ui.Box(c).Width(240).MaxWidthPercent(100).Children(func() {
				segmented.Segmented(c.Key("seg"), &runtimeKey, []segmented.SegmentOption{
					{ID: "hover", Label: navSettingsCopy(locale, "RuntimeHover")},
					{ID: "always", Label: navSettingsCopy(locale, "RuntimeAlways")},
					{ID: "hidden", Label: navSettingsCopy(locale, "RuntimeHidden")},
				}, segmented.Options{
					Label: navSettingsCopy(locale, "RuntimeTagTitle"), Size: button.Small, Block: true,
					OnChange: func(v string) {
						switch v {
						case "always":
							d.Prefs.HideRuntimeTag, d.AlwaysShowRuntimeTag = false, true
						case "hidden":
							d.Prefs.HideRuntimeTag, d.AlwaysShowRuntimeTag = true, false
						default:
							d.Prefs.HideRuntimeTag, d.AlwaysShowRuntimeTag = false, false
						}
					},
				})
			})
		})

		s.TintRow(c.Key("badge-tint"), &d.BadgeTintEdit, &d.BadgeTint, settings.TintRowOptions{
			Title:       navSettingsCopy(locale, "BadgeTintTitle"),
			Description: navSettingsCopy(locale, "BadgeTintDesc"),
			Leading:     renderSettingsRowIcon(c, icons.Palette()),
		})
	})
}

func renderNavDotSettingsSection(c *ui.Context, d *navWorkbenchDemo, compact bool) {
	locale := c.Locale()
	settings.Section(c.Key("sec-dots"), settings.SectionOptions{
		Title:         navSettingsCopy(locale, "SecDotsTitle"),
		Description:   navSettingsCopy(locale, "SecDotsDesc"),
		ModifiedCount: d.dotsModifiedCount(),
		ResetLabel:    navSettingsCopy(locale, "Reset"),
		OnReset:       d.resetDots,
	}, func(s *settings.Scope) {
		s.Row(c.Key("dot-semantics"), settings.RowOptions{
			Title:       navSettingsCopy(locale, "DotSemanticsTitle"),
			Description: navSettingsCopy(locale, "DotSemanticsDesc"),
			Leading:     renderSettingsRowIcon(c, icons.CircleDot()),
			Modified:    d.DotSemantics != "" && d.DotSemantics != "full",
			OnReset:     func() { d.DotSemantics = "full" },
		}, func() {
			ui.Box(c).Width(220).MaxWidthPercent(100).Children(func() {
				segmented.Segmented(c.Key("seg"), &d.DotSemantics, navDotSemanticsOptions(locale), segmented.Options{
					Label: navSettingsCopy(locale, "DotSemanticsTitle"), Size: button.Small, Block: true,
				})
			})
		})

		s.Row(c.Key("dot-saturation"), settings.RowOptions{
			Title:       navSettingsCopy(locale, "DotSaturationTitle"),
			Description: navSettingsCopy(locale, "DotSaturationDesc"),
			Leading:     renderSettingsRowIcon(c, icons.SlidersHorizontal()),
			Modified:    d.DotSaturation != "" && d.DotSaturation != "standard",
			OnReset:     func() { d.DotSaturation = "standard" },
		}, func() {
			ui.Box(c).Width(264).MaxWidthPercent(100).Children(func() {
				segmented.Segmented(c.Key("seg"), &d.DotSaturation, navDotSaturationOptions(locale), segmented.Options{
					Label: navSettingsCopy(locale, "DotSaturationTitle"), Size: button.Small, Block: true,
				})
			})
		})

		if !compact {
			s.Block(c.Key("dot-sample-block"), settings.BlockOptions{}, func() {
				renderNavDotLiveSampleStrip(c, d.dotSemantics(), d.dotSaturation(), d.Reduced)
			})
		}
	})
}

func renderNavHoverSettingsSection(c *ui.Context, d *navWorkbenchDemo) {
	locale := c.Locale()
	settings.Section(c.Key("sec-hover"), settings.SectionOptions{
		Title:         navSettingsCopy(locale, "SecHoverTitle"),
		Description:   navSettingsCopy(locale, "SecHoverDesc"),
		ModifiedCount: d.hoverModifiedCount(),
		ResetLabel:    navSettingsCopy(locale, "Reset"),
		OnReset:       d.resetHover,
	}, func(s *settings.Scope) {
		hoverEnabled := d.Prefs.HoverEnabled()
		s.Row(c.Key("hover-enabled"), settings.RowOptions{
			Title:       navSettingsCopy(locale, "HoverEnabledTitle"),
			Description: navSettingsCopy(locale, "HoverEnabledDesc"),
			Leading:     renderSettingsRowIcon(c, icons.Sparkles()),
			Modified:    !hoverEnabled,
			OnReset:     func() { d.Prefs.DisableHoverCard = false },
		}, func() {
			navInvertedSwitch(c.Key("sw"), &d.swHoverEnabled, &d.Prefs.DisableHoverCard, toggle.SwitchOptions{
				Label: navSettingsCopy(locale, "HoverEnabledTitle"), ReduceMotion: d.Reduced,
			})
		})

		s.Row(c.Key("hover-warm"), settings.RowOptions{
			Title:       navHoverCopy(locale, "WarmLabel"),
			Description: navSettingsCopy(locale, "HoverWarmDesc"),
			Leading:     renderSettingsRowIcon(c, icons.Clock()),
			Modified:    d.HoverWarmMode != "" && d.HoverWarmMode != "calm",
			Disabled:    !hoverEnabled,
			OnReset:     func() { d.HoverWarmMode = "calm" },
		}, func() {
			ui.Box(c).Width(220).MaxWidthPercent(100).Children(func() {
				segmented.Segmented(c.Key("seg"), &d.HoverWarmMode, []segmented.SegmentOption{
					{ID: "calm", Label: navHoverCopy(locale, "WarmCalm")},
					{ID: "instant", Label: navHoverCopy(locale, "WarmInstant")},
				}, segmented.Options{
					Label: navHoverCopy(locale, "WarmLabel"), Size: button.Small, Block: true, Disabled: !hoverEnabled,
				})
			})
		})

		s.StackedRow(c.Key("hover-fields"), settings.StackedRowOptions{
			Title:       navHoverCopy(locale, "FieldOrderTitle"),
			Description: navSettingsCopy(locale, "HoverFieldsDesc"),
			Leading:     renderSettingsRowIcon(c, icons.ListOrdered()),
			Modified:    !d.hoverFieldsDefault(),
			Disabled:    !hoverEnabled,
			OnReset:     func() { d.HoverFields = defaultSessionHoverFields() },
		}, func() {
			fieldLabel := navHoverCopy(locale, "FieldOrderTitle")
			items := make([]reorderlist.Item, len(d.HoverFields))
			for i := range d.HoverFields {
				row := &d.HoverFields[i]
				title := navHoverCopy(locale, "Field_"+row.id)
				items[i] = reorderlist.Item{
					ID: row.id, Title: title,
					Actions: func(c *ui.Context) {
						toggle.Switch(c.Key("visible"), &row.visible, toggle.SwitchOptions{
							Label: fieldLabel + " · " + title, Disabled: !hoverEnabled, ReduceMotion: d.Reduced,
						})
					},
				}
			}
			reorderlist.List(c.Key("fields-reorder"), &d.HoverFieldOrder, items, reorderlist.Options{
				Surface: reorderlist.SurfaceInset, DragHandle: reorderlist.HandleRow,
				Label: fieldLabel, HideNumbers: true, Compact: true, Disabled: !hoverEnabled, ReduceMotion: d.Reduced,
				OnReorder: func(m reorderlist.Move) {
					d.HoverFields = reorderlist.MoveSlice(d.HoverFields, m.From, m.To)
				},
			})
		})
	})
}

func renderNavSpotlightSettingsSection(c *ui.Context, d *navWorkbenchDemo) {
	locale := c.Locale()
	settings.Section(c.Key("sec-spotlight"), settings.SectionOptions{
		Title:         navSettingsCopy(locale, "SecSpotlightTitle"),
		Description:   navSettingsCopy(locale, "SecSpotlightDesc"),
		ModifiedCount: d.spotlightModifiedCount(),
		ResetLabel:    navSettingsCopy(locale, "Reset"),
		OnReset:       d.resetSpotlight,
	}, func(s *settings.Scope) {
		s.Row(c.Key("jump-enabled"), settings.RowOptions{
			Title:       navSettingsCopy(locale, "JumpTitle"),
			Description: navSettingsCopy(locale, "JumpDesc"),
			Leading:     renderSettingsRowIcon(c, icons.Hash()),
			Modified:    !d.JumpEnabled,
			OnReset:     func() { d.JumpEnabled = true },
		}, func() {
			toggle.Switch(c.Key("sw"), &d.JumpEnabled, toggle.SwitchOptions{
				Label: navSettingsCopy(locale, "JumpTitle"), ReduceMotion: d.Reduced,
			})
		})

		s.Row(c.Key("jump-mod"), settings.RowOptions{
			Title:       navSettingsCopy(locale, "JumpModTitle"),
			Description: navSettingsCopy(locale, "JumpModDesc"),
			Leading:     renderSettingsRowIcon(c, icons.Keyboard()),
			Modified:    d.JumpModifier != "" && d.JumpModifier != "alt",
			Disabled:    !d.JumpEnabled,
			OnReset:     func() { d.JumpModifier = "alt" },
		}, func() {
			ui.Box(c).Width(240).MaxWidthPercent(100).Children(func() {
				segmented.Segmented(c.Key("seg"), &d.JumpModifier, []segmented.SegmentOption{
					{ID: "alt", Label: "Alt"},
					{ID: "ctrl", Label: "Ctrl"},
					{ID: "ctrl-alt", Label: "Ctrl+Alt"},
				}, segmented.Options{
					Label: navSettingsCopy(locale, "JumpModTitle"), Size: button.Small, Block: true, Disabled: !d.JumpEnabled,
				})
			})
		})

		s.Row(c.Key("wt-peek-enabled"), settings.RowOptions{
			Title:       navSettingsCopy(locale, "WorktreePeekTitle"),
			Description: navSettingsCopy(locale, "WorktreePeekDesc"),
			Leading:     renderSettingsRowIcon(c, icons.Eye()),
			Modified:    !d.WorktreePeekEnabled,
			Disabled:    !d.Prefs.ShowWorktrees(),
			OnReset:     func() { d.WorktreePeekEnabled = true },
		}, func() {
			toggle.Switch(c.Key("sw"), &d.WorktreePeekEnabled, toggle.SwitchOptions{
				Label: navSettingsCopy(locale, "WorktreePeekTitle"), Disabled: !d.Prefs.ShowWorktrees(), ReduceMotion: d.Reduced,
			})
		})

		s.Row(c.Key("wt-peek-mod"), settings.RowOptions{
			Title:       navSettingsCopy(locale, "WorktreePeekModTitle"),
			Description: navSettingsCopy(locale, "WorktreePeekModDesc"),
			Leading:     renderSettingsRowIcon(c, icons.Keyboard()),
			Modified:    d.WorktreePeekModifier != "" && d.WorktreePeekModifier != "alt-shift",
			Disabled:    !d.WorktreePeekEnabled || !d.Prefs.ShowWorktrees(),
			OnReset:     func() { d.WorktreePeekModifier = "alt-shift" },
		}, func() {
			ui.Box(c).Width(220).MaxWidthPercent(100).Children(func() {
				segmented.Segmented(c.Key("seg"), &d.WorktreePeekModifier, []segmented.SegmentOption{
					{ID: "alt-shift", Label: "Alt+Shift"},
					{ID: "ctrl-shift", Label: "Ctrl+Shift"},
				}, segmented.Options{
					Label: navSettingsCopy(locale, "WorktreePeekModTitle"), Size: button.Small, Block: true,
					Disabled: !d.WorktreePeekEnabled || !d.Prefs.ShowWorktrees(),
				})
			})
		})
	})
}

func (s *State) projectNavigationSettingsSections() documentDetail {
	d := &s.NavSettings.Form
	if s.Browser.ModuleStageOnly {
		d = &s.NavSettings.Module
	}
	d.init(s.locale)
	code := ""
	code = navWorkbenchSource(d)
	openWB := func() { s.openNavCatalogCode("ProjectNavigation-04") }
	return documentDetail{
		Stages: []documentStage{{
			ID:    "overview",
			Title: navSettingsCopy(s.locale, "SectionOverviewTitle"),
			Preview: func(c *ui.Context, _ float32) {
				d.init(c.Locale())
				renderNavSettingsOverview(c, d, openWB, false)
			},
		}},
		Code: code,
	}
}

func projectNavigationSettingsCatalogEntry() CatalogEntry {
	return CatalogEntry{
		Index:            798,
		ID:               projectNavigationSettingsID,
		Name:             navSettingsCopy("zh-Hans", "Name"),
		ShortName:        navSettingsCopy("zh-Hans", "Name"),
		Purpose:          navSettingsCopy("zh-Hans", "Description"),
		NavigationGroup:  "AI 组件",
		NavigationModule: "项目与会话导航",
		Category:         "导航与菜单",
		Topic:            "project-navigation-settings", Guide: "project-navigation",
		sourceFile:  "project_navigation_settings.go",
		Measure:     MeasureWide,
		LivePreview: true,
		frame:       scrollFrame,
		render: func(s *State, c *ui.Context, size demoSize) {
			s.renderDocumentDetail(c, s.projectNavigationSettingsSections(), size.ContentWidth)
		},
		sections: func(s *State) documentDetail { return s.projectNavigationSettingsSections() },
	}
}
