package threadpanel

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/internal/uikernel/pathcore"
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
	showActionsMemo := ui.NewMemo(func() bool {
		d := readData()
		menuActions := filterGitMenuActions(d.MenuActions, d.PrimaryAction.ID)
		hasSecondary := d.SecondaryAction != nil && d.SecondaryAction.Label != ""
		return d.ShowCommitBox || d.PrimaryAction.Label != "" || hasSecondary || len(menuActions) > 0
	})

	readers.WatchChange(func() any {
		return struct {
			d   *GitData
			rev uint64
		}{readPtr(data), state.changes()}
	}, func() {
		d := peekData()
		menuActions := filterGitMenuActions(d.MenuActions, d.PrimaryAction.ID)
		hasSecondary := d.SecondaryAction != nil && d.SecondaryAction.Label != ""
		showActions := d.ShowCommitBox || d.PrimaryAction.Label != "" || hasSecondary || len(menuActions) > 0
		if !showActions || len(menuActions) == 0 {
			state.actionMenu.Dismiss()
		}
	})

	ui.Show(showActionsMemo, func() {
		message := state.bindString(&state.CommitMessage)
		readers.WatchUint64(func() uint64 { return state.changes() }, func(_, _ uint64) {
			if state.CommitMessage != message.Peek() {
				message.Set(state.CommitMessage)
			}
		})

		showCommitBox := ui.NewMemo(func() bool { return readData().ShowCommitBox })
		validation := ui.NewMemo(func() string {
			d := readData()
			if !d.ShowCommitBox || d.PrimaryAction.Label == "" || d.PrimaryAction.Disabled || d.PrimaryAction.Running || o.ValidateCommitMessage == nil {
				return ""
			}
			return o.ValidateCommitMessage(message.Get())
		})
		validationActive := ui.NewMemo(func() bool {
			d := readData()
			return d.ShowCommitBox && d.PrimaryAction.Label != "" && !d.PrimaryAction.Disabled && !d.PrimaryAction.Running && o.ValidateCommitMessage != nil
		})
		invalid := ui.NewMemo(func() bool { return validationActive.Get() && validation.Get() != "" })

		ui.Column().Key("actions").Style(
			s.Width(s.Fill),
			s.MinWidth(0),
			s.Gap(theme.SpaceTight),
			seamBorderColor(tokens),
			s.BorderWidth(0, 0, theme.BorderWidthBase, 0),
			s.Padding(theme.SpaceTight, theme.SpaceGroup, theme.SpaceControl),
		).Children(func() {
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

				ui.DynamicOn(func() any {
					return struct {
						d      *GitData
						rev    uint64
						locale string
					}{readPtr(data), state.changes(), c.Locale()}
				}, func(any) {
					d := peekData()
					if len(d.CommitFiles) > 0 {
						renderGitPickFiles(state, d, o)
					}
				})
			})

			hasActionRow := ui.NewMemo(func() bool {
				d := readData()
				menuActions := filterGitMenuActions(d.MenuActions, d.PrimaryAction.ID)
				hasSecondary := d.SecondaryAction != nil && d.SecondaryAction.Label != ""
				return d.PrimaryAction.Label != "" || hasSecondary || len(menuActions) > 0
			})
			ui.Show(hasActionRow, func() {
				var primaryBtn ui.Element
				hasPrimary := ui.NewMemo(func() bool { return readData().PrimaryAction.Label != "" })
				hasSecondary := ui.NewMemo(func() bool {
					d := readData()
					return d.SecondaryAction != nil && d.SecondaryAction.Label != ""
				})
				hasMenu := ui.NewMemo(func() bool {
					d := readData()
					return len(filterGitMenuActions(d.MenuActions, d.PrimaryAction.ID)) > 0
				})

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
						primaryDesc := func() string {
							d := readData()
							if d.PrimaryAction.Running {
								return gitRunningElapsed(d.PrimaryAction.RunningSince, d.Now)
							}
							if validationActive.Get() {
								return validation.Get()
							}
							if d.PrimaryAction.Disabled {
								return d.PrimaryAction.DisabledReason
							}
							return ""
						}
						// Mount with key toggling only when Progress changes (Progress is static bool in button.Options).
						mount.KeyedBool(primaryRunning, func(running bool) {
							primaryBtn = button.Button(primaryLabel, button.Options{
								Style: button.Style{
									Variant: button.Primary,
									Size:    button.Small,
									Busy:    primaryRunning,
								},
								Progress: running,
							}).Key("primary-action").Style(s.Grow(1), s.MinWidth(0)).Disabled(primaryDisabled).Description(primaryDesc)
							if o.OnPrimaryAction != nil {
								onPrimary := o.OnPrimaryAction
								bindGuardedPanelAction(primaryBtn, primaryRunning, func() string {
									d := readData()
									return gitActionIdentity(d.PrimaryAction.ID, d.Branch, d.PrimaryAction.Running, d.PrimaryAction.Disabled, d.ShowCommitBox)
								}, func() {
									d := ui.Untrack(readData)
									if d.PrimaryAction.Disabled || d.PrimaryAction.Running {
										return
									}
									text := state.CommitMessage
									if d.ShowCommitBox && o.ValidateCommitMessage != nil && o.ValidateCommitMessage(text) != "" {
										return
									}
									defer state.Refresh()
									onPrimary(d.PrimaryAction.ID, text)
								})
							}
						})
						elapsedText := ui.NewMemo(func() string {
							d := readData()
							if !d.PrimaryAction.Running {
								return ""
							}
							return gitRunningElapsed(d.PrimaryAction.RunningSince, d.Now)
						})
						ui.Show(func() bool { return elapsedText.Get() != "" }, func() {
							ui.Text(elapsedText).Style(paintutil.MutedCaption(tokens), s.FontFeatures("tnum"), s.NoShrink(true), s.SingleLine(true))
						})
					})

					ui.Show(hasSecondary, func() {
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
							}).Disabled(secDisabled).Key("secondary-action").Style(s.NoShrink(true), s.MinWidth(0))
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
					})

					ui.Show(hasMenu, func() {
						renderGitOverflowActionMenu(state, readData, o.OnMenuAction)
					})
				})

				reasonText := ui.NewMemo(func() string {
					if validationActive.Get() {
						return validation.Get()
					}
					d := readData()
					if d.PrimaryAction.Label != "" && d.PrimaryAction.Disabled && !d.PrimaryAction.Running {
						return d.PrimaryAction.DisabledReason
					}
					return ""
				})
				ui.Show(func() bool { return reasonText.Get() != "" }, func() {
					ui.Text(reasonText).Style(paintutil.MutedCaption(tokens), s.LineHeight(theme.LineHeightCaption), s.MinWidth(0))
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

func renderGitPickFiles(state *GitState, data GitData, o GitOptions) {
	c := ui.Current()
	tokens := theme.TokensOf()

	selectedCount := 0
	for _, f := range data.CommitFiles {
		if f.Staged {
			selectedCount++
		}
	}
	title := panelTextLive("threadPanelGitPickFiles", map[string]any{
		"selected": selectedCount,
		"total":    len(data.CommitFiles),
	})

	forcedOpen := true
	openPtr := &state.PickFilesOpen
	if data.ExternalPartialStaging {
		openPtr = &forcedOpen
	}

	ui.Column().Key("pick-files-wrap").Style(s.MinWidth(0), s.Margin(0, -theme.SpaceTight)).Children(func() {
		card.ExpandableCard(state.bindBool(openPtr), card.ExpandableCardOptions{
			Title:             title,
			Flat:              true,
			LeadingDisclosure: true,
		}, func() {
			ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceHairline)).Children(func() {
				if data.ExternalPartialStaging {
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
	objectID := func() string {
		if b := readData().Branch; b != "" {
			return b
		}
		return "git-panel"
	}
	menu.ActionMenu(&state.actionMenu, menu.ActionMenuOptions{
		ObjectID:     objectID,
		TriggerLabel: panelTextLive("threadPanelGitMoreActions", nil),
		CancelLabel:  panelTextLive("threadPanelCancel", nil),
		Actions: func() []menu.ActionItem {
			d := readData()
			menuActions := filterGitMenuActions(d.MenuActions, d.PrimaryAction.ID)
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
			return items
		},
	}, ui.Element{}).Key("more-actions")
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
