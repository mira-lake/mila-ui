package planreview_test

import (
	"reflect"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/ui/theme"
	"github.com/mira-lake/mila-ui/x/planreview"
)

func ready(src string) *planreview.Plan {
	return &planreview.Plan{ID: "id", Version: "1", Title: "Review", Markdown: src, Phase: planreview.Ready}
}

func change(p *planreview.Plan, offset int, original, replacement string) planreview.Decision {
	return planreview.Decision{ID: p.ID, Version: p.Version, Edits: []planreview.Edit{{Offset: offset, Original: original, Replacement: replacement}}}
}

func republish(live *ui.Signal[*planreview.Plan]) {
	next := *live.Peek()
	live.Set(&next)
}

func TestExactReplacement(t *testing.T) {
	const src = "# Title  \r\n\r\nfirst\r\n\r\n- [x] a\r\n  - b\r\n\r\n~~~js\r\n1\r\n~~~\r\n\r\nlast  "
	p := ready(src)
	live := ui.NewSignal(p)
	var st planreview.State
	var got planreview.Decision
	h := testkit.New(t, func() {
		planreview.Card(&st, planreview.CardOptions{Plan: live.Get, OnDecide: func(d planreview.Decision) { got = d }})
	}, testkit.WithSize(480, 500))
	h.SetLocale("en")
	off := strings.Index(src, "first")
	if st.Restore(p, change(p, off, "first", "```go\nbad")) {
		t.Fatal("unclosed fence")
	}
	for _, replacement := range []string{"two\n\nblocks", "", "first"} {
		republish(live)
		if !st.Restore(p, change(p, off, "first", replacement)) {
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
	st.Restore(p.Peek(), planreview.Decision{ID: "id", Version: "1", Overall: "before"})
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
	d := change(&next, 0, "source", "edited")
	d.Overall = "keep"
	st.Restore(&next, d)
	h.Frame()
	h.MustClick("Run plan")
	h.Frame()
	if !h.MustAccessByRole(ui.RoleButton, "Run plan").Busy {
		t.Fatal("missing progress")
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
	live := ui.NewSignal(p)
	var st planreview.State
	var got planreview.Decision
	visible := ui.NewSignal(true)
	read := live.Get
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
	var paragraph ui.Rect
	for _, node := range h.AccessAll() {
		if node.Name == "echo echo" && node.Bounds.X > 440 && node.Bounds.Y > paragraph.Y {
			paragraph = node.Bounds
		}
	}
	y := paragraph.Center().Y
	h.DragBetween(paragraph.X+39, y, paragraph.X+108, y, 6)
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
	edit := func(value string) {
		republish(live)
		h.SettleFrames(3)
		h.DragBetween(paragraph.X+3, y, paragraph.X+33, y, 6)
		h.SettleFrames(4)
		h.MustClick("Edit block")
		h.SettleFrames(3)
		h.Key(ui.Ctrl, ui.KeyA)
		h.Type(value)
		h.MustClick("Done")
		h.SettleFrames(3)
	}
	edit("two echo echo")
	h.Frame()
	h.MustClick("Run plan")
	if got.Comments[0].SourceChanged || got.Comments[0].Start != 9 {
		t.Fatalf("shift: %+v", got)
	}
	edit("echo")
	h.Frame()
	h.MustClick("Run plan")
	if !got.Comments[0].SourceChanged {
		t.Fatal("ambiguous duplicate was reattached")
	}
	edit("gone")
	h.Frame()
	h.MustClick("Ask AI to revise")
	if !got.Comments[0].SourceChanged || got.Comments[0].Text != "keep this" {
		t.Fatalf("%+v", got)
	}
}

func TestIdleAndUnmount(t *testing.T) {
	var st planreview.State
	p := ui.NewSignal(ready("Review the plan"))
	testkit.AssertStandardIdleAndUnmount(t, testkit.IdleUnmountConfig{Width: 480, Height: 500, Locale: "en", Build: func() { planreview.Panel(&st, planreview.PanelOptions{Plan: p.Get}) }, Interact: func(h *testkit.Harness) {
		st.Restore(p.Peek(), change(p.Peek(), 0, "Review the plan", "Read the plan"))
		h.Frame()
	}})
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
	for _, node := range h.AccessAll() {
		if node.Name == "Step in the plan." && node.Bounds.Y > 100 && !node.Offscreen {
			line := node.Bounds
			h.DragBetween(line.X+8, line.Center().Y, line.X+88, line.Center().Y, 5)
			break
		}
	}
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

func TestFeedbackAndHistoryLayout(t *testing.T) {
	p := ready("source")
	p.Title = strings.Repeat("Detailed plan ", 6)
	var st planreview.State
	d := change(p, 0, "source", "edited")
	d.Comments = []planreview.Comment{{End: 6, Quote: "edited", Text: "Check this"}}
	if !st.Restore(p, d) {
		t.Fatal("missing review")
	}
	current := ui.NewSignal(p)
	h := testkit.New(t, func() {
		planreview.Card(&st, planreview.CardOptions{Plan: current.Get, OnOpen: func() {}})
	}, testkit.WithSize(420, 480), testkit.WithMode(theme.AppearanceLight))
	h.SetLocale("en")
	tok := theme.Resolve(theme.AppearanceLight, false)
	for _, phase := range []planreview.Phase{planreview.Ready, planreview.Submitting, planreview.Replaced} {
		next := *p
		next.Phase = phase
		current.Set(&next)
		h.SettleFrames(3)
		if phase == planreview.Replaced {
			break
		}
		want := tok.FieldSurface()
		if phase == planreview.Submitting {
			want = tok.Disabled.Surface
		}
		field := h.MustAccessByRole(ui.RoleTextField, "Overall feedback").Bounds
		if h.CountColorIn(field, want, 0) < int(field.W*field.H/2) {
			t.Fatalf("wrong field surface in phase %v", phase)
		}
	}
	const counts = "1 edit · 1 comment"
	narrow := h.MustFind(counts)
	h.MustClick("Plan " + p.Title + " Revision requested")
	h.SettleFrames(4)
	total := 0
	for _, n := range h.AccessAll() {
		if n.Name == counts {
			total++
		}
	}
	if total != 1 {
		t.Fatalf("got %d history summaries", total)
	}
	h.Resize(760, 480)
	h.SettleFrames(3)
	if wide := h.MustFind(counts); narrow.W != wide.W || narrow.X+narrow.W > 420 {
		t.Fatalf("history counts clipped: narrow %v, wide %v", narrow, wide)
	}
}

func TestRestoreAtomicRoundTrip(t *testing.T) {
	p := ready("echo echo\n\n# Title")
	live := ui.NewSignal(p)
	var st planreview.State
	var got planreview.Decision
	h := testkit.New(t, func() {
		planreview.Card(&st, planreview.CardOptions{Plan: live.Get, OnDecide: func(d planreview.Decision) { got = d }})
	}, testkit.WithSize(440, 650))
	h.SetLocale("en")
	d := change(p, 0, "echo echo", "more echo echo")
	d.Overall = "Keep both"
	d.Action = planreview.Reject
	d.Markdown = "ignored"
	d.Comments = []planreview.Comment{
		{Start: 10, End: 14, Quote: "echo", Text: "Second"},
		{Offset: 11, Start: 0, End: 5, Quote: "Title", Text: "Heading"},
		{Offset: 11, Start: 90, End: 95, Quote: "Unmatched", Text: "Preserve"},
		{Offset: 11, Start: 18, End: 25, Quote: "Removed", Text: "Original", SourceChanged: true},
	}
	if !st.Restore(p, d) {
		t.Fatal("valid restore failed")
	}
	send := func() planreview.Decision { republish(live); h.SettleFrames(3); h.MustClick("Run plan"); return got }
	first := send()
	if first.Markdown != "more echo echo\n\n# Title" || !first.Changed || first.Action != planreview.Execute || !reflect.DeepEqual(first.Comments, d.Comments) {
		t.Fatalf("%+v", first)
	}
	if !st.Restore(p, planreview.Decision{ID: p.ID, Version: p.Version}) || send().Changed || len(got.Comments) > 0 || got.Overall != "" {
		t.Fatal("did not replace draft")
	}
	if !st.Restore(p, first) || !reflect.DeepEqual(first, send()) {
		t.Fatalf("round trip: %+v", got)
	}
	for _, corrupt := range []func(*planreview.Decision){
		func(d *planreview.Decision) { d.ID = "other" },
		func(d *planreview.Decision) { d.Version = "2" },
		func(d *planreview.Decision) { d.Edits[0].Original = "wrong" },
		func(d *planreview.Decision) { d.Edits[0].Offset = 1 },
		func(d *planreview.Decision) { d.Edits = append(d.Edits, d.Edits[0]) },
		func(d *planreview.Decision) { d.Comments[1].Quote = "\xff" },
		func(d *planreview.Decision) { d.Comments[0].Start = 15 },
		func(d *planreview.Decision) { d.Comments[0].Start = -1 },
		func(d *planreview.Decision) { d.Comments[1].Offset = 12 },
	} {
		bad := send()
		bad.Overall = "discard"
		corrupt(&bad)
		if st.Restore(p, bad) || !reflect.DeepEqual(send(), first) {
			t.Fatal("invalid restore altered state")
		}
	}
}

func TestMarkedDuplicatePreservesScroll(t *testing.T) {
	p := ready("echo echo\n\n" + strings.Repeat("Step in the plan.\n\n", 60))
	var st planreview.State
	visible := ui.NewSignal(true)
	h := testkit.New(t, func() {
		ui.Show(visible, func() {
			planreview.Panel(&st, planreview.PanelOptions{Plan: func() *planreview.Plan { return p }})
		})
	}, testkit.WithSize(360, 420), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	if !st.Restore(p, planreview.Decision{ID: p.ID, Version: p.Version, Comments: []planreview.Comment{{Quote: "echo", Start: 5, End: 9, Text: "Second"}}}) {
		t.Fatal("cannot restore")
	}
	h.SettleFrames(5)
	h.Scroll(ui.Point{X: 100, Y: 200}, 0, 540)
	h.SettleFrames(3)
	before := h.MustFind("echo echo").Y
	visible.Set(false)
	h.Frame()
	visible.Set(true)
	h.SettleFrames(5)
	if after := h.MustFind("echo echo").Y; after != before || before >= 0 {
		t.Fatalf("marker moved from %g to %g", before, after)
	}
}

func TestRestoreRenderedQuotes(t *testing.T) {
	for _, tc := range []struct {
		src, quote string
		start, end int
	}{
		{"- first\n  - nested", "nested", 0, 6},
		{"| A | B |\n| --- | --- |\n| one | two |", "one", 0, 3},
		{"~~~go\nreturn next()\n~~~", "next", 7, 11},
		{"See **bold** text", "bold", 4, 8},
		{"- first\n- second", "first\n\nsecond", 0, 6},
	} {
		var st planreview.State
		p := ready(tc.src)
		c := planreview.Comment{Start: tc.start, End: tc.end, Quote: tc.quote, Text: "Review"}
		if !st.Restore(p, planreview.Decision{ID: p.ID, Version: p.Version, Comments: []planreview.Comment{c}}) {
			t.Errorf("cannot restore %q from %q", tc.quote, tc.src)
		}
	}
}

func TestManyCommentsAndSubmitting(t *testing.T) {
	p := ready("Section")
	p.Choices = []planreview.Choice{{Action: planreview.NewSession}}
	live := ui.NewSignal(p)
	var st planreview.State
	d := planreview.Decision{ID: p.ID, Version: p.Version}
	for range 12 {
		d.Comments = append(d.Comments, planreview.Comment{End: 7, Quote: "Section", Text: "Details"})
	}
	if !st.Restore(p, d) {
		t.Fatal("cannot restore notes")
	}
	h := testkit.New(t, func() {
		planreview.Card(&st, planreview.CardOptions{Plan: live.Get, OnDecide: func(d planreview.Decision) {
			next := *p
			next.Action = d.Action
			next.Phase = planreview.Submitting
			live.Set(&next)
		}})
	}, testkit.WithSize(420, 520), testkit.WithReduceMotion(true))
	h.SetLocale("en")
	h.SettleFrames(4)
	before := h.MustAccessByRole(ui.RoleButton, "Ask AI to revise").Bounds
	if before.Y+before.H > 520 {
		t.Fatal("comments pushed the actions out of view")
	}
	h.MustClick("Ask AI to revise")
	h.SettleFrames(3)
	after := h.MustAccessByRole(ui.RoleButton, "Ask AI to revise")
	run := h.MustAccessByRole(ui.RoleButton, "Run plan")
	if after.Bounds != before || !after.Busy || after.Disabled || !run.Disabled || run.Busy {
		t.Fatalf("submission moved or lost actions: %v, %v, %v", before, after, run)
	}
}
