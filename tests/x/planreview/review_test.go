package planreview_test

import (
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/x/planreview"
)

func ready(src string) *planreview.Plan {
	return &planreview.Plan{ID: "id", Version: "1", Title: "Review", Markdown: src, Phase: planreview.Ready}
}

func TestExactReplacement(t *testing.T) {
	const src = "# Title  \r\n\r\nfirst\r\n\r\n- [x] a\r\n  - b\r\n\r\n~~~js\r\n1\r\n~~~\r\n\r\nlast  "
	p := ready(src)
	var st planreview.State
	var got planreview.Decision
	h := testkit.New(t, func() {
		planreview.Card(&st, planreview.CardOptions{Plan: func() *planreview.Plan { return p }, OnDecide: func(d planreview.Decision) { got = d }})
	}, testkit.WithSize(480, 500))
	h.SetLocale("en")
	off := strings.Index(src, "first")
	if st.Replace(p, off, "```go\nbad") {
		t.Fatal("unclosed fence")
	}
	for _, replacement := range []string{"two\n\nblocks", "", "first"} {
		if !st.Replace(p, off, replacement) {
			t.Fatal("missing block")
		}
		h.Frame()
		h.MustClick("Run plan")
		if got.Markdown != strings.Replace(src, "first", replacement, 1) || got.Changed != (replacement != "first") {
			t.Fatalf("%+v", got)
		}
	}
}

func TestVersionAndRetry(t *testing.T) {
	p := ui.NewSignal(ready("source"))
	var st planreview.State
	var got []planreview.Decision
	h := testkit.New(t, func() {
		planreview.Card(&st, planreview.CardOptions{Plan: p.Get, OnDecide: func(d planreview.Decision) {
			got = append(got, d)
			x := *p.Peek()
			x.Phase = planreview.Submitting
			p.Set(&x)
		}})
	}, testkit.WithSize(420, 600))
	h.SetLocale("en")
	h.Frame()
	st.SetOverall(p.Peek(), "before")
	h.Frame()
	x := testkit.AccessCenter(h.MustAccessByRole(ui.RoleButton, "Run plan"))
	h.Press(x, 0)
	next := *p.Peek()
	next.Version = "2"
	p.Set(&next)
	h.Frame()
	h.Release(x)
	if len(got) > 0 || h.HasText("before") {
		t.Fatal("version leak")
	}
	point := testkit.AccessCenter(h.MustAccessByRole(ui.RoleButton, "Run plan"))
	h.Press(point, 0)
	busy := next
	busy.Phase = planreview.Submitting
	p.Set(&busy)
	h.Frame()
	p.Set(&next)
	h.Frame()
	h.Release(point)
	if len(got) != 0 {
		t.Fatal("phase changed during press")
	}
	st.SetOverall(&next, "keep")
	st.Replace(&next, 0, "edited")
	h.Frame()
	h.MustClick("Run plan")
	h.Frame()
	if h.HasExactText("Run plan") {
		t.Fatal("still active")
	}
	retry := next
	retry.Error = "Offline"
	p.Set(&retry)
	h.Frame()
	h.MustClick("Run plan")
	if len(got) != 2 || got[1].Overall != "keep" || got[1].Markdown != "edited" {
		t.Fatalf("%+v", got)
	}
	got[0].Edits[0].Replacement = "different"
	if got[1].Edits[0].Replacement != "edited" {
		t.Fatal("shared edits")
	}
}

func TestSelectionAndRemount(t *testing.T) {
	p := ready("echo echo\n\necho echo")
	var st planreview.State
	var got planreview.Decision
	visible := ui.NewSignal(true)
	read := func() *planreview.Plan { return p }
	h := testkit.New(t, func() {
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			ui.Column().Style(s.Width(440)).Children(func() {
				planreview.Card(&st, planreview.CardOptions{Plan: read, OnDecide: func(d planreview.Decision) { got = d }})
			})
			ui.Show(visible, func() {
				ui.Column().Style(s.Width(360), s.Height(s.Fill)).Children(func() { planreview.Panel(&st, planreview.PanelOptions{Plan: read}) })
			})
		})
	}, testkit.WithSize(800, 620), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.SettleFrames(4)
	h.DragBetween(497, 130, 560, 130, 6)
	h.SettleFrames(5)
	if !h.HasExactText("Comment") {
		t.Fatalf("selection: %v", h.AccessAll())
	}
	h.MustClick("Comment")
	h.SettleFrames(3)
	h.Type("keep this")
	h.MustClick("Done")
	visible.Set(false)
	h.Frame()
	visible.Set(true)
	h.SettleFrames(3)
	h.MustClick("Run plan")
	if len(got.Comments) != 1 || got.Comments[0].Offset != 11 || got.Comments[0].Start != 5 || got.Comments[0].Quote != "echo" {
		t.Fatalf("%+v", got)
	}
	st.Replace(p, 11, "two echo echo")
	h.Frame()
	h.MustClick("Run plan")
	if got.Comments[0].SourceChanged || got.Comments[0].Start != 9 {
		t.Fatalf("shift: %+v", got)
	}
	st.Replace(p, 11, "echo")
	h.Frame()
	h.MustClick("Run plan")
	if !got.Comments[0].SourceChanged {
		t.Fatal("ambiguous duplicate was reattached")
	}
	st.Replace(p, 11, "gone")
	h.Frame()
	h.MustClick("Ask AI to revise")
	if !got.Comments[0].SourceChanged || got.Comments[0].Text != "keep this" {
		t.Fatalf("%+v", got)
	}
}

func TestIdleAndUnmount(t *testing.T) {
	var st planreview.State
	p := ui.NewSignal(ready("Review the plan"))
	testkit.AssertStandardIdleAndUnmount(t, testkit.IdleUnmountConfig{Width: 480, Height: 500, Locale: "en", Build: func() { planreview.Panel(&st, planreview.PanelOptions{Plan: p.Get}) }, Interact: func(h *testkit.Harness) { st.Replace(p.Peek(), 0, "Read the plan"); h.Frame() }})
}

func TestLongPlanReadingPosition(t *testing.T) {
	p := ready(strings.Repeat("Step in the plan.\n\n", 500))
	p.Phase = planreview.Writing
	live := ui.NewSignal(p)
	var st planreview.State
	visible := ui.NewSignal(true)
	h := testkit.New(t, func() {
		ui.Show(visible, func() { planreview.Panel(&st, planreview.PanelOptions{Plan: live.Get}) })
	}, testkit.WithSize(900, 600), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.SettleFrames(3)
	first := func() float32 { return h.MustFind("Step in the plan.").Y }
	h.Scroll(ui.Point{X: 100, Y: 240}, 0, 360)
	h.SettleFrames(2)
	before := first()
	more := *p
	more.Markdown += "Last paragraph."
	live.Set(&more)
	h.SettleFrames(2)
	if after := first(); after != before {
		t.Fatalf("streaming moved from %g to %g", before, after)
	}
	readyPlan := more
	readyPlan.Phase = planreview.Ready
	live.Set(&readyPlan)
	h.SettleFrames(3)
	h.Resize(360, 540)
	h.SettleFrames(2)
	for range 5 {
		h.Scroll(ui.Point{X: 80, Y: 220}, 0, 100)
		h.Frame()
	}
	before = first()
	visible.Set(false)
	h.Frame()
	visible.Set(true)
	h.SettleFrames(3)
	if after := first(); before != after || after >= 0 {
		t.Fatalf("reopen moved from %g to %g", before, after)
	}
	h.DragBetween(20, 133, 100, 133, 5)
	h.SettleFrames(4)
	if !h.HasText("Edit block") {
		t.Fatal("selection missing after scrolling")
	}
}

func TestActionWidths(t *testing.T) {
	p := ready("Check the manifest.")
	p.AllowReject = true
	p.Choices = []planreview.Choice{{Action: planreview.NewSession}}
	var st planreview.State
	h := testkit.New(t, func() {
		planreview.Card(&st, planreview.CardOptions{Plan: func() *planreview.Plan { return p }, OnOpen: func() {}, OnDecide: func(planreview.Decision) {}})
	}, testkit.WithSize(420, 500))
	for _, width := range []float32{420, 760} {
		h.Resize(width, 500)
		for locale, labels := range map[string][]string{"en": {"Open plan", "Ask AI to revise", "Run plan", "Reject"}, "zh-Hans": {"打开计划", "让 AI 再改一版", "开始执行", "拒绝"}} {
			h.SetLocale(locale)
			h.SettleFrames(3)
			for _, label := range labels {
				b := h.MustAccessByRole(ui.RoleButton, label).Bounds
				if b.X < 0 || b.X+b.W > width || b.W == 0 {
					t.Fatalf("%s at %g: %v", label, width, b)
				}
			}
		}
	}
}
