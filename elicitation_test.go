package mila

import (
	"github.com/egoist/mygo/ui"
	"testing"
)

func testElicitation() *ElicitationState {
	return NewElicitationState(ElicitationRequest{Ref: ElicitationRef{Session: "s", Thread: "t", Request: "r", Version: "1", Window: "w"}, Kind: ElicitationForm, NativeType: "form", Title: "表单", Fields: []FormField{{ID: "name", Label: "名称", Kind: FormText, Required: true, MaxLength: 4}, {ID: "bool", Label: "布尔", Kind: FormBool, Required: true}, {ID: "num", Label: "数字", Kind: FormInteger, Minimum: "0"}, {ID: "multi", Label: "多选", Kind: FormMulti, Required: true, Options: []FormOption{{ID: "x", Label: "同名", Value: "native-x"}, {ID: "y", Label: "另项", Value: "native-y"}}}}, Actions: []ElicitationAction{{ID: "send", Label: "提交", Decision: "accept", Answer: true}, {ID: "no", Label: "拒绝", Decision: "decline"}}})
}
func TestElicitationNativeEditing(t *testing.T) {
	s := testElicitation()
	sends := 0
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(Theme(true))
		ui.Column(c).Padding(20).Children(func() {
			ElicitationCard(c, s, ElicitationOptions{Ref: s.Request().Ref, CanSubmit: true, Submit: func(ElicitationSnapshot) { sends++ }})
		})
	}, 600, 1300)
	if e := tt.Click("名称 · 必填"); e != nil {
		t.Fatal(e)
	}
	tt.Type("报告")
	tt.Key(0, ui.KeyEnter)
	if s.Draft["name"].Text != "报告" || sends != 0 {
		t.Fatal("native edit lost or submitted", s.Draft)
	}
	if e := tt.Click("否"); e != nil {
		t.Fatal(e)
	}
	if !s.Draft["bool"].Present || s.Draft["bool"].Bool {
		t.Fatal("false collapsed to absent", s.Draft)
	}
	tt.Click("同名")
	tt.Click("数字")
	tt.Type("9007199254740993")
	tt.Click("提交")
	if sends != 1 || s.Pending().Values["num"].Number != "9007199254740993" {
		t.Fatal("exact submit lost", s.Pending())
	}
	tt.Click("提交")
	if sends != 1 {
		t.Fatal("duplicate")
	}
	snap := s.Pending()
	s.Accept(snap, ElicitationResult{Status: ElicitationNotSent, Retryable: true})
	tt.Frame()
	tt.Click("重试原回答")
	if sends != 2 || s.Pending().Intent != snap.Intent {
		t.Fatal("retry changed intent")
	}
}
func TestElicitationIdentityAndEvidence(t *testing.T) {
	s := testElicitation()
	ref := s.Request().Ref
	if _, ok := s.Begin(ref, "send"); ok || len(s.Errors) != 3 {
		t.Fatal("empty accepted", s.Errors)
	}
	s.Draft["name"] = FormValue{Present: true, Text: "报告"}
	s.Draft["bool"] = FormValue{Present: true, Bool: false}
	s.Draft["num"] = FormValue{Present: true, Number: "0"}
	s.Draft["multi"] = FormValue{Present: true, Selected: []string{"x"}}
	snap, ok := s.Begin(ref, "send")
	if !ok {
		t.Fatal(s.Errors)
	}
	snap.Values["multi"] = FormValue{Present: true, Selected: []string{"y"}}
	if s.Accept(snap, ElicitationResult{Status: ElicitationDone}) {
		t.Fatal("modified accepted")
	}
	snap = s.Pending()
	s.Draft["multi"] = FormValue{Present: true, Selected: []string{"y"}}
	other := testElicitation()
	other.request.Ref.Request = "other"
	if other.Accept(snap, ElicitationResult{Status: ElicitationDone}) {
		t.Fatal("retargeted")
	}
	if !s.Accept(snap, ElicitationResult{Status: ElicitationUnknown}) {
		t.Fatal("unknown rejected")
	}
	if _, ok := s.Retry(); ok {
		t.Fatal("unknown retry")
	}
	if !s.Accept(snap, ElicitationResult{Status: ElicitationNotSent, Retryable: true}) {
		t.Fatal("not sent rejected")
	}
	again, ok := s.Retry()
	if !ok || again.Values["multi"].Selected[0] != "x" || again.Values["num"].Number != "0" {
		t.Fatal("retry changed values")
	}
	s.Observe(ref, ElicitationResult{Status: ElicitationDone})
	if s.Accept(again, ElicitationResult{Status: ElicitationWaiting}) || s.Result().HasDecision {
		t.Fatal("revived or invented")
	}
	s = testElicitation()
	snap, _ = s.Begin(s.Request().Ref, "no")
	s.Close()
	if s.Accept(snap, ElicitationResult{Status: ElicitationDone}) {
		t.Fatal("closed accepted")
	}
	s = testElicitation()
	snap, _ = s.Begin(s.Request().Ref, "no")
	s.request.Ref.Version = "2"
	if s.Accept(snap, ElicitationResult{Status: ElicitationDone}) {
		t.Fatal("revision accepted")
	}
}
func TestElicitationConstraintsAndUnsupported(t *testing.T) {
	for _, x := range []struct {
		f FormField
		v FormValue
	}{{FormField{Kind: FormText, Pattern: "^[A-Z]+$"}, FormValue{Present: true, Text: "bad"}}, {FormField{Kind: FormNumber, Maximum: "0.100000000000000001"}, FormValue{Present: true, Number: "0.100000000000000002"}}, {FormField{Kind: FormInteger}, FormValue{Present: true, Number: "1.5"}}, {FormField{Kind: FormNumber}, FormValue{Present: true, Number: "01"}}} {
		if validateFormValue(x.f, x.v) == "" {
			t.Fatal("invalid accepted", x)
		}
	}
	s := testElicitation()
	s.request.Kind = ElicitationUnsupported
	if _, ok := s.Begin(s.request.Ref, "no"); ok {
		t.Fatal("unsupported responded")
	}
	s = testElicitation()
	s.request.Fields[0].Kind = 99
	if _, ok := s.Begin(s.request.Ref, "send"); ok {
		t.Fatal("unknown schema accepted")
	}
	s = testElicitation()
	s.request.Kind = ElicitationURL
	s.request.Fields = nil
	s.request.URL = "https://example.invalid/?a=1&b=2"
	opens, sends := 0, 0
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Padding(20).Children(func() {
			ElicitationCard(c, s, ElicitationOptions{Ref: s.Request().Ref, CanSubmit: true, Open: func(ref ElicitationRef, url string) {
				if ref.Round != "" || url != s.request.URL {
					t.Fatal("rewrote source")
				}
				opens++
			}, Submit: func(ElicitationSnapshot) { sends++ }})
		})
	}, 600, 900)
	if opens+sends != 0 {
		t.Fatal("render acted")
	}
	tt.Click("打开原链接")
	if opens != 1 || sends != 0 {
		t.Fatal("open submitted")
	}
	tt.Click("提交")
	if sends != 1 {
		t.Fatal("thread request blocked")
	}
}

func TestElicitationHistoryShowsActualAnswersWithoutDraftFallback(t *testing.T) {
	s := testElicitation()
	s.Draft["name"] = FormValue{Present: true, Text: "本地旧稿"}
	s.Draft["bool"] = FormValue{Present: true, Bool: true}
	s.Draft["num"] = FormValue{Present: true, Number: "7"}
	actual := map[string]FormValue{
		"name":  {Present: true, Text: "实际报告"},
		"bool":  {Present: true, Bool: false},
		"num":   {Present: true, Number: "9007199254740993"},
		"multi": {Present: true, Selected: []string{"x", "unknown-option"}},
	}
	if !s.Observe(s.Request().Ref, ElicitationResult{Status: ElicitationDone, HasDecision: true, Decision: "accept", Values: actual}) {
		t.Fatal("actual history rejected")
	}
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(Theme(false))
		ui.Column(c).Fill().Padding(20).Children(func() {
			ElicitationCard(c, s, ElicitationOptions{Ref: s.Request().Ref, CanSubmit: true, Submit: func(ElicitationSnapshot) { t.Fatal("historical answer submitted") }})
		})
	}, 600, 1200)
	for _, text := range []string{"实际答案", "实际报告", "否", "9007199254740993", "同名；未识别选项：unknown-option"} {
		if !tt.HasText(text) {
			t.Errorf("missing readable actual answer %q", text)
		}
	}
	if tt.HasText("本地旧稿") || tt.HasText("提交") || tt.HasText(`"Present"`) {
		t.Fatal("draft, internal structure or response controls shown as history")
	}
	if s.Draft["name"].Text != "本地旧稿" || !s.Draft["bool"].Bool || s.Draft["num"].Number != "7" {
		t.Fatal("historical rendering overwrote the local draft")
	}
	missing := testElicitation()
	missing.Draft["name"] = FormValue{Present: true, Text: "不能补成历史"}
	missing.Observe(missing.Request().Ref, ElicitationResult{Status: ElicitationDone})
	tt = ui.NewTester(func(c *ui.Context) {
		ElicitationCard(c, missing, ElicitationOptions{Ref: missing.Request().Ref})
	}, 600, 1200)
	if !tt.HasText("未提供实际答案") || tt.HasText("不能补成历史") {
		t.Fatal("missing historical answer was replaced with draft")
	}
}

func TestElicitationHistoryRetainsUnselectedOriginalOptions(t *testing.T) {
	for _, hasAnswer := range []bool{true, false} {
		s := testElicitation()
		s.Draft["multi"] = FormValue{Present: true, Selected: []string{"y"}}
		result := ElicitationResult{Status: ElicitationDone}
		if hasAnswer {
			result.Values = map[string]FormValue{"multi": {Present: true, Selected: []string{"x"}}}
		}
		s.Observe(s.Request().Ref, result)
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(Theme(false))
			ui.Column(c).Fill().Padding(20).Children(func() {
				ElicitationCard(c, s, ElicitationOptions{Ref: s.Request().Ref})
			})
		}, 390, 1200)
		for _, option := range []string{"同名", "另项"} {
			if !tt.HasText(option) {
				t.Errorf("original option missing after Done: %q, actual answer present=%v", option, hasAnswer)
			}
		}
		answer := "未提供实际答案"
		if hasAnswer {
			answer = "同名"
		}
		if !tt.HasText(answer) || s.Draft["multi"].Selected[0] != "y" {
			t.Fatal("actual answer or retained draft changed")
		}
	}
}
