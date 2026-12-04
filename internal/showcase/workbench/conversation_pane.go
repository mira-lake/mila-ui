package workbench

import (
	"fmt"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/codeblock"
	"github.com/mira-lake/mila-ui/ui/composer"
	"github.com/mira-lake/mila-ui/ui/diffviewer"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/markdown"
	"github.com/mira-lake/mila-ui/ui/meter"
	"github.com/mira-lake/mila-ui/ui/speechbubble"
	"github.com/mira-lake/mila-ui/ui/status"
	"github.com/mira-lake/mila-ui/ui/surface"
	"github.com/mira-lake/mila-ui/ui/tabs"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/ui/timer"
	"github.com/mira-lake/mila-ui/ui/working"
)

func (s *State) renderConversationPane(c *ui.Context, host Host, locale string, reduced bool) {
	tok := theme.TokensOf(c)

	tabItems := make([]tabs.TabItem, 0, len(s.tabs))
	var activeTab *centerTab
	for _, t := range s.tabs {
		tab := t
		if tab.ID == s.activeTabID {
			activeTab = tab
		}
		var icon *ui.SVG
		attention := ""
		if tab.Kind == tabSession {
			icon = icons.Bot()
			if sess, ok := s.sessions[tab.SessionID]; ok {
				if sess.ProviderIcon != nil {
					icon = sess.ProviderIcon
				}
				if sess.Execution == working.ExecutionWaiting {
					attention = wbText(locale, "等待审批", "Approval needed")
				}
			}
		} else {
			icon = icons.File()
		}
		tabItems = append(tabItems, tabs.TabItem{
			ID:        tab.ID,
			Label:     tab.Title,
			Icon:      icon,
			Closable:  len(s.tabs) > 1,
			Attention: attention,
		})
	}
	if activeTab == nil && len(s.tabs) > 0 {
		activeTab = s.tabs[0]
		s.activeTabID = activeTab.ID
	}

	ui.Column(c).Fill().MinWidth(0).MinHeight(0).Background(tok.Surface.Canvas).Children(func() {
		c.Key("wb-center-tabs")
		tabs.Tabs(c, &s.activeTabID, tabItems, tabs.Options{
			Label:        wbText(locale, "工作区标签页", "Workspace Tabs"),
			Variant:      tabs.TabsCard,
			MaxTabWidth:  220,
			ReduceMotion: reduced,
			OnAdd: func() {
				sess := s.activeSession()
				pid, wtid := "proj-atlas", "wt-atlas-main"
				if sess != nil {
					pid, wtid = sess.ProjectID, sess.WorktreeID
				}
				s.createNewSession(locale, pid, wtid)
			},
			OnClose: func(id string) {
				s.closeTab(id)
			},
			OnReorder: func(id string, toIndex int) {
				s.reorderTab(id, toIndex)
			},
		}).FillWidth().Shrink(0)

		if activeTab == nil {
			return
		}
		if activeTab.Kind == tabSession && activeTab.SessionID != "" {
			s.lastSessionID = activeTab.SessionID
		}
		c.Key("wb-tab-body:" + activeTab.ID)
		ui.Column(c).FillWidth().Grow(1).MinWidth(0).MinHeight(0).Children(func() {
			if activeTab.Kind == tabFile {
				s.renderFileTabBody(c, host, locale, activeTab)
				return
			}
			sess, ok := s.sessions[activeTab.SessionID]
			if !ok {
				return
			}
			s.renderSessionThread(c, host, locale, sess, reduced)
		})
	})
}

func (s *State) closeTab(id string) {
	if len(s.tabs) <= 1 {
		return
	}
	idx := -1
	for i, t := range s.tabs {
		if t.ID == id {
			idx = i
			break
		}
	}
	if idx < 0 {
		return
	}
	s.tabs = append(s.tabs[:idx], s.tabs[idx+1:]...)
	if s.activeTabID == id {
		next := idx
		if next >= len(s.tabs) {
			next = len(s.tabs) - 1
		}
		s.activeTabID = s.tabs[next].ID
		if s.tabs[next].Kind == tabSession && s.tabs[next].SessionID != "" {
			s.lastSessionID = s.tabs[next].SessionID
		}
	}
}

func (s *State) reorderTab(id string, toIndex int) {
	from := -1
	for i, t := range s.tabs {
		if t.ID == id {
			from = i
			break
		}
	}
	if from < 0 || toIndex < 0 || toIndex >= len(s.tabs) || from == toIndex {
		return
	}
	moved := s.tabs[from]
	rest := append(s.tabs[:from], s.tabs[from+1:]...)
	next := make([]*centerTab, 0, len(rest)+1)
	next = append(next, rest[:toIndex]...)
	next = append(next, moved)
	next = append(next, rest[toIndex:]...)
	s.tabs = next
}

func (s *State) renderFileTabBody(c *ui.Context, host Host, locale string, tab *centerTab) {
	tok := theme.TokensOf(c)
	doc, ok := s.fileDocs[tab.FilePath]
	if !ok {
		return
	}
	if tab.CodeState == nil {
		tab.CodeState = &codeblock.State{}
	}
	codeStyle := codeblock.CodeStyleAuto
	if host.CodeStyle != nil {
		codeStyle = host.CodeStyle()
	}

	ui.Column(c).Fill().MinWidth(0).MinHeight(0).Padding(theme.SpaceControl).Gap(theme.SpaceInline).Children(func() {
		ui.Row(c).FillWidth().Gap(theme.SpaceInline).AlignItems(ui.Center).Children(func() {
			ui.Text(c, doc.Path).Font(tok.Typography.MonoFont).FontSize(tok.Typography.Caption).
				TextColor(tok.Text.Secondary).Grow(1).SingleLine().Ellipsis("…")
			for _, df := range s.diffFiles {
				if df.Path == doc.Path {
					diffID := df.ID
					c.Key("file-tab-open-diff:" + diffID)
					button.Button(c, wbText(locale, "在右侧查看变更", "Inspect diff"), button.Options{
						Icon:  icons.Diff(),
						Style: button.Style{Variant: button.Neutral, Size: button.Small},
					}).OnClick(func() { s.openDiffFile(diffID) })
					break
				}
			}
		})
		c.Key("file-tab-code:" + doc.Path)
		codeblock.CodeBlock(c, tab.CodeState, doc.Content, codeblock.Options{
			Title:    tab.Title,
			Language: doc.Lang,
			Copy:     true,
			Controls: true,
			Style:    codeStyle,
		}).FillWidth().Grow(1).MinHeight(0)
	})
}

func (s *State) renderSessionThread(c *ui.Context, host Host, locale string, sess *sessionMeta, reduced bool) {
	codeStyle := codeblock.CodeStyleAuto
	if host.CodeStyle != nil {
		codeStyle = host.CodeStyle()
	}

	ui.Column(c).Fill().MinWidth(0).MinHeight(0).Children(func() {
		// Centered scrollable conversation stream.
		c.Key("thread-scroll:" + sess.ID)
		ui.Scroll(c).FillWidth().Grow(1).MinHeight(0).TrackScroll(&sess.Scroll).AlignItems(ui.Center).Children(func() {
			ui.Column(c).FillWidth().MaxWidth(760).Padding(20, 24, 24, 24).Gap(20).Children(func() {
				for _, turn := range sess.Turns {
					s.renderTurn(c, locale, sess, turn, codeStyle, reduced)
				}
			})
		})

		// Docked bottom composer rail.
		ui.Column(c).FillWidth().Shrink(0).Padding(0, 24, 16, 24).AlignItems(ui.Center).Children(func() {
			ui.Column(c).FillWidth().MaxWidth(760).Children(func() {
				s.renderComposer(c, locale, sess, reduced)
			})
		})
	})
}

func (t *conversationTurn) syncToolOpen() []toolStepKey {
	if len(t.Tools) == 0 {
		clear(t.ToolOpen)
		return nil
	}
	if t.ToolOpen == nil {
		t.ToolOpen = make(map[toolStepKey]*bool, len(t.Tools))
	}
	keys := make([]toolStepKey, len(t.Tools))
	counts := make(map[string]int, len(t.Tools))
	for i := range t.Tools {
		id := t.Tools[i].ID
		ord := counts[id]
		counts[id] = ord + 1
		key := toolStepKey{id: id, ordinal: ord}
		keys[i] = key
		if t.ToolOpen[key] == nil {
			open := false
			t.ToolOpen[key] = &open
		}
	}
	if len(t.ToolOpen) > len(keys) {
		for k := range t.ToolOpen {
			if k.ordinal < 0 || k.ordinal >= counts[k.id] {
				delete(t.ToolOpen, k)
			}
		}
	}
	return keys
}

func (s *State) renderTurn(c *ui.Context, locale string, sess *sessionMeta, turn *conversationTurn, codeStyle codeblock.CodeStyle, reduced bool) {
	c.Key("turn:" + turn.ID)
	ui.Column(c).FillWidth().Gap(12).Children(func() {
		userText := wbText(locale, turn.UserTextZh, turn.UserTextEn)
		if userText != "" {
			var tags []speechbubble.InlineTag
			if turn.UserInlineFile != "" {
				needle := "@" + turn.UserInlineFile
				if idx := strings.Index(userText, needle); idx >= 0 {
					tags = append(tags, speechbubble.InlineTag{
						ID:     "ref:" + turn.UserInlineFile,
						Start:  idx,
						End:    idx + len(needle),
						Kind:   speechbubble.TagReference,
						Label:  turn.UserInlineFile,
						Detail: wbText(locale, "点击查看文件变更", "Click to open file diff"),
					})
				}
			}
			c.Key("user:" + turn.ID)
			speechbubble.Bubble(c, speechbubble.Options{
				Text:       userText,
				Metadata:   turn.UserMeta,
				Alignment:  speechbubble.End,
				MaxWidth:   620,
				Queued:     turn.Queued,
				InlineTags: tags,
				OnInlineTagClick: func(tag speechbubble.InlineTag) {
					s.openDiffFile(tag.Label)
					if s.activeInspector != inspectorDiff {
						s.openFileTab(tag.Label)
					}
				},
			})
		}

		// Chronological ToolGroup (collapsible stage of tool calls).
		toolKeys := turn.syncToolOpen()
		if len(turn.Tools) > 0 && turn.ToolGroupState != nil {
			c.Key("toolgroup:" + turn.ID)
			card.ToolGroup(c, turn.ToolGroupState, card.ToolGroupOptions{
				Header: card.ToolCallOptions{
					Name:         wbText(locale, turn.ToolTitleZh, turn.ToolTitleEn),
					Summary:      wbText(locale, turn.ToolSummaryZh, turn.ToolSummaryEn),
					Icon:         icons.Wrench(),
					Succeeded:    true,
					ReduceMotion: reduced,
				},
				FollowingText: turn.AssistantMdZh != "" || turn.AssistantMdEn != "",
				Filters: []card.ToolGroupFilter{
					{ID: "read", Label: wbText(locale, "读取", "Read"), Count: countToolCategory(turn.Tools, "read")},
					{ID: "edit", Label: wbText(locale, "编辑", "Edit"), Count: countToolCategory(turn.Tools, "edit")},
					{ID: "shell", Label: wbText(locale, "命令", "Shell"), Count: countToolCategory(turn.Tools, "shell")},
				},
				Rows: func() {
					for i := range turn.Tools {
						step := turn.Tools[i]
						if !turn.ToolGroupState.Includes(step.ID, step.Category) {
							continue
						}
						var stats *card.ToolCallDiffStats
						if step.Added > 0 || step.Deleted > 0 {
							stats = &card.ToolCallDiffStats{Added: step.Added, Deleted: step.Deleted}
						}
						var trailing *card.ToolCallAction
						if step.DiffFileID != "" {
							diffID := step.DiffFileID
							trailing = &card.ToolCallAction{
								Icon:    icons.Diff(),
								Label:   wbText(locale, "在右侧查看变更", "View diff in inspector"),
								Tooltip: wbText(locale, "跳转至右侧 Diff 面板", "Open in right Diff pane"),
								OnClick: func() { s.openDiffFile(diffID) },
							}
						}
						var openSummary func()
						if step.FilePath != "" {
							fp := step.FilePath
							openSummary = func() { s.openFileTab(fp) }
						}
						stepKey := toolKeys[i]
						c.Key(stepKey)
						card.ToolCall(c, turn.ToolOpen[stepKey], card.ToolCallOptions{
							Name:             wbText(locale, step.NameZh, step.NameEn),
							Summary:          wbText(locale, step.SummaryZh, step.SummaryEn),
							Status:           wbText(locale, step.StatusZh, step.StatusEn),
							Elapsed:          step.Elapsed,
							NameWidth:        84,
							Icon:             step.Icon,
							DiffStats:        stats,
							TrailingAction:   trailing,
							OnOpenSummary:    openSummary,
							OpenSummaryLabel: step.FilePath,
							Succeeded:        step.Succeeded,
							Busy:             step.Busy,
							Attention:        step.Attention,
							Failed:           step.Failed,
							ReduceMotion:     reduced,
							Detail: func() {
								tok := theme.TokensOf(c)
								ui.Text(c, wbText(locale, step.DetailZh, step.DetailEn)).
									Font(tok.Typography.MonoFont).FontSize(tok.Typography.Caption).
									TextColor(tok.Text.Secondary).LineHeight(1.5)
							},
						})
					}
				},
			})
		}

		// Interactive pending approval card.
		if appr := turn.Approval; appr != nil {
			statusText := wbText(locale, "待审批", "Awaiting approval")
			attention := !appr.Resolved
			succeeded := appr.Resolved && appr.Approved
			failed := appr.Resolved && !appr.Approved
			if appr.Resolved {
				if appr.Approved {
					statusText = wbText(locale, "已批准并完成", "Approved & completed")
				} else {
					statusText = wbText(locale, "已拒绝", "Denied")
				}
			}
			c.Key("approval:" + appr.ID)
			card.ToolCall(c, &appr.Expanded, card.ToolCallOptions{
				Name:         wbText(locale, "执行审批", "Approval"),
				Summary:      appr.Command,
				Status:       statusText,
				Icon:         icons.Shield(),
				Attention:    attention,
				Succeeded:    succeeded,
				Failed:       failed,
				ReduceMotion: reduced,
				Detail: func() {
					tok := theme.TokensOf(c)
					ui.Column(c).FillWidth().Gap(8).Children(func() {
						ui.Text(c, appr.Command).Font(tok.Typography.MonoFont).FontSize(tok.Typography.Caption).
							TextColor(tok.Text.Primary).Padding(8, 10).Radius(tok.Radius.Control).
							Background(tok.Surface.Inset).Selectable()
						ui.Text(c, wbText(locale, appr.ReasonZh, appr.ReasonEn)).
							FontSize(tok.Typography.Caption).TextColor(tok.Text.Secondary)
					})
				},
				Actions: func() {
					if appr.Resolved {
						return
					}
					ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
						c.Key("approve:" + appr.ID)
						button.Button(c, wbText(locale, "批准运行", "Approve"), button.Options{
							Icon:  icons.Check(),
							Style: button.Style{Variant: button.Primary, Size: button.Small, ReduceMotion: reduced},
						}).OnClick(func() { s.resolveApproval(locale, sess, appr, true) })

						c.Key("deny:" + appr.ID)
						button.Button(c, wbText(locale, "拒绝", "Deny"), button.Options{
							Icon:  icons.X(),
							Style: button.Style{Variant: button.Neutral, Size: button.Small, ReduceMotion: reduced},
						}).OnClick(func() { s.resolveApproval(locale, sess, appr, false) })
					})
				},
			})
		}

		// Assistant prose via unframed SpeechBubble + MarkdownReader.
		mdText := wbText(locale, turn.AssistantMdZh, turn.AssistantMdEn)
		if mdText != "" {
			if turn.MdState == nil {
				turn.MdState = &markdown.State{}
			}
			c.Key("assistant:" + turn.ID)
			speechbubble.Bubble(c, speechbubble.Options{
				Alignment:    speechbubble.Start,
				Unframed:     true,
				FullWidth:    true,
				MaxWidth:     760,
				PreviewLines: -1,
				Metadata:     turn.AssistantMeta,
				Content: func() {
					c.Key("md:" + turn.ID)
					markdown.MarkdownReader(c, turn.MdState, mdText, markdown.MarkdownReaderOptions{
						HideHeader:   true,
						CopyCode:     true,
						Style:        codeStyle,
						ReduceMotion: reduced,
					})
				},
			})
		}

		// Turn file changes summary card with inline preview & jump to right Diff pane.
		if len(turn.ChangedFileIDs) > 0 && turn.TurnChanges != nil {
			changes := make([]diffviewer.FileChange, 0, len(turn.ChangedFileIDs))
			var totalAdded, totalDeleted uint64
			for _, fid := range turn.ChangedFileIDs {
				for _, df := range s.diffFiles {
					if df.ID == fid {
						totalAdded += df.Added
						totalDeleted += df.Deleted
						changes = append(changes, diffviewer.FileChange{
							ID:   df.ID,
							Path: df.Path,
							Kind: df.Kind,
							Stats: diffviewer.DiffStatsOptions{
								Added:   df.Added,
								Deleted: df.Deleted,
								Status:  diffviewer.StatsComplete,
							},
							Diff: df.PreviewDiff,
						})
					}
				}
			}
			if len(changes) > 0 {
				c.Key("turnchanges:" + turn.ID)
				diffviewer.TurnChanges(c, turn.TurnChanges, changes, diffviewer.TurnChangesOptions{
					Title: wbText(locale, "本轮文件变更", "Turn changes"),
					Total: &diffviewer.DiffStatsOptions{
						Added:   totalAdded,
						Deleted: totalDeleted,
						Status:  diffviewer.StatsComplete,
					},
					Style:        codeStyle,
					ReduceMotion: reduced,
					OnOpenDiff: func(fc diffviewer.FileChange) {
						s.openDiffFile(fc.ID)
					},
					OnOpenFile: func(fc diffviewer.FileChange) {
						s.openFileTab(fc.Path)
					},
					OnOpenAll: func() {
						s.openDiffFile(changes[0].ID)
					},
				})
			}
		}

		// Round metrics footer.
		if len(turn.MetricsSnapshot.Metrics) > 0 {
			c.Key("metrics:" + turn.ID)
			working.RoundMetrics(c, working.MetricsOptions{
				Snapshot: turn.MetricsSnapshot,
				Slot:     turn.MetricsSnapshot.Ref,
			})
		}
	})
}

func countToolCategory(tools []toolStepData, cat string) int {
	n := 0
	for _, t := range tools {
		if t.Category == cat {
			n++
		}
	}
	return n
}

func (s *State) resolveApproval(locale string, sess *sessionMeta, appr *approvalData, approved bool) {
	appr.Resolved = true
	appr.Approved = approved
	_, _, ws := s.findWorkspaceSession(sess.ID)
	if approved {
		sess.Execution = working.ExecutionCompleted
		sess.WorkingStatusZ = "基准压测已完成 (0 alloc/frame 候选已定位)"
		sess.WorkingStatusE = "Benchmark complete (pooling candidate identified)"
		if ws != nil {
			ws.Status.Tone = status.SessionIdle
			s.treeVersion++
		}
		sess.Turns = append(sess.Turns, &conversationTurn{
			ID:            fmt.Sprintf("turn-appr-%d", s.nextTurnSeq),
			MdState:       &markdown.State{},
			AssistantMdZh: "基准执行完成：`BenchmarkReadFrame-8` 耗时 `612 ns/op`、`2 allocs/op`（`bytes.Buffer` 扩容占 74%）。已准备好下一步将 `sync.Pool` 复用逻辑合入 `internal/stream/parser.go`。",
			AssistantMdEn: "Benchmark finished: `BenchmarkReadFrame-8` ran at `612 ns/op`, `2 allocs/op` (`bytes.Buffer` growth accounts for 74%). Ready to add a `sync.Pool` buffer reuse path in `internal/stream/parser.go`.",
			AssistantMeta: sess.ModelLabel + " · " + wbText(locale, "刚刚", "Just now"),
		})
		s.nextTurnSeq++
	} else {
		sess.Execution = working.ExecutionStopped
		sess.WorkingStatusZ = "已取消压测命令"
		sess.WorkingStatusE = "Benchmark command denied"
		if ws != nil {
			ws.Status.Tone = status.SessionIdle
			s.treeVersion++
		}
	}
}

func (s *State) renderComposer(c *ui.Context, locale string, sess *sessionMeta, reduced bool) {
	frameNow := c.Now()
	if sess.Composer == nil {
		sess.Composer = composer.NewState()
	}
	statusVal := composer.StatusIdle
	if sess.Execution == working.ExecutionWorking || sess.Execution == working.ExecutionThinking {
		statusVal = composer.StatusStreaming
	}

	completions := s.composerCompletions(locale)
	capKey := fmt.Sprintf("%s:%s:%d", locale, sess.ID, sess.TokensUsed)
	if sess.ContextCap == nil {
		sess.ContextCap = meter.NewContextCapacityState(buildContextSnapshot(locale, sess))
		sess.ContextCapKey = capKey
	} else if sess.ContextCapKey != capKey {
		snapshot := buildContextSnapshot(locale, sess)
		if !sess.ContextCap.Update(sess.ContextCap.Snapshot().Ref, snapshot) {
			sess.ContextCap.Close()
			sess.ContextCap = meter.NewContextCapacityState(snapshot)
		}
		sess.ContextCapKey = capKey
	}

	c.Key("wb-composer:" + sess.ID)
	composer.Composer(c, sess.Composer, composer.Options{
		Label:        wbText(locale, "工作台指令输入框", "Workbench Composer"),
		Placeholder:  wbText(locale, "输入任务目标，@ 引用文件，/ 触发快捷命令…", "Ask the agent, @ mention a file, or / run a command…"),
		Status:       statusVal,
		MinLines:     2,
		MaxLines:     6,
		ReduceMotion: reduced,
		Attachments: composer.AttachmentOptions{
			Enabled:       true,
			InlineAnchors: true,
		},
		Completion: composer.CompletionOptions{
			Items: completions,
			OnCommand: func(item composer.CompletionItem, _ string) {
				s.runSlashCommand(locale, sess, item.ID)
			},
		},
		TopTray: func(c *ui.Context) {
			active := sess.Execution == working.ExecutionWorking || sess.Execution == working.ExecutionThinking || sess.Execution == working.ExecutionWaiting
			c.Key("wb-working-bar:" + sess.ID)
			working.WorkingBar(c, working.WorkingBarOptions{
				Visible:         active,
				Docked:          true,
				Execution:       sess.Execution,
				Status:          wbText(locale, sess.WorkingStatusZ, sess.WorkingStatusE),
				AnimateActivity: !reduced && (sess.Execution == working.ExecutionWorking || sess.Execution == working.ExecutionThinking),
				ReduceMotion:    reduced,
				Trailing: func(c *ui.Context) {
					if sess.Execution == working.ExecutionWorking || sess.Execution == working.ExecutionThinking {
						c.Key("wb-stop-turn")
						button.Button(c, wbText(locale, "停止", "Stop"), button.Options{
							Icon:  icons.Square(),
							Style: button.Style{Variant: button.Quiet, Size: button.Small, ReduceMotion: reduced},
						}).OnClick(func() {
							sess.Execution = working.ExecutionStopped
							sess.WorkingStatusZ = "已手动停止当前回合"
							sess.WorkingStatusE = "Turn stopped by user"
							if _, _, ws := s.findWorkspaceSession(sess.ID); ws != nil {
								ws.Status.Tone = status.SessionIdle
							}
						})
					}
				},
			})
		},
		LeadingToolbar: func(c *ui.Context) {
			sessModelID := sess.ModelID
			if sessModelID == "" && len(s.models) > 0 {
				sessModelID = s.models[0].ID
			}
			sessProviderID := s.providerForModel(sessModelID)
			sessEffort := sess.Effort
			if sessEffort == "" {
				sessEffort = "high"
			}
			c.Key("wb-exec-picker:" + sess.ID)
			composer.ExecutionPicker(c, &sess.ExecutionUI, composer.ExecutionOptions{
				Providers:               s.providers,
				ProviderID:              sessProviderID,
				Models:                  s.models,
				ModelID:                 sessModelID,
				OnModelChange:           func(id string) { s.setSessionModel(sess, id) },
				Effort:                  sessEffort,
				OnEffortChange:          func(id string) { sess.Effort = id },
				Fast:                    s.fastEnabled,
				OnFastChange:            func(v bool) { s.fastEnabled = v },
				Permissions:             s.permissions,
				PermissionID:            s.permissionID,
				OnPermissionChange:      func(id string) { s.permissionID = id },
				ShowPermissionInTrigger: true,
				CompactTrigger:          true,
				ReduceMotion:            reduced,
				Placement:               surface.PopoverAboveStart,
			})
		},
		TrailingToolbar: func(c *ui.Context) {
			c.Key("wb-context-cap:" + sess.ID)
			meter.ContextCapacityWith(c, sess.ContextCap, meter.ContextCapacityOptions{
				Compact:      true,
				Compacting:   s.compacting,
				ReduceMotion: reduced,
				Placement:    surface.PopoverAboveEnd,
				OnCompact: func() {
					s.compacting = false
					sess.TokensUsed = max(12000, sess.TokensUsed/2)
					pct := int(float64(sess.TokensUsed) / float64(max(1, sess.ContextWindow)) * 100)
					sess.ContextPct = fmt.Sprintf("%d%%", max(1, pct))
				},
			})
		},
		OnEditor: func(ed ui.Element) {
			if s.focusComposer && s.activeSessionID() == sess.ID {
				s.focusComposer = false
				ed.Focus()
			}
		},
		OnStop: func() {
			sess.Execution = working.ExecutionStopped
			sess.WorkingStatusZ = "已停止执行"
			sess.WorkingStatusE = "Execution stopped"
			if _, _, ws := s.findWorkspaceSession(sess.ID); ws != nil {
				ws.Status.Tone = status.SessionIdle
			}
		},
		OnSubmit: func(ev composer.SubmitEvent) {
			now := c.Now()
			if now.IsZero() {
				now = frameNow
			}
			s.submitComposerMessage(now, locale, sess, ev)
		},
	})
}

func (s *State) setSessionModel(sess *sessionMeta, modelID string) {
	for _, m := range s.models {
		if m.ID == modelID {
			sess.ModelID = m.ID
			sess.ModelLabel = m.Label
			sess.ProviderName = m.Provider
			sess.ProviderIcon = m.Icon
			if _, _, ws := s.findWorkspaceSession(sess.ID); ws != nil {
				ws.ProviderIcon = m.Icon
				s.treeVersion++
			}
			break
		}
	}
}

func (s *State) composerCompletions(locale string) []composer.CompletionItem {
	if s.cachedCompLocale == locale && len(s.cachedCompItems) > 0 {
		return s.cachedCompItems
	}
	items := make([]composer.CompletionItem, 0, 4+len(s.filePaths))
	items = append(items,
		composer.CompletionItem{ID: "cmd-diff", Trigger: composer.TriggerCommand, Label: "/diff", Description: wbText(locale, "打开右侧代码变更面板", "Open right Diff inspector"), ExecuteOnSelect: true, Icon: icons.Diff()},
		composer.CompletionItem{ID: "cmd-files", Trigger: composer.TriggerCommand, Label: "/files", Description: wbText(locale, "切换至工作区文件树", "Switch to workspace Files pane"), ExecuteOnSelect: true, Icon: icons.Folder()},
		composer.CompletionItem{ID: "cmd-compact", Trigger: composer.TriggerCommand, Label: "/compact", Description: wbText(locale, "压缩当前会话上下文", "Compact session context window"), ExecuteOnSelect: true, Icon: icons.Sparkles()},
		composer.CompletionItem{ID: "cmd-new", Trigger: composer.TriggerCommand, Label: "/new", Description: wbText(locale, "在当前分支新建会话", "Start a new session in this worktree"), ExecuteOnSelect: true, Icon: icons.Plus()},
	)
	for _, df := range s.diffFiles {
		items = append(items, composer.CompletionItem{
			ID:         "file:" + df.Path,
			Trigger:    composer.TriggerMention,
			Category:   "file",
			Label:      df.Path,
			ShortToken: "@" + df.Path,
			Badge:      fmt.Sprintf("+%d -%d", df.Added, df.Deleted),
			Icon:       icons.File(),
		})
	}
	for _, path := range s.filePaths {
		if _, isDiff := s.diffByPath[path]; isDiff {
			continue
		}
		items = append(items, composer.CompletionItem{
			ID:         "file:" + path,
			Trigger:    composer.TriggerMention,
			Category:   "file",
			Label:      path,
			ShortToken: "@" + path,
			Icon:       icons.File(),
		})
	}
	s.cachedCompLocale = locale
	s.cachedCompItems = items
	return items
}

func (s *State) runSlashCommand(locale string, sess *sessionMeta, cmdID string) {
	switch cmdID {
	case "cmd-diff":
		s.activeInspector = inspectorDiff
		s.toolClosed = false
	case "cmd-files":
		s.activeInspector = inspectorFiles
		s.toolClosed = false
	case "cmd-compact":
		sess.TokensUsed = max(12000, sess.TokensUsed/2)
		pct := int(float64(sess.TokensUsed) / float64(max(1, sess.ContextWindow)) * 100)
		sess.ContextPct = fmt.Sprintf("%d%%", max(1, pct))
	case "cmd-new":
		s.createNewSession(locale, sess.ProjectID, sess.WorktreeID)
	}
	if sess.Composer != nil {
		sess.Composer.ClearDraft()
	}
}

func (s *State) submitComposerMessage(now time.Time, locale string, sess *sessionMeta, ev composer.SubmitEvent) {
	text := strings.TrimSpace(ev.Text)
	var extraParts []string
	for _, att := range ev.Attachments {
		if att.Name != "" {
			extraParts = append(extraParts, "["+att.Name+"]")
		}
	}
	for _, da := range ev.DraftAttachments {
		if da.Name != "" {
			extraParts = append(extraParts, "["+da.Name+"]")
		}
	}
	for _, sn := range ev.PastedSnippets {
		if sn.Text != "" {
			extraParts = append(extraParts, sn.Text)
		}
	}
	if text == "" && len(extraParts) == 0 {
		return
	}
	display := text
	if len(extraParts) > 0 {
		joined := strings.Join(extraParts, " ")
		if display != "" {
			display = display + "\n" + joined
		} else {
			display = joined
		}
	}
	if sess.Composer != nil {
		sess.Composer.ClearDraft()
		sess.Composer.ClearDraftAttachments()
	}
	nowLabel := now.Format("15:04")

	if sess.Execution == working.ExecutionWorking || sess.Execution == working.ExecutionThinking {
		sess.Turns = append(sess.Turns, &conversationTurn{
			ID:         fmt.Sprintf("turn-q-%d", s.nextTurnSeq),
			UserTextZh: display,
			UserTextEn: display,
			UserMeta:   wbText(locale, "已排队 · "+nowLabel, "Queued · "+nowLabel),
			Queued:     true,
		})
		s.nextTurnSeq++
		return
	}

	replyZh := fmt.Sprintf("已收到指令：**%s**。当前工作树上下文与差异已同步，如需继续审阅或修改文件可直接点选右侧面板。", display)
	replyEn := fmt.Sprintf("Received: **%s**. Workspace context and diffs are synced; continue reviewing or jump into any modified file on the right.", display)
	sess.Turns = append(sess.Turns, &conversationTurn{
		ID:            fmt.Sprintf("turn-u-%d", s.nextTurnSeq),
		UserTextZh:    display,
		UserTextEn:    display,
		UserMeta:      nowLabel,
		MdState:       &markdown.State{},
		AssistantMdZh: replyZh,
		AssistantMdEn: replyEn,
		AssistantMeta: sess.ModelLabel + " · " + nowLabel,
		MetricsSnapshot: working.MetricsSnapshot{
			Ref:      working.MetricsRef{Session: sess.ID, Round: fmt.Sprintf("turn-u-%d", s.nextTurnSeq), Window: "workbench"},
			Terminal: true,
			Outcome:  "Completed",
			Metrics: []working.Metric{
				{ID: working.MetricIDModel, Label: "Model", Value: sess.ModelLabel, Compact: sess.ModelLabel, Known: true},
				{ID: working.MetricIDElapsed, Label: "Elapsed", Value: "1.6s", Compact: "1.6s", Known: true},
				{ID: working.MetricIDTotal, Label: "Tokens", Value: "2.4K", Compact: "2.4K", Known: true},
			},
		},
	})
	s.nextTurnSeq++
	sess.TokensUsed += 2400
	pct := int(float64(sess.TokensUsed) / float64(max(1, sess.ContextWindow)) * 100)
	sess.ContextPct = fmt.Sprintf("%d%%", max(1, pct))
}

func (s *State) renderWorkerChainCard(c *ui.Context, locale string, reduced bool) {
	tok := theme.TokensOf(c)
	sess := s.activeSession()
	panel := ui.Column(c).FillWidth().Padding(12, 14).Gap(8).
		Radius(tok.Radius.Panel).Background(tok.Surface.Overlay).Border(1, tok.Border.Floating)
	tok.Shadow.Card.Apply(panel)
	panel.Children(func() {
		ui.Row(c).FillWidth().Gap(6).AlignItems(ui.Center).Children(func() {
			ui.Icon(c, icons.Layers()).Size(14, 14).TextColor(tok.Brand.Primary)
			ui.Text(c, wbText(locale, "活跃工作链", "Worker Chain")).
				FontSize(tok.Typography.Label).FontWeight(600).TextColor(tok.Text.Primary).Grow(1).SingleLine()
			c.Key("wb-workers-close")
			button.IconButton(c, wbText(locale, "收起浮层", "Close panel"), icons.X(),
				button.Style{Variant: button.Quiet, Size: button.Small, ReduceMotion: reduced}).
				OnClick(func() { s.cardsClosed = true })
		})

		if sess == nil || len(sess.Workers) == 0 {
			ui.Text(c, wbText(locale, "当前会话暂无运行中的子代理。",
				"No active background workers in this session.")).
				FontSize(tok.Typography.Caption).TextColor(tok.Text.Tertiary)
			return
		}

		for i := range sess.Workers {
			wk := &sess.Workers[i]
			c.Key("wk-row:" + wk.ID)
			ui.Column(c).FillWidth().Padding(8, 10).Gap(4).
				Radius(tok.Radius.Control).Background(tok.Surface.Inset).Border(1, tok.Border.Hairline).Children(func() {
				tone := wk.Tone
				if wk.Paused {
					tone = status.SessionIdle
				}
				ui.Row(c).FillWidth().Gap(6).AlignItems(ui.Center).Children(func() {
					status.SessionStatusDot(c, status.SessionStatusOptions{
						Tone:         tone,
						QueuePaused:  wk.Paused,
						ReduceMotion: reduced,
					})
					ui.Text(c, wk.Name).Font(tok.Typography.MonoFont).FontSize(tok.Typography.Caption).
						FontWeight(600).TextColor(tok.Text.Primary).Grow(1).MinWidth(0).SingleLine().Ellipsis("…")
					timer.Timer(c, timer.Options{
						Duration: wk.Elapsed,
						Format:   timer.Clock,
						Status:   timer.Running,
						Variant:  timer.Plain,
						Size:     timer.Small,
						HideIcon: true,
					})
					toggleIcon := icons.Square()
					toggleLabel := wbText(locale, "暂停子代理", "Pause worker")
					if wk.Paused {
						toggleIcon = icons.Play()
						toggleLabel = wbText(locale, "恢复子代理", "Resume worker")
					}
					c.Key("wk-toggle:" + wk.ID)
					button.IconButton(c, toggleLabel, toggleIcon,
						button.Style{Variant: button.Quiet, Size: button.Small, ReduceMotion: reduced}).
						OnClick(func() { wk.Paused = !wk.Paused })
				})
				ui.Text(c, wbText(locale, wk.SummaryZh, wk.SummaryEn)).FontSize(tok.Typography.Micro).
					TextColor(tok.Text.Secondary).SingleLine().Ellipsis("…")
			})
		}
	})
}
