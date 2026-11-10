//go:build mila_enhanced

package mila

import (
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"
	"strings"
	"testing"
)

func TestProposalMappingRejectsForeignAndReordered(t *testing.T) {
	ref := ProposalRef{Version: "one"}
	src := "中文🙂\n\n中文🙂"
	selected := []ui.SelectedText{{ID: 7, Text: "中文🙂", Start: 0, End: 3}}
	mapped := []markdown.SourcePart{{ID: 7, RunesStart: 0, RunesEnd: 3, Bytes: markdown.ByteRange{Start: 12, End: 22}, Expanded: true}}
	// Actual byte boundary is computed from the fixture, never searched in the adapter.
	mapped[0].Bytes = markdown.ByteRange{Start: len("中文🙂\n\n"), End: len(src)}
	r, expanded, err := proposalMappedRange(ref, src, selected, mapped)
	if err != nil || r.Start == 0 || r.Quote != "中文🙂" || !expanded {
		t.Fatalf("%+v %v %v", r, expanded, err)
	}
	if _, _, err := proposalMappedRange(ref, src, append(selected, ui.SelectedText{ID: 9, Text: "foreign", End: 1}), mapped); err == nil {
		t.Fatal("foreign selection accepted")
	}
	if _, _, err := proposalMappedRange(ref, src, append(selected, ui.SelectedText{ID: 8, End: 1}), append(mapped, markdown.SourcePart{ID: 8, RunesEnd: 1, Bytes: markdown.ByteRange{Start: 0, End: 3}})); err == nil {
		t.Fatal("reordered selection accepted")
	}
}

func TestProposalRealDragCollectAndRestore(t *testing.T) {
	s := NewProposalState(ProposalDocument{Ref: ProposalRef{Version: "one"}, Title: "方案", Markdown: "First paragraph.\n\nSecond **bold** paragraph.\n\n- list one\n- list two\n\n中文🙂 end"}, true)
	s.Open = true
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(Theme(false))
		ui.Column(c).Fill().Hidden(!s.Open).Children(func() { ProposalReader(c, s, ProposalOptions{}) })
	}, 600, 700)
	r, ok := tt.Find("Second bold paragraph.")
	if !ok {
		t.Fatal(tt.Texts())
	}
	tt.Press(r.X+1, r.Y+r.H/2)
	tt.Move(r.X+100, r.Y+r.H/2)
	tt.Release(r.X+100, r.Y+r.H/2)
	tt.Frame()
	if !s.selection.floating || s.selection.rangeValue.Start < len("First paragraph.\n\n") {
		t.Fatalf("no accurate second selection: %+v %v", s.selection, tt.Texts())
	}
	quote := s.selection.rangeValue.Quote
	if err := tt.Click("添加批注"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Type("保留这段原话")
	tt.Compose("候选", 2)
	tt.Key(ui.Cmd, ui.KeyEnter)
	if len(s.Annotations) != 0 {
		t.Fatal("IME submitted")
	}
	tt.Type("确认")
	tt.Compose("", 0)
	tt.Key(ui.Cmd, ui.KeyEnter)
	tt.Frame()
	if len(s.Annotations) != 1 || s.Annotations[0].Range.Quote != quote {
		t.Fatalf("collect failed %+v draft=%q texts=%v", s.Annotations, s.selection.draft, tt.Texts())
	}
	if !s.Eligible {
		t.Fatal("annotation invalidated proposal")
	}
	// Reselect from native pointers, capture, hide and restore the same retained nodes.
	tt.Press(r.X+1, r.Y+r.H/2)
	tt.Move(r.X+100, r.Y+r.H/2)
	tt.Release(r.X+100, r.Y+r.H/2)
	s.Open = false
	tt.Frame()
	s.Open = true
	tt.Frame()
	tt.Frame()
	tt.SetClipboard("")
	tt.Command("copy")
	if tt.Clipboard() == "" {
		t.Fatal("selection restore failed")
	}
	if !strings.Contains(s.document.Markdown, s.Annotations[0].Range.Quote) {
		t.Fatal("quote")
	}
	s.Remove(1)
	tt.Frame()
	if tt.HasText("#1") {
		t.Fatal("mark survived removal")
	}
}

func TestProposalCrossBlocksAndEscape(t *testing.T) {
	for _, source := range []string{"跨**强调**文字\n\n第二段🙂", "- 第一项\n- 第二项\n\n下一段", "```go\nfunc main() { println(42) }\n```"} {
		s := NewProposalState(ProposalDocument{Ref: ProposalRef{Source: source, Version: "one"}, Markdown: source}, true)
		s.Open = true
		tt := ui.NewTester(func(c *ui.Context) { ui.Column(c).Fill().Children(func() { ProposalReader(c, s, ProposalOptions{}) }) }, 600, 700)
		// Native select-all covers actual rendered paragraphs across syntax/blocks.
		var first string
		for _, text := range tt.Texts() {
			if strings.Contains(text, "强调") || text == "第一项" || strings.Contains(text, "func main") {
				first = text
				break
			}
		}
		r, ok := tt.Find(first)
		if !ok {
			t.Fatalf("missing %q %v", first, tt.Texts())
		}
		tt.ClickAt(r.X+5, r.Y+r.H/2)
		tt.Command("selectAll")
		tt.Frame()
		if !s.selection.floating {
			t.Fatalf("mapping failed %q: %s", source, s.selection.notice)
		}
		if !strings.Contains(s.selection.rangeValue.Quote, "**") && strings.Contains(source, "**") {
			t.Fatal("syntax envelope lost")
		}
		if err := tt.Click("添加批注"); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		tt.Type(" \n ")
		tt.Key(ui.Cmd, ui.KeyEnter)
		if len(s.Annotations) != 0 {
			t.Fatal("blank collected")
		}
		tt.Key(0, ui.KeyEscape)
		tt.Frame()
		if s.selection.floating {
			t.Fatal("Esc did not dismiss")
		}
		s.Raw = true
		tt.Frame()
		s.Raw = false
		tt.Frame()
		tt.Frame()
	}
}

func TestProposalRebuiltOwnerRefusesSnapshot(t *testing.T) {
	s := NewProposalState(ProposalDocument{Ref: ProposalRef{Version: "one"}, Markdown: "中文🙂 原文"}, true)
	s.Open = true
	key := 0
	tt := ui.NewTester(func(c *ui.Context) {
		c.Key(key)
		ui.Column(c).Fill().Hidden(!s.Open).Children(func() { ProposalReader(c, s, ProposalOptions{}) })
	}, 600, 700)
	r, _ := tt.Find("中文🙂 原文")
	tt.Press(r.X+1, r.Y+r.H/2)
	tt.Move(r.X+80, r.Y+r.H/2)
	tt.Release(r.X+80, r.Y+r.H/2)
	if !s.selection.hasSaved {
		t.Fatal("snapshot not captured")
	}
	s.Open = false
	tt.Frame()
	key++
	s.Open = true
	tt.Frame()
	tt.Frame()
	if s.selection.hasSaved || !strings.Contains(s.selection.notice, "不能恢复") {
		t.Fatalf("rebound snapshot %+v", s.selection)
	}
}

func TestProposalCoincidentMarksRemainReachable(t *testing.T) {
	s := proposalFixture()
	s.Open = true
	r := ProposalRange{Ref: s.document.Ref, Start: 0, End: len("同文"), Quote: "同文"}
	s.Collect(r, "第一条")
	s.Collect(r, "第二条")
	tt := ui.NewTester(func(c *ui.Context) { ui.Column(c).Fill().Children(func() { ProposalReader(c, s, ProposalOptions{}) }) }, 600, 700)
	tt.Frame()
	if err := tt.Click("查看此处批注"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("查看批注 #1"); err != nil {
		t.Fatal(err)
	}
	if s.selection.active != 1 || !s.Editing {
		t.Fatal("first coincident mark unreachable")
	}
}

func TestProposalSelectionLayerAvoidsBottomEdge(t *testing.T) {
	s := NewProposalState(ProposalDocument{Ref: ProposalRef{Version: "edge"}, Markdown: strings.Repeat("前文。\n\n", 30) + "最后一段可准确批注🙂"}, true)
	s.Open = true
	tt := ui.NewTester(func(c *ui.Context) { ui.Column(c).Fill().Children(func() { ProposalReader(c, s, ProposalOptions{}) }) }, 390, 844)
	tt.Scroll(180, 600, 0, 5000)
	tt.Frame()
	r, ok := tt.Find("最后一段可准确批注🙂")
	if !ok {
		t.Fatal("missing final paragraph")
	}
	tt.Press(r.X+1, r.Y+r.H/2)
	tt.Move(r.X+70, r.Y+r.H/2)
	tt.Release(r.X+70, r.Y+r.H/2)
	tt.Frame()
	b, ok := tt.Find("添加批注")
	if !ok {
		t.Fatal("missing bottom selection layer")
	}
	if b.X < 0 || b.Y < 0 || b.X+b.W > 390 || b.Y+b.H > 844 {
		t.Fatalf("out of window %+v", b)
	}
}
