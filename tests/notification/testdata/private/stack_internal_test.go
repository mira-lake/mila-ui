package notification

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestFirstSeenMapRemainsBoundedUnderStickyToastChurn(t *testing.T) {
	var state State
	var ctx *ui.Context
	tt := ui.NewTesterWith(func() {
		ctx = ui.Current()
		Viewport(&state, NotificationViewportOptions{})
	}, 480, 320, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: true}})
	defer tt.Close()

	state.Show(Notice{ID: "sticky", Title: "Sticky", Duration: -1})
	tt.Frame()

	// Churn 500 managed notifications while the sticky notice keeps the stack non-empty.
	for i := 0; i < 500; i++ {
		id := fmt.Sprintf("managed-%d", i)
		state.Show(Notice{ID: id, Title: id, Duration: -1})
		tt.Frame()
		state.Dismiss(id)
		tt.Frame()
	}
	if got := len(state.vp.firstSeen); got != 1 {
		t.Fatalf("managed churn leaked firstSeen entries: len=%d, want 1", got)
	}

	// Churn 500 native toasts while the sticky notice keeps the stack non-empty.
	for i := 0; i < 500; i++ {
		id := fmt.Sprintf("native-%d", i)
		ctx.AddToast(ui.Toast{ID: id, Title: id, Timeout: -1})
		tt.Frame()
		ctx.CloseToast(id)
		tt.Frame()
	}
	maxWant := 1 + maxDormantFirstSeen
	if got := len(state.vp.firstSeen); got > maxWant {
		t.Fatalf("native churn leaked firstSeen entries: len=%d, want <= %d", got, maxWant)
	}
}

func TestQuietRemovalPreservesHoldSnapshotForSameIDRemount(t *testing.T) {
	var state State
	var ctx *ui.Context
	tt := ui.NewTesterWith(func() {
		ctx = ui.Current()
		Viewport(&state, NotificationViewportOptions{
			Stack:     StackExpanded,
			Placement: TopEnd,
		})
	}, 480, 360, ui.TesterOptions{Preferences: ui.Preferences{ReduceMotion: false}})
	defer tt.Close()

	ctx.AddToast(ui.Toast{ID: "n1", Title: "First", Timeout: -1})
	ctx.AddToast(ui.Toast{ID: "n2", Title: "Middle", Timeout: -1})
	ctx.AddToast(ui.Toast{ID: "n3", Title: "Third", Timeout: -1})
	tt.Frame()

	vp := state.vp
	cards := vp.cardsSig.Peek()
	if len(cards) != 3 {
		t.Fatalf("expected 3 mounted cards, got %d", len(cards))
	}
	// Simulate hovered state and give middle card a prior held slot with cardHasExit=true.
	vp.hoveredSig.Set(true)
	mid := cards[1]
	const held = float32(72)
	mid.holdSpace.Jump(held)
	mid.sliding.Set(false)
	vp.setCardHasExit(mid.seq, true)

	// Quiet cleanup runs ahead of same-ID registerCard in the same update batch.
	vp.cleanupCard(mid.seq)
	if vp.isCardSeqMounted(mid.seq) {
		t.Fatal("expected old card removed by quiet cleanup")
	}

	// Remount same ID via AddToast within the same batch before c.Post drains.
	ctx.AddToast(ui.Toast{ID: "n2", Title: "Middle v2", Timeout: -1})
	var remounted mountedCard
	for _, c := range vp.cardsSig.Peek() {
		if c.id == "n2" {
			remounted = c
			break
		}
	}
	if remounted.holdSpace == nil {
		t.Fatal("missing remounted n2 card")
	}
	if got := remounted.holdSpace.Peek(); got != held {
		t.Fatalf("same-ID remount after quiet removal lost held space: got %.1f, want %.1f", got, held)
	}
	if remounted.sliding.Peek() {
		t.Fatal("hovered remount unexpectedly started sliding")
	}

	// Verify mid-collapse sliding hold snapshot also transfers across quiet removal.
	vp.hoveredSig.Set(false)
	remounted.holdSpace.Jump(36)
	remounted.sliding.Set(true)
	vp.setCardHasExit(remounted.seq, true)
	vp.cleanupCard(remounted.seq)
	ctx.AddToast(ui.Toast{ID: "n2", Title: "Middle v3", Timeout: -1})
	var slidingCard mountedCard
	for _, c := range vp.cardsSig.Peek() {
		if c.id == "n2" {
			slidingCard = c
			break
		}
	}
	if slidingCard.holdSpace == nil || slidingCard.holdSpace.Peek() <= 0 || !slidingCard.sliding.Peek() {
		t.Fatalf("mid-collapse quiet removal did not resume slide: hold=%.1f sliding=%v",
			slidingCard.holdSpace.Peek(), slidingCard.sliding.Peek())
	}

	// Hover freeze must take precedence over sliding when remounting while hovered.
	vp.hoveredSig.Set(true)
	slidingCard.holdSpace.Jump(44)
	slidingCard.sliding.Set(true)
	vp.setCardHasExit(slidingCard.seq, true)
	vp.cleanupCard(slidingCard.seq)
	ctx.AddToast(ui.Toast{ID: "n2", Title: "Middle v4", Timeout: -1})
	var frozenCard mountedCard
	for _, c := range vp.cardsSig.Peek() {
		if c.id == "n2" {
			frozenCard = c
			break
		}
	}
	if frozenCard.holdSpace == nil || frozenCard.holdSpace.Peek() != 44 || frozenCard.sliding.Peek() {
		t.Fatalf("hovered remount did not freeze sliding snapshot: hold=%.1f sliding=%v",
			frozenCard.holdSpace.Peek(), frozenCard.sliding.Peek())
	}

	// Without a same-ID remount, c.Post must clear the quiet hold snapshot.
	vp.setCardHasExit(frozenCard.seq, true)
	vp.cleanupCard(frozenCard.seq)
	tt.Frame()
	if len(vp.recentHolds) != 0 {
		t.Fatalf("expected recentHolds cleared after batch Post, got len=%d", len(vp.recentHolds))
	}
}
