package workbench

import (
	"fmt"

	"github.com/mira-lake/mila-ui/ui/dropzone"
	"github.com/mira-lake/mila-ui/ui/icons/brands"
	"github.com/mira-lake/mila-ui/x/session"
	"github.com/mira-lake/mila-ui/x/sidebar"
)

const (
	longSessionID    = "wb-sess-history"
	reportSessionID  = "wb-sess-report"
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
		if id == reportSessionID {
			title = reportSessionTitle(locale)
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
		view.transcript.extraMsgs = longSessionMessages(locale)
		if id == reportSessionID {
			view.transcript.seedReport(locale)
		}
		view.canvas.FollowLatest()
	}
	s.activeRailID = railIDWorkspace
	s.showNavSelection()
}

// The two interactive sample turns precede the saved conversation. Completed
// replies only need their text, without a live script or delivery schedule.
func longSessionMessages(locale string) []sessionExtraMessage {
	msgs := make([]sessionExtraMessage, longSessionTurns-2)
	for i := range msgs {
		round := i + 3
		minutes := 17*60 + 28 + round - 2
		m := &msgs[i]
		m.id, m.round = i+1, round
		m.sentAt = fmt.Sprintf("%02d:%02d", minutes/60%24, minutes%60)
		var prompt string
		switch {
		case round%4 == 0:
			prompt = wbText(locale, "检查这个配置文件的边界条件。", "Check this configuration file for edge cases.")
			m.attachments = []sessionExtraAttachment{{name: fmt.Sprintf("config-%d.json", round), metadata: dropzone.FormatFileSize(4096)}}
			if round%64 == 0 {
				prompt += wbText(locale,
					"\n请逐项列出预期结果。\n1. 空文件\n2. 只有空白\n3. 缺少必填项\n4. 多余字段\n5. 重复的键\n6. 无效的编码\n附上最小的回归测试。",
					"\nList the expected outcome for each input.\n1. Empty file\n2. Whitespace only\n3. Required field missing\n4. Extra fields\n5. Duplicate keys\n6. Invalid encoding\nInclude a minimal regression test.")
			}
		case round%3 == 0:
			prompt = wbText(locale, "回复还在继续，怎样保留阅读位置？", "How do we keep the reading position as the reply grows?")
		case round%3 == 2:
			prompt = wbText(locale, "给停止回复写个回归测试。", "Write a regression test for stopping a reply.")
		default:
			prompt = wbText(locale, "演示一下分段输出和排队。", "Show how streaming and queuing work.")
		}
		m.text = fmt.Sprintf("#%d · %s", round, prompt)
		m.reply = newSessionReply(sampleReplyText(locale, *m, round), false)
	}
	return msgs
}
