package gallery

import (
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/divider"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/icons/brands"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/segmented"
	"github.com/mira-lake/mila-ui/ui/shortcut"
	"github.com/mira-lake/mila-ui/ui/tag"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/session"
	"github.com/mira-lake/mila-ui/x/sidebar"
)

func navSettingsLensOptions(locale string) []segmented.SegmentOption {
	return []segmented.SegmentOption{
		{ID: "hierarchy", Label: navSettingsCopy(locale, "LensHierarchy")},
		{ID: "badges", Label: navSettingsCopy(locale, "LensBadges")},
		{ID: "dots", Label: navSettingsCopy(locale, "LensDots")},
		{ID: "hover", Label: navSettingsCopy(locale, "LensHover")},
		{ID: "spotlight", Label: navSettingsCopy(locale, "LensSpotlight")},
	}
}

func renderNavSettingsLensBar(d *navWorkbenchDemo) {
	c := ui.Current()
	segmented.Segmented(d.SettingsUI.lensGroup, func() []segmented.SegmentOption { return navSettingsLensOptions(c.Locale()) }, segmented.Options{
		Label: liveText(navSettingsCopy, "LensLabel"),
		Size:  button.Small,
		Block: true,
		OnChange: func(id string) {
			d.SettingsUI.selectLens(id)
		},
	}).Key("preview-lens-bar")
}

func renderNavSettingsSpecimenBody(d *navWorkbenchDemo, height style.Attr) {
	card := ui.Column().Key("specimen-card").Style(
		style.Width(style.Fill), style.MinWidth(0), style.NoShrink(true),
		style.Padding(8, 10), style.Gap(6),
		theme.Style(func(tok *theme.Tokens) style.Attr {
			return style.Of(
				style.Radius(tok.Radius.Control),
				style.Background(tok.Surface.Inset),
				style.BorderWidth(theme.BorderWidthBase),
				style.BorderColor(tok.Border.Hairline),
			)
		}),
	)
	card.Style(height).Children(func() {
		renderNavSettingsLensBar(d)
		ui.ScrollView().Key("specimen-scroll").TrackScroll(d.SettingsUI.specimenScroll).Style(
			style.Width(style.Fill), style.MinWidth(0), style.Grow(1), style.MinHeight(0),
		).Children(func() {
			ui.DynamicOn(d.SettingsUI.lensGroup.Get, func(group string) {
				d.SettingsUI.specimenScroll.ScrollTo(0, 0)
				switch group {
				case "hierarchy":
					renderNavSpecimenHierarchy(d)
				case "badges":
					renderNavSpecimenBadges(d)
				case "hover":
					renderNavSpecimenHoverCard(d)
				case "spotlight":
					renderNavSpecimenSpotlight(d)
				default:
					renderNavSpecimenDots(d)
				}
			})
		})
	})
}

func renderNavSpecimenDots(d *navWorkbenchDemo) {
	renderNavDotSampleGrid(d, false)
}

func renderNavSpecimenHierarchy(d *navWorkbenchDemo) {
	c := ui.Current()
	tokens := theme.TokensOf()
	dotKey := func() uint64 {
		return uint64(d.dotSemantics())<<2 | uint64(d.dotSaturation())
	}
	renderLiveRunningDot := func() {
		ui.DynamicOn(dotKey, func(k uint64) {
			session.StatusDot(func() session.Tone { return session.Running }, session.StatusOptions{
				Unread:      prop.True,
				QueuePaused: prop.True,
				Semantics:   session.DotSemantics(k >> 2),
				Saturation:  session.DotSaturation(k & 3),
			})
		})
	}
	galleryWithReduced(d.Reduced, func() {
		ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(6)).Children(func() {
			ui.Show(func() bool { d.Filter.Track(); return d.Prefs.ShowWorktrees() }, func() {
				ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(2)).Children(func() {
					ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Height(26), style.Padding(0, 6), style.Align(style.Center), style.Gap(6)).Children(func() {
						ui.Icon(icons.ChevronDown()).Style(style.Width(12), style.Height(12), style.NoShrink(true), paintutil.MutedText(tokens)).AccessHidden(true)
						ui.Show(func() bool { d.Filter.Track(); return d.Prefs.ShowWorktreeNodes() }, func() {
							ui.Text("desk").Key("specimen-wt-node").Style(
								style.Width(38), style.NoShrink(true), style.SingleLine(true), style.Ellipsis("…"),
								theme.Style(func(t *theme.Tokens) style.Attr {
									return style.Of(style.Font(t.Typography.MonoFont), style.FontSize(t.Typography.Micro), style.TextColor(t.Text.Muted))
								}),
							)
						})
						ui.Icon(icons.GitBranch()).Style(style.Width(12), style.Height(12), style.NoShrink(true), paintutil.MutedText(tokens)).AccessHidden(true)
						ui.Text("feat/session-nav").Style(
							style.Grow(1), style.MinWidth(0), style.SingleLine(true), style.Ellipsis("…"),
							theme.Style(func(t *theme.Tokens) style.Attr {
								return style.Of(style.Font(t.Typography.MonoFont), style.FontSize(t.Typography.Caption), style.TextColor(t.Text.Secondary))
							}),
						)
						session.ShellBadge(1, session.ShellBadgeOptions{Max: 9})
					})
					ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Stretch), style.PaddingStart(12)).Children(func() {
						ui.Box().Key("specimen-guide-line").Style(
							style.Width(1), style.NoShrink(true), style.Margin(0, 10, 0, 0),
							theme.Style(func(t *theme.Tokens) style.Attr {
								d.Filter.Track()
								if !d.Prefs.ShowWorktreeGuides() {
									return style.Background(style.Transparent)
								}
								return style.Background(t.Border.Separator)
							}),
						).AccessHidden(true)
						ui.Row().Style(style.Grow(1), style.MinWidth(0), style.Height(28), style.Align(style.Center), style.Gap(6)).Children(func() {
							ui.Icon(brands.OpenAI()).Style(style.Width(theme.IconSmall), style.Height(theme.IconSmall), style.NoShrink(true), style.TextColor(theme.Color(func(t *theme.Tokens) style.Color {
								return session.UnreadInk(t, d.dotSaturation())
							}))).AccessHidden(true)
							ui.Text(liveText(navWorkbenchCopy, "SessRouting")).Style(
								style.Grow(1), style.MinWidth(0), style.SingleLine(true), style.Ellipsis("…"),
								paintutil.CaptionSize(tokens), paintutil.PrimaryText(tokens),
							)
							renderLiveRunningDot()
						})
					})
				})
			}, func() {
				ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(4)).Children(func() {
					ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Height(28), style.Padding(0, 6), style.Align(style.Center), style.Gap(6)).Children(func() {
						ui.Icon(brands.OpenAI()).Style(style.Width(theme.IconSmall), style.Height(theme.IconSmall), style.NoShrink(true), style.TextColor(theme.Color(func(t *theme.Tokens) style.Color {
							return session.UnreadInk(t, d.dotSaturation())
						}))).AccessHidden(true)
						session.WorktreeBadge("feat/session-nav", session.WorktreeOptions{})
						ui.Text(liveText(navWorkbenchCopy, "SessRouting")).Style(
							style.Grow(1), style.MinWidth(0), style.SingleLine(true), style.Ellipsis("…"),
							paintutil.CaptionSize(tokens), paintutil.PrimaryText(tokens),
						)
						renderLiveRunningDot()
					})
					ui.Text(liveText(navSettingsCopy, "SpecimenFlattenedNote")).Style(
						style.Padding(0, 6), paintutil.MicroSize(tokens), paintutil.TertiaryText(tokens),
					)
				})
			})

			divider.Divider(divider.Options{Hairline: true, Decorative: true})
			ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Center), style.Gap(6)).Children(func() {
				ui.Text(liveText(navSettingsCopy, "SpecimenSortOrder")).Style(style.NoShrink(true), paintutil.MicroSize(tokens), paintutil.MutedText(tokens))
				ui.Text(func() string { return d.currentSortPreviewOrder(c.Locale()) }).TooltipTruncated().Style(
					style.Grow(1), style.MinWidth(0), style.SingleLine(true), style.Ellipsis("…"),
					paintutil.MicroSize(tokens), paintutil.SecondaryText(tokens),
				)
			})
		})
	}, style.Width(style.Fill), style.MinWidth(0))
}

func (d *navWorkbenchDemo) currentSortPreviewOrder(locale string) string {
	d.Filter.Track()
	projects, _ := d.Filter.FilterProjects(d.Projects, d.Prefs)
	titles := make([]string, 0, 3)
	for _, p := range projects {
		for _, w := range p.Worktrees {
			for _, s := range w.Sessions {
				titles = append(titles, s.Title)
				if len(titles) == 3 {
					return strings.Join(titles, " → ")
				}
			}
		}
		for _, s := range p.Sessions {
			titles = append(titles, s.Title)
			if len(titles) == 3 {
				return strings.Join(titles, " → ")
			}
		}
	}
	if len(titles) == 0 {
		return navWorkbenchCopy(locale, "SortRecent")
	}
	return strings.Join(titles, " → ")
}

func renderNavSpecimenBadges(d *navWorkbenchDemo) {
	tokens := theme.TokensOf()
	liveTint := func() theme.Tint {
		return d.BadgeTintEdit.PreviewTint(d.BadgeTint.Get())
	}
	showWorkers := func() bool {
		d.Filter.Track()
		return d.Prefs.ShowWorkerBadges()
	}
	dotKey := func() uint64 {
		return uint64(d.dotSemantics())<<2 | uint64(d.dotSaturation())
	}
	renderSampleRow := func(labelKey string, hovered bool) {
		ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Center), style.Justify(style.SpaceBetween), style.Gap(8)).Children(func() {
			ui.Text(liveText(navSettingsCopy, labelKey)).Style(style.NoShrink(true), paintutil.MicroSize(tokens), paintutil.MutedText(tokens))
			ui.Row().Style(style.NoShrink(true), style.Align(style.Center), style.Gap(6)).Children(func() {
				ui.Show(func() bool {
					mode := d.runtimeTagMode()
					if mode == sidebar.RuntimeTagHidden {
						return false
					}
					return mode == sidebar.RuntimeTagAlways || hovered
				}, func() {
					session.RuntimeTag(func() session.RuntimeKind { return session.RuntimeAgent }, session.RuntimeOptions{
						Tint: liveTint,
					})
				})
				ui.Show(showWorkers, func() {
					session.WorkerBadge(3, session.WorkerBadgeOptions{
						Tone: func() session.WorkerBadgeTone { return session.WorkerActive },
						Max:  9,
						Tint: liveTint,
					})
				})
				ui.DynamicOn(dotKey, func(k uint64) {
					session.StatusDot(func() session.Tone { return session.Running }, session.StatusOptions{
						Unread:           prop.True,
						QueuePaused:      prop.True,
						ReservePauseSlot: true,
						Semantics:        session.DotSemantics(k >> 2),
						Saturation:       session.DotSaturation(k & 3),
					})
				})
			})
		})
	}
	galleryWithReduced(d.Reduced, func() {
		ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(8)).Children(func() {
			renderSampleRow("SpecimenResting", false)
			renderSampleRow("SpecimenHovered", true)
			divider.Divider(divider.Options{Hairline: true, Decorative: true})
			ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Center), style.Justify(style.SpaceBetween), style.Gap(8)).Children(func() {
				ui.Text(liveText(navSettingsCopy, "SpecimenWorktreeRollup")).Style(style.NoShrink(true), paintutil.MicroSize(tokens), paintutil.MutedText(tokens))
				ui.Row().Style(style.NoShrink(true), style.Align(style.Center), style.Gap(6)).Children(func() {
					session.ShellBadge(1, session.ShellBadgeOptions{Max: 9})
					ui.Show(showWorkers, func() {
						session.WorkerBadge(3, session.WorkerBadgeOptions{
							Tone: func() session.WorkerBadgeTone { return session.WorkerActive },
							Max:  9,
							Tint: liveTint,
						})
					})
					session.RunningBadge(1, session.RunningBadgeOptions{
						Max:  9,
						Tint: liveTint,
					})
				})
			})
		})
	}, style.Width(style.Fill), style.MinWidth(0))
}

func (d *navWorkbenchDemo) hoverSpecimenData() (sidebar.WorkspaceSession, string, *navWorkbenchSessionMeta) {
	d.Filter.Track()
	var first sidebar.WorkspaceSession
	var parent *sidebar.WorkspaceWorktree
	for pi := range d.Projects {
		p := &d.Projects[pi]
		for wi := range p.Worktrees {
			w := &p.Worktrees[wi]
			for _, sess := range w.Sessions {
				if sess.Exiting {
					continue
				}
				if sess.ID == "wb-sess-routing" {
					return sess, w.Branch, d.ensureSessionMeta(sess, w)
				}
				if first.ID == "" {
					first, parent = sess, w
				}
			}
		}
		if first.ID == "" {
			for _, sess := range p.Sessions {
				if !sess.Exiting {
					first = sess
					break
				}
			}
		}
	}
	if first.ID == "" {
		return first, "", nil
	}
	var branch string
	if parent != nil {
		branch = parent.Branch
	}
	return first, branch, d.ensureSessionMeta(first, parent)
}

func renderNavSpecimenHoverCard(d *navWorkbenchDemo) {
	c := ui.Current()
	tokens := theme.TokensOf()
	galleryWithReduced(d.Reduced, func() {
		ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(6)).Children(func() {
			ui.Row().Style(style.Width(style.Fill), style.MinWidth(0), style.Align(style.Center), style.Justify(style.SpaceBetween), style.Gap(6)).Children(func() {
				timing := func() string {
					locale := c.Locale()
					if d.hoverDisabled() {
						return navSettingsCopy(locale, "SpecimenHoverDisabled")
					}
					warm := navHoverCopy(locale, "WarmCalm")
					if d.HoverWarmMode.Get() == "instant" {
						warm = navHoverCopy(locale, "WarmInstant")
					}
					return galleryText(locale, "projectNavSettingsSpecimenHoverTiming", map[string]any{"warm": warm})
				}
				ui.Text(timing).TooltipTruncated().Style(paintutil.MicroSize(tokens), paintutil.TertiaryText(tokens), style.SingleLine(true), style.Ellipsis("…"))
			})
			type hoverSnap struct {
				locale     string
				sess       sidebar.WorkspaceSession
				branch     string
				meta       *navWorkbenchSessionMeta
				fields     navFieldSet
				semantics  session.DotSemantics
				saturation session.DotSaturation
				disabled   bool
			}
			ui.Column().Key("specimen-hover-card-frame").Disabled(d.hoverDisabled).Style(
				style.Width(style.Fill), style.MinWidth(0), style.Padding(10, 12),
				theme.Style(func(t *theme.Tokens) style.Attr {
					bg := t.Surface.Base
					if t.Mode == theme.AppearanceBlack {
						bg = t.Surface.Canvas
					}
					return style.Of(
						style.Background(bg),
						style.Radius(t.Radius.Control),
						style.BorderWidth(theme.BorderWidthBase),
						style.BorderColor(t.Border.Subtle),
					)
				}),
			).Children(func() {
				ui.DynamicOn(func() hoverSnap {
					sess, branch, meta := d.hoverSpecimenData()
					return hoverSnap{
						locale: c.Locale(),
						sess:   sess, branch: branch, meta: meta,
						fields:     *d.HoverFields.Get(),
						semantics:  d.dotSemantics(),
						saturation: d.dotSaturation(),
						disabled:   d.hoverDisabled(),
					}
				}, func(snap hoverSnap) {
					sess, branch, meta := snap.sess, snap.branch, snap.meta
					if meta == nil {
						ui.Text(navSettingsCopy(snap.locale, "SpecimenNoSession")).Style(paintutil.SecondaryText(tokens))
						return
					}
					dot := sess.Status
					dot.Semantics = snap.semantics
					dot.Saturation = snap.saturation
					sidebar.SessionHoverCardContent(sidebar.SessionHoverCardOptions{
						ID:             "preview-" + sess.ID,
						Title:          prop.Str(sess.Title),
						Program:        prop.Str(meta.Program),
						ProgramIcon:    func() *ui.SVG { return sess.ProviderIcon },
						Runtime:        func() session.RuntimeKind { return sess.Runtime },
						Status:         func() sidebar.SessionStatus { return dot },
						WorktreeBranch: prop.Str(branch),
						Fields: func() []sidebar.SessionHoverField {
							return buildSessionHoverFields(snap.locale, snap.fields, meta.Values)
						},
						Workers:       func() []sidebar.SessionHoverWorker { return meta.Workers },
						ActiveWorkers: func() int { return sess.ActiveWorkers },
						FamilyWorkers: func() int { return meta.FamilyWorkers },
					})
				})
			})
		})
	}, style.Width(style.Fill), style.MinWidth(0))
}

func renderNavSpecimenSpotlight(d *navWorkbenchDemo) {
	c := ui.Current()
	tokens := theme.TokensOf()
	renderKeyRow := func(key string, modLabel func() string, suffix string, actionText func() string, active, enabled func() bool, stateText func() string) {
		ui.Row().Key(key).Style(
			style.Width(style.Fill), style.MinWidth(0), style.Wrap(true),
			style.Padding(5, 8), style.Gap(8), style.Align(style.Center), style.Justify(style.SpaceBetween),
			theme.Style(func(t *theme.Tokens) style.Attr {
				bg := style.Transparent
				border := t.Border.Hairline
				if active() {
					bg = t.Selection.Surface
					border = t.Selection.Border
				}
				return style.Of(style.Background(bg), style.Radius(t.Radius.Small), style.BorderWidth(theme.BorderWidthBase), style.BorderColor(border))
			}),
		).Children(func() {
			ui.Row().Style(style.NoShrink(true), style.Align(style.Center), style.Gap(4)).Children(func() {
				ui.DynamicOn(modLabel, func(joined string) {
					caps := strings.Split(joined, "+")
					for i, capText := range caps {
						if i > 0 {
							ui.Text("+").AccessHidden(true).Style(paintutil.MicroSize(tokens), paintutil.MutedText(tokens))
						}
						shortcut.Kbd(capText, shortcut.KbdOptions{
							Size:    shortcut.CapSmall,
							Pressed: func() bool { return active() && enabled() },
							Muted:   func() bool { return !enabled() },
						})
					}
					if suffix != "" {
						ui.Text("+").AccessHidden(true).Style(paintutil.MicroSize(tokens), paintutil.MutedText(tokens))
						shortcut.Kbd(suffix, shortcut.KbdOptions{
							Size:    shortcut.CapSmall,
							Pressed: func() bool { return active() && enabled() },
							Muted:   func() bool { return !enabled() },
						})
					}
				})
			})
			ui.Row().Style(style.Grow(1), style.MinWidth(0), style.Align(style.Center), style.Justify(style.End), style.Gap(6)).Children(func() {
				ui.Text(actionText).TooltipTruncated().Style(
					style.MinWidth(0), style.SingleLine(true), style.Ellipsis("…"),
					paintutil.MicroSize(tokens),
					style.TextColor(theme.Color(func(t *theme.Tokens) style.Color {
						if !enabled() {
							return t.Disabled.Text
						}
						return t.Text.Secondary
					})),
				)
				tag.Tag(stateText, tag.Options{
					Size: tag.Micro,
					Pill: true,
					Tone: func() tag.Tone {
						if enabled() {
							return tag.Processing
						}
						return tag.Neutral
					},
				}).Style(style.NoShrink(true))
			})
		})
	}

	jumpFocused := func() bool { return d.jumpSimulationActive() || d.extraJumpPreviewActive() }
	peekFocused := func() bool { return d.peekSimulationActive() || d.extraPeekPreviewActive() }

	ui.Column().Style(style.Width(style.Fill), style.MinWidth(0), style.Gap(6)).Children(func() {
		renderKeyRow(
			"specimen-jump",
			d.jumpModifierLabel,
			"1–9",
			liveText(navSettingsCopy, "SpecimenJumpAction"),
			jumpFocused,
			d.JumpEnabled.Get,
			func() string {
				if d.JumpEnabled.Get() {
					return navSettingsCopy(c.Locale(), "StateOn")
				}
				return navSettingsCopy(c.Locale(), "StateOff")
			},
		)
		renderKeyRow(
			"specimen-peek",
			d.worktreePeekModifierLabel,
			"",
			liveText(navSettingsCopy, "SpecimenPeekAction"),
			peekFocused,
			d.peekEnabled,
			func() string {
				if d.worktreesHidden() {
					return navSettingsCopy(c.Locale(), "StateNeedsWorktrees")
				}
				if d.WorktreePeekEnabled.Get() {
					return navSettingsCopy(c.Locale(), "StateOn")
				}
				return navSettingsCopy(c.Locale(), "StateOff")
			},
		)
	})
}
