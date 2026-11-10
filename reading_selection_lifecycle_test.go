//go:build mila_enhanced

package mila

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
	"reflect"
)

func proposalDraftFixture(t *testing.T) (*ProposalState, *ui.Tester) {
	t.Helper()
	s := NewProposalState(ProposalDocument{Ref: ProposalRef{Session: "original", Window: "w1", Source: "source", Version: "one"}, Markdown: "First selected paragraph.\n\nAnother paragraph."}, true)
	s.Open = true
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(Theme(false))
		ui.Column(c).Fill().Hidden(!s.Open).Children(func() { ProposalReader(c, s, ProposalOptions{}) })
	}, 600, 700)
	r, ok := tt.Find("First selected paragraph.")
	if !ok {
		t.Fatal("missing body")
	}
	tt.Press(r.X+1, r.Y+r.H/2)
	tt.Move(r.X+80, r.Y+r.H/2)
	tt.Release(r.X+80, r.Y+r.H/2)
	if err := tt.Click("添加批注"); err != nil {
		t.Fatal(err)
	}
	tt.Type("尚未收纳的意见🙂")
	return s, tt
}

func TestProposalAnnotationDraftAccessibleAfterHide(t *testing.T) {
	s, tt := proposalDraftFixture(t)
	s.Open = false
	tt.Frame()
	s.Open = true
	tt.Frame()
	tt.Frame()
	if _, ok := tt.Find("批注意见草稿"); !ok {
		t.Fatalf("draft retained only in hidden state, cannot continue writing: draft=%q floating=%v writing=%v", s.selection.draft, s.selection.floating, s.selection.writing)
	}
	if err := tt.Click("批注意见草稿"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Ctrl, ui.KeyEnd)
	tt.Type("继续写")
	if s.selection.draft != "尚未收纳的意见🙂继续写" {
		t.Fatalf("draft or focus lost: %q", s.selection.draft)
	}
}

func TestProposalAnnotationDraftAccessibleAfterRawMode(t *testing.T) {
	s, tt := proposalDraftFixture(t)
	s.Raw = true
	tt.Frame()
	s.Raw = false
	tt.Frame()
	tt.Frame()
	if _, ok := tt.Find("批注意见草稿"); !ok {
		t.Fatalf("raw roundtrip cannot continue local annotation draft: %q", s.selection.draft)
	}
}

func TestProposalAnnotationFirstOpenLocatesDistantSource(t *testing.T) {
	prefix := strings.Repeat("Earlier paragraph.\n\n", 45)
	target := "Exactly this final paragraph."
	doc := ProposalDocument{Ref: ProposalRef{Version: "v1"}, Title: "Plan", Markdown: prefix + target}
	s := NewProposalState(doc, true)
	s.Collect(ProposalRange{Ref: doc.Ref, Start: len(prefix), End: len(prefix) + len(target), Quote: target}, "Locate this")
	s.Editing = true
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Children(func() {
			ui.Scroll(c).Hidden(s.Open).Grow(1).MinHeight(0).Children(func() { ProposalCard(c, s, ProposalOptions{}) })
			ui.Column(c).Hidden(!s.Open).Fill().Children(func() { ProposalReader(c, s, ProposalOptions{}) })
		})
	}, 600, 700)
	if err := tt.Click("定位原文"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Frame()
	bounds, ok := tt.Find(target)
	if !ok || bounds.Y < 80 || bounds.Y+bounds.H > 700 {
		t.Fatalf("first-open locate dropped: bounds=%+v y=%v notice=%s", bounds, s.Scroll.Y, s.selection.notice)
	}
}

func TestProposalAnnotationWritingLayerStaysInViewport(t *testing.T) {
	source := strings.Repeat("Earlier paragraph.\n\n", 30) + "最后一段 &amp; **加重原文** 可准确批注🙂"
	s := NewProposalState(ProposalDocument{Ref: ProposalRef{Version: "edge"}, Markdown: source}, true)
	s.Open = true
	tt := ui.NewTester(func(c *ui.Context) { ui.Column(c).Fill().Children(func() { ProposalReader(c, s, ProposalOptions{}) }) }, 390, 844)
	tt.Scroll(180, 600, 0, 5000)
	tt.Frame()
	r, ok := tt.Find("最后一段 & 加重原文 可准确批注🙂")
	if !ok {
		t.Fatal(tt.Texts())
	}
	tt.Press(r.X+1, r.Y+5)
	tt.Move(r.X+r.W-1, r.Y+r.H-2)
	tt.Release(r.X+r.W-1, r.Y+r.H-2)
	if err := tt.Click("添加批注"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	b, ok := tt.Find("收纳批注")
	if !ok || b.Y+b.H > 844 || b.Y < 0 {
		t.Fatalf("writing layer outside viewport: %+v expanded=%v", b, s.selection.expanded)
	}
}

func TestProposalAnnotationNewInputWinsWhileDraftHidden(t *testing.T) {
	s := NewProposalState(ProposalDocument{Ref: ProposalRef{Window: "w", Version: "v"}, Markdown: "The plan paragraph."}, true)
	s.Open = true
	other := ""
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Children(func() {
			ui.TextInput(c, &other).Label("其它输入").FillWidth()
			ui.Column(c).Hidden(!s.Open).Grow(1).MinHeight(0).Children(func() { ProposalReader(c, s, ProposalOptions{}) })
		})
	}, 600, 700)
	r, _ := tt.Find("The plan paragraph.")
	tt.Press(r.X+1, r.Y+5)
	tt.Move(r.X+80, r.Y+5)
	tt.Release(r.X+80, r.Y+5)
	if err := tt.Click("添加批注"); err != nil {
		t.Fatal(err)
	}
	tt.Type("本端意见")
	s.Open = false
	tt.Frame()
	if err := tt.Click("其它输入"); err != nil {
		t.Fatal(err)
	}
	tt.Type("new")
	s.Open = true
	tt.Frame()
	tt.Frame()
	tt.Type("er")
	if other != "newer" || s.selection.draft != "本端意见" {
		t.Fatalf("reopening stole other input: other=%q draft=%q", other, s.selection.draft)
	}
}

func TestProposalAnnotationBatchGeometryMatchesSingle(t *testing.T) {
	source := "first **bold** paragraph.\n\nsecond 中文🙂.\n\n```go\nfunc x() {}\n```"
	ranges := []markdown.ByteRange{{Start: 0, End: len(source)}, {Start: 0, End: 5}, {Start: 0, End: 0}, {Start: 8, End: 12}, {Start: 0, End: len(source)}}
	options := ReadingMarkdown()
	var batch []markdown.SourceRectResult
	var top error
	var singles [][]ui.Rect
	var failed []bool
	var stale error
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Scroll(c).Fill().Children(func() {
			view := markdown.View(c, source, &options)
			batch, top = markdown.SourceRangesRects(view, source, ranges)
			singles = nil
			failed = nil
			for _, r := range ranges {
				rects, err := markdown.SourceRangeRects(view, source, r)
				singles = append(singles, rects)
				failed = append(failed, err != nil)
			}
			_, stale = markdown.SourceRangesRects(view, source+"stale", ranges)
		})
	}, 600, 700)
	tt.Frame()
	if top != nil || stale == nil || len(batch) != len(ranges) {
		t.Fatalf("bad batch/source guard: %v %v", top, stale)
	}
	for i, r := range batch {
		if (r.Err != nil) != failed[i] || !reflect.DeepEqual(r.Rects, singles[i]) {
			t.Fatalf("range %d changed geometry/error: %+v vs %+v (%v)", i, r, singles[i], failed[i])
		}
	}
	if len(batch[0].Rects) == 0 || batch[2].Err == nil || len(batch[3].Rects) == 0 {
		t.Fatal("invalid range hid valid ranges")
	}
}
