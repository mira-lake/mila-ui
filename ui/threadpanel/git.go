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
	"github.com/mira-lake/mila-ui/internal/uishared/i18n"
	"github.com/mira-lake/mila-ui/internal/uishared/mount"
	"github.com/mira-lake/mila-ui/internal/uishared/paintutil"
	"github.com/mira-lake/mila-ui/internal/uishared/readers"
	"github.com/mira-lake/mila-ui/internal/uishared/textmeasure"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/checkbox"
	"github.com/mira-lake/mila-ui/ui/diffviewer"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/list"
	"github.com/mira-lake/mila-ui/ui/menu"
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
func GitPanel(state *GitState, data *ui.Signal[*GitData], o GitOptions) ui.Element {
	if state == nil {
		panic("threadpanel: GitPanel requires a non-nil *GitState")
	}
	c := ui.Current()
	tokens := theme.TokensOf()
	mount.Bind(state, func(s *GitState) { s.Close() })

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
	wide := isFinitePositive(o.Width) && o.Width >= WideSplitThreshold

	if wide {
		return ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0)).
			Role(ui.RoleGroup).Label(label).Children(func() {
			master := ui.Column().Key("git-master").
				Style(s.Width(gitMasterPaneWidth), s.NoShrink(true), s.Height(s.Fill), s.MinHeight(0))
			applyLeadingPaneDivider(tokens, master).Children(func() {
				renderGitMasterScroll(state, data, o, true)
			})
			ui.Column().Key("git-detail").Style(s.Grow(1), s.MinWidth(0), s.Height(s.Fill), s.MinHeight(0)).Children(func() {
				ui.DynamicOn(func() any {
					tok := tokens.Get()
					return struct {
						d      *GitData
						rev    uint64
						locale string
						font   string
						size   float32
					}{readPtr(data), state.changes(), c.Locale(), tok.Typography.UIFont, tok.Typography.Caption}
				}, func(raw any) {
					locale := raw.(struct {
						d      *GitData
						rev    uint64
						locale string
						font   string
						size   float32
					}).locale
					d := peekData()
					selected, hasSelected := findGitCommit(d.Commits, state.SelectedSHA)
					if hasSelected {
						renderGitCommitDetailScroll(state, selected, d.Now, locale, o, true)
						return
					}
					renderEmptyPanelState(
						icons.GitCommitHorizontal(),
						i18n.Live(c, "threadPanelGitCommitDetail"),
						i18n.Live(c, "threadPanelGitSelectCommit"),
					)
				})
			})
		})
	}

	return ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0)).
		Role(ui.RoleGroup).Label(label).Children(func() {
		mount.KeyedBool(func() bool {
			d := readData()
			if !state.DetailOpen {
				return false
			}
			_, hasSelected := findGitCommit(d.Commits, state.SelectedSHA)
			return hasSelected
		}, func(inDetail bool) {
			if inDetail {
				state.actionMenu.Close()
				renderDrillBackBar(
					i18n.Live(c, "threadPanelGitCommitDetail"),
					func() { state.DetailOpen = false; state.Refresh() },
					nil,
				)
				ui.DynamicOn(func() any {
					tok := tokens.Get()
					return struct {
						d      *GitData
						rev    uint64
						locale string
						font   string
						size   float32
					}{readPtr(data), state.changes(), c.Locale(), tok.Typography.UIFont, tok.Typography.Caption}
				}, func(raw any) {
					locale := raw.(struct {
						d      *GitData
						rev    uint64
						locale string
						font   string
						size   float32
					}).locale
					d := peekData()
					if selected, ok := findGitCommit(d.Commits, state.SelectedSHA); ok {
						renderGitCommitDetailScroll(state, selected, d.Now, locale, o, false)
					}
				})
				return
			}
			renderGitMasterScroll(state, data, o, false)
		})
	})
}

func renderGitMasterScroll(state *GitState, data *ui.Signal[*GitData], o GitOptions, wide bool) {
	c := ui.Current()
	tokens := theme.TokensOf()

	peekData := func() GitData {
		if d := peekPtr(data); d != nil {
			return *d
		}
		return GitData{}
	}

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
			// Summary section: rebuilds on data/locale changes, styles live on theme changes.
			ui.DynamicOn(func() any {
				return struct {
					d      *GitData
					rev    uint64
					locale string
				}{readPtr(data), state.changes(), c.Locale()}
			}, func(raw any) {
				locale := raw.(struct {
					d      *GitData
					rev    uint64
					locale string
				}).locale
				renderGitSummary(state, peekData(), locale, o)
			})

			// Changes bridge row.
			ui.DynamicOn(func() any {
				tok := tokens.Get()
				return struct {
					d      *GitData
					rev    uint64
					locale string
					font   string
					size   float32
				}{readPtr(data), state.changes(), c.Locale(), tok.Typography.UIFont, tok.Typography.Caption}
			}, func(raw any) {
				locale := raw.(struct {
					d      *GitData
					rev    uint64
					locale string
					font   string
					size   float32
				}).locale
				d := peekData()
				if d.ChangedCount > 0 && o.OnOpenChanges != nil {
					renderGitChangesBridge(state, d, locale, o)
				}
			})

			// Actions section: keeps commit message TextArea stably mounted.
			renderGitActionsZone(state, data, o)

			// Commits list section.
			ui.DynamicOn(func() any {
				tok := tokens.Get()
				return struct {
					d      *GitData
					rev    uint64
					locale string
					font   string
					size   float32
				}{readPtr(data), state.changes(), c.Locale(), tok.Typography.UIFont, tok.Typography.Caption}
			}, func(raw any) {
				locale := raw.(struct {
					d      *GitData
					rev    uint64
					locale string
					font   string
					size   float32
				}).locale
				d := peekData()
				menuActions := filterGitMenuActions(d.MenuActions, d.PrimaryAction.ID)
				hasSecondary := d.SecondaryAction != nil && d.SecondaryAction.Label != ""
				showActions := d.ShowCommitBox || d.PrimaryAction.Label != "" || hasSecondary || len(menuActions) > 0
				showChanges := d.ChangedCount > 0 && o.OnOpenChanges != nil
				renderGitCommits(state, d, locale, o, content, showChanges, showActions, wide)
			})
		})
	})
}

func renderGitSummary(state *GitState, data GitData, locale string, o GitOptions) {
	c := ui.Current()
	tokens := theme.TokensOf()
	monoFont := func() string { return tokens.Get().Typography.MonoFont }
	branchLabel := i18n.Live(c, "threadPanelGitBranch")
	baseLabel := i18n.Live(c, "threadPanelGitBase")
	syncLabel := i18n.Live(c, "threadPanelGitSync")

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

	syncText := gitSyncSummary(data, locale)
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

	ui.Column().Key("summary").Style(
		s.Width(s.Fill),
		s.MinWidth(0),
		s.Padding(theme.SpaceTight, theme.SpaceGroup),
		s.Gap(theme.SpaceHairline),
		seamBorderColor(tokens),
		s.BorderWidth(0, 0, theme.BorderWidthBase, 0),
	).Children(func() {
		// Line 1: branch icon, mono branch name + copy button, optional inline → base picker.
		ui.Row().Key("branch-line").Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Gap(theme.SpaceMicro), s.Wrap(true)).Children(func() {
			ui.Row().Key("branch-group").Style(s.Grow(1), s.MinWidth(0), s.Align(s.Center), s.Gap(theme.SpaceMicro)).Children(func() {
				ui.Icon(icons.GitBranch()).Style(s.Width(theme.IconSmall), s.Height(theme.IconSmall), paintutil.MutedText(tokens), s.NoShrink(true)).AccessHidden(true)
				if data.Branch == "" {
					ui.Text("—").Style(paintutil.LabelSize(tokens), s.LineHeight(theme.LineHeightCompact), paintutil.MutedText(tokens))
				} else {
					tip := data.Branch
					if data.DetachedHeadDetail != "" {
						tip = data.DetachedHeadDetail
					}
					branchEl := ui.Text(data.Branch).Key("branch-value").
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
						).Tooltip(tip).Selectable()

					if data.DetachedHeadDetail != "" {
						branchEl.Description(data.DetachedHeadDetail)
					}
					copyBtn := gitCopyButton(branchLabel, data.Branch)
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
					ui.Text("→").Style(paintutil.MutedCaption(tokens), s.NoShrink(true)).AccessHidden(true)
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
					}).Key("base-select").Style(s.Font(monoFont))
				})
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
	})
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
			state.actionMenu.Close()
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

func renderGitChangesBridge(state *GitState, data GitData, locale string, o GitOptions) {
	c := ui.Current()
	tokens := theme.TokensOf()
	tok := *tokens.Peek()
	changesLabel := panelTextFor(locale, "threadPanelGitOpenChanges", map[string]any{"count": data.ChangedCount})
	statsWidth := measureDiffStatsWidth(state, tok, data.AddedLines, data.DeletedLines, 0) + theme.SpaceMicro + theme.IconSmall

	ui.Column().Key("changes-bridge").Style(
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
							Added:   data.AddedLines,
							Deleted: data.DeletedLines,
							Status:  diffviewer.StatsComplete,
						}, diffviewer.DiffStatsOptions{
							Variant:  diffviewer.StatsNumbers,
							Label:    prop.Str(changesLabel),
							OmitZero: true,
						}).Key("changes-stats")
						ui.Icon(func() *ui.SVG {
							if c.Direction() == ui.RightToLeft {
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

func renderGitCommits(state *GitState, data GitData, locale string, o GitOptions, content ui.Element, showChanges, showActions, wide bool) {
	c := ui.Current()
	tokens := theme.TokensOf()
	tok := *tokens.Peek()
	uiFont := tok.Typography.UIFont
	captionSize := tok.Typography.Caption
	commitsTitle := i18n.Live(c, "threadPanelGitCommits")
	dateLabel := i18n.Live(c, "threadPanelGitDate")
	copySHALabel := i18n.Live(c, "threadPanelCopySHA")

	ui.Column().Key("commits-section").Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceMicro), s.Padding(theme.SpaceControl, theme.SpaceGroup, 0)).
		Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Align(s.Center), s.Gap(theme.SpaceTight)).Children(func() {
				ui.Text(commitsTitle).Style(paintutil.MutedCaption(tokens), s.FontWeight(600), s.MinWidth(0), s.SingleLine(true))
				if len(data.Commits) > 0 {
					ui.Text(strconv.Itoa(len(data.Commits))).Style(paintutil.MutedCaption(tokens), s.FontFeatures("tnum"), s.NoShrink(true), s.SingleLine(true))
				}
			})

			if len(data.Commits) == 0 {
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
				timeWidth = max(timeWidth, measureRelativeTimeWidth(state, uiFont, captionSize, locale, ts, now))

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
							func() time.Time { return now },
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
						applyGitViewportFit(state, total, data, showChanges, showActions)
						limit.Set(threadcore.ResolveGitCommitLimit(total, state.autoCommitsLimit, o.FitViewport))
					})
				}

				list.List(&state.List, items, list.Options{
					Label:      commitsTitle,
					SelectedID: prop.Str(selectedItemID),
					Timeline:   true,
					Limit:      limit.Get,
					Expanded:   prop.Flag(state.CommitsExpanded),
					MoreLabel: func() string {
						if n := limit.Get(); n > 0 {
							return panelTextIn(c, "threadPanelMoreItems", map[string]any{"count": total - n})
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
		ShowChanges:   showChanges,
		ShowActions:   showActions,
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

func gitSyncSummary(data GitData, locale string) string {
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

func measureRelativeTimeWidth(state *GitState, font string, size float32, locale string, event, now time.Time) float32 {
	c := ui.Current()
	value := timer.FormatRelativeTime(event, now, locale)
	var cache *textmeasure.Table
	if state != nil {
		cache = &state.relTimeWidthCache
	}
	w := ui.Untrack(func() float32 {
		return cache.MeasureIn(c, textmeasure.Key{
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
