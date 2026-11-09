package mila

import (
	"github.com/egoist/mygo/ui"
	"testing"
)

func TestG02GoalOriginalAndUnknown(t *testing.T) {
	ref := GoalRef{Program: "codex", Session: "a", Goal: "g", Window: "w", Source: "s", Version: "1"}
	a := NewGoalState(ref, GoalDraft{Body: "原稿", TokenLimit: "50000"})
	other := ref
	other.Session = "b"
	b := NewGoalState(other, GoalDraft{Body: "乙稿"})
	i, ok := a.Begin("save")
	if !ok {
		t.Fatal("begin")
	}
	a.Draft.Body = "较新编辑"
	if b.Resolve(i, false, "") {
		t.Fatal("wrong target")
	}
	if !a.Resolve(i, true, "") {
		t.Fatal("unknown")
	}
	if _, ok = a.Begin("save"); ok {
		t.Fatal("unknown resent")
	}
	if !a.Resolve(i, false, "明确未发") || a.Draft.Body != "较新编辑" {
		t.Fatal("failed lost edit")
	}
	j, _ := a.Begin("save")
	if a.Resolve(i, false, "") {
		t.Fatal("late request")
	}
	a.Dispose()
	if a.Resolve(j, false, "") {
		t.Fatal("disposed")
	}
}
func TestG02GoalPhases(t *testing.T) {
	phases := []GoalPhase{GoalActive, GoalPausedRunning, GoalPaused, GoalBlocked, GoalComplete, GoalUnlimited, GoalUsageLimited, GoalBudgetLimited, GoalEmpty, GoalUnread, GoalDisabled, GoalPending, GoalUnknown}
	for _, p := range phases {
		t.Run(string(p), func(t *testing.T) {
			ref := GoalRef{Session: "a", Window: "w"}
			s := NewGoalState(ref, GoalDraft{Body: "稿"})
			n := 0
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).Fill().Children(func() {
					GoalDetails(c, s, GoalSnapshot{Ref: ref, Phase: p, Status: string(p), Actions: []GoalAction{{ID: "clear", Label: "清除已完成"}, {ID: "pause", Label: "暂停续跑"}}}, func(GoalIntent) { n++ }, nil)
				})
			}, 390, 844)
			if _, ok := tt.Find("清除已完成"); ok != (p == GoalComplete) {
				t.Fatal("clear scope")
			}
			if n != 0 {
				t.Fatal("render executes")
			}
			if p == GoalPending || p == GoalUnknown {
				tt.Click("暂停续跑")
				if n != 0 {
					t.Fatal("unconfirmed phase executes")
				}
			}
		})
	}
}

func TestG02GoalOldSuccessKeepsNewerEdit(t *testing.T) {
	ref := GoalRef{Session: "s", Window: "w"}
	s := NewGoalState(ref, GoalDraft{Body: "first"})
	s.Editing = true
	sent, _ := s.Begin("save")
	s.Draft.Body = "newer"
	if !s.Resolve(sent, false, "") {
		t.Fatal("reply rejected")
	}
	if !s.Editing || s.Feedback == "" {
		t.Fatal("older success hid or claimed the newer draft")
	}
}
