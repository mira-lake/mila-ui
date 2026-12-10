package threadpanel

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/pathcore"
	"github.com/mira-lake/mila-ui/internal/uishared/textmeasure"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/checkbox"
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
	gitMasterPaneWidth        float32 = 280
	gitRelativeTimeInset      float32 = 5
	gitEmptyStateMinHeight    float32 = 120
	gitCommitPreviewThreshold         = 6
	gitCommitPreviewLimit             = 5
	gitMinLabelWidth          float32 = 64
	gitCommitMinLines                 = 2
	gitCommitMaxLines                 = 4
	gitDiffStatsGap           float32 = 4
	gitShortSHALength                 = 7
	gitPreviewDiffHeight      float32 = 220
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
		panic("threadpanel: GitPanel requires a non-nil *GitState")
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
					renderGitCommitDetailScroll(c, state, selected, data.Now, o, reduced, true)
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
			state.actionMenu.Open = false
			state.actionMenu.ContextOpen = false
			renderDrillBackBar(
				c,
				panelText(c, "threadPanelGitCommitDetail", nil),
				func() { state.DetailOpen = false },
				nil,
				reduced,
			)
			renderGitCommitDetailScroll(c, state, selected, data.Now, o, reduced, false)
			return
		}
		renderGitMasterScroll(c, state, data, o, wide, reduced)
	})
}

func renderGitMasterScroll(c *ui.Context, state *GitState, data GitData, o GitOptions, wide, reduced bool) {
	menuActions := filterGitMenuActions(data.MenuActions, data.PrimaryAction.ID)
	hasSecondary := data.SecondaryAction != nil && data.SecondaryAction.Label != ""
	showActions := data.ShowCommitBox || data.PrimaryAction.Label != "" || hasSecondary || len(menuActions) > 0
	if !showActions || len(menuActions) == 0 {
		state.actionMenu.Open = false
		state.actionMenu.ContextOpen = false
	}
	showChanges := data.ChangedCount > 0 && o.OnOpenChanges != nil

	ui.Scroll(c.Key("master-scroll")).TrackScroll(&state.Scroll).Bind(&state.viewportHandle).Fill().MinWidth(0).MinHeight(0).Children(func() {
		ui.Column(c).FillWidth().MinWidth(0).Padding(0, 0, theme.SpaceControl).Children(func() {
			renderGitSummary(c, state, data, o, reduced)
			if showChanges {
				renderGitChangesBridge(c, state, data, o)
			}
			if showActions {
				renderGitActions(c, state, data, menuActions, o, reduced)
			}
			renderGitCommits(c, state, data, o, showChanges, showActions, wide, reduced)
		})
	})
}

func renderGitSummary(c *ui.Context, state *GitState, data GitData, o GitOptions, reduced bool) {
	tok := theme.TokensOf(c)
	seam := seamColor(tok)
	monoFont := tok.Typography.MonoFont
	labelSize := tok.Typography.Label
	captionSize := tok.Typography.Caption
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

	syncText := gitSyncSummary(c, data)
	syncInk := tok.Text.Secondary
	switch data.SyncState {
	case GitSyncConflict:
		syncInk = tok.Status.Danger.Text
	case GitSyncWarning:
		syncInk = tok.Status.Warning.Text
	}

	ui.Column(c.Key("summary")).FillWidth().MinWidth(0).
		Padding(theme.SpaceTight, theme.SpaceGroup).
		Gap(theme.SpaceHairline).
		BorderWidth(0, 0, theme.BorderWidthBase, 0).BorderColor(seam).
		Children(func() {
			// Line 1: branch icon, mono branch name + copy button, optional inline → base picker.
			ui.Row(c.Key("branch-line")).FillWidth().MinWidth(0).
				AlignItems(ui.Center).Gap(theme.SpaceMicro).Wrap().Children(func() {
				ui.Row(c.Key("branch-group")).Grow(1).MinWidth(0).
					AlignItems(ui.Center).Gap(theme.SpaceMicro).Children(func() {
					ui.Icon(c, icons.GitBranch()).Size(theme.IconSmall, theme.IconSmall).
						TextColor(tok.Text.Muted).Shrink(0).AccessHidden(true)
					if data.Branch == "" {
						ui.Text(c, "—").FontSize(labelSize).LineHeight(theme.LineHeightCompact).
							TextColor(tok.Text.Muted)
					} else {
						tip := data.Branch
						if data.DetachedHeadDetail != "" {
							tip = data.DetachedHeadDetail
						}
						branchEl := ui.Text(c.Key("branch-value"), data.Branch).
							Font(monoFont).FontSize(labelSize).FontWeight(500).
							LineHeight(theme.LineHeightCompact).TextColor(tok.Text.Primary).
							SingleLine().Ellipsis("…").Tooltip(tip).Selectable().
							MinWidth(0).Shrink(1)
						if data.DetachedHeadDetail != "" {
							branchEl.Description(data.DetachedHeadDetail)
						}
						copyBtn := gitCopyButton(c.Key("copy-branch"), branchLabel, data.Branch, reduced)
						if data.DetachedHeadDetail != "" {
							copyBtn.Tooltip(data.DetachedHeadDetail)
						}
					}
				})

				if showBase {
					state.baseSelected = data.BaseBranch
					currentBase := data.BaseBranch
					onSelectBase := o.OnSelectBase
					ui.Row(c.Key("base-group")).Shrink(0).MinWidth(0).
						AlignItems(ui.Center).Gap(theme.SpaceHairline).Children(func() {
						ui.Text(c, "→").FontSize(captionSize).TextColor(tok.Text.Muted).
							Shrink(0).AccessHidden(true)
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
						}).Font(monoFont)
					})
				}
			})

			// Line 2: plain-language sync summary.
			ui.Text(c.Key("sync-summary"), syncText).
				FontSize(captionSize).LineHeight(theme.LineHeightCaption).
				FontFeatures("tnum").TextColor(syncInk).Description(syncLabel).
				MinWidth(0).Selectable()

			// Optional compact warning or conflict callout row.
			if data.SyncWarning != "" {
				tone := tok.Status.Warning
				warnIcon := icons.TriangleAlert()
				if data.SyncState == GitSyncConflict {
					tone = tok.Status.Danger
					warnIcon = icons.CircleAlert()
				}
				ui.Row(c.Key("sync-warning")).FillWidth().MinWidth(0).
					Margin(theme.SpaceHairline, 0, 0, 0).
					Padding(theme.SpaceMicro, theme.SpaceTight).
					Gap(theme.SpaceMicro).AlignItems(ui.Start).
					Radius(tok.Radius.Control).
					Background(tone.Surface).
					Border(theme.BorderWidthBase, tone.Border).Children(func() {
					ui.Box(c).Size(theme.IconMicro, captionSize*theme.LineHeightCaption).
						Shrink(0).Center().AccessHidden(true).Children(func() {
						ui.Icon(c, warnIcon).Size(theme.IconMicro, theme.IconMicro).
							TextColor(tone.Text).AccessHidden(true)
					})
					ui.Text(c, data.SyncWarning).FontSize(captionSize).
						LineHeight(theme.LineHeightCaption).TextColor(tone.Text).
						MinWidth(0).Grow(1).Selectable()
				})
			}
		})
}

func renderGitActions(c *ui.Context, state *GitState, data GitData, menuActions []GitMenuAction, o GitOptions, reduced bool) {
	tok := theme.TokensOf(c)
	seam := seamColor(tok)
	captionSize := tok.Typography.Caption
	mutedInk := tok.Text.Muted

	act := data.PrimaryAction
	elapsed := ""
	if act.Running {
		elapsed = gitRunningElapsed(act.RunningSince, data.Now)
	}
	showReason := act.Label != "" && act.Disabled && !act.Running && act.DisabledReason != ""
	hasSecondary := data.SecondaryAction != nil && data.SecondaryAction.Label != ""

	ui.Column(c.Key("actions")).FillWidth().MinWidth(0).
		Padding(theme.SpaceTight, theme.SpaceGroup, theme.SpaceControl).
		Gap(theme.SpaceTight).
		BorderWidth(0, 0, theme.BorderWidthBase, 0).BorderColor(seam).
		Children(func() {
			if data.ShowCommitBox {
				commitLabel := panelText(c, "threadPanelGitCommitLabel", nil)
				if o.OnGenerateCommitMessage != nil {
					onGen := o.OnGenerateCommitMessage
					ui.Row(c.Key("commit-head")).FillWidth().MinWidth(0).
						AlignItems(ui.Center).Gap(theme.SpaceMicro).Children(func() {
						ui.Text(c, commitLabel).FontSize(captionSize).FontWeight(500).
							TextColor(mutedInk).SingleLine().MinWidth(0).Grow(1)
						button.LoadingButton(c.Key("ai-generate"), panelText(c, "threadPanelGitAIGenerate", nil), button.Options{
							Icon: icons.Sparkles(),
							Style: button.Style{
								Variant:      button.Quiet,
								Size:         button.Mini,
								Busy:         data.GeneratingCommitMessage,
								Disabled:     act.Running || data.GeneratingCommitMessage,
								ReduceMotion: reduced,
							},
						}).OnClick(onGen)
					})
				}
				textarea.TextArea(c.Key("commit-message"), &state.CommitMessage, textarea.Options{
					Label:       commitLabel,
					Placeholder: panelText(c, "threadPanelGitCommitPlaceholder", nil),
					MinLines:    gitCommitMinLines,
					MaxLines:    gitCommitMaxLines,
					Disabled:    act.Running,
				})
				if len(data.CommitFiles) > 0 {
					renderGitPickFiles(c, state, data, o)
				}
			}

			if act.Label != "" || hasSecondary || len(menuActions) > 0 {
				var primaryBtn ui.Element
				ui.Row(c.Key("action-row")).FillWidth().MinWidth(0).
					AlignItems(ui.Center).Gap(theme.SpaceInline).Wrap().Children(func() {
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
					if hasSecondary {
						sec := *data.SecondaryAction
						secID := sec.ID
						onSecondary := o.OnSecondaryAction
						secBtn := button.Button(c.Key("secondary-action"), sec.Label, button.Options{
							Style: button.Style{
								Variant:      button.Neutral,
								Size:         button.Small,
								Disabled:     sec.Disabled,
								Busy:         sec.Running,
								ReduceMotion: reduced,
							},
							Progress: sec.Running,
						}).Shrink(0).MinWidth(0)
						if !sec.Disabled && !sec.Running && onSecondary != nil {
							secBtn.OnClick(func() {
								onSecondary(secID)
							})
						}
					}
					if len(menuActions) > 0 {
						renderGitOverflowActionMenu(c, state, data, menuActions, o.OnMenuAction)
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

func renderGitPickFiles(c *ui.Context, state *GitState, data GitData, o GitOptions) {
	tok := theme.TokensOf(c)
	palette := icons.NewFileTypePalette(tok, tok.Text.Muted)

	selectedCount := 0
	for _, f := range data.CommitFiles {
		if f.Staged {
			selectedCount++
		}
	}
	title := panelText(c, "threadPanelGitPickFiles", map[string]any{
		"selected": selectedCount,
		"total":    len(data.CommitFiles),
	})

	forcedOpen := true
	openPtr := &state.PickFilesOpen
	if data.ExternalPartialStaging {
		openPtr = &forcedOpen
	}

	ui.Column(c.Key("pick-files-wrap")).MinWidth(0).Margin(0, -theme.SpaceTight).Children(func() {
		card.ExpandableCard(c.Key("pick-files"), openPtr, card.ExpandableCardOptions{
			Title:             title,
			Flat:              true,
			LeadingDisclosure: true,
		}, func() {
			ui.Column(c).FillWidth().MinWidth(0).Gap(theme.SpaceHairline).Children(func() {
				if data.ExternalPartialStaging {
					ui.Text(c.Key("partial-note"), panelText(c, "threadPanelGitPartialStagingNote", nil)).
						FontSize(tok.Typography.Micro).LineHeight(theme.LineHeightCaption).
						TextColor(tok.Status.Warning.Text).MinWidth(0).
						Padding(0, 0, theme.SpaceHairline, 0)
				}
				onToggle := o.OnToggleCommitFile
				for i, f := range data.CommitFiles {
					file := f
					checked := file.Staged
					name, dir := pathcore.SplitDisplayPath(file.Path)
					if name == "" {
						name = file.Path
					}
					ui.Row(c.Key(threadPanelSafeKey(fmt.Sprintf("pick-%d-", i), file.Path))).FillWidth().MinWidth(0).
						Height(24).Gap(theme.SpaceMicro).AlignItems(ui.Center).Children(func() {
						checkbox.Checkbox(c.Key("include"), &checked, checkbox.Options{
							Label:     file.Path,
							HideLabel: true,
							Disabled:  onToggle == nil,
						}).Shrink(0).OnChange(func() {
							if onToggle != nil {
								onToggle(file.Path, checked)
							}
						})
						palette.DrawFile(c, file.Path, theme.IconSmall, theme.Tint{})
						ui.Text(c, name).FontSize(tok.Typography.Caption).FontWeight(500).
							TextColor(tok.Text.Primary).SingleLine().Ellipsis("…").
							Tooltip(file.Path).MinWidth(0).Shrink(0)
						if dir != "" {
							ui.Text(c, dir).FontSize(tok.Typography.Caption).
								TextColor(tok.Text.Muted).SingleLine().Ellipsis("…").
								Tooltip(file.Path).MinWidth(0).Grow(1).Shrink(1)
						} else {
							ui.Box(c).Grow(1).MinWidth(0).AccessHidden(true)
						}
						diffviewer.DiffStats(c.Key("stats"), diffviewer.DiffStatsOptions{
							Added:    file.Added,
							Deleted:  file.Deleted,
							Status:   diffviewer.StatsComplete,
							Variant:  diffviewer.StatsNumbers,
							Label:    file.Path,
							OmitZero: true,
						}).Shrink(0)
					})
				}
			})
		}).BorderWidth(0)
	})
}

func renderGitOverflowActionMenu(c *ui.Context, state *GitState, data GitData, menuActions []GitMenuAction, onMenu func(string)) {
	objID := data.Branch
	if objID == "" {
		objID = "git-panel"
	}
	items := make([]menu.ActionItem, 0, len(menuActions))
	for i, itemAction := range menuActions {
		id := itemAction.ID
		if id == "" {
			id = fmt.Sprintf("menu-item-%d", i)
		}
		sec := itemAction.Section
		if sec < 0 || sec > 3 {
			sec = 0
		}
		var invoke func(string)
		if onMenu != nil && !itemAction.Disabled {
			actionID := itemAction.ID
			invoke = func(string) {
				onMenu(actionID)
			}
		}
		items = append(items, menu.ActionItem{
			ID:           id,
			Label:        itemAction.Label,
			Command:      itemAction.Command,
			Reason:       itemAction.Reason,
			HoldDuration: itemAction.HoldDuration,
			Section:      sec,
			Danger:       itemAction.Danger,
			Disabled:     itemAction.Disabled,
			LeadingIcon:  itemAction.Icon,
			OnInvoke:     invoke,
		})
	}
	menu.ActionMenu(c.Key("more-actions"), &state.actionMenu, menu.ActionMenuOptions{
		ObjectID:     objID,
		TriggerLabel: panelText(c, "threadPanelGitMoreActions", nil),
		CancelLabel:  panelText(c, "threadPanelCancel", nil),
		Actions:      items,
	}, ui.Element{})
}

func renderGitChangesBridge(c *ui.Context, state *GitState, data GitData, o GitOptions) {
	tok := theme.TokensOf(c)
	seam := seamColor(tok)
	mutedInk := tok.Text.Muted
	changesLabel := panelText(c, "threadPanelGitOpenChanges", map[string]any{"count": data.ChangedCount})
	statsWidth := measureDiffStatsWidth(c, state, tok, data.AddedLines, data.DeletedLines, 0) + theme.SpaceMicro + theme.IconSmall

	ui.Column(c.Key("changes-bridge")).FillWidth().MinWidth(0).
		Padding(theme.SpaceInline, theme.SpaceGroup).
		BorderWidth(0, 0, theme.BorderWidthBase, 0).BorderColor(seam).
		Children(func() {
			// Omit FillWidth so the stretched column absorbs both negative horizontal
			// margins and keeps list.Row's 6-DIP inset aligned with the section edge.
			ui.Column(c).MinWidth(0).Margin(0, -theme.SpaceInline).Children(func() {
				list.Row(c.Key("open-changes"), list.Item{
					ID:    "changes",
					Title: changesLabel,
					Icon:  icons.FileDiff(),
					Trailing: func() {
						ui.Row(c).AlignItems(ui.Center).Gap(theme.SpaceMicro).Children(func() {
							diffviewer.DiffStats(c.Key("changes-stats"), diffviewer.DiffStatsOptions{
								Added:    data.AddedLines,
								Deleted:  data.DeletedLines,
								Status:   diffviewer.StatsComplete,
								Variant:  diffviewer.StatsNumbers,
								Label:    changesLabel,
								OmitZero: true,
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

func renderGitCommits(c *ui.Context, state *GitState, data GitData, o GitOptions, showChanges, showActions, wide, reduced bool) {
	tok := theme.TokensOf(c)
	uiFont := tok.Typography.UIFont
	captionSize := tok.Typography.Caption
	mutedInk := tok.Text.Muted
	commitsTitle := panelText(c, "threadPanelGitCommits", nil)
	dateLabel := panelText(c, "threadPanelGitDate", nil)
	copySHALabel := panelText(c, "threadPanelCopySHA", nil)

	ui.Column(c.Key("commits-section")).FillWidth().MinWidth(0).
		Padding(theme.SpaceControl, theme.SpaceGroup, 0).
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
			state.autoCommitsLimit = 0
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
			timeWidth = max(timeWidth, measureRelativeTimeWidth(c, state, uiFont, captionSize, ts, now))

			copyValue := commit.SHA
			if copyValue == "" {
				copyValue = commit.ShortSHA
			}
			var actionsFn func()
			if copyValue != "" {
				hasCopy = true
				val := copyValue
				actionsFn = func() {
					gitCopyButton(c.Key("copy-sha"), copySHALabel, val, reduced)
				}
			}

			items = append(items, list.Item{
				ID:    itemID,
				Title: subject,
				Trailing: func() {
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
		if o.FitViewport {
			applyGitViewportFit(c, state, len(items), data, showChanges, showActions)
			if state.autoCommitsLimit > 0 && state.autoCommitsLimit < len(items) {
				limit = state.autoCommitsLimit
				moreLabel = panelText(c, "threadPanelMoreItems", map[string]any{"count": len(items) - limit})
			}
		} else {
			state.autoCommitsLimit = 0
			if len(items) > gitCommitPreviewThreshold {
				limit = gitCommitPreviewLimit
				moreLabel = panelText(c, "threadPanelMoreItems", map[string]any{"count": len(items) - limit})
			}
		}
		actionsWidth := float32(0)
		if hasCopy {
			actionsWidth = theme.ControlHeightCompact
		}
		onSelectCommit := o.OnSelectCommit

		ui.Column(c).MinWidth(0).Margin(0, -theme.SpaceInline).Bind(&state.commitsListHandle).Children(func() {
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

func applyGitViewportFit(c *ui.Context, state *GitState, total int, data GitData, showChanges, showActions bool) {
	state.autoCommitsLimit = 0
	if total <= 0 {
		return
	}

	const (
		rowH       float32 = 28
		moreRowH   float32 = 28
		bottomPadH float32 = theme.SpaceControl + theme.SpaceMicro
	)

	vpRect := state.viewportHandle.Bounds(c)
	listRect := state.commitsListHandle.Bounds(c)

	var remaining float32
	if vpRect.H > 0 && listRect.H > 0 {
		// Reconstruct the unscrolled list top so scrolling down never drifts the quota.
		unscrolledTop := listRect.Y + state.Scroll.Y
		remaining = (vpRect.Y + vpRect.H) - unscrolledTop - bottomPadH
	} else {
		availH := resolveViewportFitHeight(c, state.viewportHandle)
		if availH <= 0 {
			return
		}
		used := float32(62) + bottomPadH + theme.SpaceControl + 24
		if data.SyncWarning != "" {
			used += 38
		}
		if showChanges {
			used += 42
		}
		if showActions {
			if data.ShowCommitBox {
				used += 156
			} else {
				used += 56
			}
		}
		remaining = availH - used
	}

	maxK := total - 1
	if remaining > moreRowH {
		if bound := int((remaining-moreRowH)/rowH) + 1; bound < maxK {
			maxK = bound
		}
	} else {
		maxK = 1
	}

	sections := []viewportFitSection{
		{
			total:   total,
			limit:   &state.autoCommitsLimit,
			minKeep: 2,
			cost: func(quota int) float32 {
				if quota > 0 && quota < total {
					return float32(quota)*rowH + moreRowH
				}
				return float32(total) * rowH
			},
		},
	}
	fitViewportSections(sections, viewportFitConfig{
		remaining:      remaining,
		minQuota:       2,
		maxQuota:       maxK,
		foldOnOverflow: false,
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

func measureRelativeTimeWidth(c *ui.Context, state *GitState, font string, size float32, event, now time.Time) float32 {
	value := timer.FormatRelativeTime(event, now, c.Locale())
	var cache *textmeasure.Table
	if state != nil {
		cache = &state.relTimeWidthCache
	}
	w := cache.Measure(c, textmeasure.Key{
		Text:     value,
		Font:     font,
		Size:     size,
		Weight:   500,
		Features: "tnum",
	})
	return float32(math.Ceil(float64(w))) + 2*gitRelativeTimeInset + 2
}

func uint64Digits(n uint64) int {
	digits := 1
	for n >= 10 {
		n /= 10
		digits++
	}
	return digits
}

func resolveGitTnumMetrics(c *ui.Context, cache *gitTnumMetricsCache, tok theme.Tokens) gitTnumMetricsCache {
	font := tok.Typography.UIFont
	size := tok.Typography.Caption
	locale := c.Locale()
	zoom := c.Zoom()
	if cache != nil && cache.valid && cache.font == font && cache.size == size && cache.locale == locale && cache.zoom == zoom {
		return *cache
	}
	measure := func(text string) float32 {
		w, _ := c.MeasureText(0, ui.Span{
			Text:     text,
			Font:     font,
			Size:     size,
			Features: "tnum",
		})
		return w
	}
	w0 := measure("0")
	w8 := measure("8")
	plus1 := measure("+0")
	plus2 := measure("+00")
	minus1 := measure("−0")
	minus2 := measure("−00")

	digitW := max(max(plus2-plus1, minus2-minus1), max(w0, w8))
	m := gitTnumMetricsCache{
		valid:      true,
		font:       font,
		size:       size,
		locale:     locale,
		zoom:       zoom,
		digitWidth: digitW,
		plusBase:   max(float32(0), plus1-w0),
		minusBase:  max(float32(0), minus1-w0),
	}
	if cache != nil {
		*cache = m
	}
	return m
}

func measureDiffCounts(c *ui.Context, state *GitState, tok theme.Tokens, added, deleted uint64) (float32, float32) {
	var cache *gitTnumMetricsCache
	if state != nil {
		cache = &state.tnumMetrics
	}
	m := resolveGitTnumMetrics(c, cache, tok)
	addW := float32(math.Ceil(float64(m.plusBase + float32(uint64Digits(added))*m.digitWidth)))
	delW := float32(math.Ceil(float64(m.minusBase + float32(uint64Digits(deleted))*m.digitWidth)))
	return addW, delW
}

func measureSingleCountWidth(c *ui.Context, state *GitState, tok theme.Tokens, added, deleted uint64) float32 {
	addW, delW := measureDiffCounts(c, state, tok, added, deleted)
	return max(addW, delW) + 2
}

func measureDiffStatsWidth(c *ui.Context, state *GitState, tok theme.Tokens, added, deleted uint64, countWidth float32) float32 {
	addW, delW := measureDiffCounts(c, state, tok, added, deleted)
	if added > 0 && deleted == 0 && countWidth == 0 {
		return addW + 2
	}
	if deleted > 0 && added == 0 && countWidth == 0 {
		return delW + 2
	}
	return max(addW, countWidth) + gitDiffStatsGap + max(delW, countWidth) + 2
}
