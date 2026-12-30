package planreview_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/mira-lake/mila-ui/tests/internal/testkit"
	"github.com/mira-lake/mila-ui/x/planreview"
)

func TestBlockBoundaries(t *testing.T) {
	for _, title := range []string{"Title\n=====", "Title\r\n---", "Title\n---"} {
		p := ready(title + "\r\n\r\nTail")
		var st planreview.State
		if !st.Restore(p, change(p, 0, title, "")) {
			t.Errorf("incomplete heading %q", title)
			continue
		}
		var got planreview.Decision
		h := testkit.New(t, func() {
			planreview.Card(&st, planreview.CardOptions{Plan: func() *planreview.Plan { return p }, OnDecide: func(d planreview.Decision) { got = d }})
		}, testkit.WithSize(440, 460))
		h.SetLocale("en")
		h.MustClick("Run plan")
		if got.Markdown != "\r\n\r\nTail" {
			t.Errorf("heading left %q", got.Markdown)
		}
	}
	p := ready("First\n\nTail")
	for replacement, ok := range map[string]bool{
		"<!-- comment": false, "<script>\nrun()": false, "$$\nx + y": false, "~~~go\ncode": false,
		"<div>closed</div>": true, "- ~~~go\n  code": true, "first\n\nsecond": true, "  ": true,
	} {
		var st planreview.State
		if st.Restore(p, change(p, 0, "First", replacement)) != ok {
			t.Errorf("unexpected validation for %q", replacement)
		}
	}
}

func TestPanelQuoteRoundTrip(t *testing.T) {
	for _, tc := range []struct {
		name, src, from, to string
	}{
		{"chunk", "~~~\n" + strings.Repeat("row\n", 32) + "last line\n~~~", "last line", ""},
		{"break", "alpha  \nbeta", "alpha\nbeta", ""},
		{"tags", "Use <b>bold</b> text", "Use bold text", ""},
		{"image", "See ![logo](a.png) here", "See [logo] here", ""},
		{"math", "$$\nx + y = z\n$$", "x + y = z", ""},
		{"quote", "> ~~~\n> code example\n> ~~~\n>\n> end", "code example", "end"},
		{"alert", "> [!NOTE]\n> Remember", "Note", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := mountReview(t)
			f.Resize(800, 1200)
			p := ready("Overview\n\n" + tc.src)
			f.plan.Set(p)
			f.SettleFrames(5)
			from := f.MustFind(tc.from)
			x, y := from.X+1, from.Y+9
			endX, endY := x+120, from.Y+from.H-5
			if tc.to != "" {
				x += 39
				to := f.MustFind(tc.to)
				endX, endY = to.X+10, to.Y+9
			}
			f.DragBetween(x, y, endX, endY, 6)
			f.SettleFrames(4)
			f.MustClick("Comment")
			f.SettleFrames(3)
			f.Type("Review this")
			f.MustClick("Done")
			f.SettleFrames(4)
			f.MustClick("Run plan")
			if len(f.sent) != 1 || len(f.sent[0].Comments) != 1 {
				t.Fatal("missing comment")
			}
			before := f.sent[0]
			next := *p
			f.plan.Set(&next)
			f.SettleFrames(3)
			if !f.state.Restore(&next, before) {
				t.Fatalf("could not restore %+v", before.Comments)
			}
			f.SettleFrames(4)
			f.MustClick("Run plan")
			if len(f.sent) != 2 || !reflect.DeepEqual(before.Comments, f.sent[1].Comments) {
				t.Fatalf("comments changed: %+v", f.sent)
			}
		})
	}
}

func TestRestoreWhileComparingAndDeleting(t *testing.T) {
	f := mountReview(t)
	p := f.plan.Peek()
	restore := func(d planreview.Decision) {
		if !f.state.Restore(p, d) {
			t.Fatal("cannot restore")
		}
		f.SettleFrames(4)
	}
	restore(change(p, 9, "First paragraph", "Changed"))
	f.MustClick("Edited · Compare")
	f.SettleFrames(4)
	restore(planreview.Decision{ID: p.ID, Version: p.Version})
	if f.HasText("No changes") || !f.HasExactText("First paragraph") {
		t.Error("reader not restored")
	}
	b := f.MustFind("First paragraph")
	f.DragBetween(b.X+1, b.Y+8, b.X+50, b.Y+8, 5)
	f.SettleFrames(3)
	if !f.HasExactText("Edit block") {
		t.Error("reader no longer accepts a selection")
	}
}

func TestDeletedPlaceholder(t *testing.T) {
	f := mountReview(t)
	p := f.plan.Peek()
	for _, replacement := range []string{"", "   "} {
		if !f.state.Restore(p, change(p, 9, "First paragraph", replacement)) {
			t.Fatal("restore failed")
		}
		f.SettleFrames(4)
		if !f.HasText("Deleted block") {
			t.Error("missing deletion placeholder")
			continue
		}
		b := f.MustFind("Deleted block")
		f.DragBetween(b.X+2, b.Y+8, b.X+63, b.Y+8, 5)
		f.SettleFrames(3)
		if f.HasExactText("Comment") {
			t.Error("placeholder was selectable")
			f.Key(0, ui.KeyEscape)
		}
	}
}

func TestWritingLink(t *testing.T) {
	var st planreview.State
	p := ready("[Read more](https://example.org)")
	p.Phase = planreview.Writing
	var url string
	h := testkit.New(t, func() {
		planreview.Panel(&st, planreview.PanelOptions{Plan: func() *planreview.Plan { return p }, OnLink: func(link string) { url = link }})
	}, testkit.WithSize(400, 460))
	h.SettleFrames(3)
	b := h.MustFind("Read more")
	h.ClickAt(ui.Point{X: b.X + 12, Y: b.Y + 10})
	if url != "https://example.org" {
		t.Fatalf("link=%q", url)
	}
}
