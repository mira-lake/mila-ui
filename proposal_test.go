package mila

import (
	"github.com/egoist/mygo/ui"
	"strings"
	"testing"
)

func proposalFixture() *ProposalState {
	return NewProposalState(ProposalDocument{Ref: ProposalRef{Program: "p", Session: "s", Window: "w", Source: "src", Version: "v1", Request: "r"}, Title: "方案", Markdown: "同文\n\n同文"}, true)
}
func TestProposalExactRepeatedRanges(t *testing.T) {
	s := proposalFixture()
	r := ProposalRange{s.Document().Ref, len("同文\n\n"), len("同文\n\n同文"), "同文"}
	if !s.Collect(r, "  保留原话。\n") || s.Annotations[0].Range.Start == 0 {
		t.Fatal("lost exact second occurrence")
	}
	for _, bad := range []ProposalRange{{r.Ref, r.Start, r.End, "不同"}, {r.Ref, 1, 3, ""}, {r.Ref, -1, 3, ""}} {
		if s.Collect(bad, "意见") {
			t.Fatal("accepted invalid range")
		}
	}
	bad := r
	bad.Ref.Version = "v2"
	if s.Collect(bad, "意见") {
		t.Fatal("cross-version")
	}
	if s.Collect(r, " \n\t") {
		t.Fatal("blank opinion")
	}
	if !s.Remove(1) || len(s.Annotations) != 0 {
		t.Fatal("remove")
	}
	s.Collect(r, "second")
	if s.Annotations[0].ID != 2 {
		t.Fatal("reused number")
	}
}
func TestProposalSubmissionIdentityAndFailure(t *testing.T) {
	s := proposalFixture()
	s.Overall = " 完整原话\n"
	p, ok := s.Begin(ProposalModify)
	if !ok {
		t.Fatal("begin")
	}
	s.Overall = "newer"
	p.Overall = "tampered"
	if s.Pending().Overall != " 完整原话\n" {
		t.Fatal("snapshot changed")
	}
	wrong := s.Pending()
	wrong.Document.Ref.Window = "new"
	if s.Apply(wrong, ProposalDone, "") {
		t.Fatal("wrong window")
	}
	if !s.Apply(s.Pending(), ProposalUnknown, "unknown") {
		t.Fatal("unknown")
	}
	if _, ok = s.Begin(ProposalExecuteCurrent); ok {
		t.Fatal("unknown resent")
	}
	if !s.Apply(s.Pending(), ProposalFailed, "failed") || s.Overall != "newer" {
		t.Fatal("failure lost draft")
	}
	next, ok := s.Begin(ProposalExecuteNew)
	if !ok || next.Document.Markdown != s.Document().Markdown || next.Intent != ProposalExecuteNew {
		t.Fatal("new session incomplete")
	}
	if s.Apply(p, ProposalDone, "") {
		t.Fatal("old action")
	}
	other := proposalFixture()
	other.document.Ref.Session = "other"
	if other.Apply(next, ProposalDone, "") {
		t.Fatal("other target")
	}
	s.Dispose()
	if s.Apply(next, ProposalDone, "") {
		t.Fatal("disposed")
	}
}
func TestProposalCardExplicitIntents(t *testing.T) {
	s := proposalFixture()
	var got []ProposalSnapshot
	o := ProposalOptions{CanModify: true, CanReject: true, CanExecuteCurrent: true, CanExecuteNew: true, Submit: func(p ProposalSnapshot) { got = append(got, p) }}
	tt := ui.NewTester(func(c *ui.Context) { c.SetTheme(Theme(false)); ProposalCard(c, s, o) }, 600, 800)
	if err := tt.Click("执行选项"); err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Fatal("menu executed")
	}
	if err := tt.Click("在新会话中执行计划"); err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Intent != ProposalExecuteNew {
		t.Fatal("wrong destination")
	}
	if !s.Apply(got[0], ProposalFailed, "failed") {
		t.Fatal("apply")
	}
	tt.Frame()
	if err := tt.Click("修改计划"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("整体补充"); err != nil {
		t.Fatal(err)
	}
	tt.Type("保持原话")
	if err := tt.Click("提交修改"); err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[1].Overall != "保持原话" {
		t.Fatal("opinion not sent once")
	}
	s.Apply(got[1], ProposalUnknown, "unknown")
	tt.Frame()
	if tt.HasText("开始执行") {
		t.Fatal("unknown offered resend")
	}
}
func TestProposalReadonlyAndEmpty(t *testing.T) {
	s := proposalFixture()
	s.Eligible = false
	if _, ok := s.Begin(ProposalReject); ok {
		t.Fatal("read-only decision")
	}
	tt := ui.NewTester(func(c *ui.Context) {
		ProposalCard(c, s, ProposalOptions{CanModify: true, CanReject: true, CanExecuteCurrent: true, CanExecuteNew: true, Submit: func(ProposalSnapshot) { t.Fatal("sent") }})
	}, 390, 844)
	if err := tt.Click("打开方案"); err != nil || !s.Open {
		t.Fatal("cannot read")
	}
	if tt.HasText("开始执行") {
		t.Fatal("read-only execute")
	}
	s = NewProposalState(ProposalDocument{Title: "空方案"}, true)
	tt = ui.NewTester(func(c *ui.Context) {
		ProposalReader(c, s, ProposalOptions{CanModify: true, CanReject: true, CanExecuteCurrent: true, CanExecuteNew: true})
	}, 390, 844)
	if !tt.HasText("尚无方案正文") {
		t.Fatal("missing empty state")
	}
}

func TestProposalNativeReadingAndRetainedScroll(t *testing.T) {
	d := proposalFixture().Document()
	d.Markdown = "# Heading\n\nFirst **bold** paragraph.\n\n- one\n- two\n\n" + strings.Repeat("More reading text.\n\n", 40)
	s := NewProposalState(d, true)
	s.Open = true
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Hidden(!s.Open).Children(func() { ProposalReader(c, s, ProposalOptions{}) })
	}, 600, 600)
	r, ok := tt.Find("First bold paragraph.")
	if !ok {
		t.Fatal("markdown missing")
	}
	tt.ClickAt(r.X+2, r.Y+r.H/2)
	tt.Command("selectAll")
	tt.Command("copy")
	if !strings.Contains(tt.Clipboard(), "First bold paragraph.\n\none\ntwo") {
		t.Fatalf("native cross-block copy: %q", tt.Clipboard())
	}
	tt.Scroll(300, 400, 0, 240)
	if s.Scroll.Y <= 0 {
		t.Fatal("did not scroll")
	}
	before := s.Scroll.Y
	s.Open = false
	tt.Frame()
	s.Open = true
	tt.Frame()
	if s.Scroll.Y != before {
		t.Fatalf("hidden scroll %v -> %v", before, s.Scroll.Y)
	}
}
func TestProposalAnnotationEditorAndSnapshot(t *testing.T) {
	s := proposalFixture()
	r := ProposalRange{s.Document().Ref, 0, len("同文"), "同文"}
	s.Collect(r, "旧意见")
	s.Editing = true
	var sent ProposalSnapshot
	tt := ui.NewTester(func(c *ui.Context) {
		ProposalCard(c, s, ProposalOptions{CanModify: true, Submit: func(p ProposalSnapshot) { sent = p }})
	}, 600, 800)
	if err := tt.Click("批注意见 #1"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("  请保留。\n")
	if err := tt.Click("提交修改"); err != nil {
		t.Fatal(err)
	}
	if len(sent.Annotations) != 1 || sent.Annotations[0].Opinion != "  请保留。\n" {
		t.Fatalf("lost literal opinion %#v", sent)
	}
	s.Apply(sent, ProposalFailed, "")
	tt.Frame()
	if err := tt.Click("移除批注"); err != nil {
		t.Fatal(err)
	}
	if len(s.Annotations) != 0 || len(sent.Annotations) != 1 {
		t.Fatal("remove mutated sent snapshot")
	}
}

func TestProposalRejectCurrentAndCapabilities(t *testing.T) {
	for _, x := range []struct {
		label  string
		intent ProposalIntent
	}{{"暂不采用", ProposalReject}, {"开始执行", ProposalExecuteCurrent}} {
		s := proposalFixture()
		var sent ProposalSnapshot
		tt := ui.NewTester(func(c *ui.Context) {
			ProposalCard(c, s, ProposalOptions{CanReject: true, CanExecuteCurrent: true, Submit: func(p ProposalSnapshot) { sent = p }})
		}, 600, 800)
		if tt.HasText("修改计划") || tt.HasText("执行选项") {
			t.Fatal("invented capability")
		}
		if err := tt.Click(x.label); err != nil {
			t.Fatal(err)
		}
		if sent.Intent != x.intent || sent.Document != s.Document() {
			t.Fatal("wrong original intent")
		}
	}
}

func TestProposalReaderPresentationAndLinks(t *testing.T) {
	s := proposalFixture()
	s.document.Markdown = "[source](sample:plan.md)"
	s.document.File = "sample:original.md"
	s.Open = true
	file, link := "", ""
	tt := ui.NewTester(func(c *ui.Context) {
		ProposalReader(c, s, ProposalOptions{OpenFile: func(d ProposalDocument) { file = d.File }, OpenLink: func(d ProposalDocument, url string) {
			if d != s.Document() {
				t.Fatal("link source changed")
			}
			link = url
		}})
	}, 600, 600)
	r, ok := tt.Find("source")
	if !ok {
		t.Fatal("missing link")
	}
	tt.ClickAt(r.X+5, r.Y+r.H/2)
	if link != "sample:plan.md" || len(tt.OpenedURLs()) != 0 {
		t.Fatalf("link bypassed host: link=%q urls=%q texts=%q", link, tt.OpenedURLs(), tt.Texts())
	}
	if err := tt.Click("打开方案文件"); err != nil {
		t.Fatal(err)
	}
	if file != "sample:original.md" {
		t.Fatal("file retargeted")
	}
	if err := tt.Click("放大面板"); err != nil || !s.Expanded {
		t.Fatal("expand")
	}
	if err := tt.Click("恢复面板"); err != nil || s.Expanded {
		t.Fatal("restore")
	}
	if err := tt.Click("关闭面板"); err != nil || s.Open {
		t.Fatal("close")
	}
	if s.Document().Markdown == "" {
		t.Fatal("close deleted source")
	}
}

func TestProposalBlankCollectedOpinionShowsCorrection(t *testing.T) {
	s := proposalFixture()
	s.Collect(ProposalRange{s.Document().Ref, 0, len("同文"), "同文"}, "原意见")
	s.Editing = true
	s.Overall = "整体补充不会掩盖空白批注"
	var sends int
	tt := ui.NewTester(func(c *ui.Context) {
		ProposalCard(c, s, ProposalOptions{CanModify: true, Submit: func(ProposalSnapshot) { sends++ }})
	}, 600, 1000)
	if err := tt.Click("批注意见 #1"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Key(0, ui.KeyBackspace)
	if !tt.HasText("请填写意见，或移除此批注。") {
		t.Fatal("missing actionable field error")
	}
	if proposalHasOpinion(s) {
		t.Fatal("blank annotation wrongly enabled submission")
	}
	if _, ok := s.Begin(ProposalModify); ok || sends != 0 {
		t.Fatal("blank annotation submitted")
	}
	if err := tt.Click("移除批注"); err != nil {
		t.Fatal(err)
	}
	if !proposalHasOpinion(s) {
		t.Fatal("valid overall-only feedback stays blocked")
	}
}
