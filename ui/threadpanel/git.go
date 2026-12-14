package threadpanel

import (
	"fmt"
	"math"
	"strconv"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/pathcore"
	"github.com/mira-lake/mila-ui/internal/uikernel/threadcore"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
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
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/textarea"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/timer"
)

const (
	gitMasterPaneWidth     float32 = 280
	gitRelativeTimeInset   float32 = 5
	gitEmptyStateMinHeight float32 = 120
	gitMinLabelWidth       float32 = 64
	gitCommitMinLines              = 2
	gitCommitMaxLines              = 4
	gitDiffStatsGap        float32 = 4
	gitPreviewDiffHeight   float32 = 220
)

// GitPanel renders a reusable desktop Git inspector panel composed from Mila UI
// controls. When o.Width is below WideSplitThreshold it presents a single-column
// view with commit detail drill-down; at or above WideSplitThreshold it switches
// to a side-by-side master-detail layout.
//
// Supply a retained, non-nil state per mounted instance and window; GitPanel
// panics if state is nil. It performs no Git, filesystem, or network I/O and
// emits all user intents through o's callbacks.
func GitPanel(state *GitState, data GitData, o GitOptions) ui.Element {
	if state == nil {
		panic("threadpanel: GitPanel requires a non-nil *GitState")
	}
	mount.Bind(state, (*GitState).Close)
	root := panelFrame()
	return root.Children(func() {
		mountSnapshot(&state.panelUpdates, nil, data, o, o.Snapshot, func(d GitData, options GitOptions) { renderGitPanel(state, d, options) })
	})
}

func renderGitPanel(state *GitState, data GitData, o GitOptions) ui.Element {
	c := ui.Current()

	tok := *theme.TokensOf().Peek()
	seam := seamColor(tok)
	label := o.Label
	if label == "" {
		label = panelText("threadPanelGitTitle", nil)
	}
	reduced := motion.Reduced(o.ReduceMotion).Peek()
	wide := !math.IsNaN(float64(o.Width)) && !math.IsInf(float64(o.Width), 0) && o.Width >= WideSplitThreshold
	selected, hasSelected := findGitCommit(data.Commits, state.SelectedSHA)

	if wide {
		rtl := panelRTL(c)
		return ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0)).
			Role(ui.RoleGroup).Label(label).Children(func() {
			master := ui.Column().Key("git-master").
				Style(s.Width(gitMasterPaneWidth), s.NoShrink(true), s.Height(s.Fill), s.MinHeight(0), s.BorderColor(seam))
			if rtl {
				master.Style(s.BorderWidth(0, 0, 0, theme.BorderWidthBase))
			} else {
				master.Style(s.BorderWidth(0, theme.BorderWidthBase, 0, 0))
			}
			master.Children(func() {
				renderGitMasterScroll(state, data, o, wide, reduced)
			})
			ui.Column().Key("git-detail").Style(s.Grow(1), s.MinWidth(0), s.Height(s.Fill), s.MinHeight(0)).Children(func() {
				if hasSelected {
					renderGitCommitDetailScroll(state, selected, data.Now, o, reduced, true)
				} else {
					renderEmptyPanelState(
						icons.GitCommitHorizontal(),
						panelText("threadPanelGitCommitDetail", nil),
						panelText("threadPanelGitSelectCommit", nil),
					)
				}
			})
		})
	}

	return ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0)).
		Role(ui.RoleGroup).Label(label).Children(func() {
		if state.DetailOpen && hasSelected {
			state.actionMenu.Close()

			renderDrillBackBar(
				panelText("threadPanelGitCommitDetail", nil),
				func() { state.DetailOpen = false; state.Refresh() },
				nil,
				reduced,
			)
			renderGitCommitDetailScroll(state, selected, data.Now, o, reduced, false)
			return
		}
		renderGitMasterScroll(state, data, o, wide, reduced)
	})
}

func renderGitMasterScroll(state *GitState, data GitData, o GitOptions, wide, reduced bool) {
	menuActions := filterGitMenuActions(data.MenuActions, data.PrimaryAction.ID)
	hasSecondary := data.SecondaryAction != nil && data.SecondaryAction.Label != ""
	showActions := data.ShowCommitBox || data.PrimaryAction.Label != "" || hasSecondary || len(menuActions) > 0
	if !showActions || len(menuActions) == 0 {
		state.actionMenu.Close()
	}
	showChanges := data.ChangedCount > 0 && o.OnOpenChanges != nil

	ui.ScrollView().Key("master-scroll").TrackScroll(scrollState(&state.Scroll)).Ref(&state.viewportHandle).Style(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0)).Children(func() {
		content := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0)).Style(s.Padding(0, 0, theme.SpaceControl))
		content.Children(func() {
			renderGitSummary(state, data, o, reduced)
			if showChanges {
				renderGitChangesBridge(state, data, o)
			}
			if showActions {
				renderGitActions(state, data, menuActions, o, reduced)
			}
			renderGitCommits(state, data, o, content, showChanges, showActions, wide, reduced)
		})
	})
}

func renderGitSummary(state *GitState, data GitData, o GitOptions, reduced bool) {
	tok := *theme.TokensOf().Peek()
	seam := seamColor(tok)
	monoFont := tok.Typography.MonoFont
	labelSize := tok.Typography.Label
	captionSize := tok.Typography.Caption
	branchLabel := panelText("threadPanelGitBranch", nil)
	baseLabel := panelText("threadPanelGitBase", nil)
	syncLabel := panelText("threadPanelGitSync", nil)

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

	syncText := gitSyncSummary(data)
	syncInk := tok.Text.Secondary
	switch data.SyncState {
	case GitSyncConflict:
		syncInk = tok.Status.Danger.Text
	case GitSyncWarning:
		syncInk = tok.Status.Warning.Text
	}

	ui.Column().Key("summary").Style(s.Width(s.Fill), s.MinWidth(0), s.Padding(theme.SpaceTight, theme.SpaceGroup), s.Gap(theme.SpaceHairline), s.BorderColor(seam), s.BorderWidth(0, 0, theme.BorderWidthBase, 0)).
		Children(func() {
			// Line 1: branch icon, mono branch name + copy button, optional inline → base picker.
			ui.Row().Key("branch-line").Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Gap(theme.SpaceMicro), s.Wrap(true)).Children(func() {
				ui.Row().Key("branch-group").Style(s.Grow(1), s.MinWidth(0), s.Align(s.Center), s.Gap(theme.SpaceMicro)).Children(func() {
					ui.Icon(icons.GitBranch()).Style(s.Width(theme.IconSmall), s.Height(theme.IconSmall), s.TextColor(tok.Text.Muted), s.NoShrink(true)).AccessHidden(true)
					if data.Branch == "" {
						ui.Text("—").Style(s.FontSize(labelSize), s.LineHeight(theme.LineHeightCompact), s.TextColor(tok.Text.Muted))
					} else {
						tip := data.Branch
						if data.DetachedHeadDetail != "" {
							tip = data.DetachedHeadDetail
						}
						branchEl := ui.Text(data.Branch).Key("branch-value").
							Style(s.Font(monoFont), s.FontSize(labelSize), s.FontWeight(500), s.LineHeight(theme.LineHeightCompact), s.TextColor(tok.Text.Primary), s.SingleLine(true), s.Ellipsis("…"), s.MinWidth(0), s.Shrink(1)).Tooltip(tip).Selectable()

						if data.DetachedHeadDetail != "" {
							branchEl.Description(data.DetachedHeadDetail)
						}
						copyBtn := gitCopyButton(branchLabel, data.Branch, reduced)
						if data.DetachedHeadDetail != "" {
							copyBtn.Tooltip(data.DetachedHeadDetail)
						}
					}
				})

				if showBase {
					state.baseSelected = data.BaseBranch
					currentBase := data.BaseBranch
					onSelectBase := o.OnSelectBase
					ui.Row().Key("base-group").Style(s.NoShrink(true), s.MinWidth(0), s.Align(s.Center), s.Gap(theme.SpaceHairline)).Children(func() {
						ui.Text("→").Style(s.FontSize(captionSize), s.TextColor(tok.Text.Muted), s.NoShrink(true)).AccessHidden(true)
						choice := ui.NewSignal(currentBase)
						picker.Select(choice, choices, picker.SelectOptions{
							Variant: picker.SelectMinimal,
							Label:   prop.Str(baseLabel),
							Query:   fieldSignal(&state.BaseQuery),
							OnChange: func() {
								defer state.Refresh()
								next := choice.Peek()
								choice.Set(currentBase)
								if onSelectBase != nil && next != "" && next != currentBase {
									onSelectBase(next)
								}
							},
						}).Key("base-select").Style(s.Font(monoFont))
					})
				}
			})

			// Line 2: plain-language sync summary.
			ui.Text(syncText).Key("sync-summary").
				Style(s.FontSize(captionSize), s.LineHeight(theme.LineHeightCaption), s.FontFeatures("tnum"), s.TextColor(syncInk), s.MinWidth(0)).Description(syncLabel).
				Selectable()

			// Optional compact warning or conflict callout row.
			if data.SyncWarning != "" {
				tone := tok.Status.Warning
				warnIcon := icons.TriangleAlert()
				if data.SyncState == GitSyncConflict {
					tone = tok.Status.Danger
					warnIcon = icons.CircleAlert()
				}
				ui.Row().Key("sync-warning").Style(s.Width(s.Fill), s.MinWidth(0), s.Margin(theme.SpaceHairline, 0, 0, 0), s.Padding(theme.SpaceMicro, theme.SpaceTight), s.Gap(theme.SpaceMicro), s.Align(s.Start), s.Radius(tok.Radius.Control), s.Background(tone.Surface), s.BorderWidth(theme.BorderWidthBase), s.BorderColor(tone.Border)).Children(func() {
					ui.Box().Style(s.Width(theme.IconMicro), s.Height(captionSize*theme.LineHeightCaption), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center)).AccessHidden(true).Children(func() {
						ui.Icon(warnIcon).Style(s.Width(theme.IconMicro), s.Height(theme.IconMicro), s.TextColor(tone.Text)).AccessHidden(true)
					})
					ui.Text(data.SyncWarning).Style(s.FontSize(captionSize), s.LineHeight(theme.LineHeightCaption), s.TextColor(tone.Text), s.MinWidth(0), s.Grow(1)).Selectable()
				})
			}
		})
}

func renderGitActions(state *GitState, data GitData, menuActions []GitMenuAction, o GitOptions, reduced bool) {
	tok := *theme.TokensOf().Peek()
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

	ui.Column().Key("actions").Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceTight), s.BorderColor(seam), s.BorderWidth(0, 0, theme.BorderWidthBase, 0)).Style(s.Padding(theme.SpaceTight, theme.SpaceGroup, theme.SpaceControl)).
		Children(func() {
			var validation *ui.Memo[string]
			var invalid func() bool
			if data.ShowCommitBox {
				message := fieldSignal(&state.CommitMessage)
				if act.Label != "" && !act.Disabled && !act.Running && o.ValidateCommitMessage != nil {
					validation = ui.NewMemo(func() string { return o.ValidateCommitMessage(message.Get()) })
					invalid = func() bool { return validation.Get() != "" }
				}
				commitLabel := panelText("threadPanelGitCommitLabel", nil)
				if o.OnGenerateCommitMessage != nil {
					onGen := o.OnGenerateCommitMessage
					ui.Row().Key("commit-head").Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Gap(theme.SpaceMicro)).Children(func() {
						ui.Text(commitLabel).Style(s.FontSize(captionSize), s.FontWeight(500), s.TextColor(mutedInk), s.SingleLine(true), s.MinWidth(0), s.Grow(1))
						onPanelClick(button.LoadingButton(panelText("threadPanelGitAIGenerate", nil), button.Options{
							Icon: icons.Sparkles,
							Style: button.Style{
								Variant: button.Quiet,
								Size:    button.Mini,
								Busy:    prop.Flag(data.GeneratingCommitMessage),
							},
						}).Disabled(act.Running || data.GeneratingCommitMessage).Key("ai-generate"), func() {
							onGen()
							if text := state.CommitMessage; text != message.Peek() {
								message.Set(text)
							}
						})
					})
				}
				textarea.TextArea(message, textarea.Options{
					Label:       prop.Str(commitLabel),
					Placeholder: func() string { return panelText("threadPanelGitCommitPlaceholder", nil) },
					MinLines:    gitCommitMinLines,
					MaxLines:    gitCommitMaxLines,
				}).Disabled(act.Running).Key("commit-message")
				if len(data.CommitFiles) > 0 {
					renderGitPickFiles(state, data, o)
				}
			}

			if act.Label != "" || hasSecondary || len(menuActions) > 0 {
				var primaryBtn ui.Element
				ui.Row().Key("action-row").Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Gap(theme.SpaceInline), s.Wrap(true)).Children(func() {
					if act.Label != "" {
						actionID := act.ID
						onPrimary := o.OnPrimaryAction
						primaryBtn = button.Button(act.Label, button.Options{
							Style: button.Style{
								Variant: button.Primary,
								Size:    button.Small,
								Busy:    prop.Flag(act.Running),
							},
							Progress: act.Running,
						}).Key("primary-action").Style(s.Grow(1)).Style(s.MinWidth(0))
						if invalid != nil {
							primaryBtn.Disabled(invalid)
						} else if act.Disabled {
							primaryBtn.Disabled(true)
						}
						if elapsed != "" {
							primaryBtn.Description(elapsed)
						}
						if !act.Disabled && !act.Running && onPrimary != nil {
							onPanelClick(primaryBtn, func() {
								text := state.CommitMessage
								if validation != nil && o.ValidateCommitMessage(text) != "" {
									return
								}
								defer state.Refresh()
								onPrimary(actionID, text)
							})
						}
						if elapsed != "" {
							ui.Text(elapsed).Style(s.FontSize(captionSize), s.FontFeatures("tnum"), s.TextColor(mutedInk), s.NoShrink(true), s.SingleLine(true))
						}
					}
					if hasSecondary {
						sec := *data.SecondaryAction
						secID := sec.ID
						onSecondary := o.OnSecondaryAction
						secBtn := button.Button(sec.Label, button.Options{
							Style: button.Style{
								Variant: button.Neutral,
								Size:    button.Small,
								Busy:    prop.Flag(sec.Running),
							},
							Progress: sec.Running,
						}).Disabled(sec.Disabled).Key("secondary-action").Style(s.NoShrink(true)).Style(s.MinWidth(0))
						if !sec.Disabled && !sec.Running && onSecondary != nil {
							onPanelClick(secBtn, func() {
								onSecondary(secID)
							})
						}
					}
					if len(menuActions) > 0 {
						renderGitOverflowActionMenu(state, data, menuActions, o.OnMenuAction)
					}
				})
				if validation != nil {
					primaryBtn.Description(validation)
					ui.Show(invalid, func() {
						ui.Text(validation).Style(s.FontSize(captionSize), s.LineHeight(theme.LineHeightCaption), s.TextColor(mutedInk), s.MinWidth(0))
					})
				} else if showReason {
					reason := ui.Text(act.DisabledReason).Style(s.FontSize(captionSize), s.LineHeight(theme.LineHeightCaption), s.TextColor(mutedInk), s.MinWidth(0))
					if primaryBtn.Valid() {
						primaryBtn.DescribedBy(reason)
					}
				}
			}
		})
}

func renderGitPickFiles(state *GitState, data GitData, o GitOptions) {
	tok := *theme.TokensOf().Peek()
	palette := icons.NewFileTypePalette(tok, tok.Text.Muted)

	selectedCount := 0
	for _, f := range data.CommitFiles {
		if f.Staged {
			selectedCount++
		}
	}
	title := panelText("threadPanelGitPickFiles", map[string]any{
		"selected": selectedCount,
		"total":    len(data.CommitFiles),
	})

	forcedOpen := true
	openPtr := &state.PickFilesOpen
	if data.ExternalPartialStaging {
		openPtr = &forcedOpen
	}

	ui.Column().Key("pick-files-wrap").Style(s.MinWidth(0), s.Margin(0, -theme.SpaceTight)).Children(func() {
		card.ExpandableCard(fieldSignal(openPtr), card.ExpandableCardOptions{
			Title:             prop.Str(title),
			Flat:              true,
			LeadingDisclosure: true,
		}, func() {
			ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceHairline)).Children(func() {
				if data.ExternalPartialStaging {
					ui.Text(panelText("threadPanelGitPartialStagingNote", nil)).Key("partial-note").
						Style(s.FontSize(tok.Typography.Micro), s.LineHeight(theme.LineHeightCaption), s.TextColor(tok.Status.Warning.Text), s.MinWidth(0), s.Padding(0, 0, theme.SpaceHairline, 0))
				}
				onToggle := o.OnToggleCommitFile
				for i, f := range data.CommitFiles {
					file := f
					checked := file.Staged
					name, dir := pathcore.SplitDisplayPath(file.Path)
					if name == "" {
						name = file.Path
					}
					ui.Row().Key(threadPanelSafeKey(fmt.Sprintf("pick-%d-", i), file.Path)).Style(s.Width(s.Fill), s.MinWidth(0), s.Height(24), s.Gap(theme.SpaceMicro), s.Align(s.Center)).Children(func() {
						checkbox.Checkbox(ui.NewSignal(checked), checkbox.Options{
							Label:     prop.Str(file.Path),
							HideLabel: true,
						}).Disabled(onToggle == nil).Key("include").Style(s.NoShrink(true)).OnChange(func() {
							if onToggle != nil {
								onToggle(file.Path, !checked)
								state.Refresh()
							}
						})
						palette.DrawFile(file.Path, theme.IconSmall, theme.Tint{})
						ui.Text(name).Style(s.FontSize(tok.Typography.Caption), s.FontWeight(500), s.TextColor(tok.Text.Primary), s.SingleLine(true), s.Ellipsis("…"), s.MinWidth(0), s.NoShrink(true)).Tooltip(file.Path)
						if dir != "" {
							ui.Text(dir).Style(s.FontSize(tok.Typography.Caption), s.TextColor(tok.Text.Muted), s.SingleLine(true), s.Ellipsis("…"), s.MinWidth(0), s.Grow(1), s.Shrink(1)).Tooltip(file.Path)
						} else {
							ui.Box().Style(s.Grow(1), s.MinWidth(0)).AccessHidden(true)
						}
						diffviewer.DiffStats(diffviewer.DiffCounts{
							Added:   file.Added,
							Deleted: file.Deleted,
							Status:  diffviewer.StatsComplete,
						}, diffviewer.DiffStatsOptions{
							Variant:  diffviewer.StatsNumbers,
							Label:    prop.Str(file.Path),
							OmitZero: true,
						}).Key("stats").Style(s.NoShrink(true))
					})
				}
			})
		}).Key("pick-files").Style(s.BorderWidth(0))
	})
}

func renderGitOverflowActionMenu(state *GitState, data GitData, menuActions []GitMenuAction, onMenu func(string)) {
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
			Icon:         itemAction.Icon,
			OnInvoke:     invoke,
		})
	}
	menu.ActionMenu(&state.actionMenu, menu.ActionMenuOptions{
		ObjectID:     prop.Str(objID),
		TriggerLabel: panelTextLive("threadPanelGitMoreActions", nil),
		CancelLabel:  panelTextLive("threadPanelCancel", nil),
		Actions:      func() []menu.ActionItem { return items },
	}, ui.Element{}).Key("more-actions")
}

func renderGitChangesBridge(state *GitState, data GitData, o GitOptions) {
	c := ui.Current()
	tok := *theme.TokensOf().Peek()
	seam := seamColor(tok)
	mutedInk := tok.Text.Muted
	changesLabel := panelText("threadPanelGitOpenChanges", map[string]any{"count": data.ChangedCount})
	statsWidth := measureDiffStatsWidth(state, tok, data.AddedLines, data.DeletedLines, 0) + theme.SpaceMicro + theme.IconSmall

	ui.Column().Key("changes-bridge").Style(s.Width(s.Fill), s.MinWidth(0), s.Padding(theme.SpaceInline, theme.SpaceGroup), s.BorderColor(seam), s.BorderWidth(0, 0, theme.BorderWidthBase, 0)).
		Children(func() {
			// Omit FillWidth so the stretched column absorbs both negative horizontal
			// margins and keeps list.Row's 6-DIP inset aligned with the section edge.
			ui.Column().Style(s.MinWidth(0), s.Margin(0, -theme.SpaceInline)).Children(func() {
				list.Row(list.Item{
					ID:    "changes",
					Title: changesLabel,
					Icon:  icons.FileDiff(),
					Trailing: func() {
						ui.Row().Style(s.Align(s.Center), s.Gap(theme.SpaceMicro)).Children(func() {
							diffviewer.DiffStats(diffviewer.DiffCounts{
								Added:   data.AddedLines,
								Deleted: data.DeletedLines,
								Status:  diffviewer.StatsComplete,
							}, diffviewer.DiffStatsOptions{
								Variant:  diffviewer.StatsNumbers,
								Label:    prop.Str(changesLabel),
								OmitZero: true,
							}).Key("changes-stats")
							chevron := icons.ChevronRight()
							if panelRTL(c) {
								chevron = icons.ChevronLeft()
							}
							ui.Icon(chevron).Style(s.Width(theme.IconSmall), s.Height(theme.IconSmall), s.TextColor(mutedInk), s.NoShrink(true)).AccessHidden(true)
						})
					},
				}, list.RowOptions{
					TrailingWidth: statsWidth,
					OnActivate:    o.OnOpenChanges,
				}).Key("open-changes")
			})
		})
}

func renderGitCommits(state *GitState, data GitData, o GitOptions, content ui.Element, showChanges, showActions, wide, reduced bool) {
	tok := *theme.TokensOf().Peek()
	uiFont := tok.Typography.UIFont
	captionSize := tok.Typography.Caption
	mutedInk := tok.Text.Muted
	commitsTitle := panelText("threadPanelGitCommits", nil)
	dateLabel := panelText("threadPanelGitDate", nil)
	copySHALabel := panelText("threadPanelCopySHA", nil)

	ui.Column().Key("commits-section").Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceMicro)).Style(s.Padding(theme.SpaceControl, theme.SpaceGroup, 0)).
		Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Gap(theme.SpaceTight)).Children(func() {
				ui.Text(commitsTitle).Style(s.FontSize(captionSize), s.FontWeight(600), s.TextColor(mutedInk), s.MinWidth(0), s.SingleLine(true))
				if len(data.Commits) > 0 {
					ui.Text(strconv.Itoa(len(data.Commits))).Style(s.FontSize(captionSize), s.FontFeatures("tnum"), s.TextColor(mutedInk), s.NoShrink(true), s.SingleLine(true))
				}
			})

			if len(data.Commits) == 0 {
				state.autoCommitsLimit = 0
				ui.Column().Key("commits-empty").Style(s.Width(s.Fill), s.MinWidth(0), s.MinHeight(gitEmptyStateMinHeight)).Children(func() {
					renderEmptyPanelState(
						icons.GitCommitVertical(),
						panelText("threadPanelGitNoCommits", nil),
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
				itemID := threadcore.UniqueCommitItemID(commit.SHA, commit.ShortSHA, i, seenIDs)
				idToSHA[itemID] = commit.SHA
				if selectedItemID == "" && state.SelectedSHA != "" && commit.SHA == state.SelectedSHA {
					selectedItemID = itemID
				}

				subject := commitSubject(commit)

				ts := commit.Timestamp
				now := data.Now
				timeWidth = max(timeWidth, measureRelativeTimeWidth(state, uiFont, captionSize, ts, now))

				copyValue := commit.SHA
				if copyValue == "" {
					copyValue = commit.ShortSHA
				}
				var actionsFn func()
				if copyValue != "" {
					hasCopy = true
					val := copyValue
					actionsFn = func() {
						gitCopyButton(copySHALabel, val, reduced)
					}
				}

				items = append(items, list.Item{
					ID:    itemID,
					Title: subject,
					Trailing: func() {
						timer.RelativeTime(
							func() time.Time { return ts },
							func() time.Time { return now },
							timer.RelativeTimeOptions{
								Label: prop.Str(dateLabel),
							},
						).Key("time")
					},
					Actions: actionsFn,
				})
			}

			if !o.FitViewport {
				state.autoCommitsLimit = 0
			}
			total := len(items)
			limit := ui.NewSignal(threadcore.ResolveGitCommitLimit(total, state.autoCommitsLimit, o.FitViewport))
			actionsWidth := float32(0)
			if hasCopy {
				actionsWidth = theme.ControlHeightCompact
			}
			onSelectCommit := o.OnSelectCommit

			ui.Column().Style(s.MinWidth(0), s.Margin(0, -theme.SpaceInline)).Ref(&state.commitsListHandle).Children(func() {
				if o.FitViewport {
					// The editor and validation text can move the list without resizing it.
					vp, listBox, column := state.viewportHandle.Size(), state.commitsListHandle.Size(), content.Size()
					readers.WatchSnapshot(func() [3]ui.Size { return [3]ui.Size{vp.Get(), listBox.Get(), column.Get()} }, func(sz, _ [3]ui.Size) {
						if sz[0].Height <= 0 || sz[1].Height <= 0 {
							return
						}
						applyGitViewportFit(state, total, data, showChanges, showActions)
						limit.Set(threadcore.ResolveGitCommitLimit(total, state.autoCommitsLimit, o.FitViewport))
					})
				}

				list.List(&state.List, items, list.Options{
					Label:      prop.Str(commitsTitle),
					SelectedID: prop.Str(selectedItemID),
					Timeline:   true,
					Limit:      limit.Get,
					Expanded:   prop.Flag(state.CommitsExpanded),
					MoreLabel: func() string {
						if n := limit.Get(); n > 0 {
							return panelText("threadPanelMoreItems", map[string]any{"count": total - n})
						}
						return ""
					},
					LessLabel:     panelTextLive("threadPanelLessItems", nil),
					TrailingWidth: timeWidth,
					ActionsWidth:  actionsWidth,
					RevealActions: true,
					OnSelect: func(id string) {
						defer state.Refresh()
						sha := idToSHA[id]
						changed := state.SelectedSHA != sha
						state.SelectedSHA = sha
						if changed && onSelectCommit != nil {
							onSelectCommit(sha)
						}
					},
					OnActivate: func(id string) {
						defer state.Refresh()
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
						state.Refresh()
					},
				}).Key("commits")
			})
		})
}

func applyGitViewportFit(state *GitState, total int, data GitData, showChanges, showActions bool) {
	c := ui.Current()
	vpRect := state.viewportHandle.Bounds()
	listRect := state.commitsListHandle.Bounds()
	_, winH := c.Size().Peek().Width, c.Size().Peek().Height
	state.autoCommitsLimit = threadcore.ComputeGitAutoCommitLimit(threadcore.GitViewportFitInput{
		TotalCommits:  total,
		ViewportY:     vpRect.Y,
		ViewportH:     vpRect.H,
		ListY:         listRect.Y,
		ListH:         listRect.H,
		ScrollY:       ui.Untrack(state.Scroll.Y),
		FallbackH:     winH,
		BottomPadH:    theme.SpaceControl + theme.SpaceMicro,
		SectionPadTop: theme.SpaceControl,
		HasWarning:    data.SyncWarning != "",
		ShowChanges:   showChanges,
		ShowActions:   showActions,
		ShowCommitBox: data.ShowCommitBox,
	})
}

func gitCopyButton(label, value string, reduced bool) ui.Element {
	tok := *theme.TokensOf().Peek()
	btn := button.CopyButton(label, value, button.CopyButtonOptions{
		RetainFocus: true,
		Style: button.Style{
			Variant:  button.Quiet,
			Size:     button.Compact,
			IconOnly: true,
		},
	}).Style(s.NoShrink(true))
	btn.Style(s.TextColor(tok.Text.Muted), s.Hover(s.TextColor(tok.Text.Primary)), s.FocusVisible(s.TextColor(tok.Text.Primary)))
	return btn
}

func gitSyncSummary(data GitData) string {
	summary := threadcore.ResolveGitSyncSummary(threadcore.GitSyncState(data.SyncState), data.Branch, data.BaseBranch, data.Ahead, data.Behind)
	switch summary.Kind {
	case threadcore.GitSyncSummaryAheadBehind:
		return panelText("threadPanelGitAheadBehind", map[string]any{
			"ahead":  summary.Ahead,
			"behind": summary.Behind,
			"base":   summary.Base,
		})
	case threadcore.GitSyncSummaryEven:
		return panelText("threadPanelGitEven", map[string]any{"base": summary.Base})
	default:
		return panelText("threadPanelGitClean", nil)
	}
}

func filterGitMenuActions(actions []GitMenuAction, primaryID string) []GitMenuAction {
	indices := threadcore.FilterGitMenuActionIndices(len(actions), primaryID, func(i int) (string, string) {
		return actions[i].Label, actions[i].ID
	})
	if len(indices) == 0 {
		return nil
	}
	out := make([]GitMenuAction, len(indices))
	for i, idx := range indices {
		out[i] = actions[idx]
	}
	return out
}

func findGitCommit(commits []GitCommit, sha string) (GitCommit, bool) {
	idx := threadcore.FindGitCommitIndex(len(commits), sha, func(i int) string {
		return commits[i].SHA
	})
	if idx < 0 {
		return GitCommit{}, false
	}
	return commits[idx], true
}

func commitSubject(commit GitCommit) string {
	return threadcore.CommitSubject(commit.Subject, commit.SHA, commit.ShortSHA)
}

func shortCommitSHA(commit GitCommit) string {
	return threadcore.ShortCommitSHA(commit.SHA, commit.ShortSHA)
}

func gitRunningElapsed(since, now time.Time) string {
	if since.IsZero() || now.IsZero() {
		return ""
	}
	return timer.FormatDuration(now.Sub(since), timer.Clock)
}

func measureDescriptionLabelWidth(tok theme.Tokens, labels []string) float32 {
	var widest float32
	for _, label := range labels {
		w := ui.Untrack(func() float32 {
			return textmeasure.MeasureWidth(textmeasure.Key{Text: label, Font: tok.Typography.UIFont, Size: tok.Typography.Label})
		})
		widest = max(widest, float32(math.Ceil(float64(w))))
	}
	return max(gitMinLabelWidth, widest+theme.SpaceControl+theme.SpaceMicro)
}

func measureRelativeTimeWidth(state *GitState, font string, size float32, event, now time.Time) float32 {
	c := ui.Current()
	value := timer.FormatRelativeTime(event, now, c.Locale())
	var cache *textmeasure.Table
	if state != nil {
		cache = &state.relTimeWidthCache
	}
	w := ui.Untrack(func() float32 {
		return cache.Measure(textmeasure.Key{
			Text:     value,
			Font:     font,
			Size:     size,
			Weight:   500,
			Features: "tnum",
		})
	})
	return float32(math.Ceil(float64(w))) + 2*gitRelativeTimeInset + 2
}

func resolveGitTnumMetrics(cache *gitTnumMetricsCache, tok theme.Tokens) gitTnumMetricsCache {
	c := ui.Current()
	font := tok.Typography.UIFont
	size := tok.Typography.Caption
	locale := c.Locale()
	zoom := ui.Untrack(c.Zoom)
	if cache != nil && cache.valid && cache.font == font && cache.size == size && cache.locale == locale && cache.zoom == zoom {
		return *cache
	}
	measure := func(text string) float32 {
		w := ui.Untrack(func() float32 {
			return textmeasure.MeasureWidth(textmeasure.Key{Text: text, Font: font, Size: size, Features: "tnum"})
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

func measureDiffCounts(state *GitState, tok theme.Tokens, added, deleted uint64) (float32, float32) {
	var cache *gitTnumMetricsCache
	if state != nil {
		cache = &state.tnumMetrics
	}
	m := resolveGitTnumMetrics(cache, tok)
	addW := float32(math.Ceil(float64(m.plusBase + float32(threadcore.UintDigits(added))*m.digitWidth)))
	delW := float32(math.Ceil(float64(m.minusBase + float32(threadcore.UintDigits(deleted))*m.digitWidth)))
	return addW, delW
}

func measureSingleCountWidth(state *GitState, tok theme.Tokens, added, deleted uint64) float32 {
	addW, delW := measureDiffCounts(state, tok, added, deleted)
	return max(addW, delW) + 2
}

func measureDiffStatsWidth(state *GitState, tok theme.Tokens, added, deleted uint64, countWidth float32) float32 {
	addW, delW := measureDiffCounts(state, tok, added, deleted)
	if added > 0 && deleted == 0 && countWidth == 0 {
		return addW + 2
	}
	if deleted > 0 && added == 0 && countWidth == 0 {
		return delW + 2
	}
	return max(addW, countWidth) + gitDiffStatsGap + max(delW, countWidth) + 2
}
