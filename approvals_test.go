package mila

import (
	"github.com/egoist/mygo/ui"
	"strings"
	"testing"
	"time"
)

func approvalFixture() ApprovalRequest {
	return ApprovalRequest{Ref: ApprovalRef{"s", "t", "r", "request", "v1", "w1"}, NativeType: "native/command", Kind: ApprovalCommand, Command: "echo untouched", CWD: "/work", Actions: []ApprovalAction{{ID: "once", Label: "允许本次", Value: `{"decision":"exact"}`}, {ID: "deny", Label: "拒绝", Value: `"decline"`}}}
}
func TestApprovalImmutableLifecycle(t *testing.T) {
	r := approvalFixture()
	s := NewApprovalState(r)
	r.Actions[0].Value = "mutated"
	if _, ok := s.Begin(ApprovalRef{}, "once"); ok {
		t.Fatal("wrong ref accepted")
	}
	sent, ok := s.Begin(s.Request().Ref, "once")
	if !ok || sent.Decision != `{"decision":"exact"}` {
		t.Fatal("original lost", sent)
	}
	sent.Request.Actions[0].Value = "bad"
	if s.Accept(sent, ApprovalResult{Status: ApprovalResolved}) {
		t.Fatal("modified snapshot accepted")
	}
	sent = s.Pending()
	if _, ok := s.Begin(sent.Request.Ref, "deny"); ok {
		t.Fatal("double submission")
	}
	if !s.Accept(sent, ApprovalResult{Status: ApprovalUnknown}) {
		t.Fatal("unknown rejected")
	}
	if _, ok := s.Retry(); ok {
		t.Fatal("unknown retried")
	}
	if !s.Accept(sent, ApprovalResult{Status: ApprovalFailed, Retryable: true}) {
		t.Fatal("explicit failure rejected")
	}
	retry, ok := s.Retry()
	if !ok || !approvalSnapshotEqual(retry, sent) {
		t.Fatal("retry drift")
	}
	if !s.Observe(sent.Request.Ref, ApprovalResult{Status: ApprovalResolved}) {
		t.Fatal("external resolution rejected")
	}
	if s.Accept(sent, ApprovalResult{Status: ApprovalFailed}) || s.Result().HasDecision {
		t.Fatal("late revival or invented decision")
	}
	for _, change := range []func(*ApprovalRef){func(r *ApprovalRef) { r.Session = "x" }, func(r *ApprovalRef) { r.Thread = "x" }, func(r *ApprovalRef) { r.Round = "x" }, func(r *ApprovalRef) { r.Request = "x" }, func(r *ApprovalRef) { r.Version = "x" }, func(r *ApprovalRef) { r.Window = "x" }} {
		s := NewApprovalState(approvalFixture())
		snap, _ := s.Begin(s.Request().Ref, "once")
		change(&snap.Request.Ref)
		if s.Accept(snap, ApprovalResult{Status: ApprovalResolved}) {
			t.Fatal("wrong identity accepted")
		}
	}
	s = NewApprovalState(approvalFixture())
	sent, _ = s.Begin(s.Request().Ref, "once")
	s.Close()
	if s.Accept(sent, ApprovalResult{Status: ApprovalResolved}) {
		t.Fatal("closed revived")
	}
}
func TestApprovalScopeAndNativeInput(t *testing.T) {
	r := approvalFixture()
	r.Kind = ApprovalPermissions
	r.Scopes = []ApprovalScope{{"read", "仅只读", `{"read":["/work"]}`}, {"all", "全部范围", `{"read":["/work"],"network":true}`}}
	r.Actions[0].ScopeIDs = []string{"read", "all"}
	s := NewApprovalState(r)
	calls := 0
	o := ApprovalOptions{Ref: r.Ref, CanSubmit: true, Submit: func(snap ApprovalSnapshot) {
		calls++
		if snap.Scope != r.Scopes[0].Value {
			t.Error("scope expanded", snap.Scope)
		}
	}}
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(Theme(false))
		ui.Column(c).Fill().Padding(20).Children(func() { ApprovalCard(c, s, o) })
	}, 390, 1200)
	tt.Frame()
	if calls != 0 {
		t.Fatal("render approved")
	}
	if err := tt.Click("允许本次"); err == nil && calls != 0 {
		t.Fatal("unselected scope approved")
	}
	if err := tt.Click("仅只读"); err != nil {
		t.Fatal(err)
	}
	if calls != 0 {
		t.Fatal("choice approved")
	}
	if err := tt.Click("允许本次"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if calls != 1 {
		t.Fatal("explicit click missing", calls)
	}
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if calls != 1 {
		t.Fatal("repeated submission")
	}
}
func TestApprovalNoCapabilityAndIdentity(t *testing.T) {
	for _, mode := range []string{"nil", "mismatch", "disabled"} {
		t.Run(mode, func(t *testing.T) {
			r := approvalFixture()
			s := NewApprovalState(r)
			calls := 0
			o := ApprovalOptions{Ref: r.Ref, CanSubmit: true, Submit: func(ApprovalSnapshot) { calls++ }}
			switch mode {
			case "nil":
				o.Submit = nil
			case "mismatch":
				o.Ref.Window = "new"
			case "disabled":
				o.CanSubmit = false
			}
			tt := ui.NewTester(func(c *ui.Context) { ApprovalCard(c, s, o) }, 390, 844)
			tt.Key(0, ui.KeyTab)
			tt.Key(0, ui.KeyEnter)
			tt.Click("允许本次")
			if calls != 0 {
				t.Fatal("unavailable acted")
			}
		})
	}
}
func TestApprovalDetailsReadLifecycle(t *testing.T) {
	r := approvalFixture()
	s := &ApprovalDetails{Ref: r.Ref, Source: "saved", Raw: "old", Coverage: ApprovalPartial}
	reads := 0
	var token ApprovalRead
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(Theme(true))
		ui.Column(c).Fill().Padding(20).Children(func() { ApprovalRequestDetails(c, s, r, r.Ref, func(x ApprovalRead) { reads++; token = x }) })
	}, 390, 1200)
	if reads != 0 {
		t.Fatal("render read")
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyEnter)
	tt.Advance(250 * time.Millisecond)
	if !s.Open || reads != 0 {
		t.Fatal("expand read automatically")
	}
	if err := tt.Click("读取原请求"); err != nil {
		t.Fatal(err)
	}
	if reads != 1 {
		t.Fatal("missing read")
	}
	wrong := token
	wrong.Ref.Round = "new"
	if s.Apply(wrong, "bad", ApprovalComplete, "") {
		t.Fatal("wrong source accepted")
	}
	if !s.Apply(token, "", ApprovalMissing, "failed") || s.Raw != "old" {
		t.Fatal("failure lost content")
	}
	token, _ = s.BeginRead()
	s.Revise("next")
	if s.Apply(token, "bad", ApprovalComplete, "") {
		t.Fatal("late revision accepted")
	}
	s.Formatted = true
	s.RawScroll.Y = 12
	token, _ = s.BeginRead()
	s.Close()
	s.Open = true
	if s.Apply(token, "bad", ApprovalComplete, "") {
		t.Fatal("close late accepted")
	}
	token, _ = s.BeginRead()
	raw := `{"n":123456789012345678901,"x":1,"x":2}`
	if !s.Apply(token, raw, ApprovalComplete, "") {
		t.Fatal("complete rejected")
	}
	formatted, _ := FormatJSON(s.Raw)
	if !strings.Contains(formatted, "123456789012345678901") || strings.Count(formatted, `"x"`) != 2 {
		t.Fatal("lossy json")
	}
}

func TestApprovalMalformedDefinitionAndLongCommand(t *testing.T) {
	for _, mutate := range []func(*ApprovalRequest){func(r *ApprovalRequest) { r.Actions = append(r.Actions, r.Actions[0]) }, func(r *ApprovalRequest) { r.Actions[0].ScopeIDs = []string{"absent"} }, func(r *ApprovalRequest) { r.NativeType = "" }, func(r *ApprovalRequest) { r.Kind = 99 }} {
		r := approvalFixture()
		mutate(&r)
		s := NewApprovalState(r)
		if _, ok := s.Begin(r.Ref, "once"); ok {
			t.Fatal("malformed capability acted")
		}
	}
	r := approvalFixture()
	r.Command = strings.Repeat("printf exact-no-execution-", 80)
	r.CWD = "/workspace/" + strings.Repeat("same-name/", 25)
	s := NewApprovalState(r)
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(Theme(false))
		ui.Column(c).Fill().Padding(20).Children(func() { ApprovalCard(c, s, ApprovalOptions{Ref: r.Ref}) })
	}, 390, 1200)
	block, ok := tt.Find(r.Command)
	if !ok {
		t.Fatal("long raw lost")
	}
	tt.Scroll(block.X+10, block.Y+10, 200, 0)
	tt.Frame()
	if s.CommandScroll.X <= 0 {
		t.Fatal("raw command not scrollable")
	}
	path, ok := tt.Find(r.CWD)
	if !ok || path.X+path.W > 390 {
		t.Fatal("path overflow", path)
	}
}

func TestApprovalDetailsInvalidJSONKeepsRawScroll(t *testing.T) {
	r := approvalFixture()
	valid := "[\n" + strings.Repeat("\"original-row\",\n", 80) + "\"tail\"\n]"
	s := &ApprovalDetails{Ref: r.Ref, Source: "saved", Raw: valid, Coverage: ApprovalComplete, Open: true}
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(Theme(false))
		ui.Column(c).Fill().Padding(20).Children(func() { ApprovalRequestDetails(c, s, r, r.Ref, nil) })
	}, 600, 1200)
	wheel := func() {
		t.Helper()
		anchor := "原请求完整快照"
		if tt.HasText("格式化 JSON") {
			anchor = "格式化 JSON"
		}
		b, ok := tt.Find(anchor)
		if !ok {
			t.Fatal("missing reader anchor")
		}
		tt.Scroll(b.X+30, b.Y+b.H+SpaceInline+30, 0, 80)
		tt.Frame()
	}
	wheel()
	if s.RawScroll.Y <= 0 {
		t.Fatal("raw wheel did not move")
	}
	if err := tt.Click("格式化 JSON"); err != nil {
		t.Fatal(err)
	}
	wheel()
	if !s.Formatted || s.FormattedScroll.Y <= 0 {
		t.Fatal("formatted wheel did not move")
	}
	rawY, formattedY := s.RawScroll.Y, s.FormattedScroll.Y
	s.Revise("invalid-json")
	read, ok := s.BeginRead()
	if !ok || !s.Apply(read, strings.Repeat("incomplete native request\n", 100), ApprovalComplete, "") {
		t.Fatal("new original snapshot not accepted")
	}
	tt.Frame()
	if tt.HasText("格式化 JSON") {
		t.Fatal("invalid JSON offered formatting")
	}
	wheel()
	if s.RawScroll.Y <= rawY || s.FormattedScroll.Y != formattedY {
		t.Fatalf("fallback scrolled the wrong reader: raw %v -> %v, formatted %v -> %v", rawY, s.RawScroll.Y, formattedY, s.FormattedScroll.Y)
	}
}
