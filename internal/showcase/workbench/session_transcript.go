package workbench

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/composer"
	"github.com/mira-lake/mila-ui/ui/diffviewer"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/markdown"
	"github.com/mira-lake/mila-ui/ui/messagenav"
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

// sessionTranscriptState owns retained interactive state for the default B1
// session conversation: tool call disclosures, Markdown readers, TurnChanges
// card, interactive Q&A decision card, and user-submitted follow-up messages.
type sessionTranscriptState struct {
	initialized bool

	// Turn 1: collapsed tool group + 3 child tool calls + Markdown reply + TurnChanges.
	t1Group   card.ToolGroupState
	t1Rows    [3]bool
	t1Prose   markdown.State
	t1Changes diffviewer.TurnChangesState

	// Turn 2: interactive Q&A card + standalone tool call + Markdown wrap-up.
	qaOpen      bool
	qaChoice    string
	qaConfirmed bool
	t2SyncOpen  bool
	t2Prose     markdown.State

	// Live user messages submitted via the session composer.
	nextMsgID int
	extraMsgs []sessionExtraMessage

	// Anchors for MessageNavigation-02 turn & chapter jumping.
	anchors map[string]*ui.Handle
}

func (t *sessionTranscriptState) bindAnchor(el ui.Element, id string) {
	if t == nil || id == "" {
		return
	}
	if t.anchors == nil {
		t.anchors = make(map[string]*ui.Handle)
	}
	h, ok := t.anchors[id]
	if !ok || h == nil {
		h = new(ui.Handle)
		t.anchors[id] = h
	}
	el.Bind(h)
}

func (t *sessionTranscriptState) scrollToAnchor(c *ui.Context, id string) bool {
	if t == nil || t.anchors == nil || id == "" {
		return false
	}
	h, ok := t.anchors[id]
	if !ok || h == nil {
		return false
	}
	if el := c.Resolve(*h); el.Valid() {
		el.ScrollIntoView()
		return true
	}
	return false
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
	if t.initialized {
		return
	}
	t.initialized = true
	t.qaOpen = true
	t.qaChoice = "three-cards"
	t.qaConfirmed = false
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
	t.nextMsgID++
	t.extraMsgs = append(t.extraMsgs, sessionExtraMessage{
		id:          t.nextMsgID,
		text:        text,
		attachments: atts,
	})
	return true
}

func (t *sessionTranscriptState) close() {
	t.t1Group.Close()
	for _, h := range t.anchors {
		if h != nil {
			h.CancelFocus()
		}
	}
	clear(t.anchors)
	t.anchors = nil
}

type sessionTranscriptActions struct {
	OnOpenChanges func(path string)
	OnOpenFile    func(path string)
	OnApplyB2Mode func(showPlan bool)
}

func renderSessionTranscript(
	c *ui.Context,
	t *sessionTranscriptState,
	locale string,
	reduced bool,
	act sessionTranscriptActions,
) {
	tok := theme.TokensOf(c)
	captionSize := tok.Typography.Caption
	labelSize := tok.Typography.Label
	primaryInk := tok.Text.Primary
	mutedInk := tok.Text.Muted
	monoFont := tok.Typography.MonoFont

	ui.Column(c.Key("session-transcript")).FillWidth().MinWidth(0).Gap(theme.SpaceSection).Children(func() {
		// ---- Turn 1: User request -> ToolGroup (3 calls) -> Markdown reply -> TurnChanges ----
		turn1 := ui.Column(c.Key("turn-1")).FillWidth().MinWidth(0).Gap(theme.SpaceControl)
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
			c.Key("turn-1-user")
			speechbubble.Bubble(c, speechbubble.Options{
				Text:       user1Text,
				Alignment:  speechbubble.End,
				Metadata:   "17:12",
				InlineTags: tags1,
				OnInlineTagClick: func(tag speechbubble.InlineTag) {
					if act.OnOpenFile != nil && tag.Detail != "" {
						act.OnOpenFile(tag.Detail)
					}
				},
			})

			// Collapsed ToolGroup (FollowingText: true folds cleanly until clicked open).
			const toolNameW float32 = 68
			c.Key("turn-1-tools")
			t1Tools := card.ToolGroup(c, &t.t1Group, card.ToolGroupOptions{
				Style:         card.ToolGroupContained,
				FollowingText: true,
				Reading:       t.t1Rows[0] || t.t1Rows[1] || t.t1Rows[2],
				Header: card.ToolCallOptions{
					Name:         wbText(locale, "执行", "Tools"),
					Summary:      wbText(locale, "3 次工具调用 · 读取、编辑与回归测试", "3 tool calls · read, edit, and tests"),
					Status:       wbText(locale, "已完成", "Done"),
					Elapsed:      "2.4s",
					NameWidth:    toolNameW,
					Icon:         icons.Layers(),
					IconTone:     card.ToolIconInspect,
					Succeeded:    true,
					ReduceMotion: reduced,
				},
				Rows: func() {
					c.Key("t1-call-read")
					card.ToolCall(c, &t.t1Rows[0], card.ToolCallOptions{
						Name:         wbText(locale, "读取", "Read"),
						Summary:      "internal/showcase/workbench/rail.go",
						Status:       wbText(locale, "已完成", "Done"),
						Elapsed:      "0.2s",
						NameWidth:    toolNameW,
						Icon:         icons.FileText(),
						IconTone:     card.ToolIconInspect,
						Succeeded:    true,
						ReduceMotion: reduced,
						Detail: func() {
							ui.Text(c, "shellRailWidth = 44 · shellHeaderHeight = 36 · shellFooterHeight = 36").
								Font(monoFont).FontSize(captionSize).TextColor(mutedInk).Selectable()
						},
					})

					c.Key("t1-call-edit")
					card.ToolCall(c, &t.t1Rows[1], card.ToolCallOptions{
						Name:         wbText(locale, "编辑", "Edit"),
						Summary:      "internal/showcase/workbench/session_view.go",
						Status:       wbText(locale, "已完成", "Done"),
						Elapsed:      "0.6s",
						NameWidth:    toolNameW,
						Icon:         icons.FilePen(),
						IconTone:     card.ToolIconMutate,
						DiffStats:    &card.ToolCallDiffStats{Added: 86, Deleted: 14},
						Succeeded:    true,
						ReduceMotion: reduced,
						Detail: func() {
							ui.Text(c, wbText(locale,
								"接通主对话区与无边框右侧伴随列；画布窄于 740 DIP 时自动切换为右对齐悬浮浮层。",
								"Wired the main conversation column with a borderless companion lane; switches to a right-aligned overlay below 740 DIP.")).
								FontSize(captionSize).TextColor(mutedInk).Selectable()
						},
					})

					c.Key("t1-call-shell")
					card.ToolCall(c, &t.t1Rows[2], card.ToolCallOptions{
						Name:         wbText(locale, "终端", "Shell"),
						Summary:      "go test ./internal/showcase/workbench/...",
						Status:       wbText(locale, "通过", "Passed"),
						Elapsed:      "1.6s",
						NameWidth:    toolNameW,
						Icon:         icons.Terminal(),
						IconTone:     card.ToolIconExecute,
						Succeeded:    true,
						ReduceMotion: reduced,
						Detail: func() {
							ui.Text(c, "ok  github.com/mira-lake/mila-ui/internal/showcase/workbench  1.58s").
								Font(monoFont).FontSize(captionSize).TextColor(mutedInk).Selectable()
						},
					})
				},
			})
			t.bindAnchor(t1Tools, "turn-1-tools")

			// Assistant prose via genuine MarkdownReader (unframed directly on canvas).
			prose1 := wbText(locale,
				"多栏壳层对齐与双态辅助面板已接通：\n\n"+
					"- **顶底对齐**：导航轨、侧栏、对话区与检查器顶栏统一为 `36 DIP`，左翼底栏对齐 `36 DIP`。\n"+
					"- **空间优先级**：检查器可自由拉宽、主对话区保底 `320 DIP`、辅助面板宽裕时伴随停靠，窄态点击右上角图标改以 `296 DIP` 浮层打开。\n\n"+
					"```go\n"+
					"canDock := availW >= 740 && !disabled\n"+
					"docked := canDock && !prefs.UserClosed\n"+
					"```",
				"Multi-pane chrome alignment and dual-mode companion layout are wired:\n\n"+
					"- **Chrome alignment**: Navigation rail, sidebar, conversation, and inspector headers share `36 DIP`, matching the `36 DIP` sidebar footer.\n"+
					"- **Layout priority**: Inspector resizes freely, the main column keeps at least `320 DIP`, and the companion lane yields cleanly into a `296 DIP` overlay when narrow.\n\n"+
					"```go\n"+
					"canDock := availW >= 740 && !disabled\n"+
					"docked := canDock && !prefs.UserClosed\n"+
					"```")
			c.Key("turn-1-assistant")
			speechbubble.Bubble(c, speechbubble.Options{
				Alignment:    speechbubble.Start,
				Unframed:     true,
				FullWidth:    true,
				PreviewLines: -1,
				Content: func() {
					c.Key("turn-1-md")
					markdown.MarkdownReader(c, &t.t1Prose, prose1, markdown.MarkdownReaderOptions{
						HideHeader:   true,
						CopyCode:     true,
						ReduceMotion: reduced,
					})
				},
			})

			// Compact TurnChanges summary bar (starts collapsed, opens on click).
			c.Key("turn-1-changes")
			t1Changes := diffviewer.TurnChanges(c, &t.t1Changes, []diffviewer.FileChange{
				{ID: "tc-review-view", Path: "internal/review/view.go", Kind: diffviewer.FileModified, Stats: diffviewer.DiffStatsOptions{Added: 88, Deleted: 20, Status: diffviewer.StatsComplete}},
				{ID: "tc-review-store", Path: "internal/review/state/store.go", Kind: diffviewer.FileModified, Stats: diffviewer.DiffStatsOptions{Added: 46, Deleted: 8, Status: diffviewer.StatsComplete}},
				{ID: "tc-review-doc", Path: "docs/review.md", Kind: diffviewer.FileModified, Stats: diffviewer.DiffStatsOptions{Added: 18, Deleted: 4, Status: diffviewer.StatsComplete}},
			}, diffviewer.TurnChangesOptions{
				ReduceMotion: reduced,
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
			})
			t.bindAnchor(t1Changes, "turn-1-changes")
		})

		// ---- Turn 2: Follow-up -> Interactive Q&A Card ("一问一答") -> Standalone ToolCall -> Concise answer ----
		turn2 := ui.Column(c.Key("turn-2")).FillWidth().MinWidth(0).Gap(theme.SpaceControl)
		t.bindAnchor(turn2, "turn-2")
		turn2.Children(func() {
			c.Key("turn-2-user")
			speechbubble.Bubble(c, speechbubble.Options{
				Text: wbText(locale,
					"输入框上方接上 WorkingBar 之后，右侧辅助面板还要默认展开执行计划吗？直接点 WorkingBar 上的 Todo 按钮更顺手。",
					"With WorkingBar wired above the composer, should the companion panel still show Execution plan by default when the quick Todo button is right there?"),
				Alignment: speechbubble.End,
				Metadata:  "17:28",
			})

			// Interactive Q&A card built strictly from public card.ToolCall + radiocard.RadioCards + button.Button.
			qaSummary := wbText(locale, "辅助面板默认卡片配置", "Default companion cards & Execution plan")
			qaStatus := wbText(locale, "待确认", "Needs answer")
			if t.qaConfirmed {
				qaStatus = wbText(locale, "已确认", "Answered")
				if t.qaChoice == "four-cards" {
					qaSummary = wbText(locale, "已选：保留 4 张卡，执行计划默认折叠", "Selected: Keep all 4 cards, Execution plan folded")
				} else {
					qaSummary = wbText(locale, "已选：默认显示 3 张卡（环境 / 上下文 / 协作）", "Selected: Default to 3 cards (Env / Context / Collaboration)")
				}
			}
			c.Key("turn-2-qa")
			qaCard := card.ToolCall(c, &t.qaOpen, card.ToolCallOptions{
				Name:          wbText(locale, "提问", "Question"),
				Summary:       qaSummary,
				Status:        qaStatus,
				NameWidth:     68,
				Icon:          icons.MessageCircleQuestionMark(),
				IconTone:      card.ToolIconSand,
				SoftAttention: !t.qaConfirmed,
				Succeeded:     t.qaConfirmed,
				ReduceMotion:  reduced,
				Detail: func() {
					ui.Column(c.Key("qa-body")).FillWidth().MinWidth(0).Gap(theme.SpaceTight).Children(func() {
						ui.Text(c, wbText(locale,
							"WorkingBar 右侧已经自带 Todo 快捷按钮，右侧辅助面板默认展示哪一组卡片更合适？",
							"WorkingBar already includes a quick Todo trigger. Which default card set should the companion panel show?")).
							FontSize(labelSize).FontWeight(500).TextColor(primaryInk)

						c.Key("qa-options")
						radiocard.RadioCards(c, &t.qaChoice, []radiocard.RadioCardOption{
							{
								ID:          "three-cards",
								Label:       wbText(locale, "默认 3 张卡（执行环境 / 上下文 / 协作）", "Default 3 cards (Environment / Context / Collaboration)"),
								Description: wbText(locale, "执行计划留在右键配置里按需开启，减少与 WorkingBar 重复。", "Keep Execution plan optional in right-click settings to avoid duplicating WorkingBar."),
								Meta:        wbText(locale, "推荐", "Recommended"),
							},
							{
								ID:          "four-cards",
								Label:       wbText(locale, "保留全部 4 张卡，执行计划默认折起", "Keep all 4 cards with Execution plan folded"),
								Description: wbText(locale, "在右侧始终露出单行进度摘要，点击即可展开完整清单。", "Always show a single-line plan summary in the companion pane that expands on click."),
							},
						}, radiocard.RadioCardsOptions{
							Label:        wbText(locale, "辅助面板默认卡片配置", "Companion default cards"),
							Layout:       radiocard.RadioCardsList,
							Compact:      true,
							ReduceMotion: reduced,
							OnChange: func(_ string) {
								t.qaConfirmed = false
							},
						})

						ui.Row(c.Key("qa-actions")).FillWidth().AlignItems(ui.Center).Justify(ui.End).Gap(theme.SpaceTight).Children(func() {
							confirmLabel := wbText(locale, "应用并确认", "Apply & confirm")
							if t.qaConfirmed {
								confirmLabel = wbText(locale, "已应用", "Applied")
							}
							c.Key("qa-confirm-btn")
							button.Button(c, confirmLabel, button.Options{
								Style: button.Style{
									Variant:      button.Primary,
									Size:         button.Small,
									Disabled:     t.qaConfirmed,
									ReduceMotion: reduced,
								},
							}).OnClick(func() {
								t.qaConfirmed = true
								if act.OnApplyB2Mode != nil {
									act.OnApplyB2Mode(t.qaChoice == "four-cards")
								}
							})
						})
					})
				},
			})
			t.bindAnchor(qaCard, "turn-2-qa")

			// Standalone settled ToolCall showing config sync.
			c.Key("turn-2-sync")
			card.ToolCall(c, &t.t2SyncOpen, card.ToolCallOptions{
				Name:         wbText(locale, "配置", "Config"),
				Summary:      wbText(locale, "WorkingBar 顶部挂件 · 辅助面板默认 3 卡与拖拽排序", "WorkingBar TopTray · Companion 3-card defaults & drag reorder"),
				Status:       wbText(locale, "已完成", "Done"),
				Elapsed:      "0.3s",
				NameWidth:    68,
				Icon:         icons.SlidersHorizontal(),
				IconTone:     card.ToolIconIndigo,
				Succeeded:    true,
				ReduceMotion: reduced,
				Detail: func() {
					ui.Text(c, "TopTray: WorkingBar(Docked) + TodoPopover + GoalPopover + TaskMonitor\nCompanion order: [env, context, collab, plan] · default visible: 3").
						Font(monoFont).FontSize(captionSize).TextColor(mutedInk).Selectable()
				},
			})

			// Concise final Markdown answer.
			prose2 := wbText(locale,
				"配置已生效：输入框上方常驻 **Docked WorkingBar**（静默态继续保留读数与快捷挂件），右侧辅助面板默认展示 **执行环境 / 上下文 / 协作** 三张卡，右键右上角图标可随时拖拽重排或开启执行计划。",
				"Configuration updated: the **Docked WorkingBar** stays visible in its quiet settled face above the composer with quick Todo/Goal/Task triggers, while the companion panel defaults to **Environment / Context / Collaboration** and lets you toggle or reorder all four cards from the top-right context popover.")
			c.Key("turn-2-assistant")
			speechbubble.Bubble(c, speechbubble.Options{
				Alignment:    speechbubble.Start,
				Unframed:     true,
				FullWidth:    true,
				PreviewLines: -1,
				Content: func() {
					c.Key("turn-2-md")
					markdown.MarkdownReader(c, &t.t2Prose, prose2, markdown.MarkdownReaderOptions{
						HideHeader:   true,
						CopyCode:     true,
						ReduceMotion: reduced,
					})
				},
			})
		})

		// ---- Live user-submitted follow-up messages ----
		for _, msg := range t.extraMsgs {
			m := msg
			anchorID := fmt.Sprintf("extra-user-%d", m.id)
			c.Key(anchorID)
			var attFn func()
			if len(m.attachments) > 0 {
				atts := m.attachments
				attFn = func() {
					ui.Column(c.Key("extra-atts")).FillWidth().MinWidth(0).Gap(theme.SpaceMicro).Children(func() {
						for idx, a := range atts {
							c.Key(fmt.Sprintf("att-%d", idx))
							speechbubble.Attachment(c, speechbubble.AttachmentOptions{
								Name:     a.name,
								Metadata: a.metadata,
							})
						}
					})
				}
			}
			bubbleEl := speechbubble.Bubble(c, speechbubble.Options{
				Text:            m.text,
				Alignment:       speechbubble.End,
				Metadata:        wbText(locale, "刚刚", "Just now"),
				Attachments:     attFn,
				AttachmentCount: len(m.attachments),
			})
			t.bindAnchor(bubbleEl, anchorID)
		}
	})
}
