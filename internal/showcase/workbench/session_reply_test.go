package workbench

import (
	"slices"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/ui/dropzone"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/composer"
	"github.com/mira-lake/mila-ui/x/session"
	"github.com/mira-lake/mila-ui/x/working"
)

func TestSessionQueuedAttachmentSummaries(t *testing.T) {
	var st sessionViewState
	defer st.close()
	tt, _ := sessionTester(t, &st, nil)
	focusSessionInput(t, tt)
	send := func() {
		t.Helper()
		st.composer.AddDraftAttachment(composer.QueuedAttachment{
			Kind: "file", Name: "notes.md", Subtitle: "draft",
		})
		st.files.AddCandidates([]dropzone.Candidate{{Name: "config.txt", Data: []byte("enabled")}})
		tt.SetClipboard(strings.Repeat("diagnostic line\n", 14))
		tt.Key(ui.Cmd, ui.KeyV)
		tt.Frame()
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
	}
	send()
	send()
	if len(st.transcript.extraMsgs) != 1 || st.composer.OrchestrationMessageCount() != 1 || st.files.Len() != 0 {
		t.Fatal("expected one sent message, one queued message and an empty file selection")
	}
	tt.Advance(10 * time.Second)
	if len(st.transcript.extraMsgs) != 2 || st.composer.OrchestrationMessageCount() != 0 {
		t.Fatal("queued attachments were not dispatched once")
	}
	direct, queued := st.transcript.extraMsgs[0].attachments, st.transcript.extraMsgs[1].attachments
	want := []sessionExtraAttachment{
		{name: "config.txt", metadata: "7 B"},
		{name: "notes.md", metadata: "draft"},
		{name: "diagnostic line", lines: 14},
	}
	if !slices.Equal(direct, want) {
		t.Fatalf("direct summaries = %+v, want %+v", direct, want)
	}
	if !slices.Equal(queued, direct) {
		t.Fatalf("queued summaries = %+v, direct = %+v", queued, direct)
	}
	if !tt.HasText("7 B") || !tt.HasText("14 lines") || queued[2].detail("zh") != "14 行" {
		t.Fatal("missing size or localized line count")
	}
}

func TestSessionAttachmentReferences(t *testing.T) {
	m := messageFromSubmission(composer.SubmitEvent{
		Attachments: []dropzone.ItemSummary{
			{ID: "file", Name: "empty.txt", MIMEType: "text/plain"},
			{ID: "image", Name: "preview.png", Size: 230590},
		},
		References: []composer.Reference{
			{ID: "file", Trigger: composer.TriggerAttachment, Label: "empty.txt"},
			{ID: "file", Trigger: composer.TriggerMention, Label: "mention", Subtitle: "source"},
			{ID: "other", Trigger: composer.TriggerAttachment, Token: "unmatched"},
		},
	})
	want := []sessionExtraAttachment{
		{name: "empty.txt", metadata: "text/plain"},
		{name: "preview.png", metadata: "225 KB"},
		{name: "mention", metadata: "source"},
		{name: "unmatched"},
	}
	if !slices.Equal(m.attachments, want) {
		t.Fatalf("attachments = %+v, want %+v", m.attachments, want)
	}
}

func TestSessionStreamStopAndResume(t *testing.T) {
	var st sessionViewState
	defer st.close()
	tt, _ := sessionTester(t, &st, nil)
	focusSessionInput(t, tt)
	send := func(text string) { tt.Type(text); tt.Key(0, ui.KeyEnter); tt.Frame() }
	send("one")
	first := st.script
	tt.Advance(450 * time.Millisecond)
	send("two")
	if first == nil || st.script != first || len(st.transcript.extraMsgs) != 1 || st.composer.OrchestrationMessageCount() != 1 {
		t.Fatal("follow-up replaced the live turn")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	received := first.reply.source.Peek()
	if received == "" || received == first.text || first.reply.streaming.Peek() || !first.reply.stopped.Peek() || !st.queuePaused.Peek() {
		t.Fatal("stopping failed to freeze the incomplete reply")
	}
	tt.Advance(10 * time.Second)
	if st.script != nil || first.reply.source.Peek() != received || st.composer.OrchestrationMessageCount() != 1 {
		t.Fatal("stopped turn or queue advanced")
	}
	if err := tt.Click("Resume queue dispatch"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	second := st.script
	if second == nil || len(st.transcript.extraMsgs) != 2 || st.transcript.extraMsgs[1].text != "two" || st.composer.OrchestrationMessageCount() != 0 {
		t.Fatal("did not dispatch queued turn")
	}
	tt.Advance(10 * time.Second)
	if second.reply.source.Peek() != second.text || first.reply.source.Peek() != received || len(st.transcript.extraMsgs) != 2 || st.working.turn.Peek().execution != working.ExecutionCompleted {
		t.Fatal("reply leaked across turns")
	}
}

func TestSessionStreamQueueAndReturn(t *testing.T) {
	var st sessionViewState
	defer st.close()
	tt, shown := sessionTester(t, &st, nil)
	focusSessionInput(t, tt)
	tt.Type("read a file")
	tt.Key(0, ui.KeyEnter)
	first := st.script
	tt.Type("test again")
	tt.Key(0, ui.KeyEnter)
	tt.Type("draft")
	tt.Advance(time.Second)
	partial := first.reply.source.Peek()
	shown.Set(false)
	tt.Frame()
	tt.Advance(12 * time.Second)
	if first.reply.source.Peek() != partial || tt.Timers() != 0 {
		t.Fatal("hidden reader kept running")
	}
	shown.Set(true)
	tt.Frame()
	tt.Frame()
	if first.reply.source.Peek() != first.text || st.script == nil || st.script == first || st.composer.Text != "draft" || len(st.transcript.extraMsgs) != 2 {
		t.Fatal("lost reply, queue or draft after remount")
	}
	tt.Advance(10 * time.Second)
	if st.script != nil || len(st.transcript.extraMsgs) != 2 || st.composer.OrchestrationMessageCount() != 0 {
		t.Fatal("queue did not drain exactly once")
	}
}

func TestSessionStreamCharacterBoundaries(t *testing.T) {
	for _, locale := range []string{"en", "zh-Hans"} {
		for round := 1; round <= 4; round++ {
			m := sessionExtraMessage{}
			if round == 4 {
				m.text = "文件"
			}
			script := scriptedReply(locale, m, round)
			previous := 0
			for _, end := range script.ends {
				if end <= previous || !utf8.ValidString(script.text[previous:end]) {
					t.Fatalf("invalid %s fragment in turn %d", locale, round)
				}
				previous = end
			}
			if previous != len(script.text) {
				t.Fatal("lost tail")
			}
		}
	}
}

func TestSessionStreamInBackground(t *testing.T) {
	s := New()
	defer s.Close()
	tt := newWorkbenchTester(t, func() {
		theme.Adopt(ui.NewSignal(theme.AppearanceDark))
		s.View(Host{Chrome: ChromeWindows})
	}, 1440, 900, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	tt.SetLocale("en")
	tt.Frame()
	tt.Frame()
	focusSessionInput(t, tt)
	tt.Type("read file")
	tt.Key(0, ui.KeyEnter)
	tt.Type("draft stays here")
	tt.Advance(400 * time.Millisecond)
	const id = "wb-sess-shell"
	v := &s.b1.sessions[id].anchor.sessionView
	script := v.script
	if script == nil || s.liveSession(id).Status.Tone != session.Running {
		t.Fatal("missing active turn")
	}
	revision := s.workspaceRevision.Peek()
	for range 100 {
		tt.Frame()
	}
	if s.workspaceRevision.Peek() != revision || script.reply.source.Peek() == "" {
		t.Fatal("stream rebuilt the workspace or stalled")
	}
	open := func(prefix string) {
		t.Helper()
		for _, node := range tt.AccessAll() {
			if node.Role == ui.RoleTreeItem && strings.HasPrefix(node.Name, prefix) {
				tt.ClickAt(ui.Point{X: node.Bounds.X + 24, Y: node.Bounds.Center().Y})
				tt.Frame()
				tt.Frame()
				return
			}
		}
		t.Fatalf("no row %q", prefix)
	}
	open("OLED contrast verification")
	if v.mounted != nil || tt.HasText("draft stays here") {
		t.Fatal("did not isolate the draft on switch")
	}
	tt.Advance(10 * time.Second)
	if v.script != nil || script.reply.source.Peek() != script.text || s.liveSession(id).Status.Tone != session.Idle || !s.liveSession(id).Status.Unread || tt.HasText("Simulated reply") {
		t.Fatal("background completion leaked or failed to reach the sidebar")
	}
	open("Desktop shell and sidebar wiring")
	if !tt.HasText("Simulated reply") || v.composer.Text != "draft stays here" || s.liveSession(id).Status.Unread {
		t.Fatal("lost reply, draft or read receipt")
	}
}

func TestSessionCompactionSeparatesQueuedReplies(t *testing.T) {
	var st sessionViewState
	defer st.close()
	tt, _ := sessionTester(t, &st, nil)
	focusSessionInput(t, tt)
	for _, text := range []string{"one", "/compact", "two"} {
		tt.Type(text)
		tt.Key(0, ui.KeyEnter)
		tt.Frame()
	}
	if st.script == nil || st.compactReqID != "" || st.composer.OrchestrationMessageCount() != 1 {
		t.Fatal("compaction interrupted the first reply")
	}
	first := st.script
	tt.Advance(replyInterval * time.Duration(len(first.ends)))
	if first.reply.streaming.Peek() || st.script != nil || st.compactReqID == "" {
		t.Fatal("missing compaction between turns")
	}
	tt.Advance(time.Second)
	if st.compactReqID != "" || st.script == nil || len(st.transcript.extraMsgs) != 2 || st.transcript.extraMsgs[1].text != "two" {
		t.Fatal("queue did not resume after compaction")
	}
}
