package mila

import (
	"github.com/egoist/mygo/ui"
	"testing"
	"time"
)

func TestG02EnvironmentTypePreference(t *testing.T) {
	open := false
	ref := EnvironmentRef{Session: "a", Window: "w"}
	n := 0
	tt := ui.NewTester(func(c *ui.Context) {
		EnvironmentCard(c, EnvironmentOptions{Ref: ref, Summary: "实际 Agent", Expanded: &open, Preference: func(r EnvironmentRef, v bool) {
			if r != ref || v != open {
				t.Fatal("preference intent")
			}
			n++
		}, Values: []ValueOptions{{Label: "实际模型", Value: "actual", Known: true}, {Label: "CLI", Missing: "未知", Detail: "来源未提供"}}})
	}, 390, 844)
	if open || n != 0 {
		t.Fatal("mount default")
	}
	if err := tt.Click("执行环境 · 实际 Agent"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(250 * time.Millisecond)
	if !open || n != 1 {
		t.Fatal("preference click")
	}
	ref.Session = "b"
	tt.Frame()
	if !open {
		t.Fatal("session resets preference")
	}
	if _, ok := tt.Find("actual"); !ok {
		t.Fatal("missing actual value")
	}
}
