package mila

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"math"
	"testing"
	"time"
)

func contextReaderFixture() ContextDocument {
	return ContextDocument{Snapshot: ContextSnapshot{Ref: ContextRef{Program: "p", Session: "a", Window: "w", Snapshot: "v1", Request: "r1", Source: "native"}}, Body: "已确认原快照", Partial: true, Continuation: "page2", Entries: []ContextEntry{
		{ID: "instruction", Title: "系统指令", Category: "instructions", Role: "system", Kind: "message", Text: ActivityText{Text: "original\r\ntext", Coverage: ActivityComplete}},
		{ID: "tool", Title: "工具返回", Category: "returns", Role: "tool", Kind: "function_call_output", Text: ActivityText{Text: `{"large":9007199254740993,"x":1e+03,"x":2}`, Coverage: ActivityComplete, Language: "json"}, Continuation: "tail"},
	}}
}
func TestContextReaderReadOwnership(t *testing.T) {
	s := NewContextReaderState(contextReaderFixture())
	r, _ := s.Begin("", true)
	superseded := r
	r, _ = s.Begin("", true)
	next := s.Document()
	next.Snapshot.Ref.Snapshot = "v2"
	next.Snapshot.Ref.Request = "r2"
	if s.Apply(superseded, next, "") {
		t.Fatal("superseded accepted")
	}
	wrong := r
	wrong.Read.Ref.Window = "other"
	if s.Apply(wrong, next, "") {
		t.Fatal("wrong window accepted")
	}
	next.Snapshot.Ref.Session = "b"
	if s.Apply(r, next, "") {
		t.Fatal("cross object accepted")
	}
	next.Snapshot.Ref.Session = "a"
	s.Query = "text"
	s.entry("instruction").open = true
	s.Scroll.Y = 42
	if !s.Apply(r, next, "") {
		t.Fatal("same object new snapshot rejected")
	}
	if s.Query != "text" || !s.entry("instruction").open || s.Scroll.Y != 42 {
		t.Fatal("reading state lost")
	}
	if s.Locate(superseded.Read.Ref, "instruction") {
		t.Fatal("old request located")
	}
	if !s.Locate(next.Snapshot.Ref, "tool") {
		t.Fatal("exact locate rejected")
	}
	r, _ = s.Begin("tool", false)
	changed := s.Document()
	changed.Snapshot.Ref.Snapshot = "v3"
	if s.Apply(r, changed, "") {
		t.Fatal("continuation changed snapshot")
	}
	if !s.Apply(r, ContextDocument{}, "read failed") || s.Document().Entries[0].Text.Text != "original\r\ntext" {
		t.Fatal("failure discarded old text")
	}
	r, _ = s.Begin("", true)
	s.Close()
	s.Reopen()
	if s.Apply(r, next, "") {
		t.Fatal("closed read accepted after reopen")
	}
}
func TestContextReaderDetachedAndRemoval(t *testing.T) {
	d := contextReaderFixture()
	s := NewContextReaderState(d)
	d.Entries[0].Text.Text = "mutated"
	copy := s.Document()
	copy.Entries[0].Text.Text = "changed"
	if s.Document().Entries[0].Text.Text != "original\r\ntext" {
		t.Fatal("aliased snapshot")
	}
	r, _ := s.Begin("", true)
	bad := s.Document()
	bad.Entries = append(bad.Entries, bad.Entries[0])
	if s.Apply(r, bad, "") {
		t.Fatal("duplicate identities accepted")
	}
	s.entry("instruction").open = true
	s.Forget("instruction")
	if s.entries["instruction"] == nil {
		t.Fatal("live reader forgotten")
	}
	good := s.Document()
	good.Entries = nil
	s.Apply(r, good, "")
	s.Forget("instruction")
	if s.entries["instruction"] != nil {
		t.Fatal("obsolete reader retained")
	}
}
func TestContextReaderNativeControls(t *testing.T) {
	s := NewContextReaderState(contextReaderFixture())
	calls := 0
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(Theme(true))
		ContextReader(c, s, ContextReaderOptions{Load: func(ContextLoad) { calls++ }})
	}, 390, 844)
	tt.Frame()
	if err := tt.Click("02 工具返回"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if !tt.HasText("完整正文") {
		t.Fatal("raw body not expanded")
	}
	if err := tt.Click("格式化 · 原文"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !s.entry("tool").reader.Formatted {
		t.Fatal("format mode not native bound")
	}
	if err := tt.Click("原生角色"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyDown)
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	if s.Role != "system" {
		t.Fatalf("native role selection lost: %q", s.Role)
	}
	tt.Key(0, ui.KeyEscape)
	s.Role = ""
	s.Query = "SYSTEM"
	tt.Frame()
	if !tt.HasText("01 系统指令 · system · message") || tt.HasText("02 工具返回 · tool") {
		t.Fatal("role search")
	}
	s.Query = "missing"
	tt.Frame()
	if !tt.HasText("没有匹配") {
		t.Fatal("empty state")
	}
	s.Query = ""
	s.Category = "returns"
	tt.Frame()
	if tt.HasText("01 系统指令 · system · message") {
		t.Fatal("category ignored")
	}
	s.Category = ""
	s.Role = "system"
	tt.Frame()
	if tt.HasText("02 工具返回 · tool") {
		t.Fatal("role ignored")
	}
	if calls != 0 {
		t.Fatal("view/filter executed reads")
	}
}

func TestContextReaderRefreshKeepsVisibleAnchor(t *testing.T) {
	d := contextReaderFixture()
	for i := 0; i < 60; i++ {
		e := d.Entries[0]
		e.ID = fmt.Sprint(i)
		e.Title = fmt.Sprint("输入 ", i)
		d.Entries = append(d.Entries, e)
	}
	s := NewContextReaderState(d)
	tt := ui.NewTester(func(c *ui.Context) { ContextReader(c, s, ContextReaderOptions{}) }, 800, 900)
	s.Scroll.Y = 400
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
	anchor, offset := s.anchor, s.anchorOffset
	if anchor == "" {
		t.Fatal("no reading anchor")
	}
	r, _ := s.Begin("", true)
	next := s.Document()
	e := next.Entries[0]
	e.ID = "inserted"
	next.Entries = append([]ContextEntry{e}, next.Entries...)
	next.Snapshot.Ref.Snapshot = "v2"
	if !s.Apply(r, next, "") {
		t.Fatal("refresh rejected")
	}
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
	tt.Frame()
	if s.anchor != anchor || math.Abs(float64(s.anchorOffset-offset)) > 1 {
		t.Fatalf("anchor moved %q:%v -> %q:%v", anchor, offset, s.anchor, s.anchorOffset)
	}
}
