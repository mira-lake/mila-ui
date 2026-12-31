package planreview_test

import (
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/x/planreview"
)

type reviewFixture struct {
	*testkit.Harness
	state   planreview.State
	plan    *ui.Signal[*planreview.Plan]
	visible *ui.Signal[bool]
	sent    []planreview.Decision
}

func mountReview(t *testing.T) *reviewFixture {
	f := &reviewFixture{plan: ui.NewSignal(ready("Summary\n\nFirst paragraph\n\nSecond paragraph\n\nThird paragraph")), visible: ui.NewSignal(true)}
	f.Harness = testkit.New(t, func() {
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			ui.Column().Style(s.Width(440)).Children(func() {
				planreview.Card(&f.state, planreview.CardOptions{Plan: f.plan.Get, OnOpen: func() { f.visible.Set(true) }, OnDecide: func(d planreview.Decision) { f.sent = append(f.sent, d) }})
			})
			ui.Show(f.visible, func() {
				ui.Column().Style(s.Width(360), s.Height(s.Fill)).Children(func() {
					planreview.Panel(&f.state, planreview.PanelOptions{Plan: f.plan.Get, OnClose: func() { f.visible.Set(false) }})
				})
			})
		})
	}, testkit.WithSize(800, 620), testkit.WithReduceMotion(true))
	f.SetLocale("en")
	f.SettleFrames(4)
	return f
}

func (f *reviewFixture) selectBlock(label string, up bool, action string) {
	b := f.MustFind(label)
	x, y := b.X+44, b.Y+10
	endX, endY := x+80, y+65
	if up {
		endX, endY = 400, y-65
	}
	f.DragBetween(x, y, endX, endY, 6)
	f.SettleFrames(4)
	f.MustClick(action)
	f.SettleFrames(4)
}

func TestReleaseOutsideAndCompleteDraft(t *testing.T) {
	f := mountReview(t)
	f.selectBlock("First paragraph", false, "Edit block")
	f.Key(ui.Ctrl, ui.KeyA)
	f.Type("Changed")
	f.selectBlock("Second paragraph", true, "Comment")
	f.Type("Before")
	f.selectBlock("Third paragraph", false, "Comment")
	f.Type("After")
	f.MustClick("Ask AI to revise")
	if len(f.sent) != 1 {
		t.Fatal("lost decision")
	}
	d := f.sent[0]
	if !strings.Contains(d.Markdown, "Changed") || len(d.Comments) != 2 || d.Comments[0].Text != "Before" || d.Comments[1].Text != "After" || d.Comments[0].Start != 0 || d.Comments[1].End != len("Third paragraph") {
		t.Fatalf("%+v", d)
	}
	republish(f.plan)
	f.SettleFrames(3)
	f.MustClick("Edit comment · Before")
	f.SettleFrames(3)
	f.Key(ui.Ctrl, ui.KeyA)
	f.Type("Updated")
	f.Key(0, ui.KeyEscape)
	f.SettleFrames(3)
	f.MustClick("Run plan")
	if f.sent[1].Comments[0].Text != "Updated" {
		t.Fatalf("%+v", f.sent[1])
	}
	republish(f.plan)
	f.SettleFrames(3)
	f.MustClick("Delete comment")
	f.SettleFrames(3)
	f.MustClick("Run plan")
	if len(f.sent[2].Comments) != 1 || f.sent[2].Comments[0].Text != "After" {
		t.Fatal("wrong comment removed")
	}
}

func TestSaveCloseAndCancel(t *testing.T) {
	f := mountReview(t)
	f.selectBlock("First paragraph", false, "Comment")
	f.Type("Keep")
	f.Key(ui.Ctrl, ui.KeyEnter)
	f.SettleFrames(3)
	if !f.visible.Peek() || !f.HasText("Keep") {
		t.Fatal("Ctrl+Enter dropped draft or closed panel")
	}
	f.selectBlock("Second paragraph", false, "Comment")
	f.Type("Discard")
	f.MustClick("Cancel")
	f.SettleFrames(3)
	f.selectBlock("Third paragraph", true, "Edit block")
	f.Key(ui.Ctrl, ui.KeyA)
	f.Type("Changed")
	f.MustClick("Close panel")
	f.SettleFrames(3)
	if f.visible.Peek() {
		t.Fatal("panel not closed")
	}
	f.MustClick("Open plan")
	f.SettleFrames(3)
	f.MustClick("Edited · Compare")
	f.SettleFrames(3)
	f.MustClick("Back to plan")
	f.SettleFrames(3)
	f.selectBlock("Second paragraph", false, "Comment")
	f.MustClick("Run plan")
	if len(f.sent) != 1 || !strings.HasSuffix(f.sent[0].Markdown, "Changed") || len(f.sent[0].Comments) != 1 || f.sent[0].Comments[0].Text != "Keep" {
		t.Fatalf("%+v", f.sent)
	}
}

func TestIncompleteFenceKeepsFocusAndBlocksDecision(t *testing.T) {
	f := mountReview(t)
	f.selectBlock("First paragraph", false, "Edit block")
	f.Key(ui.Ctrl, ui.KeyA)
	f.Type("~~~go\nwork")
	f.MustClick("Run plan")
	f.SettleFrames(3)
	f.MustClick("Close panel")
	f.SettleFrames(3)
	if len(f.sent) != 0 || !f.visible.Peek() || !f.HasText("Close the unfinished block") {
		t.Fatal("invalid draft escaped")
	}
	f.Key(ui.Ctrl, ui.KeyA)
	f.Type("Corrected")
	f.MustClick("Run plan")
	if len(f.sent) != 1 || !strings.Contains(f.sent[0].Markdown, "Corrected") {
		t.Fatalf("%+v", f.sent)
	}
}

func TestDecisionWithDraftStillBoundToPress(t *testing.T) {
	f := mountReview(t)
	f.selectBlock("First paragraph", false, "Comment")
	f.Type("Old")
	pt := testkit.AccessCenter(f.MustAccessByRole(ui.RoleButton, "Run plan"))
	f.Press(pt, 0)
	p := *f.plan.Peek()
	p.Version = "next"
	f.plan.Set(&p)
	f.Frame()
	f.Release(pt)
	if len(f.sent) != 0 {
		t.Fatal("decision crossed versions")
	}
	f.MustClick("Run plan")
	if len(f.sent) != 1 || len(f.sent[0].Comments) != 0 {
		t.Fatal("draft crossed versions")
	}
}

func TestPanelKeepsReadingWidthWithMarkers(t *testing.T) {
	f := mountReview(t)
	if !f.HasExactText("Plan") || !f.HasExactText("Your decision") {
		t.Fatal("missing panel or status")
	}
	before := f.MustFind("First paragraph")
	f.selectBlock("First paragraph", false, "Comment")
	f.Type("Check this step")
	f.Key(ui.Super, ui.KeyEnter)
	f.SettleFrames(4)
	f.MustAccessByRole(ui.RoleButton, "Edit comment · Check this step")
	if after := f.MustFind("First paragraph"); after.X != before.X || after.W != before.W {
		t.Fatalf("marker changed the reading column: %v to %v", before, after)
	}
	if node, ok := f.AccessByRole(ui.RoleGroup, "Review"); !ok || node.Bounds.X < 440 {
		t.Fatal("panel lost its accessible name")
	}
}

func TestBlockDraftShortcuts(t *testing.T) {
	f := mountReview(t)
	f.selectBlock("First paragraph", false, "Edit block")
	f.Key(ui.Ctrl, ui.KeyA)
	f.Type("Updated")
	f.Key(ui.Ctrl, ui.KeyEnter)
	f.SettleFrames(4)
	if !f.HasExactText("Updated") || f.HasText("Done") {
		t.Fatal("Ctrl+Enter did not save the edit")
	}
	f.Key(0, ui.KeyEnter)
	f.SettleFrames(3)
	f.Key(ui.Ctrl, ui.KeyA)
	f.Type("~~~go")
	testkit.AssertButtonOrder(t, ui.LeftToRight, f.MustFind("Cancel"), f.MustFind("Done"))
	f.Key(0, ui.KeyEscape)
	f.SettleFrames(4)
	if !f.HasExactText("Updated") || f.HasText("Done") || !f.visible.Peek() {
		t.Fatal("Escape did not discard an incomplete block")
	}
	f.Key(0, ui.KeyEscape)
	if f.visible.Peek() {
		t.Fatal("second Escape did not close the panel")
	}
}

func TestHeldEscapeAfterPanelClose(t *testing.T) {
	f := mountReview(t)
	const header = "Plan Review Your decision"
	f.MustFocus("Close panel")
	f.KeyPress(0, ui.KeyEscape)
	f.SettleFrames(3)
	f.KeyRepeat(0, ui.KeyEscape)
	f.KeyRelease(0, ui.KeyEscape)
	if f.visible.Peek() || !f.MustAccessByRole(ui.RoleDisclosure, header).Expanded || !f.Focused("Open plan") {
		t.Fatal("held Escape collapsed the card or lost focus after closing the panel")
	}
	f.Key(0, ui.KeyEscape)
	if f.MustAccessByRole(ui.RoleDisclosure, header).Expanded {
		t.Fatal("fresh Escape did not collapse the card")
	}
}

func TestEscapeAfterLeavingDraft(t *testing.T) {
	f := mountReview(t)
	f.selectBlock("First paragraph", false, "Comment")
	f.Type("Retain")
	f.MustFocus("Close panel")
	f.Key(0, ui.KeyEscape)
	f.SettleFrames(4)
	if !f.visible.Peek() || f.HasText("Retain") || f.HasText("Done") {
		t.Fatal("escape closed the panel or retained the note")
	}
	f.Key(0, ui.KeyEnter)
	f.SettleFrames(4)
	if f.MustAccessByRole(ui.RoleTextField, "Edit block").Value != "First paragraph" {
		t.Fatal("wrong focus")
	}
}

func TestEmptyComment(t *testing.T) {
	for _, done := range []bool{true, false} {
		f := mountReview(t)
		f.selectBlock("First paragraph", false, "Comment")
		f.Type("Review")
		f.MustClick("Done")
		f.SettleFrames(4)
		f.MustClick("Edit comment · Review")
		f.SettleFrames(4)
		f.Key(ui.Ctrl, ui.KeyA)
		f.Type("   ")
		f.SettleFrames(3)
		if done {
			f.MustClick("Done")
			f.SettleFrames(3)
		}
		if f.HasText("1 comment") || f.HasText("Your feedback will be included") {
			t.Error("counted empty comment")
		}
		f.MustClick("Run plan")
		if len(f.sent) != 1 || len(f.sent[0].Comments) != 0 {
			t.Errorf("empty comment in decision: %+v", f.sent)
		}
	}
}

func TestWholeBlockComment(t *testing.T) {
	f := mountReview(t)
	f.plan.Set(ready("Summary\n\n# Read **this**"))
	f.SettleFrames(4)
	b := f.MustFind("Read this")
	f.ClickAt(ui.Point{X: b.X + 2, Y: b.Y + 8})
	f.Key(ui.Ctrl, ui.KeyK)
	f.SettleFrames(4)
	f.Type("Check")
	f.MustClick("Run plan")
	if len(f.sent) != 1 || len(f.sent[0].Comments) != 1 || f.sent[0].Comments[0].Quote != "Read this" {
		t.Fatalf("%+v", f.sent)
	}
}

func TestEscapeWithoutCloseHandler(t *testing.T) {
	p := ready("First")
	var st planreview.State
	h := testkit.New(t, func() { planreview.Panel(&st, planreview.PanelOptions{Plan: func() *planreview.Plan { return p }}) }, testkit.WithSize(400, 430))
	h.SetLocale("en")
	h.SettleFrames(3)
	b := h.MustFind("First")
	h.ClickAt(ui.Point{X: b.X + 2, Y: b.Y + 8})
	h.Key(0, ui.KeyEnter)
	h.SettleFrames(3)
	h.Key(ui.Ctrl, ui.KeyA)
	h.Type("Updated")
	h.MustFocus("Done")
	h.Key(0, ui.KeyEscape)
	h.SettleFrames(3)
	if !h.HasExactText("First") || h.HasExactText("Updated") || h.HasExactText("Done") {
		t.Fatal("Escape did not discard the draft")
	}
	h.Key(0, ui.KeyEnter)
	h.SettleFrames(3)
	h.MustAccessByRole(ui.RoleTextField, "Edit block")
}

func TestMarkerDuringEditDoesNotStealFocusLater(t *testing.T) {
	f := mountReview(t)
	p := f.plan.Peek()
	if !f.state.Restore(p, planreview.Decision{ID: p.ID, Version: p.Version, Comments: []planreview.Comment{{Offset: 9, Quote: "First", End: 5, Text: "Feedback"}}}) {
		t.Fatal("restore failed")
	}
	f.SettleFrames(4)
	f.selectBlock("First paragraph", false, "Edit block")
	f.MustClick("#1")
	f.SettleFrames(3)
	f.MustClick("Cancel")
	f.SettleFrames(5)
	for _, n := range f.AccessAll() {
		if n.Name == "#1" && n.Focused {
			t.Fatal("marker stole focus")
		}
	}
}

func TestDraftCompositionKeys(t *testing.T) {
	for _, action := range []string{"Edit block", "Comment"} {
		t.Run(action, func(t *testing.T) {
			f := mountReview(t)
			f.selectBlock("First paragraph", false, action)
			f.Key(ui.Ctrl, ui.KeyA)
			f.Type("Draft")
			f.Compose("ni", 2)
			// KeyPress delivers the raw press even during composition, unlike Key.
			for _, key := range []struct {
				mods ui.Modifiers
				key  ui.Key
			}{{ui.Ctrl, ui.KeyEnter}, {ui.Super, ui.KeyEnter}, {0, ui.KeyEscape}} {
				f.KeyPress(key.mods, key.key)
				f.KeyRelease(key.mods, key.key)
				if !f.Focused(action) {
					t.Fatalf("candidate key %v ended editing", key.key)
				}
			}
			f.Compose("", 0)
			if got := f.MustAccessByRole(ui.RoleTextField, action).Value; got != "Draft" {
				t.Fatalf("composition changed draft: %q", got)
			}
			f.Key(0, ui.KeyEscape)
			if f.HasText("Done") || !f.visible.Peek() {
				t.Fatal("fresh Escape did not cancel only the draft")
			}
		})
	}
}

func TestSelectionEscapeAfterFocusMoves(t *testing.T) {
	for _, target := range []string{"reader", "Close panel", "Comment"} {
		t.Run(target, func(t *testing.T) {
			f := mountReview(t)
			b := f.MustFind("First paragraph")
			f.DragBetween(b.X+12, b.Y+10, b.X+84, b.Y+10, 6)
			f.SettleFrames(4)
			if target == "reader" {
				f.Key(ui.Shift, ui.KeyEscape)
			} else {
				f.MustFocus(target)
			}
			f.MustAccessByRole(ui.RoleButton, "Comment")
			f.KeyPress(0, ui.KeyEscape)
			f.KeyRepeat(0, ui.KeyEscape)
			f.KeyRelease(0, ui.KeyEscape)
			f.SettleFrames(3)
			if _, open := f.AccessByRole(ui.RoleButton, "Comment"); open || !f.visible.Peek() {
				t.Fatal("Escape did not dismiss only the menu")
			}
			f.Key(0, ui.KeyEnter)
			f.SettleFrames(3)
			if f.MustAccessByRole(ui.RoleTextField, "Edit block").Value != "First paragraph" {
				t.Fatal("selection menu did not return focus to its block")
			}
		})
	}
}

func TestHeldEscapeStopsAtDraft(t *testing.T) {
	for _, host := range []string{"panel", "dialog"} {
		t.Run(host, func(t *testing.T) {
			var st planreview.State
			p := ready("First")
			open := ui.NewSignal(true)
			h := testkit.New(t, func() {
				o := planreview.PanelOptions{Plan: func() *planreview.Plan { return p }}
				if host == "dialog" {
					ui.DialogBase(open, func(_, panel ui.Element) {
						panel.Style(s.Size(380, 400))
						planreview.Panel(&st, o)
					})
				} else {
					o.OnClose = func() { open.Set(false) }
					planreview.Panel(&st, o)
				}
			}, testkit.WithSize(500, 500), testkit.WithReduceMotion(true))
			h.SetLocale("en")
			h.SettleFrames(3)
			h.MustClick("First")
			h.Key(0, ui.KeyEnter)
			h.SettleFrames(3)
			h.MustAccessByRole(ui.RoleTextField, "Edit block")
			h.KeyPress(0, ui.KeyEscape)
			h.SettleFrames(3)
			h.KeyRepeat(0, ui.KeyEscape)
			h.KeyRelease(0, ui.KeyEscape)
			if !open.Peek() || h.HasText("Done") {
				t.Fatal("held Escape did not stop after canceling the draft")
			}
			h.Key(0, ui.KeyEscape)
			if open.Peek() {
				t.Fatal("fresh Escape did not close host")
			}
		})
	}
}

func TestReadOnlyEscapeIgnoresRetiredDraft(t *testing.T) {
	f := mountReview(t)
	f.selectBlock("First paragraph", false, "Edit block")
	f.Key(ui.Ctrl, ui.KeyA)
	f.Type("~~~go")
	p := *f.plan.Peek()
	p.Phase = planreview.Decided
	f.plan.Set(&p)
	f.SettleFrames(3)
	f.MustFocus("Close panel")
	f.Key(0, ui.KeyEscape)
	if f.visible.Peek() {
		t.Fatal("retired draft intercepted Escape")
	}
	next := p
	next.Phase = planreview.Ready
	f.plan.Set(&next)
	f.visible.Set(true)
	f.SettleFrames(4)
	if f.HasText("Done") || !f.HasText("First paragraph") {
		t.Fatal("returning to Ready revived the retired draft")
	}
}

func TestReadOnlyEscapePreservesScroll(t *testing.T) {
	var state planreview.State
	plan := ui.NewSignal(ready("First paragraph\n\n" + strings.Repeat("Another step.\n\n", 40)))
	h := testkit.New(t, func() {
		planreview.Panel(&state, planreview.PanelOptions{Plan: plan.Get, OnClose: func() {}})
	}, testkit.WithSize(400, 360), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.SettleFrames(3)
	h.MustClick("First paragraph")
	h.Key(ui.Ctrl, ui.KeyK)
	h.SettleFrames(3)
	h.MustAccessByRole(ui.RoleTextField, "Comment")
	p := *plan.Peek()
	p.Phase = planreview.Submitting
	plan.Set(&p)
	h.SettleFrames(3)
	h.MustFocus("Close panel")
	h.Scroll(ui.Point{X: 140, Y: 180}, 0, 540)
	h.SettleFrames(3)
	y := h.MustFind("First paragraph").Y
	h.Key(0, ui.KeyEscape)
	h.SettleFrames(3)
	if after := h.MustFind("First paragraph").Y; y >= 0 || after != y {
		t.Fatalf("read-only Escape changed scroll position: %g to %g", y, after)
	}
}

func TestHeldDraftSave(t *testing.T) {
	for _, mods := range []ui.Modifiers{ui.Ctrl, ui.Super} {
		var st planreview.State
		p := ready("First")
		sent := 0
		h := testkit.New(t, func() {
			ui.Column().Style(s.Size(360, 420)).OnShortcut(mods, ui.KeyEnter, func() { sent++ }).Children(func() {
				planreview.Panel(&st, planreview.PanelOptions{Plan: func() *planreview.Plan { return p }})
			})
		}, testkit.WithSize(400, 480))
		h.SetLocale("en")
		h.SettleFrames(3)
		h.MustClick("First")
		h.Key(0, ui.KeyEnter)
		h.SettleFrames(3)
		h.Key(ui.Ctrl, ui.KeyA)
		h.Type("~~~go")
		h.KeyPress(mods, ui.KeyEnter)
		if !h.HasText("Close the unfinished block") || !h.Focused("Edit block") {
			t.Fatal("save did not reject the unclosed fence")
		}
		h.Key(ui.Ctrl, ui.KeyA)
		h.Type("Corrected")
		h.KeyRepeat(mods, ui.KeyEnter)
		h.KeyRelease(mods, ui.KeyEnter)
		if !h.Focused("Edit block") || !h.HasText("Done") {
			t.Fatal("repeat saved a corrected draft")
		}
		h.KeyPress(mods, ui.KeyEnter)
		h.SettleFrames(3)
		h.KeyRepeat(mods, ui.KeyEnter)
		h.KeyRelease(mods, ui.KeyEnter)
		if sent != 0 || !h.HasExactText("Corrected") || h.HasText("Done") {
			t.Fatalf("held save leaked or failed: host actions=%d", sent)
		}
		h.Key(mods, ui.KeyEnter)
		if sent != 1 {
			t.Fatal("fresh shortcut did not reach host")
		}
	}
}

func TestCompareKeepsRestoreAwayFromToggle(t *testing.T) {
	f := mountReview(t)
	f.selectBlock("First paragraph", false, "Edit block")
	f.Type("Changed")
	f.MustClick("Done")
	f.SettleFrames(4)
	compare := f.MustAccessNamed("Edited · Compare").Bounds
	f.MustClick("Edited · Compare")
	f.SettleFrames(4)
	restore := f.MustAccessNamed("Restore").Bounds
	if !restore.Intersect(compare).Empty() {
		t.Fatalf("compare %v became restore %v", compare, restore)
	}
}

func TestRepeatSelectionAfterCancel(t *testing.T) {
	f := mountReview(t)
	for i := range 2 {
		b := f.MustFind("First paragraph")
		f.DragBetween(b.X+3, b.Y+10, b.X+60, b.Y+10, 6)
		if i == 0 {
			f.SettleFrames(4)
		}
		f.MustClick("Comment")
		f.SettleFrames(4)
		f.Type("Draft")
		f.MustClick("Cancel")
		f.SettleFrames(4)
	}
}

func TestLastCommentShowsActions(t *testing.T) {
	f := mountReview(t)
	f.Resize(800, 300)
	f.SettleFrames(4)
	b := f.MustFind("Third paragraph")
	f.ClickAt(b.Center())
	f.Key(ui.Ctrl, ui.KeyK)
	f.SettleFrames(6)
	done := f.MustAccessNamed("Done").Bounds
	if done.H == 0 || done.Y+done.H > f.MustFind("Select text to edit or comment").Y {
		t.Fatalf("last draft actions outside viewport: %v", done)
	}
}

func TestPanelReturnsFocusAfterUncoveringCard(t *testing.T) {
	var state planreview.State
	p := ready("First")
	plan := func() *planreview.Plan { return p }
	open := ui.NewSignal(false)
	h := testkit.New(t, func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			planreview.Card(&state, planreview.CardOptions{Plan: plan, OnOpen: func() { open.Set(true) }}).IgnoreInput(open.Get)
			ui.Show(open.Get, func() {
				planreview.Panel(&state, planreview.PanelOptions{Plan: plan, OnClose: func() { open.Set(false) }})
			})
		})
	}, testkit.WithSize(500, 720), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.MustClick("Open plan")
	h.MustFocus("Close panel")
	h.Key(0, ui.KeyEscape)
	h.SettleFrames(3)
	if open.Peek() || !h.Focused("Open plan") {
		t.Fatal("closing the overlay lost the plan opener")
	}
}
