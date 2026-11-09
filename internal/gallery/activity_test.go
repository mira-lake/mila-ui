package gallery

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestActivityGallerySizesThemes(t *testing.T) {
	page := slices.Index(pageNames, "工具与公开思考详情")
	if page < 0 {
		t.Fatal("missing activity page")
	}
	for _, dark := range []bool{true, false} {
		for _, width := range []int{1280, 390} {
			t.Run(fmt.Sprintf("%v-%d", dark, width), func(t *testing.T) {
				s := New()
				s.Page = page
				s.Dark = dark
				h := 900
				if width == 390 {
					h = 844
				}
				tt := ui.NewTester(s.View, width, h)
				shot(t, tt, fmt.Sprintf("activity-compact-%v-%d", dark, width))
				// Open a stable original object, independent of repeated display names.
				s.Activity.Cards[0].Open = true
				tt.Frame()
				tt.Advance(250 * time.Millisecond)
				shot(t, tt, fmt.Sprintf("activity-expanded-%v-%d", dark, width))
				for i := 0; i < 4; i++ {
					s.Activity.Cards[i].Close()
				}
				s.Activity.Cards[1].Open = true
				tt.Frame()
				tt.Advance(250 * time.Millisecond)
				shot(t, tt, fmt.Sprintf("activity-error-empty-%v-%d", dark, width))
			})
		}
	}
}
func TestActivityGalleryManualReplies(t *testing.T) {
	d := newActivity()
	a, b := d.Cards[0], d.Cards[1]
	b.Detail.Complete = false
	a.Open = true
	b.Open = true
	r, _ := a.BeginRead()
	d.record(r)
	rb, _ := b.BeginRead()
	d.record(rb)
	d.reply("failure")
	if a.Failure == "" || b.Failure != "" {
		t.Fatal("same-name failure crossed")
	}
	d.reply("empty")
	if !b.Detail.Complete || a.Detail.Complete {
		t.Fatal("same-name result crossed")
	}
	r, _ = a.BeginRead()
	d.record(r)
	d.reply("wrong")
	if !a.Loading {
		t.Fatal("wrong window settled original")
	}
	a.Close()
	a.Open = true
	r, _ = a.BeginRead()
	d.record(r)
	a.Close()
	d.reply("complete")
	if a.Open || a.Detail.Complete {
		t.Fatal("close revived detail")
	}
}

func TestActivityGalleryOrderedDetail(t *testing.T) {
	s := New()
	s.Page = slices.Index(pageNames, "工具与公开思考详情")
	if s.Page < 0 {
		t.Fatal("missing activity page")
	}
	s.Activity.Cards[4].Open = true
	tt := ui.NewTester(s.View, 1280, 1800)
	tt.Advance(250 * time.Millisecond)
	if !tt.HasText("原引用位置一") || !tt.HasText("这段原文仍在两次图片引用之间。") || !tt.HasText("原引用位置二") {
		t.Fatal("same-library ordered media not composed")
	}
	shot(t, tt, "activity-ordered-detail")
	small := New()
	small.Page = s.Page
	small.Dark = false
	small.Activity.Cards[4].Open = true
	narrow := ui.NewTester(small.View, 390, 844)
	narrow.Advance(250 * time.Millisecond)
	small.Scroll[small.Page].Y = 450
	narrow.Frame()
	shot(t, narrow, "activity-ordered-narrow-head")
	small.Scroll[small.Page].Y = 1000
	narrow.Frame()
	shot(t, narrow, "activity-ordered-narrow-tail")
}
