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
	if len(f.sent) != 0 || !f.visible.Peek() || !f.HasText("Close the code fence") {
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
