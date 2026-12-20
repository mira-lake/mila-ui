package workbench

import (
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/messagenav"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/threadpanel"
)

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

func (t *sessionTranscriptState) scrollToAnchor(id string, canvas *threadpanel.SessionCanvasState) bool {
	if t.retired {
		return false
	}
	t.pendingAnchor = ""
	if suffix, ok := strings.CutPrefix(id, "extra-user-"); ok {
		n, err := strconv.Atoi(suffix)
		if err != nil || n < 1 || n > t.count() {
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

// The directory can be hidden on narrow canvases. Keep its selection in
// the session so other navigation controls can use the same anchors.
func (state *sessionViewState) selectAnchor(id string) {
	state.activeID.Set(id)
	state.landing = outlineLanding{id: id, count: state.transcript.count()}
	// A jump within the existing viewport may need no new row mounts.
	t := &state.transcript
	if t.paging != nil && t.anchors[id].Valid() && strings.HasPrefix(id, "extra-user-") {
		t.paging.reuse()
	}
}

func (state *sessionViewState) navigate(id string) {
	if state.transcript.scrollToAnchor(id, &state.canvas) {
		state.selectAnchor(id)
	}
}

func (state *sessionViewState) showLatest(id string) {
	if id != "" {
		state.selectAnchor(id)
		state.transcript.pendingAnchor = ""
		state.canvas.FollowLatest()
	}
}

// A chapter can land in the middle of the track and a turn near the end
// may not reach the top. Keep that exact choice until the reader moves.
type outlineLanding struct {
	id     string
	count  int
	top    float32
	placed bool
}

func (l *outlineLanding) holds(t *sessionTranscriptState, track ui.Rect, atEnd bool) bool {
	if l.id == "" {
		return false
	}
	// On a short transcript a new turn can arrive at the end without
	// moving the previously selected prompt.
	if atEnd && l.count != t.count() {
		l.id = ""
		return false
	}
	b := t.anchors[l.id].Bounds()
	top := b.Y - track.Y
	if !b.Empty() && top < track.H && top+b.H > 0 {
		if !l.placed {
			l.placed, l.top = true, top
		}
		if top >= l.top-0.5 && top <= l.top+0.5 {
			return true
		}
	}
	l.id = ""
	return false
}

// A prompt stays current through its reply, even when the prompt itself
// has scrolled above the track. Only mounted rows contribute anchors.
func (t *sessionTranscriptState) readingAnchor(track ui.Rect) string {
	line := track.Y + min(track.H/2, threadpanel.CompanionDefaultStackTop+theme.SpaceSection)
	var id, first string
	var top float32
	firstY := track.Y + track.H
	for key, anchor := range t.anchors {
		b := anchor.Bounds()
		if b.Empty() {
			continue
		}
		if b.Y <= line {
			if id == "" || b.Y > top {
				top, id = b.Y, key
			}
		} else if b.Y < firstY {
			firstY, first = b.Y, key
		}
	}
	// On a short track the top padding can reach past the reading line.
	if id == "" {
		return first
	}
	return id
}

const maxOutlineHeight float32 = 360

func outlineHeight(height float32) float32 {
	// Keep room for the directory button even on short tracks.
	return max(0, min(40+height*0.4, height-64, maxOutlineHeight))
}

// Track navigation for the lifetime of the canvas, including when a narrow
// window hides the rail. Only the returned slot mounts the navigator.
func (state *sessionViewState) outlineRail(locale string, reduced bool) func() {
	t := &state.transcript
	index := ui.NewMemo(func() *sessionOutline {
		t.messageCount.Get()
		return t.outlineIndex(locale)
	})
	turnCount := func() int { return state.working.turn.Get().round }
	latest := ui.NewMemo(func() string { return index.Get().lastID() })
	height := ui.NewSignal(maxOutlineHeight)
	owner := state.mounted
	ui.AfterFrame(func() {
		if t.retired || state.mounted != owner {
			return
		}
		track := state.canvas.ScrollBounds()
		height.Set(outlineHeight(track.H))
		if track.Empty() {
			return
		}
		// An unmounted chapter gets one layout to reveal its parent row.
		// A newer scroll may have replaced that request before it landed.
		if id := t.pendingAnchor; id != "" {
			t.pendingAnchor = ""
			if el := t.anchors[id]; el.Valid() {
				el.ScrollIntoView(ui.ScrollIntoViewOptions{Align: s.Center})
				return
			}
		}
		atEnd := state.canvas.AtEnd()
		if state.landing.holds(t, track, atEnd) {
			return
		}
		if atEnd {
			state.activeID.Set(latest.Peek())
		} else if id := t.readingAnchor(track); id != "" {
			state.activeID.Set(id)
		}
	})
	render := func() {
		messagenav.IndexedNavigator(&state.msgNav, func(q messagenav.IndexQuery) messagenav.EntryIndex {
			return index.Get().project(q)
		}, messagenav.NavigatorOptions{
			Options: messagenav.Options{
				Label: wbProp(locale, "对话目录", "Conversation outline"),
				ActiveID: func() string {
					if id := state.activeID.Get(); id != "" {
						return id
					}
					return latest.Get()
				},
				Height:          maxOutlineHeight,
				AvailableHeight: height.Get,
				OnNavigate:      state.navigate,
			},
			Prefs:      state.msgNavPrefs,
			TotalTurns: turnCount,
			SavedTurns: turnCount,
			OnLatest:   func() { state.showLatest(latest.Peek()) },
		}).Key("session-msg-nav")
	}
	return func() { wbWithReduced(reduced, render) }
}
