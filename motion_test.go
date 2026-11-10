//go:build mila_enhanced

package mila

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestWorkingMotionGeometryAndStop(t *testing.T) {
	ref := MetricsRef{Round: "r", Window: "w"}
	snap := MetricsSnapshot{Ref: ref, Metrics: []Metric{{ID: "total", Known: true, Label: "Token", Value: "100"}, {ID: "speed", Label: "速度", Missing: "未知"}}}
	active := true
	var detail ui.Rect
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(Theme(true))
		WorkingBar(c, WorkingBarOptions{MetricsOptions: MetricsOptions{Snapshot: snap, Slot: ref}, Visible: true, Status: "工作中", AnimateActivity: active})
	}, 390, 100)
	detail, _ = tt.Find("详情")
	snap.Metrics[0].Value = "101"
	tt.Frame()
	next, _ := tt.Find("详情")
	if detail != next {
		t.Fatal("numeric update moved fixed detail")
	}
	active = false
	tt.Frame()
	tt.Advance(2 * time.Second)
	if tt.FramePending() {
		t.Fatal("stopped sweep still requests frames")
	}
	active = true
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	tt.Frame()
	tt.Advance(time.Second)
	if tt.FramePending() {
		t.Fatal("reduced sweep")
	}
	tt.SetPreferences(ui.Preferences{})
	snap.Terminal = true
	tt.Frame()
	tt.Advance(time.Second)
	if tt.FramePending() {
		t.Fatal("terminal sweep")
	}
}
func TestManualFoldReversesAndKeepsCardIdentity(t *testing.T) {
	ref := MessageFlowRef{Session: "s", Window: "w"}
	s := NewMessageFlow(ref)
	ar := ActivityRef{Session: "s", Window: "w", Turn: "r", Call: "c"}
	a := &ActivityState{Ref: ar, Source: "saved"}
	s.Sync(ref, []MessageRound{{ID: "r", Records: []MessageRecord{{Key: "p", Kind: MessageProcess, Phase: ProcessSucceeded, Activity: a, ActivityOptions: ActivityOptions{Ref: ar, Source: "saved", Name: "原过程", Status: "完成"}}}}})
	s.SetFold(ProcessOnFinish)
	tt := ui.NewTester(func(c *ui.Context) { MessageFlow(c, s, MessageFlowOptions{ViewportHeight: 844}) }, 390, 844)
	tt.Click("› 过程 · 已加载 1 项")
	tt.Advance(250 * time.Millisecond)
	tt.Frame()
	if _, ok := tt.Find("原过程"); !ok {
		t.Fatal("did not open")
	}
	tt.Click("⌄ 过程 · 已加载 1 项")
	tt.Advance(60 * time.Millisecond)
	tt.Click("› 过程 · 已加载 1 项")
	tt.Advance(250 * time.Millisecond)
	if _, ok := tt.Find("原过程"); !ok {
		t.Fatal("reverse lost card")
	}
	if s.Rounds[0].Records[0].Activity != a {
		t.Fatal("replaced original state")
	}
	s.Sync(ref, s.Rounds)
	for _, g := range s.groups {
		if !g.Open || !g.Manual {
			t.Fatal("sync lost manual open")
		}
	}
}
func BenchmarkWorkingFrame13(b *testing.B) {
	for _, active := range []bool{false, true} {
		b.Run(fmt.Sprint("active=", active), func(b *testing.B) {
			ref := MetricsRef{Round: "r", Window: "w"}
			snap := MetricsSnapshot{Ref: ref}
			ids := []string{}
			for i := 0; i < 13; i++ {
				id := fmt.Sprint(i)
				ids = append(ids, id)
				snap.Metrics = append(snap.Metrics, Metric{ID: id, Known: true, Label: id, Value: "12345"})
			}
			tt := ui.NewTester(func(c *ui.Context) {
				WorkingBar(c, WorkingBarOptions{MetricsOptions: MetricsOptions{Snapshot: snap, Slot: ref, IDs: ids}, Visible: true, Status: "Working", AnimateActivity: active})
			}, 1280, 100)
			b.ReportAllocs()
			b.ResetTimer()
			for b.Loop() {
				tt.Advance(34 * time.Millisecond)
				tt.Frame()
			}
		})
	}
}

func TestFoldFrameSamples(t *testing.T) {
	ref := MessageFlowRef{Session: "s", Window: "w"}
	s := NewMessageFlow(ref)
	ar := ActivityRef{Session: "s", Window: "w", Turn: "r", Call: "c"}
	a := &ActivityState{Ref: ar, Source: "saved"}
	s.Sync(ref, []MessageRound{{ID: "r", Records: []MessageRecord{{Key: "p", Kind: MessageProcess, Phase: ProcessSucceeded, Activity: a, ActivityOptions: ActivityOptions{Ref: ar, Source: "saved", Name: "Original", Status: "Done"}}, {Key: "b", Kind: MessageAssistant, Text: "Tail anchor"}}}})
	s.SetFold(ProcessOnFinish)
	tt := ui.NewTester(func(c *ui.Context) {
		c.SetTheme(Theme(true))
		MessageFlow(c, s, MessageFlowOptions{ViewportHeight: 844})
	}, 390, 844)
	if err := tt.Click("› 过程 · 已加载 1 项"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(250 * time.Millisecond)
	tt.Frame()
	start, _ := tt.Find("Tail anchor")
	if err := tt.Click("⌄ 过程 · 已加载 1 项"); err != nil {
		t.Fatal(err)
	}
	save := func(name string) {
		if path := os.Getenv("MOTION_EVIDENCE"); path != "" {
			f, err := os.Create(filepath.Join(path, name+".png"))
			if err != nil {
				t.Fatal(err)
			}
			defer f.Close()
			if err := png.Encode(f, tt.Image()); err != nil {
				t.Fatal(err)
			}
		}
	}
	save("fold-000")
	tt.Advance(60 * time.Millisecond)
	save("fold-060")
	mid, _ := tt.Find("Tail anchor")
	tt.Advance(60 * time.Millisecond)
	save("fold-120")
	tt.Advance(60 * time.Millisecond)
	save("fold-180")
	end, _ := tt.Find("Tail anchor")
	t.Logf("tail y start=%g mid60=%g end180=%g", start.Y, mid.Y, end.Y)
	if !(start.Y > mid.Y && mid.Y > end.Y) {
		t.Fatal("no height interpolation")
	}
}
