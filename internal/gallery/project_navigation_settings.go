package gallery

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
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

func renderNavDotLiveSampleStrip(d *navWorkbenchDemo) {
	c := ui.Current()
	locale := c.Locale()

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

	dotKey := func() uint64 {
		return uint64(d.dotSemantics())<<2 | uint64(d.dotSaturation())
	}
	galleryWithReduced(d.Reduced, func() {
		strip := ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Wrap(true), style.Padding(10, 12), style.Gap(12), theme.Style(func(tok *theme.Tokens) style.Attr {
			return style.Of(style.Radius(tok.Radius.Control), style.Background(tok.Surface.Inset), style.BorderWidth(theme.BorderWidthBase), style.BorderColor(tok.Border.Hairline))
		}))
		strip.Children(func() {
			ui.DynamicOn(dotKey, func(k uint64) {
				sem := status.SessionDotSemantics(k >> 2)
				sat := status.SessionDotSaturation(k & 3)
				for _, item := range samples {
					item := item
					ui.Row().Style(style.NoShrink(true), style.Align(style.Center), style.Gap(6)).Children(func() {
						status.SessionStatusDot(func() status.SessionTone { return item.tone }, status.SessionStatusOptions{
							Unread:      prop.Flag(item.unread),
							QueuePaused: prop.Flag(item.paused),
							Semantics:   sem,
							Saturation:  sat,
						})
						captionTone := item.tone
						if item.tone == status.SessionIdle && item.unread {
							captionTone = status.SessionUnread
						}
						label := status.SessionStatusText(captionTone)
						if item.paused {
							label = navSettingsCopy(locale, "DotSamplePaused")
						}
						ui.Text(label).Style(paintutil.MicroSize(theme.TokensOf()), paintutil.SecondaryText(theme.TokensOf()), style.SingleLine(true))
					})
				}
			})
		})
	}, style.Width(style.Fill), style.MinWidth(0))
}

func renderNavSettingsOverview(d *navWorkbenchDemo, openWorkbench func(), compactPreview bool) {
	c := ui.Current()
	locale := c.Locale()
	d.init(locale)
	if compactPreview {
		ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.MaxWidth(640), style.Gap(10)).Children(func() {
			renderNavDotSettingsSection(d, true)
		})
		return
	}

	ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Center), style.Gap(24)).Children(func() {
		ui.Column().Key("header-wrap").Style(style.Width(style.Fill), style.MinWidth(0), style.MaxWidth(780)).Children(func() {
			settings.PageHeader(settings.PageHeaderOptions{
				Title:       prop.Str(navSettingsCopy(locale, "Title")),
				Context:     func() string { return d.summaryLine(locale) },
				Description: prop.Str(navSettingsCopy(locale, "Description")),
				Divider:     true,
				Actions: func() {
					if openWorkbench != nil {
						button.Button(navSettingsCopy(locale, "OpenWorkbench"), button.Options{
							Icon:  icons.ExternalLink,
							Style: button.Style{Variant: button.Quiet, Size: button.Small},
						}).Style(navCaption()).OnClick(openWorkbench)
					}
					button.Button(navSettingsCopy(locale, "ResetAll"), button.Options{
						Icon:  icons.RotateCcw,
						Style: button.Style{Variant: button.Quiet, Size: button.Small},
					}).Disabled(d.isPrefsDefault).Style(navCaption()).OnClick(func() { d.resetPrefs() })
				},
			})
		})

		// Live synchronized sidebar preview stage so every preference change
		// immediately updates the real WorkspaceTree, hover cards, and status dots.
		stage := ui.Column().Key("live-stage").Style(style.Width(style.Fill), style.MinWidth(0), style.MaxWidth(780), style.Padding(16), style.Gap(12))
		stage.Style(theme.Style(func(t *theme.Tokens) style.Attr { return t.PanelStyle() }))
		stage.Children(func() {
			ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Wrap(true), style.Align(style.Center), style.Justify(style.SpaceBetween), style.Gap(8)).Children(func() {
				ui.Text(navSettingsCopy(locale, "LiveStageTitle")).
					Style(navCaption(), style.FontWeight(600), paintutil.PrimaryText(theme.TokensOf()), style.SingleLine(true))
				ui.Row().Style(style.Wrap(true), style.Align(style.Center), style.Gap(6)).Children(func() {
					d.spotlightButtons(locale, true)
				})
			})
			ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Wrap(true), style.Gap(16), style.Align(style.Start)).Children(func() {
				renderNavWorkbenchPane(d, nil, false)
				ui.Column().Style(style.Basis(260), style.Grow(1), style.MinWidth(0), style.Gap(10)).Children(func() {
					ui.Text(navSettingsCopy(locale, "LiveStageNote")).
						Style(navCaption(), paintutil.SecondaryText(theme.TokensOf()), style.LineHeight(1.55))
					renderNavDotLiveSampleStrip(d)

					ui.Show(textDiffers(d.LastEvent, ""), func() {
						ui.Text(d.LastEvent.Get).Style(navCaption(), paintutil.TertiaryText(theme.TokensOf())).Role(ui.RoleStatus)
					})
				})
			})
		})

		settings.Page(settings.PageOptions{MaxWidth: 780, Gap: 24}, func() {
			renderNavHierarchySettingsSection(d)
			renderNavBadgesSettingsSection(d)
			renderNavDotSettingsSection(d, false)
			renderNavHoverSettingsSection(d)
			renderNavSpotlightSettingsSection(d)
		})
	})
}

func renderNavHierarchySettingsSection(d *navWorkbenchDemo) {
	c := ui.Current()
	locale := c.Locale()

	settings.Section(settings.SectionOptions{
		Title:         prop.Str(navSettingsCopy(locale, "SecHierarchyTitle")),
		Description:   prop.Str(navSettingsCopy(locale, "SecHierarchyDesc")),
		ModifiedCount: d.hierarchyModifiedCount,
		ResetLabel:    prop.Str(navSettingsCopy(locale, "Reset")),
		OnReset:       d.resetHierarchy,
	}, func(s *settings.Scope) {

		s.Row(settings.RowOptions{
			Title:       prop.Str(navSettingsCopy(locale, "ShowWorktreesTitle")),
			Description: prop.Str(navSettingsCopy(locale, "ShowWorktreesDesc")),
			Leading:     renderSettingsRowIcon(icons.GitBranch()),
			Modified:    d.worktreesHidden,
			OnReset:     func() { d.Prefs.HideWorktrees = false; d.Filter.Invalidate() },
		}, func() {
			d.showSwitch(&d.Prefs.HideWorktrees, toggle.SwitchOptions{
				Label: prop.Str(navSettingsCopy(locale, "ShowWorktreesTitle")),
			}, nil)
		})

		s.Row(settings.RowOptions{
			Title:       prop.Str(navSettingsCopy(locale, "GuidesTitle")),
			Description: prop.Str(navSettingsCopy(locale, "GuidesDesc")),
			Leading:     renderSettingsRowIcon(icons.ListTree()),
			Modified:    func() bool { d.Filter.Track(); return !d.Prefs.ShowWorktreeGuides() },
			OnReset:     func() { d.Prefs.HideWorktreeGuides = false; d.Filter.Invalidate() },
		}, func() {
			d.showSwitch(&d.Prefs.HideWorktreeGuides, toggle.SwitchOptions{
				Label: prop.Str(navSettingsCopy(locale, "GuidesTitle")),
			}, d.worktreesHidden)
		}).Disabled(d.worktreesHidden)

		s.Row(settings.RowOptions{
			Title:       prop.Str(navSettingsCopy(locale, "WorktreeNodesTitle")),
			Description: prop.Str(navSettingsCopy(locale, "WorktreeNodesDesc")),
			Leading:     renderSettingsRowIcon(icons.Server()),
			Modified:    func() bool { d.Filter.Track(); return !d.Prefs.ShowWorktreeNodes() },
			OnReset:     func() { d.Prefs.HideWorktreeNodes = false; d.Filter.Invalidate() },
		}, func() {
			d.showSwitch(&d.Prefs.HideWorktreeNodes, toggle.SwitchOptions{
				Label: prop.Str(navSettingsCopy(locale, "WorktreeNodesTitle")),
			}, d.worktreesHidden)
		}).Disabled(d.worktreesHidden)

		sortKey := ui.NewSignal("")
		ui.Watch(func() string {
			d.Filter.Track()
			v := d.Prefs.EffectiveSort()
			if v == sidebar.WorkspaceSortManual {
				return sidebar.WorkspaceSortRecent
			}
			return v
		}, func(v, _ string) { sortKey.Set(v) })
		s.Row(settings.RowOptions{
			Title:       prop.Str(navSettingsCopy(locale, "SortTitle")),
			Description: prop.Str(navSettingsCopy(locale, "SortDesc")),
			Leading:     renderSettingsRowIcon(icons.ArrowUpDown()),
			Modified: func() bool {
				d.Filter.Track()
				return d.Prefs.Sort == sidebar.WorkspaceSortName || d.Prefs.Sort == sidebar.WorkspaceSortStatus
			},
			OnReset: func() { d.Prefs.Sort = ""; d.Filter.Invalidate() },
		}, func() {
			ui.Box().Style(style.Width(240), style.MaxWidth(style.Percent(100))).Children(func() {
				segmented.Segmented(sortKey, navSortOptions(locale), segmented.Options{
					Label: prop.Str(navSettingsCopy(locale, "SortTitle")), Size: button.Small, Block: true,
					OnChange: func(v string) {
						defer d.Filter.Invalidate()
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

func renderNavBadgesSettingsSection(d *navWorkbenchDemo) {
	c := ui.Current()
	locale := c.Locale()
	runtimeKey := ui.NewSignal("")
	ui.Watch(func() string {
		switch d.runtimeTagMode() {
		case sidebar.RuntimeTagAlways:
			return "always"
		case sidebar.RuntimeTagHidden:
			return "hidden"
		default:
			return "hover"
		}
	}, func(v, _ string) { runtimeKey.Set(v) })
	settings.Section(settings.SectionOptions{
		Title:         prop.Str(navSettingsCopy(locale, "SecBadgesTitle")),
		Description:   prop.Str(navSettingsCopy(locale, "SecBadgesDesc")),
		ModifiedCount: d.badgesModifiedCount,
		ResetLabel:    prop.Str(navSettingsCopy(locale, "Reset")),
		OnReset:       d.resetBadges,
	}, func(s *settings.Scope) {
		s.Row(settings.RowOptions{
			Title:       prop.Str(navSettingsCopy(locale, "WorkerBadgesTitle")),
			Description: prop.Str(navSettingsCopy(locale, "WorkerBadgesDesc")),
			Leading:     renderSettingsRowIcon(icons.Network()),
			Modified:    func() bool { d.Filter.Track(); return !d.Prefs.ShowWorkerBadges() },
			OnReset:     func() { d.Prefs.HideWorkerBadges = false; d.Filter.Invalidate() },
		}, func() {
			d.showSwitch(&d.Prefs.HideWorkerBadges, toggle.SwitchOptions{
				Label: prop.Str(navSettingsCopy(locale, "WorkerBadgesTitle")),
			}, nil)
		})

		s.Row(settings.RowOptions{
			Title:       prop.Str(navSettingsCopy(locale, "RuntimeTagTitle")),
			Description: prop.Str(navSettingsCopy(locale, "RuntimeTagDesc")),
			Leading:     renderSettingsRowIcon(icons.Terminal()),
			Modified:    textDiffers(runtimeKey, "hover"),
			OnReset:     func() { d.Prefs.HideRuntimeTag = false; d.AlwaysShowRuntimeTag.Set(false); d.Filter.Invalidate() },
		}, func() {
			ui.Box().Style(style.Width(240), style.MaxWidth(style.Percent(100))).Children(func() {
				segmented.Segmented(runtimeKey, []segmented.SegmentOption{
					{ID: "hover", Label: navSettingsCopy(locale, "RuntimeHover")},
					{ID: "always", Label: navSettingsCopy(locale, "RuntimeAlways")},
					{ID: "hidden", Label: navSettingsCopy(locale, "RuntimeHidden")},
				}, segmented.Options{
					Label: prop.Str(navSettingsCopy(locale, "RuntimeTagTitle")), Size: button.Small, Block: true,
					OnChange: func(v string) {
						defer d.Filter.Invalidate()
						switch v {
						case "always":
							d.Prefs.HideRuntimeTag = false
							d.AlwaysShowRuntimeTag.Set(true)
						case "hidden":
							d.Prefs.HideRuntimeTag = true
							d.AlwaysShowRuntimeTag.Set(false)
						default:
							d.Prefs.HideRuntimeTag = false
							d.AlwaysShowRuntimeTag.Set(false)
						}
					},
				})
			})
		})

		s.TintRow(&d.BadgeTintEdit, d.BadgeTint, settings.TintRowOptions{
			Title:       prop.Str(navSettingsCopy(locale, "BadgeTintTitle")),
			Description: prop.Str(navSettingsCopy(locale, "BadgeTintDesc")),
			Leading:     renderSettingsRowIcon(icons.Palette()),
		})
	})
}

func renderNavDotSettingsSection(d *navWorkbenchDemo, compact bool) {
	c := ui.Current()
	locale := c.Locale()

	settings.Section(settings.SectionOptions{
		Title:         prop.Str(navSettingsCopy(locale, "SecDotsTitle")),
		Description:   prop.Str(navSettingsCopy(locale, "SecDotsDesc")),
		ModifiedCount: d.dotsModifiedCount,
		ResetLabel:    prop.Str(navSettingsCopy(locale, "Reset")),
		OnReset:       d.resetDots,
	}, func(s *settings.Scope) {
		s.Row(settings.RowOptions{
			Title:       prop.Str(navSettingsCopy(locale, "DotSemanticsTitle")),
			Description: prop.Str(navSettingsCopy(locale, "DotSemanticsDesc")),
			Leading:     renderSettingsRowIcon(icons.CircleDot()),
			Modified:    func() bool { return d.DotSemantics.Get() != "" && d.DotSemantics.Get() != "full" },
			OnReset:     setText(d.DotSemantics, "full"),
		}, func() {
			ui.Box().Style(style.Width(220), style.MaxWidth(style.Percent(100))).Children(func() {
				segmented.Segmented(d.DotSemantics, navDotSemanticsOptions(locale), segmented.Options{
					Label: prop.Str(navSettingsCopy(locale, "DotSemanticsTitle")), Size: button.Small, Block: true,
				})
			})
		})

		s.Row(settings.RowOptions{
			Title:       prop.Str(navSettingsCopy(locale, "DotSaturationTitle")),
			Description: prop.Str(navSettingsCopy(locale, "DotSaturationDesc")),
			Leading:     renderSettingsRowIcon(icons.SlidersHorizontal()),
			Modified:    func() bool { return d.DotSaturation.Get() != "" && d.DotSaturation.Get() != "standard" },
			OnReset:     setText(d.DotSaturation, "standard"),
		}, func() {
			ui.Box().Style(style.Width(264), style.MaxWidth(style.Percent(100))).Children(func() {
				segmented.Segmented(d.DotSaturation, navDotSaturationOptions(locale), segmented.Options{
					Label: prop.Str(navSettingsCopy(locale, "DotSaturationTitle")), Size: button.Small, Block: true,
				})
			})
		})

		if !compact {
			s.Block(settings.BlockOptions{}, func() {
				renderNavDotLiveSampleStrip(d)
			})
		}
	})
}

func renderNavHoverSettingsSection(d *navWorkbenchDemo) {
	c := ui.Current()
	locale := c.Locale()

	settings.Section(settings.SectionOptions{
		Title:         prop.Str(navSettingsCopy(locale, "SecHoverTitle")),
		Description:   prop.Str(navSettingsCopy(locale, "SecHoverDesc")),
		ModifiedCount: d.hoverModifiedCount,
		ResetLabel:    prop.Str(navSettingsCopy(locale, "Reset")),
		OnReset:       d.resetHover,
	}, func(s *settings.Scope) {

		s.Row(settings.RowOptions{
			Title:       prop.Str(navSettingsCopy(locale, "HoverEnabledTitle")),
			Description: prop.Str(navSettingsCopy(locale, "HoverEnabledDesc")),
			Leading:     renderSettingsRowIcon(icons.Sparkles()),
			Modified:    d.hoverDisabled,
			OnReset:     func() { d.Prefs.DisableHoverCard = false; d.Filter.Invalidate() },
		}, func() {
			d.showSwitch(&d.Prefs.DisableHoverCard, toggle.SwitchOptions{
				Label: prop.Str(navSettingsCopy(locale, "HoverEnabledTitle")),
			}, nil)
		})

		s.Row(settings.RowOptions{
			Title:       prop.Str(navHoverCopy(locale, "WarmLabel")),
			Description: prop.Str(navSettingsCopy(locale, "HoverWarmDesc")),
			Leading:     renderSettingsRowIcon(icons.Clock()),
			Modified:    func() bool { return d.HoverWarmMode.Get() != "" && d.HoverWarmMode.Get() != "calm" },
			OnReset:     setText(d.HoverWarmMode, "calm"),
		}, func() {
			ui.Box().Style(style.Width(220), style.MaxWidth(style.Percent(100))).Children(func() {
				segmented.Segmented(d.HoverWarmMode, []segmented.SegmentOption{
					{ID: "calm", Label: navHoverCopy(locale, "WarmCalm")},
					{ID: "instant", Label: navHoverCopy(locale, "WarmInstant")},
				}, segmented.Options{
					Label: prop.Str(navHoverCopy(locale, "WarmLabel")), Size: button.Small, Block: true,
				}).Disabled(d.hoverDisabled)
			})
		}).Disabled(d.hoverDisabled)

		s.StackedRow(settings.StackedRowOptions{
			Title:       prop.Str(navHoverCopy(locale, "FieldOrderTitle")),
			Description: prop.Str(navSettingsCopy(locale, "HoverFieldsDesc")),
			Leading:     renderSettingsRowIcon(icons.ListOrdered()),
			Modified:    func() bool { return !d.hoverFieldsDefault() },
			OnReset:     func() { d.HoverFieldOrder.Cancel(); d.HoverFields.Set(new(defaultSessionHoverFields())) },
		}, func() {
			renderNavFieldOrder(&d.HoverFieldOrder, d.HoverFields, d.Reduced, d.hoverDisabled)
		}).Disabled(d.hoverDisabled)
	})
}

func renderNavSpotlightSettingsSection(d *navWorkbenchDemo) {
	c := ui.Current()
	locale := c.Locale()

	settings.Section(settings.SectionOptions{
		Title:         prop.Str(navSettingsCopy(locale, "SecSpotlightTitle")),
		Description:   prop.Str(navSettingsCopy(locale, "SecSpotlightDesc")),
		ModifiedCount: d.spotlightModifiedCount,
		ResetLabel:    prop.Str(navSettingsCopy(locale, "Reset")),
		OnReset:       d.resetSpotlight,
	}, func(s *settings.Scope) {
		s.Row(settings.RowOptions{
			Title:       prop.Str(navSettingsCopy(locale, "JumpTitle")),
			Description: prop.Str(navSettingsCopy(locale, "JumpDesc")),
			Leading:     renderSettingsRowIcon(icons.Hash()),
			Modified:    inverted(d.JumpEnabled),
			OnReset:     setFlag(d.JumpEnabled, true),
		}, func() {
			galleryWithReduced(d.Reduced, func() {
				toggle.Switch(d.JumpEnabled, toggle.SwitchOptions{
					Label: prop.Str(navSettingsCopy(locale, "JumpTitle")),
				})
			})
		})

		s.Row(settings.RowOptions{
			Title:       prop.Str(navSettingsCopy(locale, "JumpModTitle")),
			Description: prop.Str(navSettingsCopy(locale, "JumpModDesc")),
			Leading:     renderSettingsRowIcon(icons.Keyboard()),
			Modified:    func() bool { return d.JumpModifier.Get() != "" && d.JumpModifier.Get() != "alt" },
			OnReset:     setText(d.JumpModifier, "alt"),
		}, func() {
			ui.Box().Style(style.Width(240), style.MaxWidth(style.Percent(100))).Children(func() {
				segmented.Segmented(d.JumpModifier, []segmented.SegmentOption{
					{ID: "alt", Label: "Alt"},
					{ID: "ctrl", Label: "Ctrl"},
					{ID: "ctrl-alt", Label: "Ctrl+Alt"},
				}, segmented.Options{
					Label: prop.Str(navSettingsCopy(locale, "JumpModTitle")), Size: button.Small, Block: true,
				}).Disabled(inverted(d.JumpEnabled))
			})
		}).Disabled(inverted(d.JumpEnabled))

		s.Row(settings.RowOptions{
			Title:       prop.Str(navSettingsCopy(locale, "WorktreePeekTitle")),
			Description: prop.Str(navSettingsCopy(locale, "WorktreePeekDesc")),
			Leading:     renderSettingsRowIcon(icons.Eye()),
			Modified:    inverted(d.WorktreePeekEnabled),
			OnReset:     setFlag(d.WorktreePeekEnabled, true),
		}, func() {
			galleryWithReduced(d.Reduced, func() {
				toggle.Switch(d.WorktreePeekEnabled, toggle.SwitchOptions{
					Label: prop.Str(navSettingsCopy(locale, "WorktreePeekTitle")),
				}).Disabled(d.worktreesHidden)
			})
		}).Disabled(d.worktreesHidden)

		s.Row(settings.RowOptions{
			Title:       prop.Str(navSettingsCopy(locale, "WorktreePeekModTitle")),
			Description: prop.Str(navSettingsCopy(locale, "WorktreePeekModDesc")),
			Leading:     renderSettingsRowIcon(icons.Keyboard()),
			Modified:    func() bool { return d.WorktreePeekModifier.Get() != "" && d.WorktreePeekModifier.Get() != "alt-shift" },
			OnReset:     setText(d.WorktreePeekModifier, "alt-shift"),
		}, func() {
			ui.Box().Style(style.Width(220), style.MaxWidth(style.Percent(100))).Children(func() {
				segmented.Segmented(d.WorktreePeekModifier, []segmented.SegmentOption{
					{ID: "alt-shift", Label: "Alt+Shift"},
					{ID: "ctrl-shift", Label: "Ctrl+Shift"},
				}, segmented.Options{
					Label: prop.Str(navSettingsCopy(locale, "WorktreePeekModTitle")), Size: button.Small, Block: true,
				}).Disabled(func() bool { return !d.WorktreePeekEnabled.Get() || d.worktreesHidden() })
			})
		}).Disabled(func() bool { return !d.WorktreePeekEnabled.Get() || d.worktreesHidden() })
	})
}

func (s *State) projectNavigationSettingsSections() documentDetail {
	d := &s.NavSettings.Form
	if s.Browser.ModuleStageOnly {
		d = &s.NavSettings.Module
	}
	d.init(s.locale)

	openWB := func() { s.openNavCatalogCode("ProjectNavigation-04") }
	return documentDetail{
		Stages: []documentStage{{
			ID:    "overview",
			Title: navSettingsCopy(s.locale, "SectionOverviewTitle"),
			Preview: func(_ float32) {
				c := ui.Current()
				d.init(c.Locale())
				renderNavSettingsOverview(d, openWB, false)
			},
		}},
		BuildCode: func() string { return navWorkbenchSource(d) },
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
		render: func(s *State, size demoSize) {
			s.renderDocumentDetail(s.projectNavigationSettingsSections(), size.ContentWidth)
		},
		sections: func(s *State) documentDetail { return s.projectNavigationSettingsSections() },
	}
}
