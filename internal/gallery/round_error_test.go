package gallery

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestRoundErrorGallerySizesThemes(t *testing.T) {
	for _, dark := range []bool{true, false} {
		for _, w := range []int{1280, 390} {
			t.Run(fmt.Sprintf("%v-%d", dark, w), func(t *testing.T) {
				s := New()
				s.Page = slices.Index(pageNames, "原生终轮错误")
				if s.Page < 0 {
					t.Fatal("missing page")
				}
				s.Dark = dark
				h := 900
				if w == 390 {
					h = 844
				}
				tt := ui.NewTester(s.View, w, h)
				shot(t, tt, fmt.Sprintf("round-compact-%v-%d", dark, w))
				// Actual user activation opens original card, then reads only original detail.
				if err := tt.Click("本轮失败 · 原生终止详情"); err != nil {
					t.Fatal(err)
				}
				tt.Advance(250 * time.Millisecond)
				if err := tt.Click("读取详情"); err != nil { // Narrow controls can put the card below the viewport.
					tt.Scroll(float32(w-15), float32(h-80), 0, 300)
					tt.Frame()
					if err := tt.Click("读取详情"); err != nil {
						t.Fatal(err)
					}
				}
				d := &s.RoundError
				if len(d.Pending) != 1 {
					t.Fatal("read missing")
				}
				d.reply("partial")
				tt.Frame()
				shot(t, tt, fmt.Sprintf("round-expanded-%v-%d", dark, w))
				raw, found := tt.Find(strings.Repeat("原始错误行 **not Markdown**\r\n", 32))
				if !found {
					t.Fatal("raw text missing")
				}
				if raw.Y > float32(h-150) {
					tt.Scroll(float32(w-15), float32(h-80), 0, 300)
					tt.Frame()
					raw, _ = tt.Find(strings.Repeat("原始错误行 **not Markdown**\r\n", 32))
				}
				tt.Scroll(raw.X+20, raw.Y+50, 0, 130)
				tt.Frame()
				if d.Card.RawScroll.Y <= 0 {
					t.Fatal("raw scroll did not move")
				}
				d.Card.Revise("next")
				r, _ := d.Card.BeginRead()
				d.read(r)
				d.reply("failure")
				tt.Frame()
				if d.Card.Detail.Raw == "" || d.Card.Failure == "" {
					t.Fatal("failure lost previous text")
				}
				shot(t, tt, fmt.Sprintf("round-failure-%v-%d", dark, w))
			})
		}
	}
}
func TestRoundErrorLocalComposition(t *testing.T) {
	s := New()
	s.Page = slices.Index(pageNames, "原生终轮错误")
	d := &s.RoundError
	original := d.Card
	tt := ui.NewTester(s.View, 1280, 1600)
	before, _ := tt.Find("本轮失败 · 原生终止详情")
	if err := tt.Click("切换当前轮"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("重复终止通知"); err != nil {
		t.Fatal(err)
	}
	after, _ := tt.Find("本轮失败 · 原生终止详情")
	if d.Card != original || before.Y != after.Y || d.Notifications != 2 {
		t.Fatal("duplicate/active round moved card")
	}
	for _, mode := range []string{"简洁", "标准", "完整"} {
		d.Mode = mode
		d.Grouped = true
		tt.Frame()
		if !tt.HasText("本轮失败") {
			t.Fatal("group swallowed independent card")
		}
	}
	d.Card.Open = true
	r, _ := d.Card.BeginRead()
	d.read(r)
	d.reply("complete")
	d.Card.Formatted = true
	d.Card.RawScroll.Y = 20
	if err := tt.Click("同错误新版正文"); err != nil {
		t.Fatal(err)
	}
	if d.Card != original || !d.Card.Open || !d.Card.Formatted || d.Card.RawScroll.Y != 20 {
		t.Fatal("revision reset state")
	}
	d.Loaded = false
	tt.Frame()
	if d.Card.Open {
		t.Fatal("absent slot did not close")
	}
	if tt.HasText("原始摘要") {
		t.Fatal("fake card")
	}
}
