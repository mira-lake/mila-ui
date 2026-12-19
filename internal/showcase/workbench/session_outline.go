package workbench

import (
	"slices"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/messagenav"
	"github.com/mira-lake/mila-ui/x/threadpanel"
)

// A delivered prompt never changes. Grow the directory with new messages
// and keep published prefixes intact when the user switches sessions.
type sessionOutline struct {
	locale  string
	indexed int
	entries []messagenav.Entry
}

func (t *sessionTranscriptState) navEntries(locale string) []messagenav.Entry {
	o := &t.outline
	if o.entries == nil || o.locale != locale {
		*o = sessionOutline{locale: locale}
		if !t.fresh {
			o.entries = sampleEntries(locale)
		}
	}
	entries := slices.Grow(o.entries, len(t.extraMsgs)-o.indexed)
	for i := o.indexed; i < len(t.extraMsgs); i++ {
		msg := &t.extraMsgs[i]
		label := msg.text
		if label == "" && len(msg.attachments) > 0 {
			label = msg.attachments[0].name
		}
		entries = append(entries, messagenav.Entry{
			ID:     msg.anchorID(),
			Round:  msg.round,
			Kind:   messagenav.Turn,
			Label:  label,
			Detail: msg.text,
			Meta:   msg.timestamp(locale),
		})
	}
	o.entries, o.indexed = entries, len(t.extraMsgs)
	return entries
}

func (t *sessionTranscriptState) bindAnchor(el ui.Element, id string) {
	if t.anchors == nil {
		t.anchors = make(map[string]ui.Element)
	}
	t.anchors[id] = el
	if t.pendingAnchor == id {
		// A chapter can only reveal its exact location after its turn mounts.
		ui.Current().Post(func() {
			if t.pendingAnchor == id && t.anchors[id] == el && el.Valid() {
				t.pendingAnchor = ""
				el.ScrollIntoView(ui.ScrollIntoViewOptions{Align: s.Center})
			}
		})
	}
	ui.OnCleanup(func() {
		if t.anchors[id] == el {
			delete(t.anchors, id)
		}
	})
}

func (t *sessionTranscriptState) scrollToAnchor(id string, canvas *threadpanel.SessionCanvasState) bool {
	t.pendingAnchor = ""
	if suffix, ok := strings.CutPrefix(id, "extra-user-"); ok {
		n, err := strconv.Atoi(suffix)
		if err != nil || n < 1 || n > len(t.extraMsgs) {
			return false
		}
		if !t.fresh {
			n += 2
		}
		return canvas.ScrollToRow(n - 1)
	}
	if t.fresh {
		return false
	}
	for _, e := range sampleEntries("") {
		if e.ID != id {
			continue
		}
		if e.Kind == messagenav.Chapter {
			if el := t.anchors[id]; el.Valid() {
				el.ScrollIntoView(ui.ScrollIntoViewOptions{Align: s.Center})
				return true
			}
			t.pendingAnchor = id
		}
		if canvas.ScrollToRow(e.Round - 1) {
			return true
		}
		t.pendingAnchor = ""
		return false
	}
	return false
}

func sampleEntries(locale string) []messagenav.Entry {
	return []messagenav.Entry{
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
}

func (state *sessionViewState) renderOutline(locale string, reduced bool) {
	t := &state.transcript
	entries := ui.NewMemo(func() *[]messagenav.Entry {
		t.messageCount.Get()
		return new(t.navEntries(locale))
	})
	turnCount := func() int { return state.working.turn.Get().round }
	if list := *entries.Peek(); state.activeID == "" && len(list) > 0 {
		state.activeID = list[len(list)-1].ID
	}
	active := ui.NewSignal(state.activeID)
	ui.Watch(func() string {
		list := *entries.Get()
		scroll := state.canvas.Scroll
		if len(list) == 0 || scroll == nil || scroll.Y() < scroll.MaxY()-0.5 {
			return ""
		}
		return list[len(list)-1].ID
	}, func(id, _ string) {
		if id != "" {
			state.activeID = id
			active.Set(id)
		}
	})
	navigate := func(id string) {
		if t.scrollToAnchor(id, &state.canvas) {
			state.activeID = id
			active.Set(id)
		}
	}
	wbWithReduced(reduced, func() {
		messagenav.Navigator(&state.msgNav, func() []messagenav.Entry { return *entries.Get() }, messagenav.NavigatorOptions{
			Options: messagenav.Options{
				Label:      wbProp(locale, "对话目录", "Conversation outline"),
				ActiveID:   active.Get,
				Height:     260,
				OnNavigate: navigate,
			},
			Prefs:      state.msgNavPrefs,
			TotalTurns: turnCount,
			SavedTurns: turnCount,
			OnLatest: func() {
				if list := *entries.Peek(); len(list) > 0 {
					state.activeID = list[len(list)-1].ID
					active.Set(state.activeID)
					t.pendingAnchor = ""
					state.canvas.FollowLatest()
				}
			},
		}).Key("session-msg-nav")
	})
}
