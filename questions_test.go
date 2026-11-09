package mila

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"reflect"
	"testing"
)

func questionFixture() (QuestionRef, []Question) {
	return QuestionRef{"session", "request", "v1", "window"}, []Question{
		{ID: "one", Title: "位置", Options: []QuestionOption{{ID: "a", Label: "甲"}, {ID: "b", Label: "乙"}}, AllowText: true},
		{ID: "many", Title: "保留内容", Multiple: true, Options: []QuestionOption{{ID: "a", Label: "同名甲"}, {ID: "b", Label: "同名乙"}}, AllowText: true},
	}
}
func TestQuestionSnapshotAndOriginalIdentity(t *testing.T) {
	ref, qs := questionFixture()
	d := NewQuestionDraft(ref, qs)
	s := QuestionState{Ref: ref}
	d.Values["many"].Selected = []string{"a", "b"}
	d.Values["one"].Text = "原稿"
	snap, ok := s.Begin(d, QuestionLater)
	if !ok {
		t.Fatal("begin")
	}
	d.Values["many"].Selected[0] = "changed"
	d.Values["one"].Text = "新稿"
	snap.Values["many"].Selected[1] = "callback mutation"
	pending := s.Pending()
	if !reflect.DeepEqual(pending.Values["many"].Selected, []string{"a", "b"}) {
		t.Fatal("snapshot shared reference")
	}
	if _, ok := s.Begin(d, QuestionAnswer); ok {
		t.Fatal("duplicate while answering")
	}
	wrong := pending
	wrong.Ref.Window = "new"
	if s.Accept(wrong, QuestionResult{Status: QuestionResolved}) {
		t.Fatal("wrong window accepted")
	}
	wrong = pending
	wrong.Ref.Version = "v2"
	if s.Accept(wrong, QuestionResult{Status: QuestionResolved}) {
		t.Fatal("wrong definition accepted")
	}
	if !s.Accept(pending, QuestionResult{Status: QuestionWaiting, Failed: true, Retryable: true, Detail: "failed"}) {
		t.Fatal("failure")
	}
	retry, ok := s.Retry()
	if !ok || retry.Action != pending.Action || retry.Intent != QuestionLater || retry.Values["one"].Text != "原稿" {
		t.Fatal("retry changed intent")
	}
	if !s.Accept(retry, QuestionResult{Status: QuestionUnknown}) {
		t.Fatal("unknown")
	}
	if _, ok := s.Retry(); ok {
		t.Fatal("unknown retried")
	}
	answers := map[string]QuestionValue{"one": {Text: "实际旧答案"}}
	if !s.Accept(pending, QuestionResult{Status: QuestionResolved, Answers: answers}) {
		t.Fatal("resolved")
	}
	answers["one"] = QuestionValue{Text: "mutated"}
	if d.Values["one"].Text != "新稿" || s.Result.Answers["one"].Text != "实际旧答案" {
		t.Fatal("receipt changed draft or shared answer map")
	}
	if s.Accept(pending, QuestionResult{Status: QuestionWaiting}) {
		t.Fatal("terminal reopened")
	}
}
func TestQuestionNativeChoicesAndKeys(t *testing.T) {
	ref, qs := questionFixture()
	d := NewQuestionDraft(ref, qs)
	s := QuestionState{Ref: ref}
	calls := 0
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(Theme(true))
		QuestionCard(c, &d, &s, QuestionCardOptions{Ref: ref, Title: "问题", Questions: qs, CanAnswer: true, Answer: func(QuestionSnapshot) { calls++ }})
	}, 600, 900)
	if len(d.Values["one"].Selected) != 0 {
		t.Fatal("preselected")
	}
	tt.Click("甲")
	tt.Key(0, ui.KeyDown)
	if !reflect.DeepEqual(d.Values["one"].Selected, []string{"b"}) {
		t.Fatalf("keyboard radio lost: %+v", d.Values["one"])
	}
	tt.Click("同名甲")
	tt.Click("同名乙")
	if len(d.Values["many"].Selected) != 2 || calls != 0 {
		t.Fatal("choice submitted or multi lost")
	}
	tt.Click("位置 · 自填")
	tt.Type("中文答案")
	tt.Key(ui.Ctrl, ui.KeyZ)
	tt.Type("真实稿")
	tt.Click("回答")
	tt.Click("回答")
	if calls != 1 || s.Result.Status != QuestionAnswering {
		t.Fatal("submit count")
	}
}

func TestQuestionHistoryAvailabilityAndDefinitionChange(t *testing.T) {
	for _, status := range []QuestionStatus{QuestionResolved, QuestionInvalid, QuestionUnknown, 99} {
		t.Run(fmt.Sprint(status), func(t *testing.T) {
			ref, qs := questionFixture()
			d := NewQuestionDraft(ref, qs)
			d.Values["one"].Text = "not historical"
			s := QuestionState{Ref: ref, Result: QuestionResult{Status: status}}
			calls := 0
			checks := 0
			tt := ui.NewTester(func(c *ui.Context) {
				c.SetTheme(Theme(false))
				QuestionCard(c, &d, &s, QuestionCardOptions{Ref: ref, Title: "test", Questions: qs, CanAnswer: true, Answer: func(QuestionSnapshot) { calls++ }, Check: func(QuestionRef, QuestionSnapshot) { checks++ }})
			}, 600, 900)
			if status == QuestionResolved && !tt.HasText("实际答案：未提供") {
				t.Fatal("invented historical answer")
			}
			if err := tt.Click("回答"); err == nil {
				t.Fatal("terminal or unknown offers answer")
			}
			if err := tt.Click("核原请求"); err != nil {
				t.Fatal(err)
			}
			if checks != 1 || calls != 0 {
				t.Fatal("check submitted")
			}
		})
	}
	ref, qs := questionFixture()
	d := NewQuestionDraft(ref, qs)
	s := QuestionState{Ref: ref}
	calls := 0
	o := QuestionCardOptions{Ref: ref, Title: "test", Questions: qs, Answer: func(QuestionSnapshot) { calls++ }}
	tt := ui.NewTester(func(c *ui.Context) { QuestionCard(c, &d, &s, o) }, 600, 900)
	tt.Click("回答")
	if calls != 0 {
		t.Fatal("unavailable submitted")
	}
	o.CanAnswer = true
	o.Ref.Version = "new"
	tt.Frame()
	tt.Click("回答")
	if calls != 0 || len(d.Values["one"].Selected) != 0 {
		t.Fatal("changed definition accepted old draft")
	}
}

func TestQuestionReconciliationRequiresMatchingDefinition(t *testing.T) {
	ref, qs := questionFixture()
	d := NewQuestionDraft(ref, qs)
	s := QuestionState{Ref: ref}
	sent, ok := s.Begin(d, QuestionAnswer)
	if !ok || !s.Accept(sent, QuestionResult{Status: QuestionUnknown}) {
		t.Fatal("cannot prepare unknown original request")
	}
	shown := ref
	shown.Version = "new-definition"
	checks := 0
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(Theme(false))
		QuestionCard(c, &d, &s, QuestionCardOptions{
			Ref: shown, Title: "新定义尚未就绪", Questions: qs,
			Check: func(got QuestionRef, pending QuestionSnapshot) {
				checks++
				if got != ref || pending.Ref != ref || pending.Action != sent.Action {
					t.Errorf("reconciliation lost original identity: ref=%+v pending=%+v", got, pending)
				}
			},
		})
	}, 600, 900)
	button, ok := tt.AccessByRole(ui.RoleButton, "核原请求")
	if !ok {
		t.Fatal("reconciliation action absent")
	}
	tt.ClickAt(button.Bounds.X+button.Bounds.W/2, button.Bounds.Y+button.Bounds.H/2)
	if checks != 0 || !button.Disabled {
		t.Fatalf("mismatched question remained actionable: checks=%d disabled=%v", checks, button.Disabled)
	}
	shown = ref
	tt.Frame()
	if err := tt.Click("核原请求"); err != nil {
		t.Fatal(err)
	}
	if checks != 1 {
		t.Fatal("original matching request cannot be reconciled")
	}
}
