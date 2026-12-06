package threadpanel

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/descriptions"
	"github.com/mira-lake/mila-ui/ui/diffviewer"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/list"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/motion"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/textarea"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/timer"
)

const (
	gitMasterPaneWidth           float32 = 280
	gitSelectMinimalLeadingInset float32 = -8
	gitRelativeTimeInset         float32 = 5
	gitEmptyStateMinHeight       float32 = 120
	gitCommitPreviewThreshold            = 6
	gitCommitPreviewLimit                = 5
	gitMinLabelWidth             float32 = 64
	gitCommitMinLines                    = 2
	gitCommitMaxLines                    = 4
	gitDiffStatsGap              float32 = 4
	gitShortSHALength                    = 7
)

// GitPanel renders a reusable desktop Git inspector panel composed from Mila UI
// controls. When o.Width is below WideSplitThreshold it presents a single-column
// view with commit detail drill-down; at or above WideSplitThreshold it switches
// to a side-by-side master-detail layout.
//
// Supply a retained, non-nil state per mounted instance and window; GitPanel
// panics if state is nil. It performs no Git, filesystem, or network I/O and
// emits all user intents through o's callbacks.
func GitPanel(c *ui.Context, state *GitState, data GitData, o GitOptions) ui.Element {
	if state == nil {
		panic("threadpanel: a retained GitState is required")
	}
	tok := theme.TokensOf(c)
	seam := seamColor(tok)
	label := o.Label
	if label == "" {
		label = panelText(c, "threadPanelGitTitle", nil)
	}
	reduced := motion.Reduced(c, o.ReduceMotion)
	wide := !math.IsNaN(float64(o.Width)) && !math.IsInf(float64(o.Width), 0) && o.Width >= WideSplitThreshold
	selected, hasSelected := findGitCommit(data.Commits, state.SelectedSHA)

	if wide {
		rtl := c.Direction() == ui.RightToLeft
		return ui.Row(c).Fill().MinWidth(0).MinHeight(0).
			Role(ui.RoleGroup).Label(label).Children(func() {
			master := ui.Column(c.Key("git-master")).
				Width(gitMasterPaneWidth).Shrink(0).FillHeight().MinHeight(0).
				BorderColor(seam)
			if rtl {
				master.BorderWidth(0, 0, 0, theme.BorderWidthBase)
			} else {
				master.BorderWidth(0, theme.BorderWidthBase, 0, 0)
			}
			master.Children(func() {
				renderGitMasterScroll(c, state, data, o, wide, reduced)
			})
			ui.Column(c.Key("git-detail")).Grow(1).MinWidth(0).FillHeight().MinHeight(0).Children(func() {
				if hasSelected {
					renderGitCommitDetailScroll(c, &state.DetailScroll, selected, data.Now, o, reduced, true)
				} else {
					renderEmptyPanelState(
						c,
						icons.GitCommitHorizontal(),
						panelText(c, "threadPanelGitCommitDetail", nil),
						panelText(c, "threadPanelGitSelectCommit", nil),
					)
				}
			})
		})
	}

	return ui.Column(c).Fill().MinWidth(0).MinHeight(0).
		Role(ui.RoleGroup).Label(label).Children(func() {
		if state.DetailOpen && hasSelected {
			state.menuOpen = false
			renderDrillBackBar(
				c,
				panelText(c, "threadPanelGitCommitDetail", nil),
				func() { state.DetailOpen = false },
				nil,
				reduced,
			)
			renderGitCommitDetailScroll(c, &state.DetailScroll, selected, data.Now, o, reduced, false)
			return
		}
		renderGitMasterScroll(c, state, data, o, wide, reduced)
	})
}

func renderGitMasterScroll(c *ui.Context, state *GitState, data GitData, o GitOptions, wide, reduced bool) {
	menuActions := filterGitMenuActions(data.MenuActions, data.PrimaryAction.ID)
	showActions := data.ShowCommitBox || data.PrimaryAction.Label != "" || len(menuActions) > 0
	if !showActions || len(menuActions) == 0 {
		state.menuOpen = false
	}
	showChanges := data.ChangedCount > 0 && o.OnOpenChanges != nil

	ui.Scroll(c.Key("master-scroll")).TrackScroll(&state.Scroll).Fill().MinWidth(0).MinHeight(0).Children(func() {
		ui.Column(c).FillWidth().MinWidth(0).Padding(0, 0, theme.SpaceControl).Children(func() {
			renderGitSummary(c, state, data, o, reduced)
			if showActions {
				renderGitActions(c, state, data, menuActions, o, reduced)
			}
			if showChanges {
				renderGitChangesBridge(c, data, o)
			}
			renderGitCommits(c, state, data, o, wide, reduced)
		})
	})
}

func renderGitSummary(c *ui.Context, state *GitState, data GitData, o GitOptions, reduced bool) {
	tok := theme.TokensOf(c)
	seam := seamColor(tok)
	monoFont := tok.Typography.MonoFont
	labelSize := tok.Typography.Label
	captionSize := tok.Typography.Caption
	primaryInk := tok.Text.Primary
	mutedInk := tok.Text.Muted
	warnInk := tok.Status.Warning.Text
	if data.SyncState == GitSyncConflict {
		warnInk = tok.Status.Danger.Text
	}

	branchLabel := panelText(c, "threadPanelGitBranch", nil)
	baseLabel := panelText(c, "threadPanelGitBase", nil)
	syncLabel := panelText(c, "threadPanelGitSync", nil)

	var choices []picker.SelectOption
	if !data.OnDefaultBranch && len(data.BaseOptions) > 0 {
		choices = make([]picker.SelectOption, 0, len(data.BaseOptions))
		for _, opt := range data.BaseOptions {
			if opt.ID == "" {
				continue
			}
			choiceLabel := opt.Label
			if choiceLabel == "" {
				choiceLabel = opt.ID
			}
			choices = append(choices, picker.SelectOption{
				ID:       opt.ID,
				Label:    choiceLabel,
				Group:    opt.Group,
				Meta:     opt.Meta,
				Disabled: opt.Disabled,
			})
		}
	}
	showBase := len(choices) > 0
	labels := []string{branchLabel, syncLabel}
	if showBase {
		labels = append(labels, baseLabel)
	}
	labelWidth := measureDescriptionLabelWidth(c, tok, labels)

	items := make([]descriptions.DescriptionItem, 0, 3)
	items = append(items, descriptions.DescriptionItem{
		ID:         "branch",
		Label:      branchLabel,
		SingleLine: true,
		Content: func() {
			if data.Branch == "" {
				ui.Text(c, "—").FontSize(labelSize).LineHeight(theme.LineHeightCompact).TextColor(mutedInk)
				return
			}
			row := ui.Row(c).FillWidth().MinWidth(0).Gap(theme.SpaceMicro).AlignItems(ui.Center)
			if data.DetachedHeadDetail != "" {
				row.Tooltip(data.DetachedHeadDetail)
			}
			row.Children(func() {
				pathEl := descriptions.PathValue(c.Key("branch-value"), data.Branch, descriptions.PathValueOptions{Compact: true, Mono: true}).Grow(1).MinWidth(0)
				if data.DetachedHeadDetail != "" {
					pathEl.Tooltip(data.DetachedHeadDetail).Description(data.DetachedHeadDetail)
				}
				copyBtn := gitCopyButton(c.Key("copy-branch"), branchLabel, data.Branch, reduced)
				if data.DetachedHeadDetail != "" {
					copyBtn.Tooltip(data.DetachedHeadDetail)
				}
			})
		},
	})

	if showBase {
		state.baseSelected = data.BaseBranch
		currentBase := data.BaseBranch
		onSelectBase := o.OnSelectBase
		items = append(items, descriptions.DescriptionItem{
			ID:         "base",
			Label:      baseLabel,
			SingleLine: true,
			Content: func() {
				picker.Select(c.Key("base-select"), &state.baseSelected, choices, picker.SelectOptions{
					Variant: picker.SelectMinimal,
					Label:   baseLabel,
					Query:   &state.BaseQuery,
					OnChange: func() {
						next := state.baseSelected
						state.baseSelected = currentBase
						if onSelectBase != nil && next != "" && next != currentBase {
							onSelectBase(next)
						}
					},
				}).Font(monoFont).MarginStart(gitSelectMinimalLeadingInset)
			},
		})
	}

	syncText := gitSyncSummary(c, data)
	syncInk := primaryInk
	if data.SyncWarning == "" && (data.SyncState == GitSyncWarning || data.SyncState == GitSyncConflict) {
		syncInk = warnInk
	}
	syncWarning := data.SyncWarning
	isConflict := data.SyncState == GitSyncConflict
	items = append(items, descriptions.DescriptionItem{
		ID:         "sync",
		Label:      syncLabel,
		SingleLine: syncWarning == "",
		Content: func() {
			ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceHairline).Children(func() {
				ui.Text(c, syncText).FontSize(labelSize).LineHeight(theme.LineHeightCompact).
					FontFeatures("tnum").TextColor(syncInk).MinWidth(0).Selectable()
				if syncWarning != "" {
					warnIcon := icons.TriangleAlert()
					if isConflict {
						warnIcon = icons.CircleAlert()
					}
					ui.Row(c).FillWidth().MinWidth(0).Gap(theme.SpaceMicro).AlignItems(ui.Start).Children(func() {
						ui.Box(c).Size(theme.IconMicro, captionSize*theme.LineHeightCaption).Shrink(0).Center().
							AccessHidden(true).Children(func() {
							ui.Icon(c, warnIcon).Size(theme.IconMicro, theme.IconMicro).TextColor(warnInk).AccessHidden(true)
						})
						ui.Text(c, syncWarning).FontSize(captionSize).LineHeight(theme.LineHeightCaption).
							TextColor(warnInk).MinWidth(0).Grow(1).Selectable()
					})
				}
			})
		},
	})

	c.Key("summary")
	descriptions.Descriptions(c, descriptions.Options{
		Label:      panelText(c, "threadPanelGitTitle", nil),
		Compact:    true,
		LabelWidth: labelWidth,
		Items:      items,
	}).Padding(theme.SpaceTight, theme.SpaceControl, theme.SpaceTight).
		BorderWidth(0, 0, theme.BorderWidthBase, 0).BorderColor(seam)
}

func renderGitActions(c *ui.Context, state *GitState, data GitData, menuActions []GitMenuAction, o GitOptions, reduced bool) {
	tok := theme.TokensOf(c)
	seam := seamColor(tok)
	captionSize := tok.Typography.Caption
	bodySize := tok.Typography.Body
	primaryInk := tok.Text.Primary
	mutedInk := tok.Text.Muted
	dangerInk := tok.Action.DangerText
	disabledInk := tok.Disabled.Text

	act := data.PrimaryAction
	elapsed := ""
	if act.Running {
		elapsed = gitRunningElapsed(act.RunningSince, data.Now)
	}
	showReason := act.Label != "" && act.Disabled && !act.Running && act.DisabledReason != ""

	ui.Column(c.Key("actions")).FillWidth().MinWidth(0).
		Padding(theme.SpaceControl, theme.SpaceControl).
		Gap(theme.SpaceTight).
		BorderWidth(0, 0, theme.BorderWidthBase, 0).BorderColor(seam).
		Children(func() {
			if data.ShowCommitBox {
				textarea.TextArea(c.Key("commit-message"), &state.CommitMessage, textarea.Options{
					Label:       panelText(c, "threadPanelGitCommitLabel", nil),
					Placeholder: panelText(c, "threadPanelGitCommitPlaceholder", nil),
					MinLines:    gitCommitMinLines,
					MaxLines:    gitCommitMaxLines,
					Disabled:    act.Running,
				})
			}
			if act.Label != "" || len(menuActions) > 0 {
				var primaryBtn ui.Element
				ui.Row(c.Key("action-row")).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(theme.SpaceInline).Children(func() {
					if act.Label != "" {
						actionID := act.ID
						onPrimary := o.OnPrimaryAction
						primaryBtn = button.Button(c.Key("primary-action"), act.Label, button.Options{
							Style: button.Style{
								Variant:      button.Primary,
								Size:         button.Small,
								Disabled:     act.Disabled,
								Busy:         act.Running,
								ReduceMotion: reduced,
							},
							Progress: act.Running,
						}).Grow(1).MinWidth(0)
						if elapsed != "" {
							primaryBtn.Description(elapsed)
						}
						if !act.Disabled && !act.Running && onPrimary != nil {
							primaryBtn.OnClick(func() {
								onPrimary(actionID, state.CommitMessage)
							})
						}
						if elapsed != "" {
							ui.Text(c, elapsed).FontSize(captionSize).FontFeatures("tnum").
								TextColor(mutedInk).Shrink(0).SingleLine()
						}
					}
					if len(menuActions) > 0 {
						if c.WindowHidden() {
							state.menuOpen = false
						}
						moreLabel := panelText(c, "threadPanelGitMoreActions", nil)
						parts := button.MenuButton(c.Key("more-actions"), &state.menuOpen, moreLabel, button.Options{
							Style: button.Style{
								Variant:      button.Neutral,
								Size:         button.Small,
								IconOnly:     true,
								ReduceMotion: reduced,
							},
							Icon: icons.Ellipsis(),
						})
						onMenu := o.OnMenuAction
						parts.Popup(func(panel ui.Element) {
							panel.AttachTo(parts.Trigger, ui.AnchorBottomEnd, ui.AnchorTopEnd)
							menu.StyleMenuPanel(c, panel)
							for i, itemAction := range menuActions {
								itemID := itemAction.ID
								key := itemID
								if key == "" {
									key = fmt.Sprintf("menu-item-%d", i)
								}
								c.Key(key)
								item := menu.StyleMenuItem(c, parts.Item()).
									Label(itemAction.Label).Disabled(itemAction.Disabled).FontSize(bodySize)
								ink := primaryInk
								if itemAction.Danger {
									ink = dangerInk
								}
								if itemAction.Disabled {
									ink = disabledInk
								}
								item.TextColor(ink).Children(func() {
									ui.Text(c, itemAction.Label).SingleLine().Ellipsis("…").MinWidth(0)
								})
								if !itemAction.Disabled && onMenu != nil {
									item.OnClick(func() { onMenu(itemID) })
								}
							}
						})
					}
				})
				if showReason {
					reason := ui.Text(c, act.DisabledReason).FontSize(captionSize).
						LineHeight(theme.LineHeightCaption).TextColor(mutedInk).MinWidth(0)
					if primaryBtn.Valid() {
						primaryBtn.DescribedBy(reason)
					}
				}
			}
		})
}

func renderGitChangesBridge(c *ui.Context, data GitData, o GitOptions) {
	tok := theme.TokensOf(c)
	seam := seamColor(tok)
	mutedInk := tok.Text.Muted
	changesLabel := panelText(c, "threadPanelGitOpenChanges", map[string]any{"count": data.ChangedCount})
	statsWidth := measureDiffStatsWidth(c, tok, data.AddedLines, data.DeletedLines, 0) + theme.SpaceMicro + theme.IconSmall

	ui.Column(c.Key("changes-bridge")).FillWidth().MinWidth(0).
		Padding(theme.SpaceInline, theme.SpaceControl).
		BorderWidth(0, 0, theme.BorderWidthBase, 0).BorderColor(seam).
		Children(func() {
			// Omit FillWidth so the stretched column absorbs both negative horizontal
			// margins and keeps list.Row's 6-DIP inset aligned with the section edge.
			ui.Column(c).MinWidth(0).Margin(0, -theme.SpaceInline).Children(func() {
				list.Row(c.Key("open-changes"), list.Item{
					ID:    "changes",
					Title: changesLabel,
					Icon:  icons.FileDiff(),
					Trailing: func(c *ui.Context) {
						ui.Row(c).AlignItems(ui.Center).Gap(theme.SpaceMicro).Children(func() {
							diffviewer.DiffStats(c.Key("changes-stats"), diffviewer.DiffStatsOptions{
								Added:   data.AddedLines,
								Deleted: data.DeletedLines,
								Status:  diffviewer.StatsComplete,
								Variant: diffviewer.StatsNumbers,
								Label:   changesLabel,
							})
							chevron := icons.ChevronRight()
							if c.Direction() == ui.RightToLeft {
								chevron = icons.ChevronLeft()
							}
							ui.Icon(c, chevron).Size(theme.IconSmall, theme.IconSmall).
								TextColor(mutedInk).Shrink(0).AccessHidden(true)
						})
					},
				}, list.RowOptions{
					TrailingWidth: statsWidth,
					OnActivate:    o.OnOpenChanges,
				})
			})
		})
}

func renderGitCommits(c *ui.Context, state *GitState, data GitData, o GitOptions, wide, reduced bool) {
	tok := theme.TokensOf(c)
	uiFont := tok.Typography.UIFont
	captionSize := tok.Typography.Caption
	mutedInk := tok.Text.Muted
	commitsTitle := panelText(c, "threadPanelGitCommits", nil)
	dateLabel := panelText(c, "threadPanelGitDate", nil)
	copySHALabel := panelText(c, "threadPanelCopySHA", nil)

	ui.Column(c.Key("commits-section")).FillWidth().MinWidth(0).
		Padding(theme.SpaceControl, theme.SpaceControl, 0).
		Gap(theme.SpaceMicro).Children(func() {
		ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(theme.SpaceTight).Children(func() {
			ui.Text(c, commitsTitle).FontSize(captionSize).FontWeight(600).
				TextColor(mutedInk).MinWidth(0).SingleLine()
			if len(data.Commits) > 0 {
				ui.Text(c, strconv.Itoa(len(data.Commits))).FontSize(captionSize).
					FontFeatures("tnum").TextColor(mutedInk).Shrink(0).SingleLine()
			}
		})

		if len(data.Commits) == 0 {
			ui.Column(c.Key("commits-empty")).FillWidth().MinWidth(0).MinHeight(gitEmptyStateMinHeight).Children(func() {
				renderEmptyPanelState(
					c,
					icons.GitCommitVertical(),
					panelText(c, "threadPanelGitNoCommits", nil),
					"",
				)
			})
			return
		}

		items := make([]list.Item, 0, len(data.Commits))
		idToSHA := make(map[string]string, len(data.Commits))
		seenIDs := make(map[string]bool, len(data.Commits))
		var timeWidth float32
		hasCopy := false
		selectedItemID := ""

		for i, commit := range data.Commits {
			baseID := commit.SHA
			if baseID == "" {
				baseID = commit.ShortSHA
			}
			if baseID == "" {
				baseID = fmt.Sprintf("commit-%d", i)
			}
			itemID := baseID
			for suffix := 1; seenIDs[itemID]; suffix++ {
				itemID = fmt.Sprintf("%s#%d", baseID, suffix)
			}
			seenIDs[itemID] = true
			idToSHA[itemID] = commit.SHA
			if selectedItemID == "" && state.SelectedSHA != "" && commit.SHA == state.SelectedSHA {
				selectedItemID = itemID
			}

			subject := commitSubject(commit)

			ts := commit.Timestamp
			now := data.Now
			timeWidth = max(timeWidth, measureRelativeTimeWidth(c, uiFont, captionSize, ts, now))

			copyValue := commit.SHA
			if copyValue == "" {
				copyValue = commit.ShortSHA
			}
			var actionsFn func(*ui.Context)
			if copyValue != "" {
				hasCopy = true
				val := copyValue
				actionsFn = func(c *ui.Context) {
					gitCopyButton(c.Key("copy-sha"), copySHALabel, val, reduced)
				}
			}

			items = append(items, list.Item{
				ID:    itemID,
				Title: subject,
				Trailing: func(c *ui.Context) {
					timer.RelativeTime(c.Key("time"), timer.RelativeTimeOptions{
						Time:  ts,
						Now:   now,
						Label: dateLabel,
					})
				},
				Actions: actionsFn,
			})
		}

		limit := 0
		moreLabel := ""
		if len(items) > gitCommitPreviewThreshold {
			limit = gitCommitPreviewLimit
			moreLabel = panelText(c, "threadPanelMoreItems", map[string]any{"count": len(items) - limit})
		}
		actionsWidth := float32(0)
		if hasCopy {
			actionsWidth = theme.ControlHeightCompact
		}
		onSelectCommit := o.OnSelectCommit

		ui.Column(c).MinWidth(0).Margin(0, -theme.SpaceInline).Children(func() {
			list.List(c.Key("commits"), &state.List, items, list.Options{
				Label:         commitsTitle,
				SelectedID:    selectedItemID,
				Timeline:      true,
				Limit:         limit,
				Expanded:      state.CommitsExpanded,
				MoreLabel:     moreLabel,
				LessLabel:     panelText(c, "threadPanelLessItems", nil),
				TrailingWidth: timeWidth,
				ActionsWidth:  actionsWidth,
				RevealActions: true,
				OnSelect: func(id string) {
					sha := idToSHA[id]
					changed := state.SelectedSHA != sha
					state.SelectedSHA = sha
					if changed && onSelectCommit != nil {
						onSelectCommit(sha)
					}
				},
				OnActivate: func(id string) {
					sha := idToSHA[id]
					changed := state.SelectedSHA != sha
					state.SelectedSHA = sha
					if !wide {
						state.DetailOpen = true
					}
					if changed && onSelectCommit != nil {
						onSelectCommit(sha)
					}
				},
				OnExpandedChange: func(expanded bool) {
					state.CommitsExpanded = expanded
				},
			})
		})
	})
}

func renderGitCommitDetailScroll(c *ui.Context, scroll *ui.ScrollState, commit GitCommit, now time.Time, o GitOptions, reduced, showEyebrow bool) {
	tok := theme.TokensOf(c)
	seam := seamColor(tok)
	monoFont := tok.Typography.MonoFont
	captionSize := tok.Typography.Caption
	labelSize := tok.Typography.Label
	subheadingSize := tok.Typography.Subheading
	primaryInk := tok.Text.Primary
	mutedInk := tok.Text.Muted

	detailLabel := panelText(c, "threadPanelGitCommitDetail", nil)
	authorLabel := panelText(c, "threadPanelGitAuthor", nil)
	dateLabel := panelText(c, "threadPanelGitDate", nil)
	shaLabel := panelText(c, "threadPanelGitSHA", nil)
	filesLabel := panelText(c, "threadPanelGitFiles", nil)
	copySHALabel := panelText(c, "threadPanelCopySHA", nil)
	copyPathLabel := panelText(c, "threadPanelCopyPath", nil)

	subject := commitSubject(commit)
	author := commit.Author
	if author == "" {
		author = "—"
	}
	copySHA := commit.SHA
	if copySHA == "" {
		copySHA = commit.ShortSHA
	}
	displaySHA := copySHA
	if displaySHA == "" {
		displaySHA = "—"
	}

	labelWidth := measureDescriptionLabelWidth(c, tok, []string{authorLabel, dateLabel, shaLabel})

	metaItems := []descriptions.DescriptionItem{
		{
			ID:         "author",
			Label:      authorLabel,
			Value:      author,
			SingleLine: true,
		},
		{
			ID:         "date",
			Label:      dateLabel,
			SingleLine: true,
			Content: func() {
				if commit.Timestamp.IsZero() {
					ui.Text(c, "—").FontSize(labelSize).LineHeight(theme.LineHeightCompact).TextColor(mutedInk)
					return
				}
				ui.Row(c).FillWidth().MinWidth(0).Gap(theme.SpaceInline).AlignItems(ui.Center).Wrap().Children(func() {
					ui.Text(c, commit.Timestamp.Format("2006-01-02 15:04")).
						FontSize(labelSize).LineHeight(theme.LineHeightCompact).
						FontFeatures("tnum").TextColor(primaryInk).Selectable()
					if !now.IsZero() {
						timer.RelativeTime(c.Key("detail-time"), timer.RelativeTimeOptions{
							Time:  commit.Timestamp,
							Now:   now,
							Label: dateLabel,
						})
					}
				})
			},
		},
		{
			ID:         "sha",
			Label:      shaLabel,
			SingleLine: true,
			Content: func() {
				ui.Row(c).FillWidth().MinWidth(0).Gap(theme.SpaceMicro).AlignItems(ui.Center).Children(func() {
					shaText := ui.Text(c, displaySHA).Font(monoFont).FontSize(labelSize).
						LineHeight(theme.LineHeightCompact).FontFeatures("tnum").
						TextColor(primaryInk).SingleLine().Ellipsis("…").Grow(1).MinWidth(0).Selectable()
					if copySHA != "" {
						shaText.Tooltip(copySHA)
						gitCopyButton(c.Key("detail-copy-sha"), copySHALabel, copySHA, reduced)
					} else {
						shaText.TextColor(mutedInk)
					}
				})
			},
		},
	}

	var totalAdded, totalDeleted uint64
	var fileCountWidth float32
	hasFileCopy := false
	for _, f := range commit.Files {
		totalAdded = saturatingAddUint64(totalAdded, f.Added)
		totalDeleted = saturatingAddUint64(totalDeleted, f.Deleted)
		fileCountWidth = max(fileCountWidth, measureSingleCountWidth(c, tok, f.Added, f.Deleted))
		if f.Path != "" {
			hasFileCopy = true
		}
	}
	fileTrailingWidth := float32(0)
	if len(commit.Files) > 0 {
		fileCountWidth = max(fileCountWidth, measureSingleCountWidth(c, tok, totalAdded, totalDeleted))
		fileTrailingWidth = 2*fileCountWidth + gitDiffStatsGap + 2
	}
	fileActionsWidth := float32(0)
	headerStatsPadEnd := float32(0)
	if hasFileCopy {
		fileActionsWidth = theme.ControlHeightCompact
		headerStatsPadEnd = theme.ControlHeightCompact + theme.SpaceInline
	}

	ui.Scroll(c.Key("detail-scroll")).TrackScroll(scroll).Fill().MinWidth(0).MinHeight(0).Children(func() {
		ui.Column(c).FillWidth().MinWidth(0).Padding(0, 0, theme.SpaceGroup).Children(func() {
			ui.Column(c.Key("detail-header")).FillWidth().MinWidth(0).
				Padding(theme.SpaceControl, theme.SpaceGroup, theme.SpaceTight).
				Gap(theme.SpaceMicro).Children(func() {
				if showEyebrow {
					ui.Text(c, detailLabel).FontSize(captionSize).FontWeight(600).
						TextColor(mutedInk).SingleLine()
				}
				ui.Text(c, subject).FontSize(subheadingSize).FontWeight(600).
					LineHeight(theme.LineHeightHeading).TextColor(primaryInk).MinWidth(0).Selectable()
			})

			descriptions.Descriptions(c.Key("detail-meta"), descriptions.Options{
				Label:      detailLabel,
				Compact:    true,
				LabelWidth: labelWidth,
				Items:      metaItems,
			}).Padding(0, theme.SpaceGroup, theme.SpaceControl).
				BorderWidth(0, 0, theme.BorderWidthBase, 0).BorderColor(seam)

			ui.Column(c.Key("detail-files")).FillWidth().MinWidth(0).
				Padding(theme.SpaceControl, theme.SpaceGroup, 0).
				Gap(theme.SpaceMicro).Children(func() {
				ui.Row(c).FillWidth().MinWidth(0).AlignItems(ui.Center).Gap(theme.SpaceTight).Children(func() {
					ui.Text(c, filesLabel).FontSize(captionSize).FontWeight(600).
						TextColor(mutedInk).MinWidth(0).SingleLine()
					if len(commit.Files) > 0 {
						ui.Text(c, strconv.Itoa(len(commit.Files))).FontSize(captionSize).
							FontFeatures("tnum").TextColor(mutedInk).Shrink(0).SingleLine()
					}
					ui.Spacer(c)
					if len(commit.Files) > 0 {
						stats := diffviewer.DiffStats(c.Key("detail-total-stats"), diffviewer.DiffStatsOptions{
							Added:      totalAdded,
							Deleted:    totalDeleted,
							Status:     diffviewer.StatsComplete,
							Variant:    diffviewer.StatsNumbers,
							Label:      filesLabel,
							CountWidth: fileCountWidth,
						})
						if headerStatsPadEnd > 0 {
							stats.PaddingEnd(headerStatsPadEnd)
						}
					}
				})

				if len(commit.Files) == 0 {
					ui.Text(c, "—").FontSize(captionSize).TextColor(mutedInk).Padding(theme.SpaceMicro, 0)
					return
				}

				commitSHA := commit.SHA
				onOpenFile := o.OnOpenCommitFile
				ui.Column(c).MinWidth(0).Margin(0, -theme.SpaceInline).Children(func() {
					for i, f := range commit.Files {
						filePath := f.Path
						added, deleted := f.Added, f.Deleted
						var activate func()
						if onOpenFile != nil {
							activate = func() {
								onOpenFile(commitSHA, filePath)
							}
						}
						var actionsFn func(*ui.Context)
						if filePath != "" {
							actionsFn = func(c *ui.Context) {
								gitCopyButton(c.Key("copy-path"), copyPathLabel, filePath, reduced)
							}
						}
						list.Row(c.Key(fmt.Sprintf("file-%d-%s", i, filePath)), list.Item{
							ID:    filePath,
							Title: filePath,
							Icon:  icons.FileText(),
							Trailing: func(c *ui.Context) {
								diffviewer.DiffStats(c.Key("file-stats"), diffviewer.DiffStatsOptions{
									Added:      added,
									Deleted:    deleted,
									Status:     diffviewer.StatsComplete,
									Variant:    diffviewer.StatsNumbers,
									Label:      filePath,
									CountWidth: fileCountWidth,
								})
							},
							Actions: actionsFn,
						}, list.RowOptions{
							TrailingWidth: fileTrailingWidth,
							ActionsWidth:  fileActionsWidth,
							RevealActions: true,
							OnActivate:    activate,
						})
					}
				})
			})
		})
	})
}

func gitCopyButton(c *ui.Context, label, value string, reduced bool) ui.Element {
	tok := theme.TokensOf(c)
	btn := button.CopyButton(c, label, value, button.CopyButtonOptions{
		Style: button.Style{
			Variant:      button.Quiet,
			Size:         button.Compact,
			IconOnly:     true,
			ReduceMotion: reduced,
		},
	}).Shrink(0)
	if !btn.Hovered() && !btn.FocusVisible() {
		btn.TextColor(tok.Text.Muted)
	}
	return btn
}

func gitSyncSummary(c *ui.Context, data GitData) string {
	base := strings.TrimSpace(data.BaseBranch)
	ahead := max(0, data.Ahead)
	behind := max(0, data.Behind)

	switch data.SyncState {
	case GitSyncClean:
		return panelText(c, "threadPanelGitClean", nil)
	case GitSyncAheadBehind:
		if base == "" {
			if ahead == 0 && behind == 0 {
				return panelText(c, "threadPanelGitClean", nil)
			}
			base = strings.TrimSpace(data.Branch)
			if base == "" {
				base = "HEAD"
			}
		}
		return panelText(c, "threadPanelGitAheadBehind", map[string]any{
			"ahead":  ahead,
			"behind": behind,
			"base":   base,
		})
	case GitSyncWarning, GitSyncConflict:
		if (ahead > 0 || behind > 0) && base != "" {
			return panelText(c, "threadPanelGitAheadBehind", map[string]any{
				"ahead":  ahead,
				"behind": behind,
				"base":   base,
			})
		}
		if base != "" {
			return panelText(c, "threadPanelGitEven", map[string]any{"base": base})
		}
		return panelText(c, "threadPanelGitClean", nil)
	default: // GitSyncEven
		if base == "" {
			return panelText(c, "threadPanelGitClean", nil)
		}
		return panelText(c, "threadPanelGitEven", map[string]any{"base": base})
	}
}

func filterGitMenuActions(actions []GitMenuAction, primaryID string) []GitMenuAction {
	if len(actions) == 0 {
		return nil
	}
	out := make([]GitMenuAction, 0, len(actions))
	for _, action := range actions {
		if action.Label == "" {
			continue
		}
		if primaryID != "" && action.ID == primaryID {
			continue
		}
		out = append(out, action)
	}
	return out
}

func findGitCommit(commits []GitCommit, sha string) (GitCommit, bool) {
	if sha == "" {
		return GitCommit{}, false
	}
	for _, commit := range commits {
		if commit.SHA == sha {
			return commit, true
		}
	}
	return GitCommit{}, false
}

func commitSubject(commit GitCommit) string {
	if commit.Subject != "" {
		return commit.Subject
	}
	if short := shortCommitSHA(commit); short != "" {
		return short
	}
	return "—"
}

func shortCommitSHA(commit GitCommit) string {
	if commit.ShortSHA != "" {
		return commit.ShortSHA
	}
	runes := []rune(commit.SHA)
	if len(runes) > gitShortSHALength {
		return string(runes[:gitShortSHALength])
	}
	return commit.SHA
}

func gitRunningElapsed(since, now time.Time) string {
	if since.IsZero() || now.IsZero() {
		return ""
	}
	return timer.FormatDuration(now.Sub(since), timer.Clock)
}

func measureDescriptionLabelWidth(c *ui.Context, tok theme.Tokens, labels []string) float32 {
	var widest float32
	for _, label := range labels {
		w, _ := c.MeasureText(0, ui.Span{Text: label, Font: tok.Typography.UIFont, Size: tok.Typography.Label})
		widest = max(widest, float32(math.Ceil(float64(w))))
	}
	return max(gitMinLabelWidth, widest+theme.SpaceControl+theme.SpaceMicro)
}

func measureRelativeTimeWidth(c *ui.Context, font string, size float32, event, now time.Time) float32 {
	value := timer.FormatRelativeTime(event, now, c.Locale())
	w, _ := c.MeasureText(0, ui.Span{
		Text:     value,
		Font:     font,
		Size:     size,
		Weight:   500,
		Features: "tnum",
	})
	return float32(math.Ceil(float64(w))) + 2*gitRelativeTimeInset + 2
}

func measureDiffCounts(c *ui.Context, tok theme.Tokens, added, deleted uint64) (float32, float32) {
	addW, _ := c.MeasureText(0, ui.Span{
		Text:     "+" + strconv.FormatUint(added, 10),
		Font:     tok.Typography.UIFont,
		Size:     tok.Typography.Caption,
		Features: "tnum",
	})
	delW, _ := c.MeasureText(0, ui.Span{
		Text:     "−" + strconv.FormatUint(deleted, 10),
		Font:     tok.Typography.UIFont,
		Size:     tok.Typography.Caption,
		Features: "tnum",
	})
	return float32(math.Ceil(float64(addW))), float32(math.Ceil(float64(delW)))
}

func measureSingleCountWidth(c *ui.Context, tok theme.Tokens, added, deleted uint64) float32 {
	addW, delW := measureDiffCounts(c, tok, added, deleted)
	return max(addW, delW) + 2
}

func measureDiffStatsWidth(c *ui.Context, tok theme.Tokens, added, deleted uint64, countWidth float32) float32 {
	addW, delW := measureDiffCounts(c, tok, added, deleted)
	return max(addW, countWidth) + gitDiffStatsGap + max(delW, countWidth) + 2
}
