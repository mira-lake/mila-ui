//go:build mila_enhanced

package mila

import (
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestRootHostReduceStopsTailImmediately(t *testing.T) {
	ref := MessageFlowRef{Session: "s", Window: "w"}
	s := NewMessageFlow(ref)
	p := MessageRecord{Key: "body", Kind: MessageAssistant, Text: "old", Reveal: MessageReveal{Historical: true, Revision: "history"}}
	s.Sync(ref, []MessageRound{{ID: "r", Records: []MessageRecord{p}}})
	reduced := false
	tt := ui.NewTester(func(c *ui.Context) {
		MessageFlow(c, s, MessageFlowOptions{BodyRenderer: RevealMessageBody, ReduceMotion: reduced})
	}, 700, 400)
	p.Text += " new tail"
	p.Reveal = MessageReveal{AppendTail: true, Revision: "accepted-append"}
	s.Sync(ref, []MessageRound{{ID: "r", Records: []MessageRecord{p}}})
	tt.Frame()
	if !tt.FramePending() {
		t.Fatal("tail was not active")
	}
	reduced = true
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("host preference did not stop existing tail")
	}
	reduced = false
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("same accepted event replayed after re-enabling motion")
	}
	if s.Rounds[0].Records[0].Reveal != p.Reveal {
		t.Fatal("presentation changed authoritative append evidence")
	}
}

func TestRootRemovingTailRendererStopsFrames(t *testing.T) {
	ref := MessageFlowRef{Session: "s", Window: "w"}
	s := NewMessageFlow(ref)
	p := MessageRecord{Key: "body", Kind: MessageAssistant, Text: "old", Reveal: MessageReveal{Historical: true, Revision: "history"}}
	s.Sync(ref, []MessageRound{{ID: "r", Records: []MessageRecord{p}}})
	enabled := true
	tt := ui.NewTester(func(c *ui.Context) {
		o := MessageFlowOptions{}
		if enabled {
			o.BodyRenderer = RevealMessageBody
		}
		MessageFlow(c, s, o)
	}, 700, 400)
	p.Text += " new tail"
	p.Reveal = MessageReveal{AppendTail: true, Revision: "accepted-append"}
	s.Sync(ref, []MessageRound{{ID: "r", Records: []MessageRecord{p}}})
	tt.Frame()
	if !tt.FramePending() {
		t.Fatal("tail was not active")
	}
	enabled = false
	tt.Frame()
	if tt.FramePending() {
		t.Fatal("immediate renderer continued the old tail")
	}
	tt.Advance(time.Second)
	if tt.FramePending() {
		t.Fatal("immediate renderer left the old tail redraw loop running")
	}
}

func TestRootFoldUsesActualViewport(t *testing.T) {
	for _, tc := range []struct {
		name     string
		height   float32
		animated bool
	}{
		{"clipped", 50, false}, {"unknown", 0, false}, {"invalid", float32(math.NaN()), false},
		{"unbounded", float32(math.Inf(1)), false}, {"short", 500, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ref := MessageFlowRef{Session: "s", Window: "w"}
			s := NewMessageFlow(ref)
			ar := ActivityRef{Session: "s", Window: "w", Turn: "r", Call: "c"}
			a := &ActivityState{Ref: ar, Source: "saved"}
			s.Sync(ref, []MessageRound{{ID: "r", Records: []MessageRecord{{Key: "p", Kind: MessageProcess, Phase: ProcessSucceeded, Activity: a, ActivityOptions: ActivityOptions{Ref: ar, Source: "saved", Name: "Process", Status: "Done"}}}}})
			s.SetFold(ProcessOnFinish)
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).Height(50).Clip().Children(func() { MessageFlow(c, s, MessageFlowOptions{ViewportHeight: tc.height}) })
			}, 700, 844)
			if err := tt.Click("› 过程 · 已加载 1 项"); err != nil {
				t.Fatal(err)
			}
			tt.Advance(time.Second)
			var group *messageGroupUI
			for _, g := range s.groups {
				group = g
			}
			if group == nil || group.ExpandedHeight <= 50 {
				t.Fatal("counterexample not tall enough")
			}
			if err := tt.Click("⌄ 过程 · 已加载 1 项"); err != nil {
				t.Fatal(err)
			}
			if group.Animate != tc.animated {
				t.Fatalf("animated=%v, want %v for viewport=%v", group.Animate, tc.animated, tc.height)
			}
		})
	}
}
