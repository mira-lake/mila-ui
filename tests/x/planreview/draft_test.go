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

func TestEscapeCloseAndCancel(t *testing.T) {
	f := mountReview(t)
	f.selectBlock("First paragraph", false, "Comment")
	f.Type("Keep")
	f.Key(0, ui.KeyEscape)
	f.SettleFrames(3)
	if !f.visible.Peek() || !f.HasText("Keep") {
		t.Fatal("escape dropped draft or closed panel")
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
	f.Key(0, ui.KeyEscape)
	f.SettleFrames(4)
	f.MustAccessByRole(ui.RoleButton, "Edit comment · Check this step")
	if after := f.MustFind("First paragraph"); after.X != before.X || after.W != before.W {
		t.Fatalf("marker changed the reading column: %v to %v", before, after)
	}
	if node, ok := f.AccessByRole(ui.RoleGroup, "Review"); !ok || node.Bounds.X < 440 {
		t.Fatal("panel lost its accessible name")
	}
}

func TestEscapeAfterLeavingDraft(t *testing.T) {
	f := mountReview(t)
	f.selectBlock("First paragraph", false, "Comment")
	f.Type("Retain")
	f.MustFocus("Close panel")
	f.Key(0, ui.KeyEscape)
	f.SettleFrames(4)
	if !f.visible.Peek() || !f.HasText("Retain") {
		t.Fatal("escape closed the panel or discarded the note")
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
	if !h.HasExactText("Updated") || h.HasExactText("Done") {
		t.Fatal("draft not saved")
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
