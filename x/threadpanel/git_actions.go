package threadpanel

import (
	"fmt"
	"slices"
	"strconv"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/threadcore"
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/diffviewer"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/menu"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/textarea"
	"github.com/mira-lake/mila-ui/ui/theme"
)

func gitActionsVisible(d GitData) bool {
	return d.ShowCommitBox || gitActionRowVisible(d)
}

func gitActionRowVisible(d GitData) bool {
	return d.PrimaryAction.Label != "" ||
		d.SecondaryAction != nil && d.SecondaryAction.Label != "" ||
		gitHasMenuActions(d.MenuActions, d.PrimaryAction.ID)
}

func gitHasMenuActions(actions []GitMenuAction, primaryID string) bool {
	for i := range actions {
		if threadcore.IncludeGitMenuAction(actions[i].Label, actions[i].ID, primaryID) {
			return true
		}
	}
	return false
}

func gitMenuSilentlyBusy(actions []GitMenuAction, primaryID string) bool {
	hasAny, anyBlankReason := false, false
	for i := range actions {
		a := actions[i]
		if !threadcore.IncludeGitMenuAction(a.Label, a.ID, primaryID) {
			continue
		}
		hasAny = true
		if !a.Disabled {
			return false
		}
		if a.Reason == "" {
			anyBlankReason = true
		}
	}
	return hasAny && anyBlankReason
}

func gitNeedsCommitFileSelection(d GitData, selected int, o GitOptions, panelDisabled bool) bool {
	if panelDisabled || !d.ShowCommitBox {
		return false
	}
	if d.PrimaryAction.ID != "commit" || d.PrimaryAction.Label == "" {
		return false
	}
	if !d.PrimaryAction.Disabled || d.PrimaryAction.Running || d.PrimaryAction.DisabledReason != "" {
		return false
	}
	if d.GeneratingCommitMessage || (d.SecondaryAction != nil && d.SecondaryAction.Running) {
		return false
	}
	if d.SyncState == GitSyncConflict || d.SyncState == GitSyncWarning || d.SyncWarning != "" {
		return false
	}
	if d.Branch == "" || len(d.CommitFiles) == 0 || selected > 0 {
		return false
	}
	if o.OnPrimaryAction == nil || o.OnToggleCommitFile == nil {
		return false
	}
	return !gitMenuSilentlyBusy(d.MenuActions, d.PrimaryAction.ID)
}

func renderGitActionsZone(state *GitState, data *ui.Signal[*GitData], o GitOptions) {
	c := ui.Current()
	tokens := theme.TokensOf()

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
	showActionsMemo := ui.NewMemo(func() bool { return gitActionsVisible(readData()) })

	readers.WatchChange(func() any {
		return struct {
			d   *GitData
			rev uint64
		}{readPtr(data), state.changes()}
	}, func() {
		d := peekData()
		if !gitHasMenuActions(d.MenuActions, d.PrimaryAction.ID) {
			state.actionMenu.Dismiss()
		}
	})

	ui.Show(showActionsMemo, func() {
		message := state.bindString(&state.CommitMessage)
		normalPickOpen := state.bindBool(&state.PickFilesOpen)
		partialPickOpen := ui.NewSignal(true)
		pickOpen := func(partial bool) *ui.Signal[bool] {
			if partial {
				return partialPickOpen
			}
			return normalPickOpen
		}
		lastPartialBranch := peekData().Branch
		readers.WatchChange(func() any {
			d := readData()
			return struct {
				branch  string
				partial bool
			}{d.Branch, d.ExternalPartialStaging}
		}, func() {
			d := peekData()
			if !d.ExternalPartialStaging || d.Branch != lastPartialBranch {
				partialPickOpen.Set(true)
			}
			lastPartialBranch = d.Branch
		})

		var (
			lastFilesPtr *GitFileSelection
			lastFilesLen int
			lastFilesRev uint64
			lastSelected int
		)
		selectedCount := ui.NewMemo(func() int {
			rev := state.changes()
			files := readData().CommitFiles
			var start *GitFileSelection
			if len(files) > 0 {
				start = &files[0]
			}
			if start == lastFilesPtr && len(files) == lastFilesLen && rev == lastFilesRev {
				return lastSelected
			}
			selected := 0
			for i := range files {
				if files[i].Staged {
					selected++
				}
			}
			lastFilesPtr, lastFilesLen, lastFilesRev = start, len(files), rev
			lastSelected = selected
			return lastSelected
		})

		showCommitBox := ui.NewMemo(func() bool { return readData().ShowCommitBox })
		validationActive := ui.NewMemo(func() bool {
			d := readData()
			return d.ShowCommitBox && d.PrimaryAction.Label != "" && !d.PrimaryAction.Disabled && !d.PrimaryAction.Running && o.ValidateCommitMessage != nil
		})
		validation := ui.NewMemo(func() string {
			if !validationActive.Get() {
				return ""
			}
			return o.ValidateCommitMessage(message.Get())
		})
		invalid := ui.NewMemo(func() bool { return validation.Get() != "" })

		actionsCol := ui.Column().Key("actions").Style(
			s.Width(s.Fill),
			s.MinWidth(0),
			s.Gap(theme.SpaceTight),
			seamBorderColor(tokens),
			s.BorderWidth(0, 0, theme.BorderWidthBase, 0),
			s.Padding(theme.SpaceTight, theme.SpaceGroup, theme.SpaceControl),
		)
		panelDisabled := paintutil.EffectiveDisabled(actionsCol)
		selectFilesHint := i18n.Live(c, "threadPanelGitSelectFilesHint")
		needsFiles := ui.NewMemo(func() bool {
			d := readData()
			return d.PrimaryAction.Disabled && gitNeedsCommitFileSelection(d, selectedCount.Get(), o, panelDisabled.Get())
		})
		guidance := ui.NewMemo(func() string {
			if validationActive.Get() {
				return validation.Get()
			}
			if needsFiles.Get() {
				return selectFilesHint()
			}
			if action := readData().PrimaryAction; action.Label != "" && action.Disabled && !action.Running {
				return action.DisabledReason
			}
			return ""
		})
		actionsCol.Children(func() {
			ui.Show(showCommitBox, func() {
				commitLabel := i18n.Live(c, "threadPanelGitCommitLabel")
				if o.OnGenerateCommitMessage != nil {
					onGen := o.OnGenerateCommitMessage
					generating := func() bool { return readData().GeneratingCommitMessage }
					ui.Row().Key("commit-head").Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Gap(theme.SpaceMicro)).Children(func() {
						ui.Text(commitLabel).Style(paintutil.MutedCaption(tokens), s.FontWeight(500), s.SingleLine(true), s.MinWidth(0), s.Grow(1))
						genBtn := button.LoadingButton(i18n.Live(c, "threadPanelGitAIGenerate"), button.Options{
							Icon: icons.Sparkles,
							Style: button.Style{
								Variant: button.Quiet,
								Size:    button.Mini,
								Busy:    generating,
							},
						}).Disabled(func() bool {
							d := readData()
							return d.PrimaryAction.Running || d.GeneratingCommitMessage
						}).Key("ai-generate")
						bindGuardedPanelAction(genBtn, generating, func() string {
							d := readData()
							return gitActionIdentity("generate", d.Branch, d.GeneratingCommitMessage, d.PrimaryAction.Running, d.ShowCommitBox)
						}, func() {
							onGen()
							if text := state.CommitMessage; text != message.Peek() {
								message.Set(text)
							}
						})
					})
				}
				textarea.TextArea(message, textarea.Options{
					Label:       commitLabel,
					Placeholder: i18n.Live(c, "threadPanelGitCommitPlaceholder"),
					MinLines:    gitCommitMinLines,
					MaxLines:    gitCommitMaxLines,
				}).Disabled(func() bool { return readData().PrimaryAction.Running }).Key("commit-message")

				mountGitFileChoices(state, data, pickOpen, selectedCount.Get, o)
			})

			hasActionRow := ui.NewMemo(func() bool { return gitActionRowVisible(readData()) })
			ui.Show(hasActionRow, func() {
				hasPrimary := ui.NewMemo(func() bool { return readData().PrimaryAction.Label != "" })
				hasSecondary := ui.NewMemo(func() bool {
					d := readData()
					return d.SecondaryAction != nil && d.SecondaryAction.Label != ""
				})
				hasMenu := ui.NewMemo(func() bool {
					d := readData()
					return gitHasMenuActions(d.MenuActions, d.PrimaryAction.ID)
				})

				secondaryReason := func() string {
					if sec := readData().SecondaryAction; sec != nil && sec.Label != "" && sec.Disabled && !sec.Running {
						return sec.DisabledReason
					}
					return ""
				}
				ui.Row().Key("action-row").Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Gap(theme.SpaceInline), s.Wrap(true)).Children(func() {
					ui.Show(hasPrimary, func() {
						primaryLabel := func() string { return readData().PrimaryAction.Label }
						primaryRunning := func() bool { return readData().PrimaryAction.Running }
						primaryDisabled := func() bool {
							d := readData()
							if d.PrimaryAction.Disabled {
								return true
							}
							return invalid.Get()
						}
						elapsedText := ui.NewMemo(func() string {
							d := readData()
							if !d.PrimaryAction.Running {
								return ""
							}
							return gitRunningElapsed(d.PrimaryAction.RunningSince, d.Now)
						})
						primaryDesc := func() string {
							if primaryRunning() {
								return elapsedText.Get()
							}
							return guidance.Get()
						}
						// Mount with key toggling only when Progress changes (Progress is static bool in button.Options).
						mount.KeyedBool(primaryRunning, func(running bool) {
							primaryBtn := button.Button(primaryLabel, button.Options{
								Style: button.Style{
									Variant: button.Primary,
									Size:    button.Small,
									Busy:    primaryRunning,
								},
								Progress: running,
							}).Key("primary-action").Style(s.Grow(1), s.MinWidth(0)).Disabled(primaryDisabled).Description(primaryDesc)
							if o.OnPrimaryAction != nil {
								onPrimary := o.OnPrimaryAction
								identity := func() string {
									d := readData()
									return gitActionIdentity(d.PrimaryAction.ID, d.Branch, d.PrimaryAction.Running, d.PrimaryAction.Disabled, d.ShowCommitBox)
								}
								bindGuardedPanelAction(primaryBtn, primaryRunning, identity, func() {
									d := ui.Untrack(readData)
									if d.PrimaryAction.Disabled || d.PrimaryAction.Running {
										return
									}
									text := state.CommitMessage
									if d.ShowCommitBox && o.ValidateCommitMessage != nil {
										target := ui.Untrack(identity)
										if o.ValidateCommitMessage(text) != "" {
											return
										}
										// Validation can replace the panel, action, or draft.
										ui.Flush()
										if !primaryBtn.Valid() || state.CommitMessage != text || ui.Untrack(identity) != target || ui.Untrack(primaryDisabled) {
											return
										}
									}
									defer state.Refresh()
									onPrimary(d.PrimaryAction.ID, text)
								})
							}
						})
						ui.Show(func() bool { return elapsedText.Get() != "" }, func() {
							ui.Text(elapsedText).Style(paintutil.MutedCaption(tokens), s.FontFeatures("tnum"), s.NoShrink(true), s.SingleLine(true))
						})
					})

					ui.Show(hasSecondary, func() {
						elapsed := ui.NewMemo(func() string {
							d := readData()
							if sec := d.SecondaryAction; sec != nil && sec.Running {
								return gitRunningElapsed(sec.RunningSince, d.Now)
							}
							return ""
						})
						secRunning := func() bool {
							if sec := readData().SecondaryAction; sec != nil {
								return sec.Running
							}
							return false
						}
						secLabel := func() string {
							if sec := readData().SecondaryAction; sec != nil {
								return sec.Label
							}
							return ""
						}
						secDisabled := func() bool {
							if sec := readData().SecondaryAction; sec != nil {
								return sec.Disabled
							}
							return true
						}
						mount.KeyedBool(secRunning, func(running bool) {
							secBtn := button.Button(secLabel, button.Options{
								Style: button.Style{
									Variant: button.Neutral,
									Size:    button.Small,
									Busy:    secRunning,
								},
								Progress: running,
							}).Disabled(secDisabled).Description(func() string {
								if secRunning() {
									return elapsed.Get()
								}
								return secondaryReason()
							}).Key("secondary-action").Style(s.NoShrink(true), s.MinWidth(0))
							if o.OnSecondaryAction != nil {
								onSecondary := o.OnSecondaryAction
								bindGuardedPanelAction(secBtn, secRunning, func() string {
									d := readData()
									if d.SecondaryAction == nil {
										return ""
									}
									return gitActionIdentity(d.SecondaryAction.ID, d.Branch, d.SecondaryAction.Running, d.SecondaryAction.Disabled, false)
								}, func() {
									d := ui.Untrack(readData)
									if d.SecondaryAction == nil || d.SecondaryAction.Disabled || d.SecondaryAction.Running {
										return
									}
									onSecondary(d.SecondaryAction.ID)
								})
							}
						})
						ui.Show(func() bool { return elapsed.Get() != "" }, func() {
							ui.Text(elapsed).Style(paintutil.MutedCaption(tokens), s.FontFeatures("tnum"), s.NoShrink(true), s.SingleLine(true))
						})
					})

					ui.Show(hasMenu, func() {
						renderGitOverflowActionMenu(state, readData, o.OnMenuAction)
					})
				})

				ui.Show(func() bool { return secondaryReason() != "" }, func() {
					ui.Text(func() string {
						reason := secondaryReason()
						if sec := readData().SecondaryAction; sec != nil && guidance.Get() != "" {
							return sec.Label + ": " + reason
						}
						return reason
					}).Key("secondary-reason").Style(paintutil.MutedCaption(tokens), s.LineHeight(theme.LineHeightCaption), s.MinWidth(0))
				})
				guidanceKind := ui.NewMemo(func() int {
					if guidance.Get() == "" {
						return 0
					}
					if needsFiles.Get() && !pickOpen(readData().ExternalPartialStaging).Get() {
						return 2
					}
					return 1
				})
				mount.KeyedInt(guidanceKind.Get, func(kind int) {
					switch kind {
					case 1:
						ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.MinHeight(button.Mini.Height()), s.Align(s.Center)).Children(func() {
							ui.Text(guidance.Get).Key("action-reason").
								Style(paintutil.MutedCaption(tokens), s.LineHeight(theme.LineHeightCaption), s.MinWidth(0))
						})
					case 2:
						hintBtn := button.Button(guidance.Get, button.Options{
							Style: button.Style{
								Variant: button.Quiet,
								Size:    button.Mini,
							},
						}).Key("select-files-hint").Style(
							s.AlignSelf(s.Start),
							s.Padding(0, theme.SpaceMicro),
							s.Margin(0, -theme.SpaceMicro),
							paintutil.CaptionSize(tokens),
							s.FontWeight(400),
							theme.Style(func(tok *theme.Tokens) s.Attr {
								return s.Of(s.TextColor(tok.Action.InlineText), s.Hover(s.TextColor(tok.Action.InlineHover)))
							}),
						)
						bindGuardedPanelAction(hintBtn, nil, func() string {
							d := readData()
							return gitActionIdentity("select-files-hint", d.Branch, d.PrimaryAction.Running, d.PrimaryAction.Disabled, d.ShowCommitBox) + "\x00" + strconv.FormatBool(d.ExternalPartialStaging)
						}, func() {
							if !panelDisabled.Peek() && guidanceKind.Peek() == 2 {
								pickOpen(peekData().ExternalPartialStaging).Set(true)
							}
						})
					}
				})
			})
		})
	})
}

func gitActionIdentity(id, branch string, running, disabled, showCommitBox bool) string {
	flags := byte('0')
	if running {
		flags |= 1
	}
	if disabled {
		flags |= 2
	}
	if showCommitBox {
		flags |= 4
	}
	return id + "\x00" + branch + "\x00" + string(flags)
}

func renderGitPickFiles(files []GitFileSelection, partial bool, openSig *ui.Signal[bool], selectedCount func() int, staged func(int) bool, o GitOptions) {
	c := ui.Current()
	tokens := theme.TokensOf()

	title := func() string {
		return panelTextIn(c, "threadPanelGitPickFiles", map[string]any{"selected": selectedCount(), "total": len(files)})
	}

	ui.Column().Key("pick-files-wrap").Style(s.MinWidth(0), s.Margin(0, -theme.SpaceTight)).Children(func() {
		card.ExpandableCard(openSig, card.ExpandableCardOptions{
			Title:             title,
			Flat:              true,
			LeadingDisclosure: true,
		}, func() {
			ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceHairline)).Children(func() {
				if partial {
					ui.Text(i18n.Live(c, "threadPanelGitPartialStagingNote")).Key("partial-note").
						Style(
							paintutil.MicroSize(tokens),
							s.LineHeight(theme.LineHeightCaption),
							s.TextColor(theme.Color(func(tok *theme.Tokens) s.Color { return tok.Status.Warning.Text })),
							s.MinWidth(0),
							s.Padding(0, 0, theme.SpaceHairline, 0),
						)
				}
				onToggle := o.OnToggleCommitFile
				for i, f := range files {
					file := f
					dir, name := gitFileParts(file.Path)
					ui.Row().Key(threadPanelSafeKey(fmt.Sprintf("pick-%d-", i), file.Path)).Style(s.Width(s.Fill), s.MinWidth(0), s.Height(24), s.Gap(theme.SpaceMicro), s.Align(s.Center)).Children(func() {
						mount.KeyedBool(func() bool { return staged(i) }, func(checked bool) {
							value := ui.NewSignal(checked)
							checkbox.Checkbox(value, checkbox.Options{
								Label:     prop.Str(file.Path),
								HideLabel: true,
							}).Disabled(onToggle == nil).Key("include").Style(s.NoShrink(true)).OnChange(func() {
								// The host owns staging. Wait for the next snapshot
								// even if it declines or defers this request.
								value.Set(checked)
								if onToggle != nil {
									onToggle(file.Path, !checked)
								}
							})
						})
						icons.DrawFileType(file.Path, theme.IconSmall, theme.Tint{})
						ui.Text(name).Style(paintutil.CaptionSize(tokens), s.FontWeight(500), paintutil.PrimaryText(tokens), s.SingleLine(true), s.Ellipsis("…"), s.MinWidth(0), s.NoShrink(true)).Tooltip(file.Path)
						if dir != "" {
							ui.Text(dir).Style(paintutil.MutedCaption(tokens), s.SingleLine(true), s.Ellipsis("…"), s.MinWidth(0), s.Grow(1), s.Shrink(1)).Tooltip(file.Path)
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

func renderGitOverflowActionMenu(state *GitState, readData func() GitData, onMenu func(string)) {
	objectID := func() string { return "branch:" + readData().Branch }
	var previous []GitMenuAction
	var primary string
	var cached []menu.ActionItem
	menu.ActionMenu(&state.actionMenu, menu.ActionMenuOptions{
		ObjectID:     objectID,
		TriggerLabel: panelTextLive("threadPanelGitMoreActions", nil),
		CancelLabel:  panelTextLive("threadPanelCancel", nil),
		Actions: func() []menu.ActionItem {
			d := readData()
			if primary == d.PrimaryAction.ID && slices.Equal(previous, d.MenuActions) {
				return cached
			}
			primary = d.PrimaryAction.ID
			previous = slices.Clone(d.MenuActions)
			indices := threadcore.FilterGitMenuActionIndices(len(previous), primary, func(i int) (string, string) { return previous[i].Label, previous[i].ID })
			items := make([]menu.ActionItem, 0, len(indices))
			for _, index := range indices {
				itemAction := previous[index]
				id := "action:" + itemAction.ID
				if itemAction.ID == "" {
					id = fmt.Sprintf("menu-item-%d", len(items))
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
			cached = items
			return items
		},
	}, ui.Element{}).Key("more-actions")
}
