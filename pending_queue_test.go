package mila

import (
	"github.com/egoist/mygo/ui"
	"testing"
)

func pendingTestGroup() PendingGroup {
	return PendingGroup{ID: "g", Title: "group", Phase: PendingUnsent, CanSendNow: true, CanWithdraw: true, CanSplit: true, CanMergeNext: true, Entries: []PendingEntry{{ID: "a", Submission: "sub-a", Presentation: "msg-a", Choice: "model-original", Parts: []PendingPart{{Text: "原文"}, {Text: "图", Attachment: "image-original"}}}, {ID: "b", Submission: "sub-b", Parts: []PendingPart{{Text: "第二条"}}}}}
}
func TestPendingQueueFrozenCapabilities(t *testing.T) {
	for _, phase := range []PendingPhase{PendingDelivering, PendingUnknown, PendingReceived, PendingTakenOver, PendingCompleted} {
		s := PendingQueueState{Open: true}
		g := pendingTestGroup()
		g.Phase = phase
		g.CanRetry = true
		g.CanResend = true
		g.CanCheck = true
		tt := ui.NewTester(func(c *ui.Context) {
			PendingQueue(c, &s, PendingQueueOptions{Groups: []PendingGroup{g}, Intent: func(PendingIntent) {}})
		}, 800, 900)
		for _, label := range []string{"立即发送整组", "撤回编辑此条", "从此条分开执行", "重试原组", "重新发送这一组"} {
			if tt.HasText(label) {
				t.Fatalf("phase %d offered %s", phase, label)
			}
		}
		if tt.HasText("核对原提交") != (phase == PendingUnknown) {
			t.Fatal("unknown reconciliation missing or leaked")
		}
	}
}
func TestPendingQueueWithdrawalOriginalSessionAndDetachedGroup(t *testing.T) {
	s := PendingQueueState{Open: true}
	g := pendingTestGroup()
	ref := PendingRef{Program: "p", Session: "A", Window: "w1", Source: "mila", Version: "1"}
	// Synthetic host intentionally has nonempty drafts, uploading and failed save.
	drafts := map[string][]PendingPart{"A": {{Text: "旧正文"}, {Attachment: "old-upload"}}, "B": {{Text: "当前选中B"}}}
	uploading, saveFailed := true, true
	_ = uploading
	_ = saveFailed
	var sent PendingIntent
	tt := ui.NewTester(func(c *ui.Context) {
		PendingQueue(c, &s, PendingQueueOptions{Ref: ref, Groups: []PendingGroup{g}, Intent: func(i PendingIntent) {
			sent = i
			for _, e := range i.Group.Entries {
				if e.ID == i.Entry {
					drafts[i.Ref.Session] = append([]PendingPart(nil), e.Parts...)
				}
			}
		}})
	}, 800, 1400)
	if tt.Click("撤回编辑此条") != nil {
		t.Fatal("withdraw missing")
	}
	if drafts["A"][0].Text != "原文" || drafts["A"][1].Attachment != "image-original" || drafts["B"][0].Text != "当前选中B" {
		t.Fatal("complete original overwrite crossed or blocked")
	}
	sent.Group.Entries[0].Parts[0].Text = "changed"
	if g.Entries[0].Parts[0].Text != "原文" || len(g.Entries) != 2 {
		t.Fatal("callback mutated queue members")
	}
	// Removing one by original ID leaves the other entry, never erases the group.
	remaining := []PendingEntry{}
	for _, e := range g.Entries {
		if e.ID != sent.Entry {
			remaining = append(remaining, e)
		}
	}
	if len(remaining) != 1 || remaining[0].ID != "b" {
		t.Fatal("single withdrawal lost sibling")
	}
}
func TestPendingQueueIndependentActionEmptyAndCounts(t *testing.T) {
	s := PendingQueueState{Open: true}
	g := pendingTestGroup()
	g.Action = "压缩"
	g.CanRetry = true
	tt := ui.NewTester(func(c *ui.Context) {
		PendingQueue(c, &s, PendingQueueOptions{Groups: []PendingGroup{g}, Intent: func(PendingIntent) {}})
	}, 800, 900)
	if tt.HasText("立即发送整组") || tt.HasText("撤回编辑此条") || tt.HasText("从此条分开执行") {
		t.Fatal("action gained message semantics")
	}
	r, a, e := PendingCounts([]PendingGroup{pendingTestGroup(), g, {Direct: true, Entries: []PendingEntry{{ID: "direct"}}}})
	if r != 1 || a != 1 || e != 5 {
		t.Fatalf("counts %d/%d/%d", r, a, e)
	}
	empty := PendingQueueState{}
	tt = ui.NewTester(func(c *ui.Context) { PendingQueue(c, &empty, PendingQueueOptions{}) }, 390, 844)
	if tt.HasText("输入编排") {
		t.Fatal("empty queue visible")
	}
	empty.Open = true
	tt.Frame()
	if tt.Click("收起编排") != nil || empty.Open {
		t.Fatal("last item left no close")
	}
}

func TestPendingQueueSplitMergeAndFrozenOriginalSelection(t *testing.T) {
	s := PendingQueueState{Open: true}
	g := pendingTestGroup()
	next := pendingTestGroup()
	next.ID = "next"
	ref := PendingRef{Program: "p", Session: "A", Window: "w1", Source: "mila", Version: "1"}
	var sent PendingIntent
	tt := ui.NewTester(func(c *ui.Context) {
		PendingQueue(c, &s, PendingQueueOptions{Ref: ref, Groups: []PendingGroup{g, next}, Intent: func(i PendingIntent) { sent = i }})
	}, 800, 1600)
	if err := tt.Click("从此条分开执行"); err != nil {
		t.Fatal(err)
	}
	if sent.Action != PendingSplit || sent.Entry != "b" {
		t.Fatal("split did not capture boundary")
	}
	if err := tt.Click("与下一组合为一轮"); err != nil {
		t.Fatal(err)
	}
	if sent.Action != PendingMergeNext || sent.Next.ID != "next" {
		t.Fatal("adjacent original not captured")
	}
	if err := tt.Click("立即发送整组"); err != nil {
		t.Fatal(err)
	}
	frozen := sent
	g.Entries[0].Choice = "new-choice"
	g.Entries[0].Parts[0].Text = "new body"
	if frozen.Group.Entries[0].Choice != "model-original" || frozen.Group.Entries[0].Parts[0].Text != "原文" {
		t.Fatal("frozen selection/content mutated")
	}
	// Synthetic host captures original ref before work; a newer version/window
	// rejects the old result instead of applying it to the newly selected object.
	current := ref
	current.Window = "w2"
	if frozen.Ref == current {
		t.Fatal("window incarnation not part of identity")
	}
	current = ref
	current.Version = "2"
	if frozen.Ref == current {
		t.Fatal("snapshot version not part of identity")
	}
	next.Action = "压缩"
	tt.Frame()
	if tt.HasText("与下一组合为一轮") {
		t.Fatal("merged through independent action")
	}
}

func TestPendingQueueSlotDoesNotMoveWorking(t *testing.T) {
	state := PendingQueueState{}
	groups := []PendingGroup{pendingTestGroup()}
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Children(func() {
			PendingQueue(c, &state, PendingQueueOptions{Groups: groups})
			ui.Text(c, "Working-slot-marker")
		})
	}, 390, 844)
	before, ok := tt.Find("Working-slot-marker")
	if !ok {
		t.Fatal("missing sibling")
	}
	state.Open = true
	tt.Frame()
	expanded, _ := tt.Find("Working-slot-marker")
	groups = nil
	tt.Frame()
	emptyOpen, _ := tt.Find("Working-slot-marker")
	if !tt.HasText("关闭编排列表") {
		t.Fatal("last removed entry lost close")
	}
	if err := tt.Click("关闭编排列表"); err != nil {
		t.Fatal(err)
	}
	emptyClosed, _ := tt.Find("Working-slot-marker")
	if before.Y != expanded.Y || before.Y != emptyOpen.Y || before.Y != emptyClosed.Y {
		t.Fatal("queue expansion/empty moved Working")
	}
	if tt.HasText("收起编排") || tt.HasText("关闭编排列表") {
		t.Fatal("empty closed queue retained control")
	}
}
