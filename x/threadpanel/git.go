package threadpanel

import (
	"math"
	"strconv"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/threadcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/textmeasure"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/diffviewer"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/list"
	"github.com/mira-lake/mila-ui/ui/picker"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/timer"
)

const (
	gitMasterPaneWidth     float32 = 280
	gitEmptyStateMinHeight float32 = 120
	gitMinLabelWidth       float32 = 64
	gitCommitMinLines              = 2
	gitCommitMaxLines              = 4
	gitDiffStatsGap        float32 = 4
	gitPreviewDiffHeight   float32 = 220
)

// GitPanel renders a reusable desktop Git inspector panel composed from Mila UI
// controls. A finite positive o.Width sets the layout width. Other values use
// the measured panel width. Below WideSplitThreshold it presents a single-column
// view with commit detail drill-down; at or above WideSplitThreshold it switches
// to a side-by-side master-detail layout.
//
// Supply a retained, non-nil state per mounted instance and window; GitPanel
// panics if state is nil. It performs no Git, filesystem, or network I/O and
// emits all user intents through o's callbacks.
func GitPanel(state *GitState, data *ui.Signal[*GitData], o GitOptions) ui.Element {
	if state == nil {
		panic("threadpanel: GitPanel requires a non-nil *GitState")
	}
	c := ui.Current()
	tokens := theme.TokensOf()
	mount.Bind(state, func(s *GitState) { s.Reset() })

	readData := func() GitData {
		state.changes()
		if d := readPtr(data); d != nil {
			return *d
		}
		return GitData{}
	}
	peekData := func() GitData {
		if d := peekPtr(data); d != nil {
			return *d
		}
		return GitData{}
	}

	label := propTextOrI18n(c, o.Label, "threadPanelGitTitle")

	var selection gitSelectionCache
	renderDetail := func(wide bool) {
		mountGitHistory(state, data, true, func(locale string, now func() time.Time) {
			d := peekData()
			if commit := selection.resolve(state, d); commit != nil {
				renderGitCommitDetailScroll(state, *commit, now, locale, o, wide)
			} else if wide {
				renderEmptyPanelState(
					icons.GitCommitHorizontal(),
					i18n.Live(c, "threadPanelGitCommitDetail"),
					i18n.Live(c, "threadPanelGitSelectCommit"),
				)
			}
		})
	}

	renderWideChildren := func() {
		master := ui.Column().Key("git-master").
			Style(s.Width(gitMasterPaneWidth), s.NoShrink(true), s.Height(s.Fill), s.MinHeight(0))
		applyLeadingPaneDivider(tokens, master).Children(func() {
			renderGitMasterScroll(state, data, o, true)
		})
		ui.Column().Key("git-detail").Style(s.Grow(1), s.MinWidth(0), s.Height(s.Fill), s.MinHeight(0)).Children(func() {
			renderDetail(true)
		})
	}

	renderNarrowChildren := func() {
		var returnToList bool
		mount.KeyedBool(func() bool {
			d := readData()
			if !state.DetailOpen {
				selection = gitSelectionCache{}
				state.previewSHA, state.previewFile = "", ""
				return false
			}
			return selection.resolve(state, d) != nil
		}, func(inDetail bool) {
			restore := returnToList
			returnToList = false
			if inDetail {
				state.actionMenu.Dismiss()
				renderDrillBackBar(
					i18n.Live(c, "threadPanelGitCommitDetail"),
					ui.Untrack(state.viewportHandle.FocusWithin),
					func() {
						returnToList = true
						state.DetailOpen = false
						state.Refresh()
					},
				)
				renderDetail(false)
				return
			}
			renderGitMasterScroll(state, data, o, false)
			if restore {
				scheduleDrillFocus(c, func() bool { return len(peekData().Commits) > 0 }, func() { state.List.Focus() })
			}
		})
	}

	if isFinitePositive(o.Width) {
		if o.Width >= WideSplitThreshold {
			return ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0)).
				Role(ui.RoleGroup).Label(label).Children(renderWideChildren)
		}
		return ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0)).
			Role(ui.RoleGroup).Label(label).Children(renderNarrowChildren)
	}

	root := ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0)).
		Role(ui.RoleGroup).Label(label)
	panelWidthSig := ui.NewSignal(float32(0))
	var lastSize ui.Size
	mount.WatchSize(root, &lastSize, func(wChanged, _ bool) {
		if wChanged {
			panelWidthSig.Set(lastSize.Width)
		}
	})
	wideMemo := ui.NewMemo(func() bool {
		return panelWidthSig.Get() >= WideSplitThreshold
	})
	return root.Children(func() {
		mount.KeyedBool(wideMemo.Get, func(wide bool) {
			if wide {
				ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0)).
					Children(renderWideChildren)
				return
			}
			renderNarrowChildren()
		})
	})
}

func renderGitMasterScroll(state *GitState, data *ui.Signal[*GitData], o GitOptions, wide bool) {
	scrollEl := ui.ScrollView().Key("master-scroll").TrackScroll(scrollState(&state.Scroll)).Ref(&state.viewportHandle).
		Style(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0))
	ui.OnCleanup(func() {
		if state.viewportHandle == scrollEl {
			state.viewportHandle = ui.Element{}
		}
	})

	scrollEl.Children(func() {
		content := ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Padding(0, 0, theme.SpaceControl))
		content.Children(func() {
			mountGitSummary(state, data, o)
			mountGitChangesBridge(state, data, o)

			// Actions section: keeps commit message TextArea stably mounted.
			renderGitActionsZone(state, data, o)

			mountGitHistory(state, data, false, func(locale string, now func() time.Time) {
				renderGitCommits(state, data, now, o, content, wide)
			})
		})
	})
}

func renderGitSummary(state *GitState, data gitSummary, options []GitBranchOption, o GitOptions, syncSummary func() gitSummary) {
	c := ui.Current()
	tokens := theme.TokensOf()
	monoFont := func() string { return tokens.Get().Typography.MonoFont }
	branchLabel := i18n.Live(c, "threadPanelGitBranch")
	baseLabel := i18n.Live(c, "threadPanelGitBase")

	var choices []picker.SelectOption
	if len(options) > 0 {
		choices = make([]picker.SelectOption, 0, len(options))
		for _, opt := range options {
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

	ui.Column().Key("summary").Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Padding(theme.SpaceTight, theme.SpaceGroup),
		s.Gap(theme.SpaceHairline),
		seamBorderColor(tokens),
		s.BorderWidth(0, 0, theme.BorderWidthBase, 0),
	).Children(func() {
		// Line 1: branch icon, mono branch name + copy button, optional inline compare-base picker.
		branchLine := ui.Row().Key("branch-line").Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Gap(theme.SpaceMicro), s.Wrap(true))
		branchLine.Children(func() {
			ui.Row().Key("branch-group").Style(s.Grow(1), s.MinWidth(0), s.Align(s.Center), s.Gap(theme.SpaceMicro)).Children(func() {
				ui.Icon(icons.GitBranch()).Style(s.Width(theme.IconSmall), s.Height(theme.IconSmall), paintutil.MutedText(tokens), s.NoShrink(true)).AccessHidden(true)
				if data.Branch == "" {
					ui.Text("—").Style(paintutil.LabelSize(tokens), s.LineHeight(theme.LineHeightCompact), paintutil.MutedText(tokens))
				} else {
					branch := ui.Text(data.Branch).Key("branch-value").
						Style(
							s.Font(monoFont),
							paintutil.LabelSize(tokens),
							s.FontWeight(500),
							s.LineHeight(theme.LineHeightCompact),
							paintutil.PrimaryText(tokens),
							s.SingleLine(true),
							s.Ellipsis("…"),
							s.MinWidth(0),
							s.Shrink(1),
						).Selectable()

					copyBtn := gitCopyButton(branchLabel, data.Branch)
					if data.DetachedHeadDetail != "" {
						branch.Tooltip(data.DetachedHeadDetail)
						copyBtn.Tooltip(data.DetachedHeadDetail)
					} else {
						branch.TooltipTruncated()
					}
				}
			})

			if showBase {
				currentBase := data.BaseBranch
				onSelectBase := o.OnSelectBase
				baseDisplay := currentBase
				for _, ch := range choices {
					if ch.ID == currentBase && ch.Label != "" {
						baseDisplay = ch.Label
						break
					}
				}
				fullPrefix := panelTextFor(data.locale, "threadPanelGitComparePrefix", nil)
				compactPrefix := panelTextFor(data.locale, "threadPanelGitCompareCompact", nil)
				compareTip := ""
				if baseDisplay != "" {
					compareTip = panelTextFor(data.locale, "threadPanelGitCompareTooltip", map[string]any{"base": baseDisplay})
				}
				lineSize := branchLine.Size()
				fullBaseW := ui.NewMemo(func() float32 {
					tok := tokens.Get()
					prefixW := textmeasure.MeasureWidth(textmeasure.Key{
						Text: fullPrefix,
						Font: tok.Typography.UIFont,
						Size: tok.Typography.Caption,
					})
					baseW := textmeasure.MeasureWidth(textmeasure.Key{
						Text: baseDisplay,
						Font: tok.Typography.MonoFont,
						Size: tok.Typography.Label,
					})
					// Reserve minimal trigger chrome + chevron + group spacing.
					return float32(math.Ceil(float64(prefixW+baseW))) + 44
				})
				useCompact := ui.NewMemo(func() bool {
					lineW := lineSize.Get().Width
					if lineW <= 0 {
						return false
					}
					w := fullBaseW.Get()
					return w > lineW*0.58 || lineW-w < 104
				})
				baseGroup := ui.Row().Key("base-group").Style(s.NoShrink(true), s.MaxWidth(s.Percent(100)), s.MinWidth(0), s.Align(s.Center), s.Gap(theme.SpaceHairline))
				if compareTip != "" {
					baseGroup.Tooltip(compareTip)
				}
				baseGroup.Children(func() {
					prefix := ui.Text(func() string {
						if useCompact.Get() {
							return compactPrefix
						}
						return fullPrefix
					}).Key("base-prefix").Style(paintutil.MutedCaption(tokens), s.SingleLine(true), s.NoShrink(true)).AccessHidden(true)
					if compareTip != "" {
						prefix.Tooltip(compareTip)
					}
					choice := ui.NewSignal(currentBase)
					picker.Select(choice, choices, picker.SelectOptions{
						Variant: picker.SelectMinimal,
						Label:   baseLabel,
						Query:   state.bindString(&state.BaseQuery),
						OnChange: func() {
							defer state.Refresh()
							next := choice.Peek()
							choice.Set(currentBase)
							if onSelectBase != nil && next != "" && next != currentBase {
								onSelectBase(next)
							}
						},
					}).Key("base-select").Style(s.Font(monoFont), s.MinWidth(0), s.Shrink(1))
				})
			}
		})

		mount.KeyedAny(func() any { return syncSummary() }, func(value any) {
			renderGitSync(value.(gitSummary))
		})
	})
}

func renderGitSync(data gitSummary) {
	tokens := theme.TokensOf()
	syncLabel := i18n.Live(ui.Current(), "threadPanelGitSync")
	syncText := gitSyncSummary(data, data.locale)
	syncInk := theme.Color(func(tok *theme.Tokens) s.Color {
		switch data.SyncState {
		case GitSyncConflict:
			return tok.Status.Danger.Text
		case GitSyncWarning:
			return tok.Status.Warning.Text
		default:
			return tok.Text.Secondary
		}
	})

	// Line 2: plain-language sync summary.
	ui.Text(syncText).Key("sync-summary").
		Style(paintutil.CaptionSize(tokens), s.LineHeight(theme.LineHeightCaption), s.FontFeatures("tnum"), s.TextColor(syncInk), s.MinWidth(0)).
		Description(syncLabel).
		Selectable()

	// Optional compact warning or conflict callout row.
	if data.SyncWarning != "" {
		conflict := data.SyncState == GitSyncConflict
		warnIcon := icons.TriangleAlert()
		if conflict {
			warnIcon = icons.CircleAlert()
		}
		toneOf := func(tok *theme.Tokens) theme.Tone {
			if conflict {
				return tok.Status.Danger
			}
			return tok.Status.Warning
		}
		ui.Row().Key("sync-warning").Style(
			s.Width(s.Fill),
			s.MinWidth(0),
			s.Margin(theme.SpaceHairline, 0, 0, 0),
			s.Padding(theme.SpaceMicro, theme.SpaceTight),
			s.Gap(theme.SpaceMicro),
			s.Align(s.Start),
			paintutil.ControlRadius(tokens),
			s.Background(theme.Color(func(tok *theme.Tokens) s.Color { return toneOf(tok).Surface })),
			s.BorderWidth(theme.BorderWidthBase),
			s.BorderColor(theme.Color(func(tok *theme.Tokens) s.Color { return toneOf(tok).Border })),
		).Children(func() {
			ui.Box().Style(
				s.Width(theme.IconMicro),
				s.Height(func() float32 { return tokens.Get().Typography.Caption * theme.LineHeightCaption }),
				s.NoShrink(true),
				s.Align(s.Center),
				s.Justify(s.Center),
			).AccessHidden(true).Children(func() {
				ui.Icon(warnIcon).Style(
					s.Width(theme.IconMicro),
					s.Height(theme.IconMicro),
					s.TextColor(theme.Color(func(tok *theme.Tokens) s.Color { return toneOf(tok).Text })),
				).AccessHidden(true)
			})
			ui.Text(data.SyncWarning).Style(
				paintutil.CaptionSize(tokens),
				s.LineHeight(theme.LineHeightCaption),
				s.TextColor(theme.Color(func(tok *theme.Tokens) s.Color { return toneOf(tok).Text })),
				s.MinWidth(0),
				s.Grow(1),
			).Selectable()
		})
	}
}

func renderGitChangesBridge(state *GitState, count int, added, deleted uint64, locale string, o GitOptions) {
	c := ui.Current()
	tokens := theme.TokensOf()
	tok := *tokens.Peek()
	changesLabel := panelTextFor(locale, "threadPanelGitOpenChanges", map[string]any{"count": count})
	statsWidth := measureDiffStatsWidth(state, tok, added, deleted, 0) + theme.SpaceMicro + theme.IconSmall

	bridge := ui.Column().Key("changes-bridge")
	bridge.Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Padding(theme.SpaceInline, theme.SpaceGroup),
		seamBorderColor(tokens),
		s.BorderWidth(0, 0, theme.BorderWidthBase, 0),
	).Children(func() {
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
							Added:   added,
							Deleted: deleted,
							Status:  diffviewer.StatsComplete,
						}, diffviewer.DiffStatsOptions{
							Variant:  diffviewer.StatsNumbers,
							Label:    prop.Str(changesLabel),
							OmitZero: true,
						}).Key("changes-stats")
						ui.Icon(func() *ui.SVG {
							if mount.Direction(c, bridge) == ui.RightToLeft {
								return icons.ChevronLeft()
							}
							return icons.ChevronRight()
						}).Style(s.Width(theme.IconSmall), s.Height(theme.IconSmall), paintutil.MutedText(tokens), s.NoShrink(true)).AccessHidden(true)
					})
				},
			}, list.RowOptions{
				TrailingWidth: statsWidth,
				OnActivate:    o.OnOpenChanges,
			}).Key("open-changes")
		})
	})
}

func renderGitCommits(state *GitState, data *ui.Signal[*GitData], now func() time.Time, o GitOptions, content ui.Element, wide bool) {
	var commits []GitCommit
	if d := peekPtr(data); d != nil {
		commits = d.Commits
	}
	c := ui.Current()
	tokens := theme.TokensOf()
	commitsTitle := i18n.Live(c, "threadPanelGitCommits")
	dateLabel := i18n.Live(c, "threadPanelGitDate")
	copySHALabel := i18n.Live(c, "threadPanelCopySHA")

	ui.Column().Key("commits-section").Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceMicro), s.Padding(theme.SpaceControl, theme.SpaceGroup, 0)).
		Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Gap(theme.SpaceTight)).Children(func() {
				ui.Text(commitsTitle).Style(paintutil.MutedCaption(tokens), s.FontWeight(600), s.MinWidth(0), s.SingleLine(true))
				if len(commits) > 0 {
					ui.Text(strconv.Itoa(len(commits))).Style(paintutil.MutedCaption(tokens), s.FontFeatures("tnum"), s.NoShrink(true), s.SingleLine(true))
				}
			})

			if len(commits) == 0 {
				state.autoCommitsLimit = 0
				ui.Column().Key("commits-empty").Style(s.Width(s.Fill), s.MinWidth(0), s.MinHeight(gitEmptyStateMinHeight)).Children(func() {
					renderEmptyPanelState(
						icons.GitCommitVertical(),
						i18n.Live(c, "threadPanelGitNoCommits"),
						nil,
					)
				})
				return
			}

			items := make([]list.Item, 0, len(commits))
			idToSHA := make(map[string]string, len(commits))
			seenIDs := make(map[string]bool, len(commits))
			firstID := make(map[string]string, len(commits))
			hasCopy := false

			for i, commit := range commits {
				itemID := threadcore.UniqueCommitItemID(commit.SHA, commit.ShortSHA, i, seenIDs)
				if commit.SHA != "" {
					if prev, duplicate := firstID[commit.SHA]; duplicate {
						delete(idToSHA, prev)
						firstID[commit.SHA] = ""
					} else {
						idToSHA[itemID] = commit.SHA
						firstID[commit.SHA] = itemID
					}
				}

				subject := commitSubject(commit)

				ts := commit.Timestamp

				copyValue := commit.SHA
				if copyValue == "" {
					copyValue = commit.ShortSHA
				}
				var actionsFn func()
				if copyValue != "" {
					hasCopy = true
					val := copyValue
					actionsFn = func() {
						gitCopyButton(copySHALabel, val)
					}
				}

				items = append(items, list.Item{
					ID:    itemID,
					Title: subject,
					Trailing: func() {
						timer.RelativeTime(
							func() time.Time { return ts },
							now,
							timer.RelativeTimeOptions{
								Label: dateLabel,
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

			listWrap := ui.Column().Style(s.MinWidth(0), s.Margin(0, -theme.SpaceInline)).Ref(&state.commitsListHandle)
			ui.OnCleanup(func() {
				if state.commitsListHandle == listWrap {
					state.commitsListHandle = ui.Element{}
				}
			})
			listWrap.Children(func() {
				if o.FitViewport {
					// The editor and validation text can move the list without resizing it.
					vp, listBox, column := state.viewportHandle.Size(), state.commitsListHandle.Size(), content.Size()
					readers.WatchChange(func() any {
						return struct{ vpH, listH, colH float32 }{
							vpH:   vp.Get().Height,
							listH: listBox.Get().Height,
							colH:  column.Get().Height,
						}
					}, func() {
						if vp.Peek().Height <= 0 || listBox.Peek().Height <= 0 {
							return
						}
						// The commit rows can outlive changes to the controls above them.
						if d := peekPtr(data); d != nil {
							applyGitViewportFit(state, total, *d, o.OnOpenChanges != nil)
						}
						limit.Set(threadcore.ResolveGitCommitLimit(total, state.autoCommitsLimit, o.FitViewport))
					})
				}

				selected := ui.NewMemo(func() string {
					state.changes()
					readPtr(data)
					return firstID[state.SelectedSHA]
				})
				expanded := ui.NewMemo(func() bool {
					state.changes()
					readPtr(data)
					return state.CommitsExpanded
				})
				selectCommit := func(id string, activate bool) {
					sha := idToSHA[id]
					// Timeline titles select before activating. Respect a host
					// that redirected selection during OnSelectCommit.
					if sha == "" || (activate && state.SelectedSHA != sha) {
						return
					}
					defer state.Refresh()
					changed := state.SelectedSHA != sha
					state.SelectedSHA = sha
					if activate && !wide {
						state.DetailOpen = true
					}
					if changed && onSelectCommit != nil {
						onSelectCommit(sha)
					}
				}
				var ignoreRepeat func() bool
				listEl := list.List(&state.List, items, list.Options{
					Label:      commitsTitle,
					SelectedID: selected.Get,
					Timeline:   true,
					Limit:      limit.Get,
					Expanded:   expanded.Get,
					MoreLabel: func() string {
						if n := limit.Get(); n > 0 {
							return panelTextIn(c, "threadPanelMoreItems", map[string]any{"count": total - n})
						}
						return ""
					},
					LessLabel:     panelTextLive("threadPanelLessItems", nil),
					FitTrailing:   true,
					ActionsWidth:  actionsWidth,
					RevealActions: true,
					OnSelect:      func(id string) { selectCommit(id, false) },
					OnActivate: func(id string) {
						if ignoreRepeat != nil && ignoreRepeat() {
							return
						}
						selectCommit(id, true)
					},
					OnExpandedChange: func(expanded bool) {
						state.CommitsExpanded = expanded
						state.Refresh()
					},
				}).Key("commits")
				ignoreRepeat = trackInheritedEnterRepeat(listEl)
			})
		})
}

func applyGitViewportFit(state *GitState, total int, data GitData, canOpenChanges bool) {
	c := ui.Current()
	vpRect := state.viewportHandle.Bounds()
	listRect := state.commitsListHandle.Bounds()
	winH := c.Size().Peek().Height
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
		ShowChanges:   data.ChangedCount > 0 && canOpenChanges,
		ShowActions:   gitActionsVisible(data),
		ShowCommitBox: data.ShowCommitBox,
	})
}

func gitCopyButton(label prop.Text, value string) ui.Element {
	btn := button.CopyButton(propTextOr(label, ""), value, button.CopyButtonOptions{
		RetainFocus: true,
		Style: button.Style{
			Variant:  button.Quiet,
			Size:     button.Compact,
			IconOnly: true,
		},
	}).Style(s.NoShrink(true))
	btn.Style(theme.Style(func(tok *theme.Tokens) s.Attr {
		hot := s.TextColor(tok.Text.Primary)
		return s.Of(s.TextColor(tok.Text.Muted), s.Hover(hot), s.FocusVisible(hot))
	}))
	return btn
}

func gitSyncSummary(data gitSummary, locale string) string {
	summary := threadcore.ResolveGitSyncSummary(threadcore.GitSyncState(data.SyncState), data.Branch, data.BaseBranch, data.Ahead, data.Behind)
	switch summary.Kind {
	case threadcore.GitSyncSummaryAheadBehind:
		return panelTextFor(locale, "threadPanelGitAheadBehind", map[string]any{
			"ahead":  summary.Ahead,
			"behind": summary.Behind,
			"base":   summary.Base,
		})
	case threadcore.GitSyncSummaryEven:
		return panelTextFor(locale, "threadPanelGitEven", map[string]any{"base": summary.Base})
	default:
		return panelTextFor(locale, "threadPanelGitClean", nil)
	}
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

func resolveGitTnumMetrics(cache *gitTnumMetricsCache, tok theme.Tokens) gitTnumMetricsCache {
	c := ui.Current()
	font := tok.Typography.UIFont
	size := tok.Typography.Caption
	locale := ui.Untrack(func() string { return c.Locale() })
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
