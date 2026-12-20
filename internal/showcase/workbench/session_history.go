package workbench

import (
	"fmt"

	"github.com/mira-lake/mila-ui/ui/dropzone"
	"github.com/mira-lake/mila-ui/ui/icons/brands"
	"github.com/mira-lake/mila-ui/x/session"
	"github.com/mira-lake/mila-ui/x/sidebar"
	"github.com/mira-lake/mila-ui/x/working"
)

const (
	longSessionID    = "wb-sess-history"
	reportSessionID  = "wb-sess-report"
	pagingSessionID  = "wb-sess-paging"
	longSessionTurns = 10000
)

func longSessionTitle(locale string) string {
	return wbText(locale, "万轮会话 · 项目检查", "Project checks · 10,000 turns")
}

// OpenLongSession opens a numbered example in the regular workspace. Defer
// creation until the first mount supplies the locale and the project tree.
func (s *State) OpenLongSession() {
	s.openExampleSession(longSessionID)
}

// OpenReportSession opens a long history ending in one large Markdown report.
func (s *State) OpenReportSession() {
	s.openExampleSession(reportSessionID)
}

// OpenPagingSession opens the long example with its page cache visible.
func (s *State) OpenPagingSession() {
	s.openExampleSession(pagingSessionID)
}

func (s *State) openExampleSession(id string) {
	if s.closed || s.nav.archived[id] {
		return
	}
	if !s.nav.initialized {
		s.pendingExample = id
		return
	}
	s.selectExampleSession(id)
	s.workspaceChanged()
}

func (s *State) selectExampleSession(id string) {
	if s.isLiveSession(id) {
		s.nav.selectID(id)
		s.nav.markSessionRead(id)
		s.nav.reveal(id)
	} else {
		locale := s.nav.locale
		title := longSessionTitle(locale)
		switch id {
		case reportSessionID:
			title = reportSessionTitle(locale)
		case pagingSessionID:
			title = pagingSessionTitle(locale)
		}
		sess := sidebar.WorkspaceSession{
			ID: id, Title: title,
			ProviderIcon: brands.OpenAI(), Runtime: session.RuntimeAgent,
			Status: sidebar.SessionStatus{Tone: session.Idle},
		}
		if !s.nav.insertLaunchedSession("wb-proj-ui", "wb-wt-ui-main", sess, true) {
			return
		}
		view := &s.ensureSessionBucket(sess).anchor.sessionView
		view.transcript.saved = savedHistory{locale: locale, count: longSessionTurns - 2}
		switch id {
		case reportSessionID:
			view.transcript.saved.report = configurationReport(locale)
		case pagingSessionID:
			view.transcript.paging = newPagingDemo()
		}
		view.canvas.FollowLatest()
	}
	s.activeRailID = railIDWorkspace
	s.showNavSelection()
}

// savedHistory is a random-access example source. The two interactive turns
// come first. A prompt can be searched without opening its attachments or reply.
type savedHistory struct {
	locale string
	count  int
	report string
}

type savedPrompt int

const (
	configurationPrompt savedPrompt = iota
	detailedPrompt
	readingPrompt
	stoppingPrompt
	streamingPrompt
	reportPrompt
	savedPromptCount
)

func (h savedHistory) template(i int) savedPrompt {
	round := i + 3
	switch {
	case i == h.count-1 && h.report != "":
		return reportPrompt
	case round%64 == 0:
		return detailedPrompt
	case round%4 == 0:
		return configurationPrompt
	case round%3 == 0:
		return readingPrompt
	case round%3 == 2:
		return stoppingPrompt
	default:
		return streamingPrompt
	}
}

func (k savedPrompt) text(locale string) string {
	switch k {
	case reportPrompt:
		return wbText(locale,
			"汇总各个配置文件的边界检查，列出样例、预期结果和复测方法。",
			"Show the boundary checks for each configuration file, with examples, expected results and steps to reproduce.")
	case configurationPrompt:
		return wbText(locale, "检查这个配置文件的边界条件。", "Check this configuration file for edge cases.")
	case detailedPrompt:
		return configurationPrompt.text(locale) + wbText(locale,
			"\n请逐项列出预期结果。\n1. 空文件\n2. 只有空白\n3. 缺少必填项\n4. 多余字段\n5. 重复的键\n6. 无效的编码\n附上最小的回归测试。",
			"\nList the expected outcome for each input.\n1. Empty file\n2. Whitespace only\n3. Required field missing\n4. Extra fields\n5. Duplicate keys\n6. Invalid encoding\nInclude a minimal regression test.")
	case readingPrompt:
		return wbText(locale, "回复还在继续，怎样保留阅读位置？", "How do we keep the reading position as the reply grows?")
	case stoppingPrompt:
		return wbText(locale, "给停止回复写个回归测试。", "Write a regression test for stopping a reply.")
	default:
		return wbText(locale, "演示一下分段输出和排队。", "Show how streaming and queuing work.")
	}
}

func historyTimestamp(i int) string {
	minutes := 17*60 + 29 + i
	return fmt.Sprintf("%02d:%02d", minutes/60%24, minutes%60)
}

func (h savedHistory) header(i int) sessionExtraMessage {
	return sessionExtraMessage{
		id: i + 1, round: i + 3,
		text:   fmt.Sprintf("#%d · %s", i+3, h.template(i).text(h.locale)),
		sentAt: historyTimestamp(i),
	}
}

func (h savedHistory) read(i int) sessionRow {
	m := h.header(i)
	if h.template(i) == reportPrompt {
		return sessionRow{m, newSessionReply(h.report, working.ExecutionCompleted)}
	}
	if m.round%4 == 0 {
		m.attachments = []sessionExtraAttachment{{name: fmt.Sprintf("config-%d.json", m.round), metadata: dropzone.FormatFileSize(4096)}}
	}
	return sessionRow{m, newSessionReply(sampleReplyText(h.locale, m, m.round), working.ExecutionCompleted)}
}
