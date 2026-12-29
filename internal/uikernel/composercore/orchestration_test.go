package composercore

import (
	"reflect"
	"slices"
	"strings"
	"testing"
)

func orchestrationDraft() DraftSnapshot {
	return DraftSnapshot{
		Text: "@file",
		References: []TrackedRef{{
			Token: "@file", ByteEnd: 5, RuneEnd: 5, Meta: map[string]string{"path": "file"},
		}},
		Attachments: []QueuedAttachment{{ID: "attachment", Kind: "file", Name: "file", Subtitle: "5 KB"}},
	}
}

func orchestrationMessage(id string) QueuedMessage {
	draft := orchestrationDraft()
	return QueuedMessage{ID: id, Text: draft.Text, References: draft.References, Attachments: draft.Attachments}
}

func orchestrationQueue(ids ...string) OrchestrationQueue {
	var q OrchestrationQueue
	for _, id := range ids {
		if id == "gate" {
			q.Blocks = append(q.Blocks, TurnBlock{ID: id, Kind: TurnBlockBarrier})
		} else {
			q.Blocks = append(q.Blocks, TurnBlock{ID: id, Messages: []QueuedMessage{orchestrationMessage("msg-" + id)}})
		}
	}
	return q
}

func requireBlockIDs(t *testing.T, q OrchestrationQueue, want ...string) {
	t.Helper()
	var got []string
	for _, block := range q.Blocks {
		got = append(got, block.ID)
	}
	if !slices.Equal(got, want) {
		t.Fatalf("block IDs = %v, want %v", got, want)
	}
}

func requireMessageIDs(t *testing.T, block TurnBlock, want ...string) {
	t.Helper()
	if got := messageIDs(block); !slices.Equal(got, want) {
		t.Fatalf("messages in %q = %v, want %v", block.ID, got, want)
	}
}

func requireUniqueQueueIDs(t *testing.T, q OrchestrationQueue) {
	t.Helper()
	seen := make(map[string]bool)
	for _, block := range q.Blocks {
		for _, id := range append([]string{block.ID}, messageIDs(block)...) {
			if id == "" || seen[id] {
				t.Fatalf("empty or duplicate queue ID %q", id)
			}
			seen[id] = true
		}
	}
}

func TestOrchestrationEnqueue(t *testing.T) {
	for _, test := range []struct {
		name, label, wantLabel string
	}{
		{"empty label", "", "/compact"},
		{"whitespace label", " \t", "/compact"},
		{"custom label", "/checkpoint", "/checkpoint"},
	} {
		t.Run(test.name, func(t *testing.T) {
			q := OrchestrationQueue{Blocks: []TurnBlock{{
				ID: "qm-5", Messages: []QueuedMessage{orchestrationMessage("tb-1")},
			}}}
			caller := q.EnqueueMessage(orchestrationMessage("tb-2"))
			auto := q.EnqueueMessage(orchestrationMessage(""))
			gate := q.EnqueueBarrier(test.label)

			requireBlockIDs(t, q, "qm-5", "tb-3", "tb-4", gate.ID)
			requireMessageIDs(t, caller, "tb-2")
			requireMessageIDs(t, auto, "qm-6")
			if gate.Kind != TurnBlockBarrier || gate.Label != test.wantLabel || len(gate.Messages) != 0 {
				t.Fatalf("barrier = %+v, want an empty barrier labeled %q", gate, test.wantLabel)
			}
			requireUniqueQueueIDs(t, q)
			if q.Len() != 4 || q.TurnCount() != 3 || q.MessageCount() != 3 {
				t.Fatalf("counts = %d blocks, %d turns, %d messages; want 4, 3, 3", q.Len(), q.TurnCount(), q.MessageCount())
			}
		})
	}
}

func messageIDs(block TurnBlock) []string {
	var ids []string
	for _, msg := range block.Messages {
		ids = append(ids, msg.ID)
	}
	return ids
}

func TestOrchestrationShortLabel(t *testing.T) {
	q := orchestrationQueue("a", "gate", "b")
	q.Blocks[0].Messages[0].Text = "\n \t\r\n　"
	q.Blocks[0].Messages = append(q.Blocks[0].Messages, QueuedMessage{Text: "\n　中文🙂末尾  \r\n第二行"})
	q.Blocks[2].Messages[0].Text = " \n\t"
	single := q.EnqueueMessage(QueuedMessage{Text: strings.Repeat("　", 32) + "🙂\r\nnext"})
	invalid := q.EnqueueMessage(QueuedMessage{Text: "\xff\xfe界🙂"})
	barrier := q.EnqueueBarrier("  /checkpoint  ")
	for _, test := range []struct {
		id    string
		limit int
		want  string
	}{
		{"a", 4, "中文🙂…"},
		{"a", 1, "…"},
		{"a", 7, "中文🙂末尾  "},
		{"a", 0, "中文🙂末尾  "},
		{"a", -1, "中文🙂末尾  "},
		{single.ID, 1, "🙂"},
		{invalid.ID, 3, "��…"},
		{invalid.ID, 4, "\xff\xfe界🙂"},
		{invalid.ID, 0, "\xff\xfe界🙂"},
		{"gate", 1, "/compact"},
		{barrier.ID, 1, "  /checkpoint  "},
		{"b", 4, ""},
		{"missing", 0, ""},
	} {
		if idx := q.IndexOf(test.id); idx >= 0 {
			if got := q.Blocks[idx].ShortLabel(test.limit); got != test.want {
				t.Errorf("ShortLabel(%q, %d) = %q, want %q", test.id, test.limit, got, test.want)
			}
		} else if test.want != "" {
			t.Errorf("missing block %q expected %q", test.id, test.want)
		}
	}
}

func BenchmarkTurnBlockShortLabel(b *testing.B) {
	for _, test := range []struct {
		name string
		text string
	}{
		{"ASCII32", strings.Repeat("a", 32)},
		{"ASCII4KiB", strings.Repeat("a", 4<<10)},
		{"ASCII64KiB", strings.Repeat("a", 64<<10)},
		{"CJK21845", strings.Repeat("界", 21845)},
	} {
		b.Run(test.name, func(b *testing.B) {
			block := TurnBlock{Messages: []QueuedMessage{{Text: test.text}}}
			b.ReportAllocs()
			for b.Loop() {
				block.ShortLabel(24)
			}
		})
	}
}

func TestOrchestrationMerge(t *testing.T) {
	for _, test := range []struct {
		name, src, dst, checkout, reason string
		wantMessages                     []string
	}{
		{name: "source earlier", src: "a", dst: "b", wantMessages: []string{"msg-b", "b2", "msg-a", "a2"}},
		{name: "source later", src: "b", dst: "a", wantMessages: []string{"msg-a", "a2", "msg-b", "b2"}},
		{name: "same", src: "a", dst: "a", reason: "same"},
		{name: "missing source", src: "missing", dst: "a", reason: "not_found"},
		{name: "missing destination", src: "a", dst: "missing", reason: "not_found"},
		{name: "barrier source", src: "gate", dst: "a", reason: "barrier"},
		{name: "barrier destination", src: "a", dst: "gate", reason: "barrier"},
		{name: "crossing forward", src: "a", dst: "c", reason: "crosses_barrier"},
		{name: "crossing backward", src: "c", dst: "a", reason: "crosses_barrier"},
		{name: "editing source", src: "a", dst: "b", checkout: "a", reason: "checked_out"},
		{name: "editing destination", src: "a", dst: "b", checkout: "b", reason: "checked_out"},
	} {
		t.Run(test.name, func(t *testing.T) {
			q := orchestrationQueue("a", "b", "gate", "c")
			q.Blocks[0].Messages = append(q.Blocks[0].Messages, orchestrationMessage("a2"))
			q.Blocks[1].Messages = append(q.Blocks[1].Messages, orchestrationMessage("b2"))
			if test.checkout != "" {
				q.BeginCheckout(test.checkout, DraftSnapshot{})
			}
			before := cloneTestQueue(&q)
			wantOK := test.reason == ""
			if ok, reason := q.CanMerge(test.src, test.dst); ok != wantOK || reason != test.reason {
				t.Fatalf("CanMerge = %v, %q; want %v, %q", ok, reason, wantOK, test.reason)
			}
			if ok := q.Merge(test.src, test.dst); ok != wantOK {
				t.Fatalf("Merge = %v, want %v", ok, wantOK)
			}
			if !wantOK {
				if !reflect.DeepEqual(q, before) {
					t.Fatal("rejected merge changed the queue")
				}
				return
			}
			requireBlockIDs(t, q, test.dst, "gate", "c")
			requireMessageIDs(t, q.Blocks[0], test.wantMessages...)
			if q.TurnCount() != 2 || q.MessageCount() != 5 {
				t.Fatalf("merged counts = %d turns, %d messages; want 2, 5", q.TurnCount(), q.MessageCount())
			}
		})
	}
}

func TestOrchestrationMergeRange(t *testing.T) {
	for _, test := range []struct {
		name, checkout string
		ids, want      []string
		wantMessages   []string
	}{
		{name: "two nonconsecutive", ids: []string{"c", "a"}, want: []string{"a", "b", "gate", "d"}, wantMessages: []string{"msg-a", "msg-c", "c2"}},
		{name: "three unsorted with duplicates", ids: []string{"c", "c", "missing", "b", "a"}, want: []string{"a", "gate", "d"}, wantMessages: []string{"msg-a", "msg-b", "msg-c", "c2"}},
		{name: "too few", ids: []string{"a", "a", "missing"}},
		{name: "selected barrier at end", ids: []string{"gate", "a"}},
		{name: "selected barrier within span", ids: []string{"gate", "a", "d"}},
		{name: "unselected barrier within span", ids: []string{"a", "d"}},
		{name: "selected checkout", checkout: "b", ids: []string{"a", "b", "c"}},
		{name: "unselected checkout", checkout: "b", ids: []string{"a", "c"}, want: []string{"a", "b", "gate", "d"}, wantMessages: []string{"msg-a", "msg-c", "c2"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			q := orchestrationQueue("a", "b", "c", "gate", "d")
			q.Blocks[2].Messages = append(q.Blocks[2].Messages, orchestrationMessage("c2"))
			if test.checkout != "" {
				q.BeginCheckout(test.checkout, orchestrationDraft())
			}
			before := cloneTestQueue(&q)
			wantOK := test.want != nil
			if got := q.MergeRange(test.ids); got != wantOK {
				t.Fatalf("MergeRange(%v) = %v, want %v", test.ids, got, wantOK)
			}
			if !wantOK {
				if !reflect.DeepEqual(q, before) {
					t.Fatal("rejected range merge changed the queue")
				}
				return
			}
			requireBlockIDs(t, q, test.want...)
			requireMessageIDs(t, q.Blocks[0], test.wantMessages...)
			if test.checkout != "" && !reflect.DeepEqual(q.Checkout, before.Checkout) {
				t.Fatal("range merge changed the active checkout")
			}
		})
	}
}

func TestOrchestrationSplit(t *testing.T) {
	for _, test := range []struct {
		name, block, checkout string
		wantOK                bool
	}{
		{name: "all messages", block: "b", wantOK: true},
		{name: "missing block", block: "missing"},
		{name: "single message", block: "a"},
		{name: "barrier", block: "gate"},
		{name: "editing block", block: "b", checkout: "b"},
	} {
		t.Run(test.name, func(t *testing.T) {
			q := orchestrationQueue("a", "b", "gate", "tb-1")
			q.Blocks[1].Messages = append(q.Blocks[1].Messages, orchestrationMessage("second"), orchestrationMessage("third"))
			if test.checkout != "" {
				q.BeginCheckout(test.checkout, DraftSnapshot{})
			}
			before := cloneTestQueue(&q)
			returned, ok := q.Split(test.block)
			if ok != test.wantOK {
				t.Fatalf("split = %v, want %v", ok, test.wantOK)
			}
			if !ok {
				if !reflect.DeepEqual(q, before) {
					t.Fatal("rejected split changed the queue")
				}
				return
			}

			if len(returned) != 3 {
				t.Fatalf("Split returned %d blocks, want 3", len(returned))
			}
			requireBlockIDs(t, q, "a", "b", returned[1].ID, returned[2].ID, "gate", "tb-1")
			for i, original := range before.Blocks[1].Messages {
				if block := returned[i]; block.Kind != TurnBlockMessage || !reflect.DeepEqual(block.Messages, []QueuedMessage{original}) {
					t.Fatalf("split block %d = %+v, want single message %+v", i, block, original)
				}
			}
			if returned[0].ID != "b" {
				t.Fatalf("first split block ID = %q, want b", returned[0].ID)
			}
			requireUniqueQueueIDs(t, q)
			for _, block := range returned {
				stored, _ := testQueueBlock(&q, block.ID)
				if !reflect.DeepEqual(block, stored) {
					t.Fatalf("returned block = %+v, stored = %+v", block, stored)
				}
				block.Messages[0].References[0].Meta["path"] = "changed"
				block.Messages[0].Attachments[0].Name = "changed"
				after, _ := testQueueBlock(&q, block.ID)
				if !reflect.DeepEqual(after, stored) {
					t.Fatal("editing a split result changed its queue payload")
				}
			}
		})
	}
}

func TestOrchestrationReorder(t *testing.T) {
	for _, test := range []struct {
		name, id string
		index    int
		want     []string
	}{
		{"forward", "a", 3, []string{"gate", "b", "a", "c"}},
		{"backward", "c", 1, []string{"a", "c", "gate", "b"}},
		{"barrier moves to end", "gate", 99, []string{"a", "b", "c", "gate"}},
		{"checked-out block moves to start", "b", -99, []string{"b", "a", "gate", "c"}},
		{"same boundary", "b", 2, nil},
		{"adjacent boundary", "b", 3, nil},
		{"missing", "missing", 0, nil},
	} {
		t.Run(test.name, func(t *testing.T) {
			q := orchestrationQueue("a", "gate", "b", "c")
			q.BeginCheckout("b", orchestrationDraft())
			before := cloneTestQueue(&q)
			if ok := q.Reorder(test.id, test.index); ok != (test.want != nil) {
				t.Fatalf("Reorder = %v, want %v", ok, test.want != nil)
			}
			if test.want == nil {
				if !reflect.DeepEqual(q, before) {
					t.Fatal("no-op reorder changed the queue")
				}
				return
			}
			requireBlockIDs(t, q, test.want...)
			if !reflect.DeepEqual(q.Checkout, before.Checkout) {
				t.Fatal("reorder changed the active checkout")
			}
			if test.id == "gate" && !q.Merge("a", "c") {
				t.Fatal("merge was rejected after the barrier moved out of the span")
			}
			if test.id == "b" {
				if _, ok := q.PopNext(); ok {
					t.Fatal("reordered checkout dispatched from the head")
				}
				if _, ok := q.CancelCheckout(); !ok {
					t.Fatal("cancel failed after reorder")
				}
				requireBlockIDs(t, q, test.want...)
			}
		})
	}
}

func TestOrchestrationSteerAndRemove(t *testing.T) {
	for _, test := range []struct {
		name, id string
		steer    bool
		want     []string
	}{
		{"steer message past checkout", "b", true, []string{"a", "gate"}},
		{"steer barrier past checkout", "gate", true, []string{"a", "b"}},
		{"reject steering checkout", "a", true, nil},
		{"reject steering missing block", "missing", true, nil},
		{"remove checkout", "a", false, []string{"gate", "b"}},
		{"remove barrier", "gate", false, []string{"a", "b"}},
		{"reject removing missing block", "missing", false, nil},
	} {
		t.Run(test.name, func(t *testing.T) {
			q := orchestrationQueue("a", "gate", "b")
			q.BeginCheckout("a", orchestrationDraft())
			stashed := q.Checkout.StashedDraft
			want, wantOK := testQueueBlock(&q, test.id)
			if test.want == nil {
				want, wantOK = TurnBlock{}, false
			}
			action := q.Remove
			if test.steer {
				action = q.SteerNow
			}
			if got, ok := action(test.id); !reflect.DeepEqual(got, want) || ok != wantOK {
				t.Fatalf("result = %+v, %v; want %+v, %v", got, ok, want, wantOK)
			}
			if wantOK {
				requireBlockIDs(t, q, test.want...)
			} else {
				requireBlockIDs(t, q, "a", "gate", "b")
			}
			if !test.steer && test.id == "a" {
				if q.Checkout != nil || !reflect.DeepEqual(*stashed, orchestrationDraft()) {
					t.Fatal("removing checked-out block did not end checkout or changed the caller's saved draft")
				}
			} else if !q.IsCheckedOut("a") {
				t.Fatal("operation ended a checkout that should remain active")
			}
		})
	}
}

func TestOrchestrationCheckoutCompletion(t *testing.T) {
	for _, test := range []struct {
		name                   string
		main, edited           DraftSnapshot
		cancel, remove, single bool
	}{
		{name: "commit without stash", edited: DraftSnapshot{Text: "new text"}},
		{name: "cancel without stash", main: DraftSnapshot{Text: "　\t\n"}, cancel: true},
		{name: "commit with stash", main: orchestrationDraft(), edited: orchestrationDraft()},
		{name: "cancel with stash", main: orchestrationDraft(), cancel: true},
		{name: "commit empty with stash", main: orchestrationDraft(), edited: DraftSnapshot{Text: "　 "}, remove: true, single: true},
		{name: "clear first of two", main: orchestrationDraft(), edited: DraftSnapshot{Text: "　 "}},
		{name: "attachment only", edited: DraftSnapshot{Attachments: []QueuedAttachment{{ID: "only"}}}},
		{name: "reference only", edited: DraftSnapshot{References: []TrackedRef{{ID: "only"}}}},
	} {
		t.Run(test.name, func(t *testing.T) {
			q := orchestrationQueue("a", "b", "gate")
			if !test.single {
				q.Blocks[0].Messages = append(q.Blocks[0].Messages, orchestrationMessage("second"))
			}
			original, _ := testQueueBlock(&q, "a")
			main, edited := test.main.Clone(), test.edited.Clone()
			sessionBlock, ok := q.BeginCheckout("a", main)
			if !ok || !reflect.DeepEqual(sessionBlock, original) || !q.IsCheckedOut("a") {
				t.Fatalf("BeginCheckout = %+v, %v; want original block with an active checkout", sessionBlock, ok)
			}
			requireBlockIDs(t, q, "a", "b", "gate")
			for name, dispatch := range map[string]func() (TurnBlock, bool){"NextDispatchable": q.NextDispatchable, "PopNext": q.PopNext} {
				if _, ok := dispatch(); ok {
					t.Fatalf("%s dispatched while head is checked out", name)
				}
			}

			sessionBlock.Messages[0].Text = "tampered checkout result"
			session := q.Checkout
			if again, ok := q.BeginCheckout("a", DraftSnapshot{Text: "extra draft"}); !ok || q.Checkout != session || !reflect.DeepEqual(again, original) {
				t.Fatal("reopening the same block changed the session or returned an altered original")
			}
			if main.HasContent() {
				main.References[0].Meta["path"] = "tampered caller input"
				main.Attachments[0].Subtitle = "tampered caller input"
			} else if session.StashedDraft != nil {
				t.Fatal("empty main draft was stashed")
			}

			want := original
			var restored *DraftSnapshot
			if test.cancel {
				q.Blocks[0].Messages[0].Text = "changed placeholder"
				restored, ok = q.CancelCheckout()
			} else {
				restored, ok = q.CommitCheckout(edited)
				if test.remove {
					want = q.Blocks[0]
					if want.ID != "b" {
						t.Fatalf("empty checkout commit left head %q, want b", want.ID)
					}
				} else if !test.edited.HasContent() {
					want.Messages = want.Messages[1:]
				} else {
					want.Messages[0] = QueuedMessage{
						ID: "msg-a", Text: test.edited.Text, References: test.edited.References, Attachments: test.edited.Attachments,
					}
					if len(edited.References) > 0 {
						edited.References[0].Token = "tampered edit"
					}
					if len(edited.Attachments) > 0 {
						edited.Attachments[0].Name = "tampered edit"
					}
				}
			}
			if !ok || q.Checkout != nil {
				t.Fatal("completion failed to end checkout")
			}
			if test.main.HasContent() {
				if restored == nil || !reflect.DeepEqual(*restored, test.main) {
					t.Fatalf("restored = %+v, want stashed draft %+v", restored, test.main)
				}
			} else if restored != nil {
				t.Fatalf("restored = %+v, want nil", restored)
			}
			if next, ok := q.NextDispatchable(); !ok || !reflect.DeepEqual(next, want) {
				t.Fatalf("NextDispatchable = %+v, %v; want %+v", next, ok, want)
			}
			if popped, ok := q.PopNext(); !ok || !reflect.DeepEqual(popped, want) {
				t.Fatalf("PopNext = %+v, %v; want %+v", popped, ok, want)
			}
			if test.remove {
				requireBlockIDs(t, q, "gate")
			} else {
				requireBlockIDs(t, q, "b", "gate")
			}
			if _, ok := q.CancelCheckout(); ok {
				t.Fatal("CancelCheckout reported an inactive checkout")
			}
			if _, ok := q.CommitCheckout(DraftSnapshot{}); ok {
				t.Fatal("CommitCheckout reported an inactive checkout")
			}
		})
	}
}

func TestOrchestrationSwitchCheckout(t *testing.T) {
	for _, test := range []struct {
		name string
		edit DraftSnapshot
	}{
		{"commit previous edits", DraftSnapshot{Text: "edited A", Attachments: []QueuedAttachment{{ID: "new", Kind: "image"}}}},
		{"restore previous original if editing draft is empty", DraftSnapshot{Text: "\n　 "}},
	} {
		t.Run(test.name, func(t *testing.T) {
			q := orchestrationQueue("a", "gate", "b")
			q.Blocks[0].Messages = append(q.Blocks[0].Messages, orchestrationMessage("second"))
			originalA, _ := testQueueBlock(&q, "a")
			originalB, _ := testQueueBlock(&q, "b")
			main := orchestrationDraft()
			q.BeginCheckout("a", main)
			stashed := q.Checkout.StashedDraft
			for _, invalid := range []string{"gate", "missing"} {
				if _, ok := q.BeginCheckout(invalid, test.edit); ok || !q.IsCheckedOut("a") {
					t.Fatalf("attempting checkout of %q interrupted checkout of a", invalid)
				}
			}
			if block, ok := q.BeginCheckout("b", test.edit); !ok || !reflect.DeepEqual(block, originalB) {
				t.Fatalf("checkout of b = %+v, %v; want original b", block, ok)
			}
			requireBlockIDs(t, q, "a", "gate", "b")
			if !q.IsCheckedOut("b") || q.Checkout.StashedDraft != stashed {
				t.Fatal("switch did not move checkout to b with the same stash")
			}
			want := originalA
			if test.edit.HasContent() {
				want.Messages[0] = QueuedMessage{ID: "msg-a", Text: test.edit.Text, Attachments: test.edit.Attachments}
			}
			if got, ok := q.PopNext(); !ok || !reflect.DeepEqual(got, want) {
				t.Fatalf("dispatch after switch = %+v, %v; want %+v", got, ok, want)
			}
			if gate, ok := q.PopNext(); !ok || gate.ID != "gate" {
				t.Fatalf("dispatch of head barrier = %+v, %v", gate, ok)
			}
			if _, ok := q.PopNext(); ok {
				t.Fatal("dispatched b after it became the checked-out head")
			}
			if got, ok := q.CancelCheckout(); !ok || got == nil || !reflect.DeepEqual(*got, main) {
				t.Fatalf("cancel restored %+v, %v; want %+v", got, ok, main)
			}
			if got, ok := q.PopNext(); !ok || !reflect.DeepEqual(got, originalB) {
				t.Fatalf("dispatch after cancel = %+v, %v; want original b", got, ok)
			}
			if _, ok := q.NextDispatchable(); ok {
				t.Fatal("empty queue had a dispatchable block")
			}
			if _, ok := q.PopNext(); ok {
				t.Fatal("pop succeeded on an empty queue")
			}
		})
	}
}

func TestOrchestrationClear(t *testing.T) {
	for _, test := range []struct {
		name     string
		checkout bool
		main     DraftSnapshot
	}{
		{name: "no checkout"},
		{name: "checkout without stash", checkout: true},
		{name: "checkout with stash", checkout: true, main: orchestrationDraft()},
	} {
		t.Run(test.name, func(t *testing.T) {
			q := orchestrationQueue("a", "gate")
			if test.checkout {
				q.BeginCheckout("a", test.main)
			}
			restored := q.Clear()
			if q.Len() != 0 || q.Checkout != nil {
				t.Fatal("Clear left blocks or a checkout")
			}
			if test.main.HasContent() {
				if restored == nil || !reflect.DeepEqual(*restored, test.main) {
					t.Fatalf("Clear returned %+v, want %+v", restored, test.main)
				}
			} else if restored != nil {
				t.Fatalf("Clear returned %+v, want nil", restored)
			}
		})
	}
}

func TestCheckoutPreservesMessageLocalOffsets(t *testing.T) {
	block := TurnBlock{ID: "turn", Messages: []QueuedMessage{
		{
			Text: "首行\n请看 @猫",
			References: []TrackedRef{{
				Token: "@猫", ByteStart: 14, ByteEnd: 18, RuneStart: 6, RuneEnd: 8,
				Meta: map[string]string{"path": "猫"},
			}},
			Attachments: []QueuedAttachment{{ID: "a"}},
		},
		{Attachments: []QueuedAttachment{{ID: "b", Name: "报告.pdf"}}},
		{
			Text: "🚀 #模型\n第二行",
			References: []TrackedRef{{
				Token: "#模型", ByteStart: 5, ByteEnd: 12, RuneStart: 2, RuneEnd: 5,
			}},
			Attachments: []QueuedAttachment{{ID: "c"}},
		},
	}}
	q := OrchestrationQueue{Blocks: []TurnBlock{CloneTurnBlock(block)}}
	opened, ok := q.BeginCheckout(block.ID, DraftSnapshot{})
	if !ok {
		t.Fatal("cannot open merged turn")
	}
	if got := q.Checkout.MessagePreview(1); got != "报告.pdf" {
		t.Fatalf("attachment-only preview = %q", got)
	}
	draft := opened.Messages[0].draft()
	for _, index := range []int{1, 2, 0} {
		draft, ok = q.Checkout.SelectMessage(index, draft)
		if !ok || !reflect.DeepEqual(draft, block.Messages[index].draft()) {
			t.Fatalf("message %d: unexpected draft %+v", index, draft)
		}
		runes := []rune(draft.Text)
		for _, ref := range draft.References {
			if byBytes, byRunes := draft.Text[ref.ByteStart:ref.ByteEnd], string(runes[ref.RuneStart:ref.RuneEnd]); byBytes != ref.Token || byRunes != ref.Token {
				t.Errorf("offsets for %q selected %q by byte and %q by rune", ref.Token, byBytes, byRunes)
			}
		}
	}
	if _, ok := q.CommitCheckout(draft); !ok || !reflect.DeepEqual(q.Blocks[0], block) {
		t.Fatalf("round trip changed messages: %+v", q.Blocks)
	}
	draft.References[0].Meta["path"] = "changed"
	draft.Attachments[0].ID = "changed"
	if !reflect.DeepEqual(q.Blocks[0], block) {
		t.Fatal("saved messages share writable data with the editor")
	}
}

func TestOrchestrationMutationIsolation(t *testing.T) {
	for _, test := range []struct {
		name string
		get  func(*OrchestrationQueue, TurnBlock) TurnBlock
	}{
		{"enqueue result", func(_ *OrchestrationQueue, block TurnBlock) TurnBlock { return block }},
		{"dispatch preview", func(q *OrchestrationQueue, _ TurnBlock) TurnBlock { got, _ := q.NextDispatchable(); return got }},
		{"pop result", func(q *OrchestrationQueue, _ TurnBlock) TurnBlock { got, _ := q.PopNext(); return got }},
		{"remove result", func(q *OrchestrationQueue, block TurnBlock) TurnBlock { got, _ := q.Remove(block.ID); return got }},
	} {
		t.Run(test.name, func(t *testing.T) {
			var q OrchestrationQueue
			msg := orchestrationMessage("original")
			enqueued := q.EnqueueMessage(msg)
			stored := q.Blocks[0]
			msg.Text = "mutated input"
			msg.References[0].Meta["path"] = "mutated input"
			msg.Attachments[0].Name = "mutated input"
			result := test.get(&q, enqueued)
			result.Messages[0].Text = "mutated result"
			result.Messages[0].References[0].Meta["path"] = "mutated result"
			result.Messages[0].Attachments[0].Name = "mutated result"
			if want := orchestrationMessage("original"); !reflect.DeepEqual(stored.Messages[0], want) {
				t.Fatalf("stored payload changed to %+v, want %+v", stored.Messages[0], want)
			}
		})
	}
}

func cloneTestQueue(q *OrchestrationQueue) OrchestrationQueue {
	cloned := *q
	cloned.Blocks = make([]TurnBlock, len(q.Blocks))
	for i, b := range q.Blocks {
		cloned.Blocks[i] = CloneTurnBlock(b)
	}
	if q.Checkout != nil {
		session := *q.Checkout
		session.Original = CloneTurnBlock(session.Original)
		if session.StashedDraft != nil {
			draft := session.StashedDraft.Clone()
			session.StashedDraft = &draft
		}
		cloned.Checkout = &session
	}
	return cloned
}

func testQueueBlock(q *OrchestrationQueue, blockID string) (TurnBlock, bool) {
	idx := q.IndexOf(blockID)
	if idx < 0 {
		return TurnBlock{}, false
	}
	return CloneTurnBlock(q.Blocks[idx]), true
}

func TestCheckoutMessageEditsFollowReorderedTurn(t *testing.T) {
	for _, end := range []string{"save", "cancel", "switch turns"} {
		t.Run(end, func(t *testing.T) {
			q := orchestrationQueue("a", "b", "c", "d")
			if !q.MergeRange([]string{"c", "b", "a"}) {
				t.Fatal("cannot merge turns")
			}
			original, ok := q.BeginCheckout("a", orchestrationDraft())
			if !ok {
				t.Fatal("cannot begin checkout")
			}
			one := orchestrationDraft()
			one.References[0].Meta["path"] = "first"
			for _, index := range []int{-1, 0, 3} {
				if _, ok := q.Checkout.SelectMessage(index, one); ok {
					t.Fatalf("moved to invalid or active message %d", index)
				}
			}
			two, ok := q.Checkout.SelectMessage(1, one)
			if !ok || !reflect.DeepEqual(two, orchestrationDraft()) {
				t.Fatalf("second message = %+v", two)
			}
			one.References[0].Meta["path"] = "external"
			two.Attachments[0].Name = "edited"
			third, ok := q.Checkout.SelectMessage(2, two)
			if !ok || !reflect.DeepEqual(third, orchestrationDraft()) {
				t.Fatalf("third message = %+v", third)
			}
			two.Attachments[0].Name = "external"
			if !q.Reorder("d", 0) || !reflect.DeepEqual(q.Blocks[1], original) || !reflect.DeepEqual(q.Checkout.Original, original) {
				t.Fatalf("edits leaked into queue or original: %+v", q.Blocks)
			}
			again, ok := q.Checkout.SelectMessage(0, DraftSnapshot{})
			if !ok || again.References[0].Meta["path"] != "first" {
				t.Fatalf("lost first draft: %+v", again)
			}
			want := CloneTurnBlock(original)
			if end != "cancel" {
				want.Messages[0].References[0].Meta["path"] = "first"
				want.Messages[1].Attachments[0].Name = "edited"
			}
			var restored *DraftSnapshot
			switch end {
			case "save":
				restored, ok = q.CommitCheckout(again)
				want.Messages = want.Messages[:2]
			case "cancel":
				restored, ok = q.CancelCheckout()
			case "switch turns":
				if _, ok := q.BeginCheckout("d", again); !ok {
					t.Fatal("cannot switch turns")
				}
				restored, ok = q.CancelCheckout()
			}
			if !ok || restored == nil || !reflect.DeepEqual(*restored, orchestrationDraft()) {
				t.Fatalf("restored = %+v", restored)
			}
			requireBlockIDs(t, q, "d", "a")
			if !reflect.DeepEqual(q.Blocks[1], want) {
				t.Fatalf("saved turn = %+v, want %+v", q.Blocks[1], want)
			}
		})
	}
}

func TestSavedCheckoutMessageOwnership(t *testing.T) {
	var q OrchestrationQueue
	block := q.EnqueueMessage(QueuedMessage{Text: "first"})
	q.Blocks[0].Messages = append(q.Blocks[0].Messages, QueuedMessage{Text: "second"})
	q.BeginCheckout(block.ID, DraftSnapshot{})
	old := q.Checkout
	old.SelectMessage(1, DraftSnapshot{Text: "edited", Attachments: []QueuedAttachment{{Name: "kept"}}})
	q.CommitCheckout(DraftSnapshot{Text: "second"})
	stale, _ := old.SelectMessage(0, DraftSnapshot{})
	if len(stale.Attachments) > 0 {
		stale.Attachments[0].Name = "changed"
	}
	if got := q.Blocks[0].Messages[0].Attachments[0].Name; got != "kept" {
		t.Fatalf("saved file %q", got)
	}
}

func TestMergeSharedMessageStorage(t *testing.T) {
	for _, op := range []string{"auto", "merge", "range"} {
		t.Run(op, func(t *testing.T) {
			messages := []QueuedMessage{{ID: "one"}, {ID: "two"}, {ID: "three"}}
			q := orchestrationQueue("a", "b", "c")
			for i := range q.Blocks {
				q.Blocks[i].Messages = messages[i : i+1]
			}
			want := []string{"one", "three", "two"}
			switch op {
			case "auto":
				q.Blocks[0].Source = TurnSourceAgentCallback
				q.EnqueueMessageWithPolicy(QueuedMessage{ID: "four"}, TurnSourceAgentCallback, QueuePriorityAgentFirst, true)
				want = []string{"one", "four", "two", "three"}
			case "merge":
				if !q.Merge("c", "a") {
					t.Fatal("merge failed")
				}
			case "range":
				if !q.MergeRange([]string{"c", "a"}) {
					t.Fatal("merge failed")
				}
			}
			var got []string
			for block, ok := q.PopNext(); ok; block, ok = q.PopNext() {
				for _, msg := range block.Messages {
					got = append(got, msg.ID)
				}
			}
			if !slices.Equal(got, want) {
				t.Fatalf("dispatched %q, want %q", got, want)
			}
		})
	}
}
