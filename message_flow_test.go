package mila

import (
	"github.com/egoist/mygo/ui"
	"strings"
	"testing"
)

func messageTestFlow() *MessageFlowState {
	ref := MessageFlowRef{Program: "p", Session: "s", Window: "w", Source: "source", Version: "1"}
	s := NewMessageFlow(ref)
	var records []MessageRecord
	for i, id := range []string{"public", "same-1", "same-2", "unknown"} {
		ar := ActivityRef{Session: "s", Turn: "r", Call: id, Window: "w"}
		a := &ActivityState{Ref: ar, Source: "source", Detail: ActivityDetail{Complete: true, Summary: ActivityText{Text: "官方公开摘要", Coverage: ActivityComplete}}}
		p := MessageRecord{Key: id, Kind: MessageProcess, Phase: ProcessSucceeded, Activity: a, ActivityOptions: ActivityOptions{Ref: ar, Source: "source", Name: "same", PublicSummary: i == 0}}
		if i == 2 {
			p.Phase = ProcessRunning
		}
		if i == 3 {
			p.Phase = ProcessUnknown
		}
		records = append(records, p)
	}
	s.Sync(ref, []MessageRound{{ID: "r", Program: "Program", Agent: "Agent", Live: true, Records: records}})
	return s
}
func TestMessageModesAndStableHandoff(t *testing.T) {
	s := messageTestFlow()
	r := &s.Rounds[0]
	a := r.Records[0].Activity
	b := r.Records[1].Activity
	if !a.Open || b.Open {
		t.Fatal("thinking defaults")
	}
	a.Open = false
	b.Open = true
	b.Detail.Result.Text = "retained"
	b.readers[1].Raw.Y = 31
	r.Records[1].NativeID = "formal-id"
	s.Sync(s.Ref, s.Rounds)
	if a.Open || !b.Open || b.readers[1].Raw.Y != 31 {
		t.Fatal("increment/handoff reset manual state")
	}
	for _, mode := range []MessageMode{MessageNormal, MessageVerbose, MessageThinking} {
		s.SetMode(mode)
		if a.Open != (mode != MessageNormal) || b.Open != (mode == MessageVerbose) {
			t.Fatal("wrong explicit default")
		}
	}
	foreign := s.Ref
	foreign.Window = "other"
	if s.Sync(foreign, nil) {
		t.Fatal("foreign accepted")
	}
}
func TestMessageGroupingConcurrencyBoundariesAndReadCancellation(t *testing.T) {
	s := messageTestFlow()
	r := s.Rounds[0]
	seg := messageSegments(r)[0]
	s.SetFold(ProcessOnFinish)
	if !s.grouped(r.Records[0], seg) || s.grouped(r.Records[2], seg) || s.grouped(r.Records[3], seg) {
		t.Fatal("end/running/unknown classification")
	}
	s.SetFold(ProcessOnBody)
	if s.grouped(r.Records[0], seg) {
		t.Fatal("no later real body")
	}
	r.Records = append(r.Records, MessageRecord{Key: "empty", Kind: MessageAssistant}, MessageRecord{Key: "management", Kind: MessageManagement})
	s.Sync(s.Ref, []MessageRound{r})
	if messageSegments(r)[0].bodyAfter {
		t.Fatal("empty is not body")
	}
	r.Records = append(r.Records, MessageRecord{Key: "body", Kind: MessageAssistant, Text: "real"})
	s.Sync(s.Ref, []MessageRound{r})
	seg = messageSegments(r)[0]
	if !s.grouped(r.Records[0], seg) || s.grouped(r.Records[2], seg) {
		t.Fatal("body fold hid active")
	}
	g := s.groups[seg.key]
	g.Open = true
	g.Manual = true
	s.Sync(s.Ref, []MessageRound{r})
	if !g.Open {
		t.Fatal("manual overridden")
	}
	g.Open = false
	a := r.Records[0].Activity
	a.Detail.Complete = false
	a.Open = true
	token, _ := a.BeginRead()
	s.Sync(s.Ref, []MessageRound{r})
	if a.Apply(token, ActivityDetail{}, "") || !a.Open {
		t.Fatal("hidden read accepted or disclosure lost")
	}
}
func TestMessageOriginalOrderSignatureAndFooterSlot(t *testing.T) {
	s := messageTestFlow()
	r := s.Rounds[0]
	r.Records = append([]MessageRecord{{Key: "user", Kind: MessageUser, Text: "user"}}, r.Records...)
	r.Records = append(r.Records, MessageRecord{Key: "body", Kind: MessageAssistant, Text: "actual body"})
	mr := MetricsRef{Session: "s", Round: "r", Window: "w"}
	r.Metrics = &MetricsOptions{Slot: mr, Snapshot: MetricsSnapshot{Ref: mr, Terminal: true}}
	s.Sync(s.Ref, []MessageRound{r})
	tt := ui.NewTester(func(c *ui.Context) { MessageFlow(c, s, MessageFlowOptions{}) }, 500, 1200)
	texts := tt.Texts()
	count := 0
	for _, v := range texts {
		if v == "Program · Agent" {
			count++
		}
	}
	if count != 1 {
		t.Fatalf("signature %d: %v", count, texts)
	}
	u, _ := tt.Find("user")
	body, _ := tt.Find("actual body")
	if u.Y >= body.Y {
		t.Fatal("order")
	}
	// No real end boundary means metrics remain absent even if a snapshot exists.
	if tt.HasText("统计详情") {
		t.Fatal("false ending")
	}
}
func TestMessageSharedSelectionAcrossBodies(t *testing.T) {
	ref := MessageFlowRef{Session: "s", Window: "w"}
	s := NewMessageFlow(ref)
	s.Sync(ref, []MessageRound{{ID: "r", Records: []MessageRecord{{Key: "one", Kind: MessageAssistant, Text: "First body selectable"}, {Key: "two", Kind: MessageAssistant, Text: "Second body selectable"}}}})
	h := NewMessageHistory(ref, false)
	tt := ui.NewTester(func(c *ui.Context) { MessageHistoryPane(c, h, func() { MessageFlow(c, s, MessageFlowOptions{}) }) }, 600, 400)
	a, _ := tt.Find("First body selectable")
	b, _ := tt.Find("Second body selectable")
	tt.Press(a.X+1, a.Y+a.H/2)
	tt.Move(b.X+b.W-1, b.Y+b.H/2)
	tt.Release(b.X+b.W-1, b.Y+b.H/2)
	tt.Key(ui.Ctrl, ui.KeyC)
	if !strings.Contains(tt.Clipboard(), "First body") || !strings.Contains(tt.Clipboard(), "Second body") {
		t.Fatalf("cross copy: %q", tt.Clipboard())
	}
}
func TestMessageManualGroupAndTerminalIncrement(t *testing.T) {
	s := messageTestFlow()
	s.SetFold(ProcessOnFinish)
	tt := ui.NewTester(func(c *ui.Context) { MessageFlow(c, s, MessageFlowOptions{}) }, 600, 900)
	if err := tt.Click("› 过程 · 已加载 4 项"); err != nil {
		t.Fatal(err)
	}
	key := messageSegments(s.Rounds[0])[0].key
	g := s.groups[key]
	if !g.Open || !g.Manual {
		t.Fatal("real header did not set manual")
	}
	original := s.Rounds[0].Records[0].Activity
	s.Rounds[0].Records[2].Phase = ProcessSucceeded
	s.Rounds[0].Terminal = true
	s.Sync(s.Ref, s.Rounds)
	tt.Frame()
	if !g.Open || s.Rounds[0].Records[0].Activity != original {
		t.Fatal("increment replaced group/card")
	}
}
