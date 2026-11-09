package mila

import (
	"github.com/egoist/mygo/ui"
	"strings"
	"testing"
	"time"
)

func roundFixture() (*RoundErrorState, RoundErrorOptions) {
	r := RoundErrorRef{"s", "thread", "round-4", "native-error", "window-1"}
	s := &RoundErrorState{Ref: r, Source: "source-1"}
	return s, RoundErrorOptions{Ref: r, Slot: r, Source: s.Source, Terminated: true, SlotLoaded: true, Summary: "原始摘要"}
}
func TestRoundErrorOriginalReadLifecycle(t *testing.T) {
	s, _ := roundFixture()
	s.Open = true
	r, ok := s.BeginRead()
	if !ok {
		t.Fatal("no read")
	}
	for _, change := range []func(*RoundErrorRead){func(r *RoundErrorRead) { r.Ref.Session = "other" }, func(r *RoundErrorRead) { r.Ref.Thread = "other" }, func(r *RoundErrorRead) { r.Ref.Round = "other" }, func(r *RoundErrorRead) { r.Ref.Error = "other" }, func(r *RoundErrorRead) { r.Ref.Window = "other" }, func(r *RoundErrorRead) { r.Source = "other" }, func(r *RoundErrorRead) { r.Revision = "other" }, func(r *RoundErrorRead) { r.Generation++ }} {
		wrong := r
		change(&wrong)
		if s.Apply(wrong, RoundErrorDetail{}, "") {
			t.Fatal("wrong target accepted")
		}
	}
	partial := RoundErrorDetail{Raw: "exact\r\n**not markdown**", Coverage: RoundErrorPartial}
	if !s.Apply(r, partial, "") {
		t.Fatal("partial rejected")
	}
	r, _ = s.BeginRead()
	if !s.Apply(r, RoundErrorDetail{}, "read failed") || s.Detail != partial {
		t.Fatal("failure lost content")
	}
	s.Formatted = true
	s.RawScroll.Y = 31
	s.FormattedScroll.X = 12
	r, _ = s.BeginRead()
	s.Revise("body-2")
	if s.Apply(r, RoundErrorDetail{}, "") || !s.Open || !s.Formatted || s.RawScroll.Y != 31 || s.Detail != partial {
		t.Fatal("revision reset instance/readers or accepted late read")
	}
	next, _ := s.BeginRead()
	s.Close()
	s.Open = true
	if s.Apply(next, RoundErrorDetail{}, "") {
		t.Fatal("closed request revived")
	}
	next, _ = s.BeginRead()
	if !s.Apply(next, RoundErrorDetail{Coverage: RoundErrorEmpty}, "") || s.Detail.Raw != "" {
		t.Fatal("explicit empty not replacement")
	}
	if _, ok := s.BeginRead(); ok {
		t.Fatal("empty treated as missing")
	}
	s.Revise("body-3")
	next, ok = s.BeginRead()
	if !ok {
		t.Fatal("new revision blocked by old empty")
	}
	s.Apply(next, RoundErrorDetail{Raw: `{"x":1,"x":2,"n":1234567890123456789012345}`, JSON: true, Coverage: RoundErrorComplete}, "")
	s.Revise("body-4")
	if s.Detail.Coverage != RoundErrorComplete {
		t.Fatal("old coverage relabeled")
	}
}
func TestRoundErrorFactAndSlotGate(t *testing.T) {
	for _, change := range []func(*RoundErrorOptions){func(o *RoundErrorOptions) { o.Terminated = false }, func(o *RoundErrorOptions) { o.SlotLoaded = false }, func(o *RoundErrorOptions) { o.Slot.Round = "current" }, func(o *RoundErrorOptions) { o.Ref.Thread = "other" }, func(o *RoundErrorOptions) { o.Source = "other" }, func(o *RoundErrorOptions) { o.Ref.Error = "" }} {
		s, o := roundFixture()
		change(&o)
		s.Open = true
		s.BeginRead()
		tt := ui.NewTester(func(c *ui.Context) { c.SetTheme(Theme(false)); RoundErrorCard(c, s, o) }, 390, 844)
		if tt.HasText("本轮失败") || s.Open || s.Loading {
			t.Fatal("unconfirmed/absent slot made a card")
		}
	}
}
func TestRoundErrorKeyboardReadAndGeometry(t *testing.T) {
	for _, w := range []int{390, 1280} {
		s, o := roundFixture()
		o.Summary = strings.Repeat("长中文与 English native error summary 自然换行。", 8)
		var reads []RoundErrorRead
		o.Read = func(r RoundErrorRead) { reads = append(reads, r) }
		tt := ui.NewTester(func(c *ui.Context) {
			c.SetTheme(Theme(false))
			ui.Column(c).Fill().Padding(20).Children(func() { RoundErrorCard(c, s, o) })
		}, w, 900)
		summary, ok := tt.Find(o.Summary)
		if !ok || summary.H < 40 || summary.X+summary.W > float32(w) {
			t.Fatalf("summary clipped %+v", summary)
		}
		tt.Key(0, ui.KeyTab)
		tt.Key(0, ui.KeyEnter)
		tt.Advance(250 * time.Millisecond)
		if !s.Open {
			t.Fatal("keyboard disclosure failed")
		}
		if err := tt.Click("读取详情"); err != nil {
			t.Fatal(err)
		}
		if len(reads) != 1 {
			t.Fatal("click did not read")
		}
		s.Apply(reads[0], RoundErrorDetail{Raw: strings.Repeat("raw line\n", 100), Coverage: RoundErrorPartial}, "")
		tt.Frame()
		// Collapsing the native trigger leaves focus at that trigger, not in removed content.
		if err := tt.Click("本轮失败 · 原生终止详情"); err != nil {
			t.Fatal(err)
		}
		tt.Advance(250 * time.Millisecond)
		if s.Open || !tt.Focused("本轮失败 · 原生终止详情") {
			t.Fatal("collapse focus lost")
		}
	}
}
