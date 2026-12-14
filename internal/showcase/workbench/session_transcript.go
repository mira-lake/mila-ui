package workbench

import (
	"fmt"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/composer"
	"github.com/mira-lake/mila-ui/ui/diffviewer"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/markdown"
	"github.com/mira-lake/mila-ui/ui/messagenav"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/radiocard"
	"github.com/mira-lake/mila-ui/ui/speechbubble"
	"github.com/mira-lake/mila-ui/ui/theme"
)

type sessionExtraAttachment struct {
	name     string
	metadata string
}

type sessionExtraMessage struct {
	id          int
	text        string
	attachments []sessionExtraAttachment
}

// sessionTranscriptState owns retained interactive state for the default
// session conversation: tool call disclosures, Markdown readers, TurnChanges
// card, interactive Q&A decision card, and user-submitted follow-up messages.
type sessionTranscriptState struct {
	// Turn 1: collapsed tool group + 3 child tool calls + Markdown reply + TurnChanges.
	t1Group   card.ToolGroupState
	t1Rows    [3]*ui.Signal[bool]
	t1Prose   markdown.State
	t1Changes diffviewer.TurnChangesState

	// Turn 2: interactive Q&A card + standalone tool call + Markdown wrap-up.
	qaOpen      *ui.Signal[bool]
	qaChoice    *ui.Signal[string]
	qaConfirmed *ui.Signal[bool]
	t2SyncOpen  *ui.Signal[bool]
	t2Prose     markdown.State

	// Live user messages submitted via the session composer.
	messageCount *ui.Signal[int]
	extraMsgs    []sessionExtraMessage

	// Anchors for outline turn & chapter jumping.
	anchors map[string]ui.Element
}

func (t *sessionTranscriptState) bindAnchor(el ui.Element, id string) {
	if t.anchors == nil {
		t.anchors = make(map[string]ui.Element)
	}
	t.anchors[id] = el
	ui.OnCleanup(func() {
		if t.anchors[id] == el {
			delete(t.anchors, id)
		}
	})
}

func (t *sessionTranscriptState) scrollToAnchor(id string) bool {
	el := t.anchors[id]
	if !el.Valid() {
		return false
	}
	el.ScrollIntoView(ui.ScrollIntoViewOptions{})
	return true
}

func (t *sessionTranscriptState) navEntries(locale string) []messagenav.Entry {
	entries := []messagenav.Entry{
		{
			ID:     "turn-1",
			Round:  1,
			Kind:   messagenav.Turn,
			Label:  wbText(locale, "检查审阅状态与栏头对齐", "Check review state & header alignment"),
			Detail: wbText(locale, "检查 @internal/review/view.go 和 @docs/review.md，接通右侧辅助面板与对话输入框。", "Check review state and layout alignment, and wire the companion panel with the composer."),
			Meta:   "17:12",
		},
		{
			ID:     "turn-1-tools",
			Round:  1,
			Kind:   messagenav.Chapter,
			Label:  wbText(locale, "执行 · 3 次工具调用", "Tools · 3 tool calls"),
			Detail: wbText(locale, "读取、编辑与回归测试（2.4s）", "Read, edit, and regression tests (2.4s)"),
			Meta:   wbText(locale, "工具", "Tools"),
		},
		{
			ID:     "turn-1-changes",
			Round:  1,
			Kind:   messagenav.Chapter,
			Label:  wbText(locale, "本轮变更 · 3 个文件", "Turn changes · 3 files"),
			Detail: "internal/review/view.go, internal/review/state/store.go, docs/review.md",
			Meta:   "+152 -32",
		},
		{
			ID:     "turn-2",
			Round:  2,
			Kind:   messagenav.Turn,
			Label:  wbText(locale, "辅助面板默认卡片配置", "Companion default cards & plan"),
			Detail: wbText(locale, "输入框上方接上 WorkingBar 后，右侧辅助面板还要默认展开执行计划吗？", "With WorkingBar wired above the composer, should the companion panel show Execution plan by default?"),
			Meta:   "17:28",
		},
		{
			ID:     "turn-2-qa",
			Round:  2,
			Kind:   messagenav.Chapter,
			Label:  wbText(locale, "提问 · 确认辅助面板默认卡片", "Question · Confirm default companion cards"),
			Detail: wbText(locale, "默认 3 张卡（执行环境 / 上下文 / 协作） vs 保留 4 张卡", "Default 3 cards vs keep all 4 cards"),
			Meta:   wbText(locale, "交互卡", "Q&A"),
		},
	}
	for i, msg := range t.extraMsgs {
		label := msg.text
		if label == "" && len(msg.attachments) > 0 {
			label = msg.attachments[0].name
		}
		entries = append(entries, messagenav.Entry{
			ID:     fmt.Sprintf("extra-user-%d", msg.id),
			Round:  3 + i,
			Kind:   messagenav.Turn,
			Label:  label,
			Detail: msg.text,
			Meta:   wbText(locale, "刚刚", "Just now"),
		})
	}
	return entries
}

func (t *sessionTranscriptState) ensureInitialized() {
	if t.messageCount != nil {
		return
	}
	t.messageCount = ui.NewSignal(len(t.extraMsgs))
	for i := range t.t1Rows {
		t.t1Rows[i] = ui.NewSignal(false)
	}
	t.t2SyncOpen = ui.NewSignal(false)
	t.qaOpen = ui.NewSignal(true)
	t.qaChoice = ui.NewSignal("three-cards")
	t.qaConfirmed = ui.NewSignal(false)
}

func (t *sessionTranscriptState) appendSubmitEvent(ev composer.SubmitEvent) bool {
	text := strings.TrimSpace(ev.Text)
	var atts []sessionExtraAttachment
	for _, file := range ev.Attachments {
		name := strings.TrimSpace(file.Name)
		if name == "" {
			name = "attachment"
		}
		meta := file.MIMEType
		if file.Size > 0 {
			meta = fmt.Sprintf("%d B", file.Size)
		}
		atts = append(atts, sessionExtraAttachment{name: name, metadata: meta})
	}
	for _, draft := range ev.DraftAttachments {
		name := strings.TrimSpace(draft.Name)
		if name == "" {
			name = "attachment"
		}
		atts = append(atts, sessionExtraAttachment{name: name, metadata: draft.Subtitle})
	}
	for _, snippet := range ev.PastedSnippets {
		name := strings.TrimSpace(snippet.Preview)
		if name == "" {
			name = "snippet"
		}
		atts = append(atts, sessionExtraAttachment{name: name, metadata: fmt.Sprintf("%d lines", max(1, snippet.LineCount))})
	}
	for _, ref := range ev.References {
		name := strings.TrimSpace(ref.Label)
		if name == "" {
			name = ref.Token
		}
		if name != "" {
			atts = append(atts, sessionExtraAttachment{name: name, metadata: ref.Subtitle})
		}
	}
	if text == "" && len(atts) == 0 {
		return false
	}
	t.ensureInitialized()
	t.extraMsgs = append(t.extraMsgs, sessionExtraMessage{
		id:          len(t.extraMsgs) + 1,
		text:        text,
		attachments: atts,
	})
	t.messageCount.Set(len(t.extraMsgs))
	return true
}

func (t *sessionTranscriptState) close() {
	t.t1Group.Close()
	t.t1Prose.Close()
	t.t2Prose.Close()
	t.anchors = nil
}

type sessionTranscriptActions struct {
	OnOpenChanges func(path string)
	OnOpenFile    func(path string)
	OnApplyB2Mode func(showPlan bool)
}

func renderSessionTranscript(
	t *sessionTranscriptState,
	locale string,
	reduced bool,
	act sessionTranscriptActions,
) {
	tok := theme.TokensOf()
	caption := wbCaptionSize(tok)
	muted := wbMutedText(tok)
	mono := s.Font(func() string { return tok.Get().Typography.MonoFont })

	ui.Column().Key("session-transcript").Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceSection)).Children(func() {
		// ---- Turn 1: User request -> ToolGroup (3 calls) -> Markdown reply -> TurnChanges ----
		turn1 := ui.Column().Key("turn-1").Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceControl))
		t.bindAnchor(turn1, "turn-1")
		turn1.Children(func() {
			user1Text := wbText(locale,
				"检查 @internal/review/view.go 和 @docs/review.md 的审阅状态与顶底栏对齐，同时接通右侧辅助面板与对话输入框。",
				"Check the review state and chrome alignment in @internal/review/view.go and @docs/review.md, and wire the companion panel with the composer.")
			var tags1 []speechbubble.InlineTag
			if idx := strings.Index(user1Text, "@internal/review/view.go"); idx >= 0 {
				tags1 = append(tags1, speechbubble.InlineTag{
					ID:     "ref-review-view",
					Start:  idx,
					End:    idx + len("@internal/review/view.go"),
					Kind:   speechbubble.TagReference,
					Detail: "internal/review/view.go",
				})
			}
			if idx := strings.Index(user1Text, "@docs/review.md"); idx >= 0 {
				tags1 = append(tags1, speechbubble.InlineTag{
					ID:     "ref-review-doc",
					Start:  idx,
					End:    idx + len("@docs/review.md"),
					Kind:   speechbubble.TagReference,
					Detail: "docs/review.md",
				})
			}
			speechbubble.Bubble(speechbubble.Options{
				Text:       prop.Str(user1Text),
				Alignment:  speechbubble.End,
				Metadata:   prop.Str("17:12"),
				InlineTags: tags1,
				OnInlineTagClick: func(tag speechbubble.InlineTag) {
					if act.OnOpenFile != nil && tag.Detail != "" {
						act.OnOpenFile(tag.Detail)
					}
				},
			}).Key("turn-1-user")

			// Collapsed ToolGroup (FollowingText: true folds cleanly until clicked open).
			const toolNameW float32 = 68
			wbWithReduced(reduced, func() {
				t1Tools := card.ToolGroup(&t.t1Group, card.ToolGroupOptions{
					Style:         card.ToolGroupContained,
					FollowingText: prop.True,
					Reading:       func() bool { return t.t1Rows[0].Get() || t.t1Rows[1].Get() || t.t1Rows[2].Get() },
					Header: card.ToolCallOptions{
						Name:      wbProp(locale, "执行", "Tools"),
						Summary:   wbProp(locale, "3 次工具调用 · 读取、编辑与回归测试", "3 tool calls · read, edit, and tests"),
						Status:    wbProp(locale, "已完成", "Done"),
						Elapsed:   prop.Str("2.4s"),
						NameWidth: toolNameW,
						Icon:      icons.Layers(),
						IconTone:  card.ToolIconInspect,
						Succeeded: prop.True,
					},
					Rows: func() {
						card.ToolCall(t.t1Rows[0], card.ToolCallOptions{
							Name:      wbProp(locale, "读取", "Read"),
							Summary:   prop.Str("internal/showcase/workbench/rail.go"),
							Status:    wbProp(locale, "已完成", "Done"),
							Elapsed:   prop.Str("0.2s"),
							NameWidth: toolNameW,
							Icon:      icons.FileText(),
							IconTone:  card.ToolIconInspect,
							Succeeded: prop.True,
							Detail: func() {
								ui.Text("shellRailWidth = 44 · shellHeaderHeight = 36 · shellFooterHeight = 36").
									Style(mono, caption, muted).Selectable()
							},
						}).Key("t1-call-read")

						card.ToolCall(t.t1Rows[1], card.ToolCallOptions{
							Name:      wbProp(locale, "编辑", "Edit"),
							Summary:   prop.Str("internal/showcase/workbench/session_view.go"),
							Status:    wbProp(locale, "已完成", "Done"),
							Elapsed:   prop.Str("0.6s"),
							NameWidth: toolNameW,
							Icon:      icons.FilePen(),
							IconTone:  card.ToolIconMutate,
							DiffStats: func() *card.ToolCallDiffStats { return &card.ToolCallDiffStats{Added: 86, Deleted: 14} },
							Succeeded: prop.True,
							Detail: func() {
								ui.Text(wbText(locale,
									"接通主对话区与无边框右侧伴随列；画布窄于 880 DIP 时自动切换为右对齐悬浮浮层。",
									"Wired the main conversation column with a borderless companion lane; switches to a right-aligned overlay below 880 DIP.")).
									Style(caption, muted).Selectable()
							},
						}).Key("t1-call-edit")

						card.ToolCall(t.t1Rows[2], card.ToolCallOptions{
							Name:      wbProp(locale, "终端", "Shell"),
							Summary:   prop.Str("go test ./internal/showcase/workbench/..."),
							Status:    wbProp(locale, "通过", "Passed"),
							Elapsed:   prop.Str("1.6s"),
							NameWidth: toolNameW,
							Icon:      icons.Terminal(),
							IconTone:  card.ToolIconExecute,
							Succeeded: prop.True,
							Detail: func() {
								ui.Text("ok  github.com/mira-lake/mila-ui/internal/showcase/workbench  1.58s").
									Style(mono, caption, muted).Selectable()
							},
						}).Key("t1-call-shell")
					},
				}).Key("turn-1-tools")
				t.bindAnchor(t1Tools, "turn-1-tools")
			}, s.Width(s.Fill), s.MinWidth(0))

			// Assistant prose via genuine MarkdownReader (unframed directly on canvas).
			prose1 := wbText(locale,
				"多栏壳层对齐与双态辅助面板已接通：\n\n"+
					"- **顶底对齐**：导航轨、侧栏、对话区与检查器顶栏统一为 `36 DIP`，左翼底栏对齐 `36 DIP`。\n"+
					"- **空间优先级**：检查器可自由拉宽、主对话区保底 `320 DIP`、辅助面板宽裕时伴随停靠，窄态点击右上角图标改以 `296 DIP` 浮层打开。\n\n"+
					"```go\n"+
					"canDock := availW >= 880 && !disabled\n"+
					"docked := canDock && !prefs.UserClosed\n"+
					"```",
				"Multi-pane chrome alignment and dual-mode companion layout are wired:\n\n"+
					"- **Chrome alignment**: Navigation rail, sidebar, conversation, and inspector headers share `36 DIP`, matching the `36 DIP` sidebar footer.\n"+
					"- **Layout priority**: Inspector resizes freely, the main column keeps at least `320 DIP`, and the companion lane yields cleanly into a `296 DIP` overlay when narrow.\n\n"+
					"```go\n"+
					"canDock := availW >= 880 && !disabled\n"+
					"docked := canDock && !prefs.UserClosed\n"+
					"```")
			speechbubble.Bubble(speechbubble.Options{
				Alignment:    speechbubble.Start,
				Unframed:     true,
				FullWidth:    true,
				PreviewLines: -1,
				Content: func() {
					wbWithReduced(reduced, func() {
						markdown.MarkdownReader(&t.t1Prose, prose1, markdown.MarkdownReaderOptions{
							HideHeader: true,
							CopyCode:   true,
						}).Key("turn-1-md")
					}, s.Width(s.Fill), s.MinWidth(0))
				},
			}).Key("turn-1-assistant")

			// Compact TurnChanges summary bar (starts collapsed, opens on click).
			wbWithReduced(reduced, func() {
				t1Changes := diffviewer.TurnChanges(&t.t1Changes, []diffviewer.FileChange{
					{ID: "tc-review-view", Path: "internal/review/view.go", Kind: diffviewer.FileModified, Stats: diffviewer.DiffCounts{Added: 88, Deleted: 20, Status: diffviewer.StatsComplete}},
					{ID: "tc-review-store", Path: "internal/review/state/store.go", Kind: diffviewer.FileModified, Stats: diffviewer.DiffCounts{Added: 46, Deleted: 8, Status: diffviewer.StatsComplete}},
					{ID: "tc-review-doc", Path: "docs/review.md", Kind: diffviewer.FileModified, Stats: diffviewer.DiffCounts{Added: 18, Deleted: 4, Status: diffviewer.StatsComplete}},
				}, diffviewer.TurnChangesOptions{
					OnOpenDiff: func(fc diffviewer.FileChange) {
						if act.OnOpenChanges != nil {
							act.OnOpenChanges(fc.Path)
						}
					},
					OnOpenAll: func() {
						if act.OnOpenChanges != nil {
							act.OnOpenChanges("")
						}
					},
				}).Key("turn-1-changes")
				t.bindAnchor(t1Changes, "turn-1-changes")
			}, s.Width(s.Fill), s.MinWidth(0))
		})

		// ---- Turn 2: Follow-up -> Interactive Q&A Card ("一问一答") -> Standalone ToolCall -> Concise answer ----
		turn2 := ui.Column().Key("turn-2").Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceControl))
		t.bindAnchor(turn2, "turn-2")
		turn2.Children(func() {
			speechbubble.Bubble(speechbubble.Options{
				Text: wbProp(locale,
					"输入框上方接上 WorkingBar 之后，右侧辅助面板还要默认展开执行计划吗？直接点 WorkingBar 上的 Todo 按钮更顺手。",
					"With WorkingBar wired above the composer, should the companion panel still show Execution plan by default when the quick Todo button is right there?"),
				Alignment: speechbubble.End,
				Metadata:  prop.Str("17:28"),
			}).Key("turn-2-user")

			// Interactive Q&A card built strictly from public card.ToolCall + radiocard.RadioCards + button.Button.
			qaSummary := func() string {
				if !t.qaConfirmed.Get() {
					return wbText(locale, "辅助面板默认卡片配置", "Default companion cards & Execution plan")
				}
				if t.qaChoice.Get() == "four-cards" {
					return wbText(locale, "已选：保留 4 张卡，执行计划默认折叠", "Selected: Keep all 4 cards, Execution plan folded")
				}
				return wbText(locale, "已选：默认显示 3 张卡（环境 / 上下文 / 协作）", "Selected: Default to 3 cards (Env / Context / Collaboration)")
			}
			qaStatus := func() string {
				if t.qaConfirmed.Get() {
					return wbText(locale, "已确认", "Answered")
				}
				return wbText(locale, "待确认", "Needs answer")
			}
			wbWithReduced(reduced, func() {
				qaCard := card.ToolCall(t.qaOpen, card.ToolCallOptions{
					Name:          wbProp(locale, "提问", "Question"),
					Summary:       qaSummary,
					Status:        qaStatus,
					NameWidth:     68,
					Icon:          icons.MessageCircleQuestionMark(),
					IconTone:      card.ToolIconSand,
					SoftAttention: func() bool { return !t.qaConfirmed.Get() },
					Succeeded:     t.qaConfirmed.Get,
					Detail: func() {
						ui.Column().Key("qa-body").Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceTight)).Children(func() {
							ui.Text(wbText(locale,
								"WorkingBar 右侧已经自带 Todo 快捷按钮，右侧辅助面板默认展示哪一组卡片更合适？",
								"WorkingBar already includes a quick Todo trigger. Which default card set should the companion panel show?")).
								Style(wbLabelSize(tok), s.FontWeight(500), wbPrimaryText(tok))

							wbWithReduced(reduced, func() {
								radiocard.RadioCards(t.qaChoice, []radiocard.Option{
									{
										ID:          "three-cards",
										Label:       wbText(locale, "默认 3 张卡（执行环境 / 上下文 / 协作）", "Default 3 cards (Environment / Context / Collaboration)"),
										Description: wbText(locale, "执行计划留在面板设置里按需开启，减少与 WorkingBar 重复。", "Keep Execution plan optional in panel settings to avoid duplicating WorkingBar."),
										Meta:        wbText(locale, "推荐", "Recommended"),
									},
									{
										ID:          "four-cards",
										Label:       wbText(locale, "保留全部 4 张卡，执行计划默认折起", "Keep all 4 cards with Execution plan folded"),
										Description: wbText(locale, "在右侧始终露出单行进度摘要，点击即可展开完整清单。", "Always show a single-line plan summary in the companion pane that expands on click."),
									},
								}, radiocard.Options{
									Label:   wbProp(locale, "辅助面板默认卡片配置", "Companion default cards"),
									Layout:  radiocard.List,
									Compact: true,
									OnChange: func(_ string) {
										t.qaConfirmed.Set(false)
									},
								}).Key("qa-options")
							}, s.Width(s.Fill), s.MinWidth(0))

							ui.Row().Key("qa-actions").Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.End), s.Gap(theme.SpaceTight)).Children(func() {
								confirmLabel := func() string {
									if t.qaConfirmed.Get() {
										return wbText(locale, "已应用", "Applied")
									}
									return wbText(locale, "应用并确认", "Apply & confirm")
								}
								confirm := button.Button(confirmLabel, button.Options{
									Style: button.Style{
										Variant: button.Primary,
										Size:    button.Small,
									},
								}).Disabled(t.qaConfirmed.Get).Key("qa-confirm-btn")
								onLaunchClick(confirm, func() {
									if t.qaConfirmed.Peek() {
										return
									}
									t.qaConfirmed.Set(true)
									if act.OnApplyB2Mode != nil {
										act.OnApplyB2Mode(t.qaChoice.Peek() == "four-cards")
									}
								})
							})
						})
					},
				}).Key("turn-2-qa")
				t.bindAnchor(qaCard, "turn-2-qa")
			}, s.Width(s.Fill), s.MinWidth(0))

			// Standalone settled ToolCall showing config sync.
			wbWithReduced(reduced, func() {
				card.ToolCall(t.t2SyncOpen, card.ToolCallOptions{
					Name:      wbProp(locale, "配置", "Config"),
					Summary:   wbProp(locale, "WorkingBar 顶部挂件 · 辅助面板默认 3 卡与拖拽排序", "WorkingBar TopTray · Companion 3-card defaults & drag reorder"),
					Status:    wbProp(locale, "已完成", "Done"),
					Elapsed:   prop.Str("0.3s"),
					NameWidth: 68,
					Icon:      icons.SlidersHorizontal(),
					IconTone:  card.ToolIconIndigo,
					Succeeded: prop.True,
					Detail: func() {
						ui.Text("TopTray: WorkingBar(Docked) + TodoPopover + GoalPopover + TaskMonitor\nCompanion order: [env, context, collab, plan] · default visible: 3").
							Style(mono, caption, muted).Selectable()
					},
				}).Key("turn-2-sync")
			}, s.Width(s.Fill), s.MinWidth(0))

			// Concise final Markdown answer.
			prose2 := wbText(locale,
				"配置已生效：输入框上方常驻 **Docked WorkingBar**（静默态继续保留读数与快捷挂件），右侧辅助面板默认展示 **执行环境 / 上下文 / 协作** 三张卡，右键右上角图标可随时拖拽重排或开启执行计划。",
				"Configuration updated: the **Docked WorkingBar** stays visible in its quiet settled face above the composer with quick Todo/Goal/Task triggers, while the companion panel defaults to **Environment / Context / Collaboration** and lets you toggle or reorder all four cards from the top-right context popover.")
			speechbubble.Bubble(speechbubble.Options{
				Alignment:    speechbubble.Start,
				Unframed:     true,
				FullWidth:    true,
				PreviewLines: -1,
				Content: func() {
					wbWithReduced(reduced, func() {
						markdown.MarkdownReader(&t.t2Prose, prose2, markdown.MarkdownReaderOptions{
							HideHeader: true,
							CopyCode:   true,
						}).Key("turn-2-md")
					}, s.Width(s.Fill), s.MinWidth(0))
				},
			}).Key("turn-2-assistant")
		})

		// ---- Live user-submitted follow-up messages ----
		ui.For(func() []int { return rowIndices(0, t.messageCount.Get()) }, intKey, func(i int) {
			m := t.extraMsgs[i]
			anchorID := fmt.Sprintf("extra-user-%d", m.id)
			var attFn func()
			if len(m.attachments) > 0 {
				atts := m.attachments
				attFn = func() {
					ui.Column().Key("extra-atts").Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceMicro)).Children(func() {
						for idx, a := range atts {
							speechbubble.Attachment(speechbubble.AttachmentOptions{
								Name:     prop.Str(a.name),
								Metadata: prop.Str(a.metadata),
							}).Key(fmt.Sprintf("att-%d", idx))
						}
					})
				}
			}
			bubbleEl := speechbubble.Bubble(speechbubble.Options{
				Text:            prop.Str(m.text),
				Alignment:       speechbubble.End,
				Metadata:        wbProp(locale, "刚刚", "Just now"),
				Attachments:     attFn,
				AttachmentCount: len(m.attachments),
			})
			t.bindAnchor(bubbleEl.Key(anchorID), anchorID)
		})
	})
}
