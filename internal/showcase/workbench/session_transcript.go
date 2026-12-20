package workbench

import (
	"fmt"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/button"
	"github.com/mira-lake/mila-ui/ui/card"
	"github.com/mira-lake/mila-ui/ui/diffviewer"
	"github.com/mira-lake/mila-ui/ui/icons"
	"github.com/mira-lake/mila-ui/ui/markdown"
	"github.com/mira-lake/mila-ui/ui/prop"
	"github.com/mira-lake/mila-ui/ui/radiocard"
	"github.com/mira-lake/mila-ui/ui/speechbubble"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/threadpanel"
)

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

	// Saved and locally submitted messages share stable row positions.
	fresh        bool
	retired      bool
	messageCount *ui.Signal[int]
	saved        savedHistory
	extraMsgs    []sessionSubmission
	pages        []sessionPage
	paging       *pagingDemo
	expanded     map[int]bool

	// Keep the ordinal keys across mounts, but only bind visible anchors.
	keys          []uint64
	anchors       map[string]ui.Element
	pendingAnchor string
}

// A message keeps its index for the lifetime of this append-only session.
// The two optional example turns precede the live rows.
func (t *sessionTranscriptState) rows() []uint64 {
	if t.retired {
		return nil
	}
	count := t.messageCount.Get()
	if !t.fresh {
		count += 2
	}
	return t.ordinals(count)
}

func (t *sessionTranscriptState) rowIndex(key uint64) int {
	if t.fresh {
		return int(key) - 1
	}
	return int(key) - 3
}

func (t *sessionTranscriptState) ensureInitialized() {
	if t.messageCount != nil {
		return
	}
	t.messageCount = ui.NewSignal(t.count())
	for i := range t.t1Rows {
		t.t1Rows[i] = ui.NewSignal(false)
	}
	t.t2SyncOpen = ui.NewSignal(false)
	t.qaOpen = ui.NewSignal(true)
	t.qaChoice = ui.NewSignal("three-cards")
	t.qaConfirmed = ui.NewSignal(false)
}

func (t *sessionTranscriptState) close() {
	t.retired = true
	t.t1Group.Dismiss()
	t.t1Prose.Reset()
	t.t2Prose.Reset()
	t.keys = nil
	t.anchors = nil
	t.pendingAnchor = ""
	t.extraMsgs = nil
	t.saved = savedHistory{}
	t.pages = nil
	t.paging = nil
	t.expanded = nil
	if t.messageCount != nil {
		t.messageCount.Set(0)
	}
}

type sessionTranscriptActions struct {
	OnOpenChanges func(path string)
	OnOpenFile    func(path string)
	OnApplyB2Mode func(showPlan bool)
}

func renderSessionRow(t *sessionTranscriptState, i int, locale string, reduced bool, act sessionTranscriptActions) {
	// The list can finish placing a previous frame after permanent removal.
	if t.retired {
		return
	}
	switch i {
	case -2:
		renderSampleReview(t, locale, reduced, act)
	case -1:
		renderSampleQuestion(t, locale, reduced, act)
	default:
		ui.Column().Style(s.Width(s.Fill), s.MinWidth(0), s.Gap(theme.SpaceSection)).Children(func() {
			m := t.message(i)
			anchorID := m.anchorID()
			var attFn func()
			if len(m.attachments) > 0 {
				atts := m.attachments
				attFn = func() {
					// A short body cannot determine the width of a file's name and details.
					ui.Column().Key("extra-atts").Style(s.Width(300), s.MaxWidth(s.Percent(100)), s.MinWidth(0), s.Gap(theme.SpaceMicro)).Children(func() {
						for idx, a := range atts {
							speechbubble.Attachment(speechbubble.AttachmentOptions{
								Name:     prop.Str(a.name),
								Metadata: prop.Str(a.detail(locale)),
							}).Key(fmt.Sprintf("att-%d", idx))
						}
					})
				}
			}
			bubbleEl := speechbubble.Bubble(speechbubble.Options{
				Text:            prop.Str(m.text),
				Alignment:       speechbubble.End,
				Metadata:        prop.Str(m.timestamp(locale)),
				Attachments:     attFn,
				Expanded:        t.expansion(m.id),
				AttachmentCount: len(m.attachments),
			})
			t.bindAnchor(bubbleEl.Key(anchorID), anchorID)
			if r := m.reply; r != nil {
				wbWithReduced(reduced, func() {
					// The reply owns its text and measurements across mounts.
					threadpanel.SessionReply(nil, r.source, threadpanel.SessionReplyOptions{
						Streaming: r.streaming.Get,
						Flow:      &r.layout,
						Metadata: func() string {
							if r.stopped.Get() {
								return wbText(locale, "模拟回复 · 已停止", "Simulated reply · Stopped")
							}
							return wbText(locale, "模拟回复", "Simulated reply")
						},
					}).Key(fmt.Sprintf("reply-%d", m.id))
				}, s.Width(s.Fill), s.MinWidth(0))
			}
		})
	}
}

func renderSampleReview(t *sessionTranscriptState, locale string, reduced bool, act sessionTranscriptActions) {
	mutedCaption := wbStyle(wbRecipeMutedCaption)
	mono := wbStyle(wbRecipeMonoFont)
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
								Style(mono, mutedCaption).Selectable()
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
								"接通主对话区与无边框右侧伴随列；画布窄于 880\u00a0DIP 时自动切换为右对齐悬浮浮层。",
								"Wired the main conversation column with a borderless companion lane; switches to a right-aligned overlay below 880\u00a0DIP.")).
								Style(mutedCaption).Selectable()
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
								Style(mono, mutedCaption).Selectable()
						},
					}).Key("t1-call-shell")
				},
			}).Key("turn-1-tools")
			t.bindAnchor(t1Tools, "turn-1-tools")
		}, s.Width(s.Fill), s.MinWidth(0))

		// Assistant prose via genuine MarkdownReader (unframed directly on canvas).
		prose1 := wbText(locale,
			"多栏壳层对齐与双态辅助面板已接通：\n\n"+
				"- **顶底对齐**：导航轨、侧栏、对话区与检查器顶栏统一为 `36\u00a0DIP`，左翼底栏对齐 `36\u00a0DIP`。\n"+
				"- **空间优先级**：检查器可自由拉宽、主对话区保底 `320\u00a0DIP`、辅助面板宽裕时伴随停靠，窄态点击右上角图标改以 `296\u00a0DIP` 浮层打开。\n\n"+
				"```go\n"+
				"canDock := availW >= 880 && !disabled\n"+
				"docked := canDock && !prefs.UserClosed\n"+
				"```",
			"Multi-pane chrome alignment and dual-mode companion layout are wired:\n\n"+
				"- **Chrome alignment**: Navigation rail, sidebar, conversation, and inspector headers share `36\u00a0DIP`, matching the `36\u00a0DIP` sidebar footer.\n"+
				"- **Layout priority**: Inspector resizes freely, the main column keeps at least `320\u00a0DIP`, and the companion lane yields cleanly into a `296\u00a0DIP` overlay when narrow.\n\n"+
				"```go\n"+
				"canDock := availW >= 880 && !disabled\n"+
				"docked := canDock && !prefs.UserClosed\n"+
				"```")
		wbWithReduced(reduced, func() {
			threadpanel.SessionReply(&t.t1Prose, prose1, threadpanel.SessionReplyOptions{}).Key("turn-1-assistant")
		}, s.Width(s.Fill), s.MinWidth(0))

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

}
func renderSampleQuestion(t *sessionTranscriptState, locale string, reduced bool, act sessionTranscriptActions) {
	mutedCaption := wbStyle(wbRecipeMutedCaption)
	mono := wbStyle(wbRecipeMonoFont)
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
							Style(wbStyle(wbRecipePrimaryLabel), s.FontWeight(500))

						wbWithReduced(reduced, func() {
							radiocard.RadioCards(t.qaChoice, []radiocard.Option{
								{
									ID:          "three-cards",
									Label:       wbText(locale, "默认 3 张卡（执行环境 / 上下文 / 协作）", "Default 3 cards (Environment / Context / Collaboration)"),
									Description: wbText(locale, "执行计划留在面板设置里按需开启，减少与 WorkingBar 重复。", "Keep Execution plan optional in panel settings to avoid duplicating WorkingBar."),
									Meta:        wbText(locale, "推荐", "Top pick"),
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
						Style(mono, mutedCaption).Selectable()
				},
			}).Key("turn-2-sync")
		}, s.Width(s.Fill), s.MinWidth(0))

		// Concise final Markdown answer.
		prose2 := wbText(locale,
			"配置已生效：输入框上方常驻 **Docked WorkingBar**（静默态继续保留读数与快捷挂件），右侧辅助面板默认展示 **执行环境 / 上下文 / 协作** 三张卡，右键右上角图标可随时拖拽重排或开启执行计划。",
			"Configuration updated: the **Docked WorkingBar** stays visible in its quiet settled face above the composer with quick Todo/Goal/Task triggers, while the companion panel defaults to **Environment / Context / Collaboration** and lets you toggle or reorder all four cards from the top-right context popover.")
		wbWithReduced(reduced, func() {
			threadpanel.SessionReply(&t.t2Prose, prose2, threadpanel.SessionReplyOptions{}).Key("turn-2-assistant")
		}, s.Width(s.Fill), s.MinWidth(0))
	})

}
