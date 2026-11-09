package mila

import (
	"github.com/egoist/mygo/ui"
	"testing"
)

func TestG02SidechatFrozenFailureAndIdentity(t *testing.T) {
	ref := SidechatRef{Program: "Kimi", Session: "main", Sidechat: "a", Window: "w", Source: "s", Version: "1"}
	a := NewSidechatState(ref)
	other := ref
	other.Sidechat = "b"
	b := NewSidechatState(other)
	a.Draft = SidechatDraft{Body: "原文", Attachments: []SidechatAttachment{{ID: "a", Name: "同名"}, {ID: "b", Name: "同名"}}}
	i, ok := a.BeginSend()
	if !ok {
		t.Fatal("send")
	}
	i.Attachments[0].Name = "外部修改"
	a.Draft.Body = "新稿"
	if b.Resolve(i, false, "") {
		t.Fatal("wrong sidechat")
	}
	bad := i
	bad.Ref.Window = "old"
	if a.Resolve(bad, false, "") {
		t.Fatal("old window")
	}
	a.Resolve(i, true, "")
	if _, ok = a.BeginSend(); ok {
		t.Fatal("unknown duplicated")
	}
	if !a.Resolve(i, false, "失败") || a.Draft.Body != "原文" || a.Draft.Attachments[0].Name != "同名" || a.Draft.Attachments[1].ID != "b" {
		t.Fatal("snapshot/order/overwrite")
	}
	j, _ := a.BeginSend()
	if a.Resolve(i, false, "") {
		t.Fatal("old request")
	}
	a.Draft.Body = "发送后新稿"
	a.Resolve(j, false, "")
	if a.Draft.Body != "发送后新稿" {
		t.Fatal("success erased newer draft")
	}
	k, _ := a.BeginSend()
	a.Dispose()
	if a.Resolve(k, false, "") {
		t.Fatal("disposed")
	}
}
func TestG02SidechatNativeInput(t *testing.T) {
	ref := SidechatRef{Session: "a", Sidechat: "s", Window: "w"}
	s := NewSidechatState(ref)
	s.Draft.Body = "独立正文"
	n := 0
	tt := ui.NewTester(func(c *ui.Context) {
		SidechatPanel(c, s, SidechatOptions{Ref: ref, Title: "侧聊", CanSend: true, Send: func(SidechatSend) { n++ }})
	}, 390, 844)
	if err := tt.Click("发送侧聊"); err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Fatal("send")
	}
	tt.Click("发送侧聊")
	if n != 1 {
		t.Fatal("pending resend")
	}
	if s.Feedback == "" {
		t.Fatal("pending not shown")
	}
}

func TestG02SidechatSendDoesNotResurrectUndo(t *testing.T) {
	ref := SidechatRef{Session: "s", Sidechat: "a", Window: "w"}
	s := NewSidechatState(ref)
	tt := ui.NewTester(func(c *ui.Context) {
		SidechatPanel(c, s, SidechatOptions{Ref: ref, Title: "side", CanSend: true, Send: func(SidechatSend) {}})
	}, 600, 700)
	if err := tt.Click("侧聊输入"); err != nil {
		t.Fatal(err)
	}
	tt.Type("already sent")
	if err := tt.Click("发送侧聊"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("侧聊输入"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Cmd, ui.KeyZ)
	if s.Draft.Body != "" {
		t.Fatalf("send clear resurrected old input: %q", s.Draft.Body)
	}
}
func TestG02SidechatCompositionDoesNotSend(t *testing.T) {
	ref := SidechatRef{Session: "s", Sidechat: "a", Window: "w"}
	s := NewSidechatState(ref)
	count := 0
	tt := ui.NewTester(func(c *ui.Context) {
		SidechatPanel(c, s, SidechatOptions{Ref: ref, Title: "side", CanSend: true, Send: func(SidechatSend) { count++ }})
	}, 600, 700)
	if err := tt.Click("侧聊输入"); err != nil {
		t.Fatal(err)
	}
	tt.Compose("中文", 2)
	tt.Key(ui.Cmd, ui.KeyEnter)
	if count != 0 {
		t.Fatal("IME composition shortcut sent input")
	}
}

func TestG02SidechatAttachmentOnlyClearResetsUndo(t *testing.T) {
	ref := SidechatRef{Session: "s", Sidechat: "a", Window: "w"}
	s := NewSidechatState(ref)
	tt := ui.NewTester(func(c *ui.Context) {
		SidechatPanel(c, s, SidechatOptions{Ref: ref, Title: "side", CanSend: true, Send: func(SidechatSend) {}})
	}, 600, 700)
	if err := tt.Click("侧聊输入"); err != nil {
		t.Fatal(err)
	}
	tt.Type("old deleted input")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Key(0, ui.KeyBackspace)
	s.Draft.Attachments = []SidechatAttachment{{ID: "a", Name: "image"}}
	tt.Frame()
	if err := tt.Click("发送侧聊"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("侧聊输入"); err != nil {
		t.Fatal(err)
	}
	tt.Key(ui.Cmd, ui.KeyZ)
	if s.Draft.Body != "" {
		t.Fatalf("attachment-only clear resurrected input: %q", s.Draft.Body)
	}
}
func TestG02SidechatKeyboardSendKeepsTypingTarget(t *testing.T) {
	ref := SidechatRef{Session: "s", Sidechat: "a", Window: "w"}
	s := NewSidechatState(ref)
	tt := ui.NewTester(func(c *ui.Context) {
		SidechatPanel(c, s, SidechatOptions{Ref: ref, Title: "side", CanSend: true, Send: func(SidechatSend) {}})
	}, 600, 700)
	tt.Click("侧聊输入")
	tt.Type("first")
	tt.Key(ui.Cmd, ui.KeyEnter)
	tt.Type("next draft")
	if s.Draft.Body != "next draft" {
		t.Fatalf("send lost input focus: %q", s.Draft.Body)
	}
}
