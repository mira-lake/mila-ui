package gallery

import (
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/settings"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/toggle"
	"github.com/mira-lake/mila-ui/x/session"
	"github.com/mira-lake/mila-ui/x/sidebar"
)

const (
	navSettingsWideBreakpoint float32 = 840
	navSettingsMinStageHeight float32 = 460
	navSettingsMaxStageHeight float32 = 720
)

func navSettingsCopy(locale, key string) string {
	return galleryText(locale, "projectNavSettings"+key)
}

func renderNavDotLiveSampleStrip(d *navWorkbenchDemo) {
	renderNavDotSampleGrid(d, true)
}

func renderNavDotSampleGrid(d *navWorkbenchDemo, framed bool) {
	samples := []struct {
		tone   session.Tone
		unread bool
		paused bool
	}{
		{session.Running, false, false},
		{session.Running, false, true},
		{session.Waiting, false, false},
		{session.Error, false, false},
		{session.Agents, false, false},
		{session.Idle, true, false},
		{session.Idle, false, false},
		{session.Hibernated, false, false},
		{session.Unknown, false, false},
	}

	dotKey := func() uint64 {
		return uint64(d.dotSemantics())<<2 | uint64(d.dotSaturation())
	}
	galleryWithReduced(d.Reduced, func() {
		attrs := []style.Attr{style.Width(style.Fill), style.MinWidth(0), style.Wrap(true), style.Gap(7)}
		if framed {
			attrs = append(attrs, style.Padding(10, 12), theme.Style(func(tok *theme.Tokens) style.Attr {
				return style.Of(style.Radius(tok.Radius.Control), style.Background(tok.Surface.Inset), style.BorderWidth(theme.BorderWidthBase), style.BorderColor(tok.Border.Hairline))
			}))
		} else {
			attrs = append(attrs, style.Padding(2, 0))
		}
		strip := ui.Row().Style(attrs...)
		strip.Children(func() {
			ui.DynamicOn(dotKey, func(k uint64) {
				sem := session.DotSemantics(k >> 2)
				sat := session.DotSaturation(k & 3)
				for _, item := range samples {
					item := item
					ui.Row().Style(style.NoShrink(true), style.Align(style.Center), style.Gap(5)).Children(func() {
						session.StatusDot(func() session.Tone { return item.tone }, session.StatusOptions{
							Unread:      prop.Flag(item.unread),
							QueuePaused: prop.Flag(item.paused),
							Semantics:   sem,
							Saturation:  sat,
						})
						captionTone := item.tone
						if item.tone == session.Idle && item.unread {
							captionTone = session.Unread
						}
						label := func() string { return session.StatusText(captionTone) }
						if item.paused {
							label = liveText(navSettingsCopy, "DotSamplePaused")
						}
						ui.Text(label).Style(paintutil.MicroSize(theme.TokensOf()), paintutil.SecondaryText(theme.TokensOf()), style.SingleLine(true))
					})
				}
			})
		})
	}, style.Width(style.Fill), style.MinWidth(0))
}

func renderNavSettingsOverview(d *navWorkbenchDemo, openWorkbench func(), compactPreview bool) {
	renderNavSettingsOverviewAt(d, openWorkbench, compactPreview, 0)
}

func renderNavSettingsOverviewAt(d *navWorkbenchDemo, openWorkbench func(), compactPreview bool, initialWidth float32) {
	c := ui.Current()
	d.ensureInit()
	d.SettingsUI.init()
	if compactPreview {
		ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.MaxWidth(640), style.Gap(10)).Children(func() {
			renderNavDotSettingsSection(d, true)
		})
		return
	}

	ui.OnCleanup(func() {
		d.SettingsUI.clearTransient()
		d.HoverScope.Dismiss()
	})

	root := ui.Column().Key("nav-settings-root").Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(12))
	rootSize := root.Size()
	winSize := c.Size()

	availW := func() float32 {
		if w := rootSize.Get().Width; w > 0 {
			return w
		}
		if initialWidth > 0 {
			return initialWidth
		}
		return winSize.Get().Width
	}
	isWide := ui.NewMemo(func() bool {
		return availW() >= navSettingsWideBreakpoint
	})
	stageHeight := func() float32 {
		h := winSize.Get().Height
		if isWide.Get() {
			// Leave space for the page title and the settings header.
			return max(416, min(navSettingsMaxStageHeight, h-304))
		}
		return max(navSettingsMinStageHeight, min(navSettingsMaxStageHeight, h-280))
	}
	rightPaneWidth := func() float32 {
		w := availW()
		switch {
		case w >= 1040:
			return 408
		case w >= 880:
			return 392
		default:
			return 376
		}
	}
	renderSections := func() {
		renderNavHierarchySettingsSection(d)
		renderNavBadgesSettingsSection(d)
		renderNavDotSettingsSection(d, false)
		renderNavHoverSettingsSection(d)
		renderNavSpotlightSettingsSection(d)
	}

	root.Children(func() {
		ui.Column().Key("header-wrap").Style(style.Width(style.Fill), style.MinWidth(0)).Children(func() {
			settings.PageHeader(settings.PageHeaderOptions{
				Context:     func() string { return d.summaryLine(c.Locale()) },
				Description: liveText(navSettingsCopy, "Description"),
				Actions: func() {
					ui.Row().Style(style.MaxWidth(availW), style.Wrap(true), style.Gap(theme.SpaceTight), style.Align(style.Center)).Children(func() {
						if openWorkbench != nil {
							button.Button(liveText(navSettingsCopy, "OpenWorkbench"), button.Options{
								Icon:  icons.ExternalLink,
								Style: button.Style{Variant: button.Quiet, Size: button.Small},
							}).Style(navCaption()).OnClick(openWorkbench)
						}
						button.Button(liveText(navSettingsCopy, "ResetAll"), button.Options{
							Icon:  icons.RotateCcw,
							Style: button.Style{Variant: button.Quiet, Size: button.Small},
						}).Disabled(d.isPrefsDefault).Style(navCaption()).OnClick(func() { d.resetPrefs() })
					})
				},
			})
		})

		mount.KeyedInt(func() int {
			if isWide.Get() {
				return 1
			}
			return 0
		}, func(wide int) {
			if wide == 1 {
				ui.Row().Key("nav-settings-split").Style(
					style.Width(style.Fill), style.MinWidth(0), style.Height(stageHeight),
					style.Gap(18), style.Align(style.Stretch),
				).Children(func() {
					ui.ScrollView().Key("nav-settings-scroll").TrackScroll(d.SettingsUI.settingsScroll).Style(
						style.Grow(1), style.MinWidth(0), style.Height(style.Fill), style.MinHeight(0),
					).Children(func() {
						ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(18), style.Padding(0, 8, 20, 0)).Children(renderSections)
					})
					ui.Column().Key("nav-settings-preview-col").Style(
						style.Width(rightPaneWidth), style.NoShrink(true), style.Height(style.Fill), style.MinHeight(0),
					).Children(func() {
						renderNavSettingsPreviewPane(d, stageHeight)
					})
				})
				return
			}

			narrowTreeH := func() float32 {
				if stageHeight() < 560 {
					return 140
				}
				return 162
			}
			narrowMeta := ui.NewMemo(func() navFocusMeta {
				return d.focusMeta(c.Locale(), d.SettingsUI.activeTopic.Get())
			})
			ui.Column().Key("nav-settings-narrow-box").Style(
				style.Width(style.Fill), style.MinWidth(0), style.Height(stageHeight),
			).Children(func() {
				settings.PinnedStage(d.SettingsUI.narrowPinned, settings.PinnedStageOptions{
					Title: func() string { return narrowMeta.Get().title },
					Status: func() string {
						if d.SettingsUI.activeTopic.Get() == navTopicOverview {
							return d.summaryLine(c.Locale())
						}
						return narrowMeta.Get().badge
					},
					Scroll:     d.SettingsUI.settingsScroll,
					FillHeight: true,
					Gap:        18,
					HeaderExtra: func() {
						segmented.Segmented(d.SettingsUI.narrowViewMode, func() []segmented.SegmentOption {
							locale := c.Locale()
							return []segmented.SegmentOption{
								{ID: "tree", Label: navSettingsCopy(locale, "NarrowModeTree")},
								{ID: "detail", Label: navSettingsCopy(locale, "NarrowModeDetail")},
							}
						}, segmented.Options{
							Label: liveText(navSettingsCopy, "NarrowModeLabel"),
							Size:  button.Small,
						}).Key("narrow-preview-mode")
					},
				}, func() {
					renderNavSettingsNarrowPreview(d, narrowTreeH)
				}, renderSections).Key("nav-settings-narrow-stage")
			})
		})
	})
}

func renderNavHierarchySettingsSection(d *navWorkbenchDemo) {
	c := ui.Current()
	settings.Section(settings.SectionOptions{
		Title:         liveText(navSettingsCopy, "SecHierarchyTitle"),
		Description:   liveText(navSettingsCopy, "SecHierarchyDesc"),
		ModifiedCount: d.hierarchyModifiedCount,
		ResetLabel:    liveText(navSettingsCopy, "Reset"),
		OnReset: func() {
			d.resetHierarchy()
			d.SettingsUI.editRow(navTopicShowWorktrees)
		},
	}, func(s *settings.Scope) {
		r1 := s.Row(settings.RowOptions{
			Title:       liveText(navSettingsCopy, "ShowWorktreesTitle"),
			Description: liveText(navSettingsCopy, "ShowWorktreesDesc"),
			Leading:     renderSettingsRowIcon(icons.GitBranch()),
			Modified:    d.worktreesHidden,
			OnReset: func() {
				d.Prefs.HideWorktrees = false
				d.Filter.Invalidate()
				d.SettingsUI.editRow(navTopicShowWorktrees)
			},
		}, func() {
			d.showSwitchEdit(&d.Prefs.HideWorktrees, toggle.SwitchOptions{
				Label: liveText(navSettingsCopy, "ShowWorktreesTitle"),
			}, nil, func() { d.SettingsUI.editRow(navTopicShowWorktrees) })
		})
		d.bindSettingsRowFocus(r1, navTopicShowWorktrees)

		r2 := s.Row(settings.RowOptions{
			Title:       liveText(navSettingsCopy, "GuidesTitle"),
			Description: liveText(navSettingsCopy, "GuidesDesc"),
			Leading:     renderSettingsRowIcon(icons.ListTree()),
			Modified:    func() bool { d.Filter.Track(); return !d.Prefs.ShowWorktreeGuides() },
			OnReset: func() {
				d.Prefs.HideWorktreeGuides = false
				d.Filter.Invalidate()
				d.SettingsUI.editRow(navTopicGuides)
			},
		}, func() {
			d.showSwitchEdit(&d.Prefs.HideWorktreeGuides, toggle.SwitchOptions{
				Label: liveText(navSettingsCopy, "GuidesTitle"),
			}, d.worktreesHidden, func() { d.SettingsUI.editRow(navTopicGuides) })
		}).Disabled(d.worktreesHidden)
		d.bindSettingsRowFocus(r2, navTopicGuides)

		r3 := s.Row(settings.RowOptions{
			Title:       liveText(navSettingsCopy, "WorktreeNodesTitle"),
			Description: liveText(navSettingsCopy, "WorktreeNodesDesc"),
			Leading:     renderSettingsRowIcon(icons.Server()),
			Modified:    func() bool { d.Filter.Track(); return !d.Prefs.ShowWorktreeNodes() },
			OnReset: func() {
				d.Prefs.HideWorktreeNodes = false
				d.Filter.Invalidate()
				d.SettingsUI.editRow(navTopicWorktreeNodes)
			},
		}, func() {
			d.showSwitchEdit(&d.Prefs.HideWorktreeNodes, toggle.SwitchOptions{
				Label: liveText(navSettingsCopy, "WorktreeNodesTitle"),
			}, d.worktreesHidden, func() { d.SettingsUI.editRow(navTopicWorktreeNodes) })
		}).Disabled(d.worktreesHidden)
		d.bindSettingsRowFocus(r3, navTopicWorktreeNodes)

		sortKey := ui.NewSignal("")
		ui.Watch(func() string {
			d.Filter.Track()
			v := d.Prefs.EffectiveSort()
			if v == sidebar.WorkspaceSortManual {
				return sidebar.WorkspaceSortRecent
			}
			return v
		}, func(v, _ string) { sortKey.Set(v) })
		r4 := s.Row(settings.RowOptions{
			Title:         liveText(navSettingsCopy, "SortTitle"),
			Description:   liveText(navSettingsCopy, "SortDesc"),
			Leading:       renderSettingsRowIcon(icons.ArrowUpDown()),
			MinLabelWidth: 164,
			Modified: func() bool {
				d.Filter.Track()
				return d.Prefs.Sort == sidebar.WorkspaceSortName || d.Prefs.Sort == sidebar.WorkspaceSortStatus
			},
			OnReset: func() {
				d.Prefs.Sort = ""
				d.Filter.Invalidate()
				d.SettingsUI.editRow(navTopicSort)
			},
		}, func() {
			ui.Box().Style(style.Width(220), style.MaxWidth(style.Percent(100))).Children(func() {
				segmented.Segmented(sortKey, func() []segmented.SegmentOption { return navSortOptions(c.Locale()) }, segmented.Options{
					Label: liveText(navSettingsCopy, "SortTitle"), Size: button.Small, Block: true,
					OnChange: func(v string) {
						defer d.Filter.Invalidate()
						if v == sidebar.WorkspaceSortRecent {
							d.Prefs.Sort = ""
						} else {
							d.Prefs.Sort = v
						}
						d.SettingsUI.editRow(navTopicSort)
					},
				})
			})
		})
		d.bindSettingsRowFocus(r4, navTopicSort)
	}).Key("sec-hierarchy")
}

func renderNavBadgesSettingsSection(d *navWorkbenchDemo) {
	c := ui.Current()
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
		Title:         liveText(navSettingsCopy, "SecBadgesTitle"),
		Description:   liveText(navSettingsCopy, "SecBadgesDesc"),
		ModifiedCount: d.badgesModifiedCount,
		ResetLabel:    liveText(navSettingsCopy, "Reset"),
		OnReset: func() {
			d.resetBadges()
			d.SettingsUI.editRow(navTopicRuntimeTag)
		},
	}, func(s *settings.Scope) {
		r1 := s.Row(settings.RowOptions{
			Title:       liveText(navSettingsCopy, "WorkerBadgesTitle"),
			Description: liveText(navSettingsCopy, "WorkerBadgesDesc"),
			Leading:     renderSettingsRowIcon(icons.Network()),
			Modified:    func() bool { d.Filter.Track(); return !d.Prefs.ShowWorkerBadges() },
			OnReset: func() {
				d.Prefs.HideWorkerBadges = false
				d.Filter.Invalidate()
				d.SettingsUI.editRow(navTopicWorkerBadges)
			},
		}, func() {
			d.showSwitchEdit(&d.Prefs.HideWorkerBadges, toggle.SwitchOptions{
				Label: liveText(navSettingsCopy, "WorkerBadgesTitle"),
			}, nil, func() { d.SettingsUI.editRow(navTopicWorkerBadges) })
		})
		d.bindSettingsRowFocus(r1, navTopicWorkerBadges)

		r2 := s.Row(settings.RowOptions{
			Title:         liveText(navSettingsCopy, "RuntimeTagTitle"),
			Description:   liveText(navSettingsCopy, "RuntimeTagDesc"),
			Leading:       renderSettingsRowIcon(icons.Terminal()),
			MinLabelWidth: 164,
			Modified:      textDiffers(runtimeKey, "hover"),
			OnReset: func() {
				d.Prefs.HideRuntimeTag = false
				d.AlwaysShowRuntimeTag.Set(false)
				d.Filter.Invalidate()
				d.SettingsUI.editRow(navTopicRuntimeTag)
			},
		}, func() {
			ui.Box().Style(style.Width(220), style.MaxWidth(style.Percent(100))).Children(func() {
				segmented.Segmented(runtimeKey, func() []segmented.SegmentOption {
					locale := c.Locale()
					return []segmented.SegmentOption{
						{ID: "hover", Label: navSettingsCopy(locale, "RuntimeHover")},
						{ID: "always", Label: navSettingsCopy(locale, "RuntimeAlways")},
						{ID: "hidden", Label: navSettingsCopy(locale, "RuntimeHidden")},
					}
				}, segmented.Options{
					Label: liveText(navSettingsCopy, "RuntimeTagTitle"), Size: button.Small, Block: true,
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
						d.SettingsUI.editRow(navTopicRuntimeTag)
					},
				})
			})
		})
		d.bindSettingsRowFocus(r2, navTopicRuntimeTag)

		r3 := s.TintRow(&d.BadgeTintEdit, d.BadgeTint, settings.TintRowOptions{
			Title:       liveText(navSettingsCopy, "BadgeTintTitle"),
			Description: liveText(navSettingsCopy, "BadgeTintDesc"),
			Leading:     renderSettingsRowIcon(icons.Palette()),
			OnChange:    func() { d.SettingsUI.editRow(navTopicBadgeTint) },
			OnCommit:    func() { d.SettingsUI.editRow(navTopicBadgeTint) },
			OnReset:     func() { d.SettingsUI.editRow(navTopicBadgeTint) },
		})
		d.bindSettingsRowFocus(r3, navTopicBadgeTint)
	}).Key("sec-badges")
}

func renderNavDotSettingsSection(d *navWorkbenchDemo, compact bool) {
	c := ui.Current()
	settings.Section(settings.SectionOptions{
		Title:         liveText(navSettingsCopy, "SecDotsTitle"),
		Description:   liveText(navSettingsCopy, "SecDotsDesc"),
		ModifiedCount: d.dotsModifiedCount,
		ResetLabel:    liveText(navSettingsCopy, "Reset"),
		OnReset: func() {
			d.resetDots()
			if !compact {
				d.SettingsUI.editRow(navTopicDotSemantics)
			}
		},
	}, func(s *settings.Scope) {
		r1 := s.Row(settings.RowOptions{
			Title:         liveText(navSettingsCopy, "DotSemanticsTitle"),
			Description:   liveText(navSettingsCopy, "DotSemanticsDesc"),
			Leading:       renderSettingsRowIcon(icons.CircleDot()),
			MinLabelWidth: 164,
			Modified:      func() bool { return d.DotSemantics.Get() != "" && d.DotSemantics.Get() != "full" },
			OnReset: func() {
				d.DotSemantics.Set("full")
				if !compact {
					d.SettingsUI.editRow(navTopicDotSemantics)
				}
			},
		}, func() {
			ui.Box().Style(style.Width(220), style.MaxWidth(style.Percent(100))).Children(func() {
				segmented.Segmented(d.DotSemantics, func() []segmented.SegmentOption { return navDotSemanticsOptions(c.Locale()) }, segmented.Options{
					Label: liveText(navSettingsCopy, "DotSemanticsTitle"), Size: button.Small, Block: true,
					OnChange: func(string) {
						if !compact {
							d.SettingsUI.editRow(navTopicDotSemantics)
						}
					},
				})
			})
		})
		if !compact {
			d.bindSettingsRowFocus(r1, navTopicDotSemantics)
		}

		r2 := s.Row(settings.RowOptions{
			Title:         liveText(navSettingsCopy, "DotSaturationTitle"),
			Description:   liveText(navSettingsCopy, "DotSaturationDesc"),
			Leading:       renderSettingsRowIcon(icons.SlidersHorizontal()),
			MinLabelWidth: 164,
			Modified:      func() bool { return d.DotSaturation.Get() != "" && d.DotSaturation.Get() != "standard" },
			OnReset: func() {
				d.DotSaturation.Set("standard")
				if !compact {
					d.SettingsUI.editRow(navTopicDotSaturation)
				}
			},
		}, func() {
			ui.Box().Style(style.Width(220), style.MaxWidth(style.Percent(100))).Children(func() {
				segmented.Segmented(d.DotSaturation, func() []segmented.SegmentOption { return navDotSaturationOptions(c.Locale()) }, segmented.Options{
					Label: liveText(navSettingsCopy, "DotSaturationTitle"), Size: button.Small, Block: true,
					OnChange: func(string) {
						if !compact {
							d.SettingsUI.editRow(navTopicDotSaturation)
						}
					},
				})
			})
		})
		if !compact {
			d.bindSettingsRowFocus(r2, navTopicDotSaturation)
		}
	}).Key("sec-dots")
}

func renderNavHoverSettingsSection(d *navWorkbenchDemo) {
	c := ui.Current()
	settings.Section(settings.SectionOptions{
		Title:         liveText(navSettingsCopy, "SecHoverTitle"),
		Description:   liveText(navSettingsCopy, "SecHoverDesc"),
		ModifiedCount: d.hoverModifiedCount,
		ResetLabel:    liveText(navSettingsCopy, "Reset"),
		OnReset: func() {
			d.resetHover()
			d.SettingsUI.editRow(navTopicHoverEnabled)
		},
	}, func(s *settings.Scope) {
		r1 := s.Row(settings.RowOptions{
			Title:       liveText(navSettingsCopy, "HoverEnabledTitle"),
			Description: liveText(navSettingsCopy, "HoverEnabledDesc"),
			Leading:     renderSettingsRowIcon(icons.Sparkles()),
			Modified:    d.hoverDisabled,
			OnReset: func() {
				d.Prefs.DisableHoverCard = false
				d.Filter.Invalidate()
				d.SettingsUI.editRow(navTopicHoverEnabled)
			},
		}, func() {
			d.showSwitchEdit(&d.Prefs.DisableHoverCard, toggle.SwitchOptions{
				Label: liveText(navSettingsCopy, "HoverEnabledTitle"),
			}, nil, func() { d.SettingsUI.editRow(navTopicHoverEnabled) })
		})
		d.bindSettingsRowFocus(r1, navTopicHoverEnabled)

		r2 := s.Row(settings.RowOptions{
			Title:         liveText(navHoverCopy, "WarmLabel"),
			Description:   liveText(navSettingsCopy, "HoverWarmDesc"),
			Leading:       renderSettingsRowIcon(icons.Clock()),
			MinLabelWidth: 164,
			Modified:      func() bool { return d.HoverWarmMode.Get() != "" && d.HoverWarmMode.Get() != "calm" },
			OnReset: func() {
				d.HoverWarmMode.Set("calm")
				d.SettingsUI.editRow(navTopicHoverWarm)
			},
		}, func() {
			ui.Box().Style(style.Width(212), style.MaxWidth(style.Percent(100))).Children(func() {
				segmented.Segmented(d.HoverWarmMode, func() []segmented.SegmentOption {
					locale := c.Locale()
					return []segmented.SegmentOption{
						{ID: "calm", Label: navHoverCopy(locale, "WarmCalm")},
						{ID: "instant", Label: navHoverCopy(locale, "WarmInstant")},
					}
				}, segmented.Options{
					Label: liveText(navHoverCopy, "WarmLabel"), Size: button.Small, Block: true,
					OnChange: func(string) { d.SettingsUI.editRow(navTopicHoverWarm) },
				}).Disabled(d.hoverDisabled)
			})
		}).Disabled(d.hoverDisabled)
		d.bindSettingsRowFocus(r2, navTopicHoverWarm)

		r3 := s.StackedRow(settings.StackedRowOptions{
			Title:       liveText(navHoverCopy, "FieldOrderTitle"),
			Description: liveText(navSettingsCopy, "HoverFieldsDesc"),
			Leading:     renderSettingsRowIcon(icons.ListOrdered()),
			Modified:    func() bool { return !d.hoverFieldsDefault() },
			OnReset: func() {
				d.HoverFieldOrder.Cancel()
				d.HoverFields.Set(new(defaultSessionHoverFields()))
				d.SettingsUI.editRow(navTopicHoverFields)
			},
		}, func() {
			renderNavFieldOrderWith(&d.HoverFieldOrder, d.HoverFields, d.Reduced, d.hoverDisabled, func(id string) {
				d.SettingsUI.editRow(navTopicHoverFields)
				d.SettingsUI.editedField.Set(id)
			})
		}).Disabled(d.hoverDisabled)
		d.bindSettingsRowFocus(r3, navTopicHoverFields)
	}).Key("sec-hover")
}

func renderNavSpotlightSettingsSection(d *navWorkbenchDemo) {
	c := ui.Current()
	settings.Section(settings.SectionOptions{
		Title:         liveText(navSettingsCopy, "SecSpotlightTitle"),
		Description:   liveText(navSettingsCopy, "SecSpotlightDesc"),
		ModifiedCount: d.spotlightModifiedCount,
		ResetLabel:    liveText(navSettingsCopy, "Reset"),
		OnReset: func() {
			d.resetSpotlight()
			d.SettingsUI.editRow(navTopicJumpEnabled)
		},
	}, func(s *settings.Scope) {
		r1 := s.Row(settings.RowOptions{
			Title: liveText(navSettingsCopy, "JumpTitle"),
			Description: func() string {
				return galleryText(c.Locale(), "projectNavSettingsJumpDesc", map[string]any{"mod": d.jumpModifierLabel()})
			},
			Leading:  renderSettingsRowIcon(icons.Hash()),
			Modified: inverted(d.JumpEnabled),
			OnReset: func() {
				d.JumpEnabled.Set(true)
				d.SettingsUI.editRow(navTopicJumpEnabled)
			},
		}, func() {
			galleryWithReduced(d.Reduced, func() {
				toggle.Switch(d.JumpEnabled, toggle.SwitchOptions{
					Label: liveText(navSettingsCopy, "JumpTitle"),
				}).OnChange(func() {
					if !d.JumpEnabled.Peek() {
						d.JumpSimulated.Set(false)
					}
					d.SettingsUI.editRow(navTopicJumpEnabled)
				})
			})
		})
		d.bindSettingsRowFocus(r1, navTopicJumpEnabled)

		r2 := s.Row(settings.RowOptions{
			Title:         liveText(navSettingsCopy, "JumpModTitle"),
			Description:   liveText(navSettingsCopy, "JumpModDesc"),
			Leading:       renderSettingsRowIcon(icons.Keyboard()),
			MinLabelWidth: 164,
			Modified:      func() bool { return d.JumpModifier.Get() != "" && d.JumpModifier.Get() != "alt" },
			OnReset: func() {
				d.JumpModifier.Set("alt")
				d.SettingsUI.editRow(navTopicJumpModifier)
			},
		}, func() {
			ui.Box().Style(style.Width(220), style.MaxWidth(style.Percent(100))).Children(func() {
				segmented.Segmented(d.JumpModifier, []segmented.SegmentOption{
					{ID: "alt", Label: "Alt"},
					{ID: "ctrl", Label: "Ctrl"},
					{ID: "ctrl-alt", Label: "Ctrl+Alt"},
				}, segmented.Options{
					Label: liveText(navSettingsCopy, "JumpModTitle"), Size: button.Small, Block: true,
					OnChange: func(string) { d.SettingsUI.editRow(navTopicJumpModifier) },
				}).Disabled(inverted(d.JumpEnabled))
			})
		}).Disabled(inverted(d.JumpEnabled))
		d.bindSettingsRowFocus(r2, navTopicJumpModifier)

		r3 := s.Row(settings.RowOptions{
			Title: liveText(navSettingsCopy, "WorktreePeekTitle"),
			Description: func() string {
				return galleryText(c.Locale(), "projectNavSettingsWorktreePeekDesc", map[string]any{"mod": d.worktreePeekModifierLabel()})
			},
			Leading:  renderSettingsRowIcon(icons.Eye()),
			Modified: inverted(d.WorktreePeekEnabled),
			OnReset: func() {
				d.WorktreePeekEnabled.Set(true)
				d.SettingsUI.editRow(navTopicWorktreePeekEnabled)
			},
		}, func() {
			galleryWithReduced(d.Reduced, func() {
				toggle.Switch(d.WorktreePeekEnabled, toggle.SwitchOptions{
					Label: liveText(navSettingsCopy, "WorktreePeekTitle"),
				}).Disabled(d.worktreesHidden).OnChange(func() {
					if !d.WorktreePeekEnabled.Peek() {
						d.WorktreePeekSimulated.Set(false)
					}
					d.SettingsUI.editRow(navTopicWorktreePeekEnabled)
				})
			})
		}).Disabled(d.worktreesHidden)
		d.bindSettingsRowFocus(r3, navTopicWorktreePeekEnabled)

		r4 := s.Row(settings.RowOptions{
			Title:         liveText(navSettingsCopy, "WorktreePeekModTitle"),
			Description:   liveText(navSettingsCopy, "WorktreePeekModDesc"),
			Leading:       renderSettingsRowIcon(icons.Keyboard()),
			MinLabelWidth: 164,
			Modified:      func() bool { return d.WorktreePeekModifier.Get() != "" && d.WorktreePeekModifier.Get() != "alt-shift" },
			OnReset: func() {
				d.WorktreePeekModifier.Set("alt-shift")
				d.SettingsUI.editRow(navTopicWorktreePeekModifier)
			},
		}, func() {
			ui.Box().Style(style.Width(212), style.MaxWidth(style.Percent(100))).Children(func() {
				segmented.Segmented(d.WorktreePeekModifier, []segmented.SegmentOption{
					{ID: "alt-shift", Label: "Alt+Shift"},
					{ID: "ctrl-shift", Label: "Ctrl+Shift"},
				}, segmented.Options{
					Label: liveText(navSettingsCopy, "WorktreePeekModTitle"), Size: button.Small, Block: true,
					OnChange: func(string) { d.SettingsUI.editRow(navTopicWorktreePeekModifier) },
				}).Disabled(func() bool { return !d.WorktreePeekEnabled.Get() || d.worktreesHidden() })
			})
		}).Disabled(func() bool { return !d.WorktreePeekEnabled.Get() || d.worktreesHidden() })
		d.bindSettingsRowFocus(r4, navTopicWorktreePeekModifier)
	}).Key("sec-spotlight")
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
			ID:            "overview",
			Title:         navSettingsCopy(s.locale, "SectionOverviewTitle"),
			HeadingInBody: true,
			DirectStage:   true,
			Preview: func(width float32) {
				renderNavSettingsOverviewAt(d, openWB, false, width)
			},
		}},
		Code: compiledExample("ProjectNavigation-05"),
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
		sections:    func(s *State) documentDetail { return s.projectNavigationSettingsSections() },
	}
}
